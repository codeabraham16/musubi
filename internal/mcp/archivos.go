package mcp

// archivos.go es PASAR ARCHIVOS POR LA FLOTA del lado del cerebro (panel de la flota 4c, C1).
// El dominio y el porqué de cada decisión están en internal/fleet/archivos.go; acá están las
// puertas y el orden en que se cruzan.
//
// ────────────────────────────────────────────────────────────────────────────────────────────
// LAS PUERTAS
//
// De PERSONA (registro de principals, igual que /mcp):
//   - PUT  /fleet/files/send?device=&name=[&project=]  el cuerpo crudo es el archivo (≤100 MB)
//   - GET  /fleet/files/download?id=                   lo que se bajó de una máquina
//   - y por /mcp: musubi_fleet_file_get (pedir que se baje uno) y musubi_fleet_files (la bitácora)
//
// Del AGENTE (token de la máquina, tabla `devices`, igual que el latido):
//   - GET  /fleet/files/agent/info?id=      qué hay que hacer: sentido, nombre, tamaño, huella
//   - GET  /fleet/files/agent/content?id=   el contenido de un `poner` (admite Range)
//   - PUT  /fleet/files/agent/upload?id=    el contenido de un `traer`, con X-Musubi-SHA256
//   - POST /fleet/files/agent/done?id=      cómo terminó, con la huella de lo que quedó escrito
//
// EL ORDEN DE LAS COMPUERTAS es el de la shell, por la decisión 4c-4 («la misma regla que la
// consola»): existe y podés (los dos candados, 4c-5) → `prohibido` veta → cuatro ojos → `pide`
// pregunta → `avisa` avisa. Inexistente y sin permiso dan la misma respuesta.
//
// CUATRO OJOS TODAVÍA NO TIENE CAMINO PARA ARCHIVOS: una máquina que los exige RECHAZA la
// transferencia. Cerrado ante la duda: dejarla pasar sería saltear la aprobación que el dueño
// pidió para esa máquina, y armar la aprobación de archivos es trabajo aparte.
// ────────────────────────────────────────────────────────────────────────────────────────────

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"musubi/internal/fleet"
	"musubi/internal/logx"
	"musubi/internal/memory"

	"github.com/google/uuid"
)

const (
	archivoMandarPath = "/fleet/files/send"
	archivoBajarPath  = "/fleet/files/download"
	// Las rutas del agente van como LITERALES y no como fleet.RutaArchivoAgente*: la guarda de
	// los oráculos (rechazo_no_es_oraculo_en_ninguna_puerta_test.go) lee el valor de cada ruta del
	// código fuente y sólo sabe leer un literal. Que coincidan con las del dominio —las que pide el
	// agente— lo prueba TestElAgenteDeVerdadAtiendeLosDosSentidos, que hace hablar a los dos.
	archivoAgenteInfo   = "/fleet/files/agent/info"
	archivoAgenteBajar  = "/fleet/files/agent/content"
	archivoAgenteSubir  = "/fleet/files/agent/upload"
	archivoAgenteTermin = "/fleet/files/agent/done"
	// cabeceraHuella es la huella que manda el agente con lo que sube: el cerebro la recalcula y
	// tienen que coincidir, así que un corte a mitad del camino no queda guardado como el archivo.
	cabeceraHuella = fleet.CabeceraHuella
	// plazoDeTransferencia es cuánto puede durar UN request que mueve un archivo. El ReadTimeout
	// del server (30 s) está pensado para /mcp y cortaría una subida legítima de 100 MB; acá se
	// corre, pero con techo, para que un cliente lento a propósito no tenga la conexión para siempre.
	plazoDeTransferencia = fleet.ComandoTimeoutMax
)

var (
	avisoArchivoPoner = avisoDeAcceso{"le está mandando un archivo a la carpeta de entrega de esta máquina.", fleet.HechoCanalArchivoPoner, "archivo:poner", fleet.OrigenPersona}
	avisoArchivoTraer = avisoDeAcceso{"está bajando un archivo de la carpeta de entrega de esta máquina.", fleet.HechoCanalArchivoTraer, "archivo:traer", fleet.OrigenPersona}
)

func avisoDeArchivo(s fleet.SentidoArchivo) avisoDeAcceso {
	if s == fleet.ArchivoTraer {
		return avisoArchivoTraer
	}
	return avisoArchivoPoner
}

func opDeArchivo(s fleet.SentidoArchivo) (string, fleet.TipoDeHecho) {
	if s == fleet.ArchivoTraer {
		return fleet.OpArchivoTraer, fleet.HechoCanalArchivoTraer
	}
	return fleet.OpArchivoPoner, fleet.HechoCanalArchivoPoner
}

// ── El almacén: el contenido mientras viaja ─────────────────────────────────────────────────

func (s *McpServer) dirArchivos() string {
	return filepath.Join(s.projectPath, ".musubi", "archivos")
}

// rutaContenido es la ÚNICA forma de pasar de un id a una ruta, y sólo acepta un UUID: el id
// viene en la URL y, sin esto, un `../` lo convertiría en una lectura de cualquier archivo.
func (s *McpServer) rutaContenido(id string) (string, bool) {
	u, err := uuid.Parse(id)
	if err != nil || u.String() != id {
		return "", false
	}
	return filepath.Join(s.dirArchivos(), id), true
}

// guardarContenido copia el cuerpo al almacén, con el tope y la huella al vuelo. Escribe a un
// temporal y lo renombra al final: un corte a mitad nunca deja un archivo con el nombre bueno.
func (s *McpServer) guardarContenido(id string, r io.Reader) (int64, string, error) {
	ruta, ok := s.rutaContenido(id)
	if !ok {
		return 0, "", fmt.Errorf("id de transferencia inválido")
	}
	if err := os.MkdirAll(s.dirArchivos(), 0o700); err != nil {
		return 0, "", err
	}
	tmp := ruta + ".parcial"
	f, err := os.OpenFile(tmp, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if err != nil {
		return 0, "", err
	}
	h := sha256.New()
	n, err := io.Copy(io.MultiWriter(f, h), io.LimitReader(r, fleet.ArchivoMaxBytes+1))
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	switch {
	case err != nil:
	case n > fleet.ArchivoMaxBytes:
		err = fleet.ErrArchivoGrande
	case n == 0:
		err = fleet.ErrArchivoVacio
	}
	if err != nil {
		_ = os.Remove(tmp)
		return 0, "", err
	}
	if err := os.Rename(tmp, ruta); err != nil {
		_ = os.Remove(tmp)
		return 0, "", err
	}
	return n, hex.EncodeToString(h.Sum(nil)), nil
}

func (s *McpServer) borrarContenido(id string) {
	if ruta, ok := s.rutaContenido(id); ok {
		_ = os.Remove(ruta)
		_ = os.Remove(ruta + ".parcial")
	}
}

// purgarArchivos borra del disco lo que ya no hace falta y lo deja anotado. Corre cada vez que
// nace una transferencia (la bitácora es de sólo lectura y no escribe): no hace falta un reloj
// aparte, y lo peor que pasa sin uso es que unos archivos esperen en una carpeta 0700.
func (s *McpServer) purgarArchivos(ahora time.Time) {
	ids, err := s.engine.ArchivosParaBorrar(ahora)
	if err != nil {
		logx.Warn("flota: no se pudo listar qué archivos borrar", "error", err)
		return
	}
	for _, id := range ids {
		s.borrarContenido(id)
		if err := s.engine.MarcarArchivoBorrado(id); err != nil {
			logx.Warn("flota: no se pudo marcar un archivo como borrado", "id", id, "error", err)
		}
	}
}

// ── Las compuertas, en el orden de la consola ───────────────────────────────────────────────

// puertaDeArchivo decide si esta persona puede mover un archivo en ese sentido sobre esa máquina.
// Devuelve la máquina, o el error que hay que contestar tal cual.
func (s *McpServer) puertaDeArchivo(p *Principal, proyectoDeclarado, nombreDevice string, sentido fleet.SentidoArchivo) (fleet.Device, string, *RpcError) {
	capNecesaria, ok := fleet.CapDeSentido(sentido)
	if !ok {
		return fleet.Device{}, "", rpcErrorf(codeInvalidParams, "sentido desconocido")
	}
	nombre := strings.TrimSpace(nombreDevice)
	if nombre == "" {
		return fleet.Device{}, "", rpcErrorf(codeInvalidParams, "falta `device`: en qué máquina")
	}
	proyecto := fleetReadScopeFor(p, proyectoDeclarado)
	if proyecto == "" {
		return fleet.Device{}, "", rpcErrorf(codeInvalidParams, "no se pudo determinar el proyecto: declaralo en `project`")
	}
	d, existe, err := s.engine.DevicePorNombre(proyecto, nombre)
	if err != nil {
		return fleet.Device{}, "", rpcErrorf(codeInternalError, "%v", err)
	}
	// LOS DOS CANDADOS (4c-5), en una sola pregunta: PuedeSobreDevice mira primero el APARATO
	// (d.Permite: la máquina tiene que tener la capacidad en sus Caps, y eso se pone a mano dentro
	// del server) y después la CREDENCIAL (su sección `fleet:`). Inexistente y sin permiso, igual.
	if !existe || !PuedeSobreDevice(p, d, capNecesaria) {
		return fleet.Device{}, "", rpcErrorf(codeUnauthorized,
			"no podés %s en %q: o no existe en el proyecto %q, o falta la capacidad `%s` — en la máquina (se le agrega dentro del server con `musubi fleet-caps`) o en tu credencial (sección `fleet:` de principals.yaml). Mandar y bajar son permisos distintos.",
			map[fleet.SentidoArchivo]string{fleet.ArchivoPoner: "mandar un archivo", fleet.ArchivoTraer: "bajar un archivo"}[sentido],
			nombre, proyecto, capNecesaria)
	}
	if consent := d.ConsentimientoEfectivo(); consent.Bloquea() {
		return fleet.Device{}, "", rpcErrorf(codeUnauthorized,
			"no se pasan archivos con %q: %v. El grado configurado es %q (un `pide` en una máquina que no puede preguntar se endurece a prohibido).",
			nombre, fleet.ErrConsentimientoProhibido, d.Consentimiento)
	}
	if d.RequiereAprobacion {
		return fleet.Device{}, "", rpcErrorf(codeUnauthorized,
			"%q exige cuatro ojos y pasar archivos todavía no tiene aprobación: se rechaza en vez de saltearla. Quitale el requisito o esperá a que exista la aprobación de archivos.", nombre)
	}
	if d.Capver < fleet.CapverArchivos {
		return fleet.Device{}, "", rpcErrorf(codeInvalidParams,
			"el agente de %q declara el contrato %d y pasar archivos necesita el %d: actualizá el agente de esa máquina.", nombre, d.Capver, fleet.CapverArchivos)
	}
	return d, proyecto, nil
}

// arrancarTransferencia registra la transferencia y la pone en camino según el consentimiento.
// En `pide` sólo pregunta: la operación se encola recién con el sí (responderConsentimientoDeArchivo).
func (s *McpServer) arrancarTransferencia(d fleet.Device, p *Principal, t fleet.Transferencia, ahora time.Time) (fleet.Transferencia, error) {
	pide := d.ConsentimientoEfectivo() == fleet.ConsentimientoPide
	if pide {
		t.Estado = fleet.ArchivoEsperandoPermiso
	}
	t, err := s.engine.AltaTransferencia(t)
	if err != nil {
		return t, err
	}
	quien := nombrePrincipal(p)
	if pide {
		que := "MANDAR el archivo «%s» a la carpeta de entrega de esta máquina"
		if t.Sentido == fleet.ArchivoTraer {
			que = "BAJAR el archivo «%s» de la carpeta de entrega de esta máquina"
		}
		texto := fmt.Sprintf("Musubi: %s pide permiso para "+que+". ¿Lo permitís?",
			fleet.RecortarRunas(quien, 64), fleet.RecortarRunas(t.Nombre, 80))
		_, clase := opDeArchivo(t.Sentido)
		_, err := s.engine.EncolarComando(fleet.Comando{
			DeviceID: d.ID, ProjectID: d.ProjectID, Principal: quien, Origen: fleet.OrigenPersona,
			Argv: []string{comandoPreguntar, t.ID, texto}, Clasificacion: clase,
			Timeout: fleet.ComandoTimeoutDefault,
		})
		return t, err
	}
	if d.ConsentimientoEfectivo().AvisaAlUsuario() {
		s.encolarAvisoDeAcceso(d, p, avisoDeArchivo(t.Sentido))
	}
	return t, s.encolarOpDeArchivo(d, t)
}

func (s *McpServer) encolarOpDeArchivo(d fleet.Device, t fleet.Transferencia) error {
	op, clase := opDeArchivo(t.Sentido)
	_, err := s.engine.EncolarComando(fleet.Comando{
		DeviceID: d.ID, ProjectID: d.ProjectID, Principal: t.Principal, Origen: fleet.OrigenPersona,
		Argv: []string{op, t.ID}, Clasificacion: clase, Timeout: fleet.ComandoTimeoutMax,
	})
	return err
}

// responderConsentimientoDeArchivo es el tercer intento de la respuesta a `musubi:preguntar`
// (fleet_http.go): pantalla, shell y archivo comparten la pregunta, y el id es de una sola tabla.
// Con el sí, encola la operación; la máquina se relee para no encolarle nada a una revocada.
func (s *McpServer) responderConsentimientoDeArchivo(deviceID, id string, r fleet.RespuestaAviso, ahora time.Time) error {
	if err := s.engine.ResponderConsentimientoDeArchivo(deviceID, id, r, ahora); err != nil {
		return err
	}
	if !r.Concede() {
		return nil
	}
	t, ok, err := s.engine.Transferencia(id)
	if err != nil || !ok {
		return fmt.Errorf("la transferencia %s no se pudo releer después del sí: %v", id, err)
	}
	d, ok, err := s.engine.DevicePorID(deviceID)
	if err != nil || !ok {
		return fmt.Errorf("la máquina %s no se pudo releer después del sí: %v", deviceID, err)
	}
	if c, _ := fleet.CapDeSentido(t.Sentido); !d.Permite(c) {
		_ = s.engine.TerminarTransferencia(deviceID, id, fleet.ArchivoFallido, "la máquina perdió la capacidad mientras se esperaba el permiso", ahora)
		return nil
	}
	return s.encolarOpDeArchivo(d, t)
}

// ── Las puertas de persona ──────────────────────────────────────────────────────────────────

// personaParaArchivos autentica y EXIGE identidad. El modo de un solo token (legacy) y la
// confianza local no tienen nombre que poner en la bitácora, y mover archivos sin saber quién lo
// hizo no se ofrece.
func personaParaArchivos(opt httpOptions, w http.ResponseWriter, r *http.Request) (*Principal, bool) {
	p, ok := autenticarPersona(opt, w, r)
	if !ok {
		return nil, false
	}
	if p == nil {
		http.Error(w, "pasar archivos exige una credencial con nombre (registro de principals)", http.StatusForbidden)
		return nil, false
	}
	return p, true
}

func jsonDeArchivo(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func statusDeRpc(e *RpcError) int {
	if e != nil && e.Code == codeUnauthorized {
		return http.StatusForbidden
	}
	return http.StatusBadRequest
}

func (s *McpServer) handlerArchivoMandar(opt httpOptions) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPut {
			w.Header().Set("Allow", "PUT")
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		p, ok := personaParaArchivos(opt, w, r)
		if !ok {
			return
		}
		q := r.URL.Query()
		nombre, err := fleet.ValidarNombreArchivo(q.Get("name"))
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		if r.ContentLength > fleet.ArchivoMaxBytes {
			http.Error(w, fleet.ErrArchivoGrande.Error(), http.StatusRequestEntityTooLarge)
			return
		}
		d, proyecto, rpcErr := s.puertaDeArchivo(p, q.Get("project"), q.Get("device"), fleet.ArchivoPoner)
		if rpcErr != nil {
			http.Error(w, rpcErr.Message, statusDeRpc(rpcErr))
			return
		}
		// Las dos fechas límite: la de LECTURA para recibir el cuerpo, y la de ESCRITURA porque la
		// del server corre desde que llegó el pedido y vencería antes de contestar una subida larga.
		rc := http.NewResponseController(w)
		_ = rc.SetReadDeadline(time.Now().Add(plazoDeTransferencia))
		_ = rc.SetWriteDeadline(time.Now().Add(plazoDeTransferencia + 30*time.Second))
		id := uuid.NewString()
		tam, huella, err := s.guardarContenido(id, r.Body)
		if err != nil {
			status := http.StatusBadRequest
			if errors.Is(err, fleet.ErrArchivoGrande) {
				status = http.StatusRequestEntityTooLarge
			}
			http.Error(w, err.Error(), status)
			return
		}
		ahora := time.Now().UTC()
		s.purgarArchivos(ahora)
		t, err := s.arrancarTransferencia(d, p, fleet.Transferencia{
			ID: id, DeviceID: d.ID, ProjectID: proyecto, Principal: nombrePrincipal(p),
			Sentido: fleet.ArchivoPoner, Nombre: nombre, Tamano: tam, SHA256: huella, Creada: ahora,
		}, ahora)
		if err != nil && t.ID == "" {
			s.borrarContenido(id)
			http.Error(w, "no se pudo registrar la transferencia", http.StatusInternalServerError)
			return
		}
		if err != nil {
			logx.Warn("flota: la transferencia quedó registrada pero no se pudo encolar", "id", t.ID, "error", err)
		}
		jsonDeArchivo(w, http.StatusAccepted, respuestaDeTransferencia(t, d, ahora))
	}
}

func (s *McpServer) handlerArchivoBajar(opt httpOptions) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			w.Header().Set("Allow", "GET, HEAD")
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		p, ok := personaParaArchivos(opt, w, r)
		if !ok {
			return
		}
		const noHay = "esa transferencia no existe, no es tuya para bajar o ya no está"
		t, hay, err := s.engine.Transferencia(r.URL.Query().Get("id"))
		if err != nil {
			http.Error(w, "registry unavailable", http.StatusServiceUnavailable)
			return
		}
		var d fleet.Device
		if hay {
			d, hay, err = s.engine.DevicePorID(t.DeviceID)
		}
		// Bajar lo que se trajo exige `files:get` sobre ESA máquina, hoy: quien lo pidió y perdió
		// la capacidad ya no lo baja. Mismo mensaje para todo, por el oráculo.
		if err != nil || !hay || t.Sentido != fleet.ArchivoTraer || t.EstadoActual(time.Now()) != fleet.ArchivoTerminado ||
			t.Borrado || !PuedeVerHistorialDeDevice(p, d, fleet.CapFilesGet) {
			http.Error(w, noHay, http.StatusNotFound)
			return
		}
		ruta, _ := s.rutaContenido(t.ID)
		f, err := os.Open(ruta)
		if err != nil {
			http.Error(w, noHay, http.StatusNotFound)
			return
		}
		defer f.Close()
		_ = http.NewResponseController(w).SetWriteDeadline(time.Now().Add(plazoDeTransferencia))
		w.Header().Set("Content-Type", "application/octet-stream")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("Content-Disposition", mime.FormatMediaType("attachment", map[string]string{"filename": t.Nombre}))
		w.Header().Set(cabeceraHuella, t.SHA256)
		http.ServeContent(w, r, "", t.Terminada, f)
	}
}

func respuestaDeTransferencia(t fleet.Transferencia, d fleet.Device, ahora time.Time) map[string]any {
	out := map[string]any{
		"transfer_id": t.ID, "device": d.Name, "sentido": string(t.Sentido), "nombre": t.Nombre,
		"estado": string(t.EstadoActual(ahora)), "carpeta": fleet.CarpetaEntrega(d.OS),
		"creada": t.Creada.UTC().Format(time.RFC3339), "vence": t.Vence.UTC().Format(time.RFC3339),
	}
	if t.Tamano > 0 {
		out["tamano"] = t.Tamano
	}
	if t.SHA256 != "" {
		out["sha256"] = t.SHA256
	}
	if t.Principal != "" {
		out["principal"] = t.Principal
	}
	if t.Consentimiento != "" {
		out["consentimiento"] = string(t.Consentimiento)
	}
	if t.Error != "" {
		out["error"] = t.Error
	}
	if !t.Terminada.IsZero() {
		out["terminada"] = t.Terminada.UTC().Format(time.RFC3339)
	}
	switch t.EstadoActual(ahora) {
	case fleet.ArchivoEsperandoPermiso:
		out["aviso"] = "esta máquina pide el permiso de quien la usa. Se le preguntó; el agente recoge la pregunta en su próximo latido y el diálogo espera " + fleet.AvisoTimeout.String() + ". Mirá cómo sigue con musubi_fleet_files."
	case fleet.ArchivoPendiente:
		out["aviso"] = "encolado: el agente lo toma en su próximo latido (hasta 30 s). Mirá cómo sigue con musubi_fleet_files."
	case fleet.ArchivoTerminado:
		if t.Sentido == fleet.ArchivoTraer && !t.Borrado {
			out["descarga"] = archivoBajarPath + "?id=" + t.ID
		}
	}
	return out
}

// ── Las puertas del agente ──────────────────────────────────────────────────────────────────

// transferenciaDelAgente autentica la máquina y devuelve la transferencia SI es suya, está
// pendiente y la máquina tiene la capacidad de ese sentido. Todo lo demás es el mismo 404.
func (s *McpServer) transferenciaDelAgente(limiter *authLimiter, auditoria *registroDeAuth, w http.ResponseWriter, r *http.Request) (fleet.Device, fleet.Transferencia, bool) {
	d, ok := s.autenticarDevice(limiter, auditoria, w, r)
	if !ok {
		return fleet.Device{}, fleet.Transferencia{}, false
	}
	t, hay, err := s.engine.Transferencia(r.URL.Query().Get("id"))
	if err != nil {
		http.Error(w, "registry unavailable", http.StatusServiceUnavailable)
		return fleet.Device{}, fleet.Transferencia{}, false
	}
	c, _ := fleet.CapDeSentido(t.Sentido)
	if !hay || t.DeviceID != d.ID || t.EstadoActual(time.Now()) != fleet.ArchivoPendiente || !d.Permite(c) {
		http.Error(w, "esa transferencia no es de esta máquina o ya no está pendiente", http.StatusNotFound)
		return fleet.Device{}, fleet.Transferencia{}, false
	}
	return d, t, true
}

func (s *McpServer) handlerArchivoAgenteInfo(limiter *authLimiter, auditoria *registroDeAuth) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		d, t, ok := s.transferenciaDelAgente(limiter, auditoria, w, r)
		if !ok {
			return
		}
		jsonDeArchivo(w, http.StatusOK, map[string]any{
			"id": t.ID, "sentido": string(t.Sentido), "nombre": t.Nombre, "tamano": t.Tamano,
			"sha256": t.SHA256, "carpeta": fleet.CarpetaEntrega(d.OS), "tope": fleet.ArchivoMaxBytes,
		})
	}
}

func (s *McpServer) handlerArchivoAgenteBajar(limiter *authLimiter, auditoria *registroDeAuth) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		_, t, ok := s.transferenciaDelAgente(limiter, auditoria, w, r)
		if !ok {
			return
		}
		if t.Sentido != fleet.ArchivoPoner {
			http.Error(w, "esta transferencia no tiene contenido para bajar", http.StatusConflict)
			return
		}
		ruta, _ := s.rutaContenido(t.ID)
		f, err := os.Open(ruta)
		if err != nil {
			http.Error(w, "el contenido ya no está", http.StatusGone)
			return
		}
		defer f.Close()
		_ = http.NewResponseController(w).SetWriteDeadline(time.Now().Add(plazoDeTransferencia))
		w.Header().Set("Content-Type", "application/octet-stream")
		w.Header().Set(cabeceraHuella, t.SHA256)
		http.ServeContent(w, r, "", t.Creada, f)
	}
}

func (s *McpServer) handlerArchivoAgenteSubir(limiter *authLimiter, auditoria *registroDeAuth) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPut {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		d, t, ok := s.transferenciaDelAgente(limiter, auditoria, w, r)
		if !ok {
			return
		}
		if t.Sentido != fleet.ArchivoTraer || t.SHA256 != "" {
			http.Error(w, "esta transferencia no espera una subida", http.StatusConflict)
			return
		}
		declarada, err := fleet.ValidarSHA256(r.Header.Get(cabeceraHuella))
		if err != nil {
			http.Error(w, "falta "+cabeceraHuella+" con la huella de lo que se sube", http.StatusBadRequest)
			return
		}
		if r.ContentLength > fleet.ArchivoMaxBytes {
			_ = s.engine.TerminarTransferencia(d.ID, t.ID, fleet.ArchivoFallido, fleet.ErrArchivoGrande.Error(), time.Now())
			http.Error(w, fleet.ErrArchivoGrande.Error(), http.StatusRequestEntityTooLarge)
			return
		}
		// Las dos fechas límite: la de LECTURA para recibir el cuerpo, y la de ESCRITURA porque la
		// del server corre desde que llegó el pedido y vencería antes de contestar una subida larga.
		rc := http.NewResponseController(w)
		_ = rc.SetReadDeadline(time.Now().Add(plazoDeTransferencia))
		_ = rc.SetWriteDeadline(time.Now().Add(plazoDeTransferencia + 30*time.Second))
		tam, huella, err := s.guardarContenido(t.ID, r.Body)
		if err != nil {
			if errors.Is(err, fleet.ErrArchivoGrande) || errors.Is(err, fleet.ErrArchivoVacio) {
				_ = s.engine.TerminarTransferencia(d.ID, t.ID, fleet.ArchivoFallido, err.Error(), time.Now())
			}
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		if huella != declarada {
			// Lo que llegó no es lo que el agente dice que mandó: se tira, y el agente puede
			// reintentar mientras la transferencia siga pendiente.
			s.borrarContenido(t.ID)
			http.Error(w, "la huella no coincide con lo que llegó", http.StatusUnprocessableEntity)
			return
		}
		if err := s.engine.CompletarSubida(d.ID, t.ID, tam, huella); err != nil {
			s.borrarContenido(t.ID)
			http.Error(w, "esa transferencia ya no espera una subida", http.StatusConflict)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	}
}

// cuerpoArchivoTerminado es lo que dice el agente al terminar. `SHA256` es la huella de lo que
// quedó ESCRITO en la carpeta (poner) o de lo que leyó (traer): el cerebro la compara con la suya.
type cuerpoArchivoTerminado struct {
	OK     bool   `json:"ok"`
	SHA256 string `json:"sha256"`
	Error  string `json:"error"`
}

func (s *McpServer) handlerArchivoAgenteTerminar(limiter *authLimiter, auditoria *registroDeAuth) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		d, t, ok := s.transferenciaDelAgente(limiter, auditoria, w, r)
		if !ok {
			return
		}
		var c cuerpoArchivoTerminado
		if err := json.NewDecoder(io.LimitReader(r.Body, 8<<10)).Decode(&c); err != nil {
			http.Error(w, "cuerpo inválido", http.StatusBadRequest)
			return
		}
		estado, motivo := fleet.ArchivoFallido, strings.TrimSpace(c.Error)
		if c.OK {
			huella, err := fleet.ValidarSHA256(c.SHA256)
			switch {
			case t.SHA256 == "":
				motivo = "el agente dio por terminado un archivo que nunca subió"
			case err != nil || huella != t.SHA256:
				motivo = "la huella de lo que quedó en la máquina no coincide con la del cerebro"
			default:
				estado, motivo = fleet.ArchivoTerminado, ""
			}
		}
		if motivo == "" && estado == fleet.ArchivoFallido {
			motivo = "el agente no dijo por qué"
		}
		ahora := time.Now().UTC()
		if err := s.engine.TerminarTransferencia(d.ID, t.ID, estado, motivo, ahora); err != nil {
			if errors.Is(err, memory.ErrArchivoAjeno) {
				http.Error(w, "esa transferencia ya no está pendiente", http.StatusConflict)
				return
			}
			http.Error(w, "registry unavailable", http.StatusServiceUnavailable)
			return
		}
		if t.Sentido == fleet.ArchivoPoner {
			s.borrarContenido(t.ID)
			_ = s.engine.MarcarArchivoBorrado(t.ID)
		}
		w.WriteHeader(http.StatusNoContent)
	}
}

// ── Las tools ───────────────────────────────────────────────────────────────────────────────

func (s *McpServer) toolFleetFileGet(ctx context.Context, raw json.RawMessage) (interface{}, *RpcError) {
	p := principalFrom(ctx)
	var args struct {
		Device  string `json:"device"`
		Project string `json:"project"`
		Name    string `json:"name"`
	}
	if len(raw) > 0 {
		if err := json.Unmarshal(raw, &args); err != nil {
			return nil, rpcErrorf(codeInvalidParams, "argumentos inválidos: %v", err)
		}
	}
	if p == nil {
		return nil, rpcErrorf(codeUnauthorized, "pasar archivos exige una credencial con nombre (registro de principals)")
	}
	nombre, err := fleet.ValidarNombreArchivo(args.Name)
	if err != nil {
		return nil, rpcErrorf(codeInvalidParams, "%v", err)
	}
	d, proyecto, rpcErr := s.puertaDeArchivo(p, args.Project, args.Device, fleet.ArchivoTraer)
	if rpcErr != nil {
		return nil, rpcErr
	}
	ahora := time.Now().UTC()
	s.purgarArchivos(ahora)
	t, err := s.arrancarTransferencia(d, p, fleet.Transferencia{
		DeviceID: d.ID, ProjectID: proyecto, Principal: nombrePrincipal(p),
		Sentido: fleet.ArchivoTraer, Nombre: nombre, Creada: ahora,
	}, ahora)
	if err != nil && t.ID == "" {
		return nil, rpcErrorf(codeInternalError, "%v", err)
	}
	if err != nil {
		logx.Warn("flota: la transferencia quedó registrada pero no se pudo encolar", "id", t.ID, "error", err)
	}
	return jsonResult(respuestaDeTransferencia(t, d, ahora))
}

func (s *McpServer) toolFleetFiles(ctx context.Context, raw json.RawMessage) (interface{}, *RpcError) {
	p := principalFrom(ctx)
	var args struct {
		Device  string `json:"device"`
		Project string `json:"project"`
		Limite  int    `json:"limite"`
	}
	if len(raw) > 0 {
		if err := json.Unmarshal(raw, &args); err != nil {
			return nil, rpcErrorf(codeInvalidParams, "argumentos inválidos: %v", err)
		}
	}
	nombre := strings.TrimSpace(args.Device)
	if nombre == "" {
		return nil, rpcErrorf(codeInvalidParams, "falta `device`: de qué máquina")
	}
	proyecto := fleetReadScopeFor(p, args.Project)
	if proyecto == "" {
		return nil, rpcErrorf(codeInvalidParams, "no se pudo determinar el proyecto: declaralo en `project`")
	}
	d, existe, err := s.engine.DevicePorNombre(proyecto, nombre)
	if err != nil {
		return nil, rpcErrorf(codeInternalError, "%v", err)
	}
	// Cada fila la ve quien tiene la capacidad de SU sentido, o `audit`. Saber qué archivos
	// salieron de una máquina es casi tan revelador como bajarlos.
	vePoner := existe && (PuedeVerHistorialDeDevice(p, d, fleet.CapFilesPut) || PuedeAuditarDevice(p, d))
	veTraer := existe && (PuedeVerHistorialDeDevice(p, d, fleet.CapFilesGet) || PuedeAuditarDevice(p, d))
	if !vePoner && !veTraer {
		return nil, rpcErrorf(codeUnauthorized,
			"no podés ver los archivos de %q: o no existe en el proyecto %q, o tu credencial no tiene `files:put`, `files:get` ni `audit` sobre esa máquina.", nombre, proyecto)
	}
	tope := args.Limite
	if tope <= 0 {
		tope = 20
	}
	if tope > 200 {
		tope = 200
	}
	ts, err := s.engine.TransferenciasDe(d.ID, tope)
	if err != nil {
		return nil, rpcErrorf(codeInternalError, "%v", err)
	}
	ahora := time.Now().UTC()
	filas := make([]map[string]any, 0, len(ts))
	ocultas := 0
	for _, t := range ts {
		if (t.Sentido == fleet.ArchivoPoner && !vePoner) || (t.Sentido == fleet.ArchivoTraer && !veTraer) {
			ocultas++
			continue
		}
		fila := respuestaDeTransferencia(t, d, ahora)
		delete(fila, "aviso")
		if !PuedeVerHistorialDeDevice(p, d, fleet.CapFilesGet) {
			delete(fila, "descarga") // `audit` ve que se bajó, no se lo lleva
		}
		filas = append(filas, fila)
	}
	return jsonResult(map[string]any{
		"device": d.Name, "carpeta": fleet.CarpetaEntrega(d.OS), "transferencias": filas,
		"total": len(filas), "ocultas_por_permiso": ocultas,
	})
}
