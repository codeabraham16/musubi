package memory

// Persistencia de las transferencias de archivos (migración 60, internal/fleet/archivos.go).

import (
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	"musubi/internal/fleet"

	"github.com/google/uuid"
)

// ErrArchivoAjeno dice que la transferencia no existe, no es de esa máquina o no está en el estado que se
// pidió. El MISMO error para las tres, como en los comandos y las sesiones: distinguirlas sería un
// oráculo de qué transferencias existen en otras máquinas.
var ErrArchivoAjeno = errors.New("esa transferencia no existe, no es de este dispositivo o ya no está en ese estado")

const columnasArchivo = `id, device_id, project_id, principal, sentido, nombre, tamano, sha256, estado,
	consentimiento, creada, vence, terminada, error, borrado`

func horaTexto(t time.Time) string {
	if t.IsZero() {
		return ""
	}
	return t.UTC().Format(time.RFC3339Nano)
}

func textoHora(s string) time.Time {
	t, _ := time.Parse(time.RFC3339Nano, s)
	return t
}

func escanearArchivo(sc interface{ Scan(...any) error }) (fleet.Transferencia, error) {
	var (
		t                                            fleet.Transferencia
		sentido, estado, consent, creada, vence, fin string
		borrado                                      int
	)
	if err := sc.Scan(&t.ID, &t.DeviceID, &t.ProjectID, &t.Principal, &sentido, &t.Nombre, &t.Tamano, &t.SHA256,
		&estado, &consent, &creada, &vence, &fin, &t.Error, &borrado); err != nil {
		return fleet.Transferencia{}, err
	}
	t.Sentido, t.Estado, t.Consentimiento = fleet.SentidoArchivo(sentido), fleet.EstadoArchivo(estado), fleet.RespuestaAviso(consent)
	t.Creada, t.Vence, t.Terminada = textoHora(creada), textoHora(vence), textoHora(fin)
	t.Borrado = borrado != 0
	return t, nil
}

// AltaTransferencia registra una transferencia nueva. El estado inicial sólo puede ser
// `esperando_permiso` (máquina en `pide`) o `pendiente`; cualquier otro se normaliza a pendiente.
func (e *DbEngine) AltaTransferencia(t fleet.Transferencia) (fleet.Transferencia, error) {
	if strings.TrimSpace(t.DeviceID) == "" || strings.TrimSpace(t.ProjectID) == "" {
		return fleet.Transferencia{}, fmt.Errorf("una transferencia necesita dispositivo y proyecto")
	}
	if _, ok := fleet.CapDeSentido(t.Sentido); !ok {
		return fleet.Transferencia{}, fmt.Errorf("sentido de transferencia desconocido: %q", t.Sentido)
	}
	nombre, err := fleet.ValidarNombreArchivo(t.Nombre)
	if err != nil {
		return fleet.Transferencia{}, err
	}
	t.Nombre = nombre
	if t.ID == "" {
		t.ID = uuid.NewString()
	}
	if t.Estado != fleet.ArchivoEsperandoPermiso {
		t.Estado = fleet.ArchivoPendiente
	}
	if t.Creada.IsZero() {
		t.Creada = time.Now().UTC()
	}
	if t.Vence.IsZero() {
		t.Vence = t.Creada.Add(fleet.ArchivoVidaMax)
	}
	_, err = e.db.Exec(`INSERT INTO device_files (`+columnasArchivo+`)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, '', ?, ?, '', '', 0)`,
		t.ID, t.DeviceID, t.ProjectID, t.Principal, string(t.Sentido), t.Nombre, t.Tamano, t.SHA256,
		string(t.Estado), horaTexto(t.Creada), horaTexto(t.Vence))
	if err != nil {
		return fleet.Transferencia{}, fmt.Errorf("error al registrar la transferencia: %w", err)
	}
	return t, nil
}

// Transferencia lee una por id.
func (e *DbEngine) Transferencia(id string) (fleet.Transferencia, bool, error) {
	t, err := escanearArchivo(e.db.QueryRow(`SELECT `+columnasArchivo+` FROM device_files WHERE id = ?`, strings.TrimSpace(id)))
	if errors.Is(err, sql.ErrNoRows) {
		return fleet.Transferencia{}, false, nil
	}
	if err != nil {
		return fleet.Transferencia{}, false, fmt.Errorf("error al leer la transferencia: %w", err)
	}
	return t, true, nil
}

// TransferenciasDe lista las de una máquina, las más nuevas primero.
func (e *DbEngine) TransferenciasDe(deviceID string, limite int) ([]fleet.Transferencia, error) {
	if limite <= 0 || limite > 500 {
		limite = 100
	}
	rows, err := e.db.Query(`SELECT `+columnasArchivo+` FROM device_files WHERE device_id = ?
		ORDER BY creada DESC LIMIT ?`, deviceID, limite)
	if err != nil {
		return nil, fmt.Errorf("error al listar transferencias: %w", err)
	}
	defer rows.Close()
	var out []fleet.Transferencia
	for rows.Next() {
		t, err := escanearArchivo(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, t)
	}
	return out, rows.Err()
}

// ResponderConsentimientoDeArchivo registra lo que contestó la persona de la máquina. Sí → la
// transferencia pasa a `pendiente`; cualquier otra respuesta → `sin_permiso`, terminada. Sólo
// mueve una que esté esperando permiso EN ESA MÁQUINA.
func (e *DbEngine) ResponderConsentimientoDeArchivo(deviceID, id string, r fleet.RespuestaAviso, ahora time.Time) error {
	deviceID, id = strings.TrimSpace(deviceID), strings.TrimSpace(id)
	if deviceID == "" || id == "" || !r.Valida() {
		return ErrArchivoAjeno
	}
	estado, fin := fleet.ArchivoSinPermiso, horaTexto(ahora)
	if r.Concede() {
		estado, fin = fleet.ArchivoPendiente, ""
	}
	res, err := e.db.Exec(`UPDATE device_files SET estado = ?, consentimiento = ?, terminada = ?
		WHERE id = ? AND device_id = ? AND estado = ?`,
		string(estado), string(r), fin, id, deviceID, string(fleet.ArchivoEsperandoPermiso))
	if err != nil {
		return fmt.Errorf("error al registrar el consentimiento del archivo: %w", err)
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ErrArchivoAjeno
	}
	return nil
}

// CompletarSubida guarda tamaño y huella de lo que el agente subió en un `traer`. No termina la
// transferencia: eso lo hace TerminarTransferencia, para que las dos cosas no se crucen.
func (e *DbEngine) CompletarSubida(deviceID, id string, tamano int64, sha string) error {
	res, err := e.db.Exec(`UPDATE device_files SET tamano = ?, sha256 = ?
		WHERE id = ? AND device_id = ? AND sentido = 'traer' AND estado = ?`,
		tamano, sha, id, deviceID, string(fleet.ArchivoPendiente))
	if err != nil {
		return fmt.Errorf("error al guardar la subida: %w", err)
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ErrArchivoAjeno
	}
	return nil
}

// TerminarTransferencia la cierra con `terminado` o `fallido`. Sólo cierra una pendiente de esa
// máquina: una ya terminada no se reescribe.
func (e *DbEngine) TerminarTransferencia(deviceID, id string, estado fleet.EstadoArchivo, motivo string, ahora time.Time) error {
	if estado != fleet.ArchivoTerminado && estado != fleet.ArchivoFallido {
		return fmt.Errorf("una transferencia se termina sólo como terminado o fallido, no %q", estado)
	}
	res, err := e.db.Exec(`UPDATE device_files SET estado = ?, error = ?, terminada = ?
		WHERE id = ? AND device_id = ? AND estado = ?`,
		string(estado), fleet.RecortarRunas(motivo, 500), horaTexto(ahora), id, deviceID, string(fleet.ArchivoPendiente))
	if err != nil {
		return fmt.Errorf("error al terminar la transferencia: %w", err)
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ErrArchivoAjeno
	}
	return nil
}

// MarcarArchivoBorrado deja constancia de que el contenido ya no está en el disco del cerebro.
func (e *DbEngine) MarcarArchivoBorrado(id string) error {
	_, err := e.db.Exec(`UPDATE device_files SET borrado = 1 WHERE id = ?`, id)
	return err
}

// ArchivosParaBorrar devuelve los ids cuyo contenido ya no tiene por qué estar en disco: los
// terminados hace más de la retención, y los que no terminaron y vencieron.
func (e *DbEngine) ArchivosParaBorrar(ahora time.Time) ([]string, error) {
	rows, err := e.db.Query(`SELECT ` + columnasArchivo + ` FROM device_files WHERE borrado = 0`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []string
	for rows.Next() {
		t, err := escanearArchivo(rows)
		if err != nil {
			return nil, err
		}
		switch {
		case t.Vencida(ahora):
			out = append(out, t.ID)
		case t.Estado.Terminal() && (t.Sentido == fleet.ArchivoPoner || ahora.Sub(t.Terminada) > fleet.ArchivoRetencion):
			// Lo que se mandó ya está en la máquina: el cerebro no lo necesita más. Lo que se
			// bajó se guarda la retención, para que alguien lo descargue.
			out = append(out, t.ID)
		}
	}
	return out, rows.Err()
}

// FijarCapsDevice reemplaza las capacidades del APARATO. Es el segundo candado de la 4c-5 y lo usa
// sólo el comando `musubi fleet caps`, que corre DENTRO del server: ninguna tool remota lo llama.
// Valida contra la matriz del tier (una capacidad que el tier no sabe honrar no se guarda).
func (e *DbEngine) FijarCapsDevice(deviceID string, caps []fleet.Cap) (bool, error) {
	var tier string
	err := e.db.QueryRow(`SELECT tier FROM devices WHERE id = ? AND revoked = 0`, deviceID).Scan(&tier)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("error al leer el dispositivo: %w", err)
	}
	for _, c := range caps {
		if !fleet.TierAdmite(fleet.Tier(tier), c) {
			return false, fmt.Errorf("%w: el tier %s no sabe honrar %q", fleet.ErrCapFueraDeTier, tier, c)
		}
	}
	res, err := e.db.Exec(`UPDATE devices SET caps = ? WHERE id = ? AND revoked = 0`, fleet.CapsComoTexto(caps), deviceID)
	if err != nil {
		return false, fmt.Errorf("error al fijar las capacidades: %w", err)
	}
	n, _ := res.RowsAffected()
	return n > 0, nil
}
