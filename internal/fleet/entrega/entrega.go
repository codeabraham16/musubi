// Package entrega es el lado del AGENTE de pasar archivos por la flota (panel de la flota 4c, C2).
//
// El cerebro encola `musubi:archivo:poner <id>` o `musubi:archivo:traer <id>`; el agente llama a
// Atender, que habla con /fleet/files/agent/* con el token de la máquina y deja o lee el archivo
// en la CARPETA DE ENTREGA. El dominio y el porqué de cada decisión del dueño están en
// internal/fleet/archivos.go.
//
// ────────────────────────────────────────────────────────────────────────────────────────────
// EL AGENTE NO LE CREE AL CEREBRO EN LO QUE TOCA EL DISCO
//
// El agente corre como root/SYSTEM. Si el cerebro estuviera comprometido —o alguien le hablara
// con un token de máquina robado— lo único que no puede pasar es que esto se vuelva una
// escritura o una lectura arbitraria del disco. Por eso acá se rehace todo lo que importa:
//   - la carpeta la decide el AGENTE (fleet.CarpetaEntrega de su propio sistema), no la que diga
//     el cerebro;
//   - el nombre se vuelve a validar con fleet.ValidarNombreArchivo, que no deja pasar ninguna
//     barra ni `..`;
//   - al MANDAR no se pisa nada: si ya hay un archivo con ese nombre, falla. Se escribe a un
//     temporal y se publica con un enlace duro, que falla si el nombre existe, así que tampoco
//     se sigue un enlace simbólico plantado con ese nombre;
//   - al BAJAR sólo se lee un archivo REGULAR: un enlace simbólico en la carpeta (que podría
//     apuntar a /etc/shadow) se rechaza, y se comprueba que lo que se abrió es lo mismo que se
//     miró;
//   - el tope y la huella se comprueban de este lado también.
//
// ────────────────────────────────────────────────────────────────────────────────────────────
package entrega

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"musubi/internal/fleet"

	"github.com/google/uuid"
)

// PermisoCarpeta y PermisoArchivo: la carpeta y lo que se deja en ella son del agente (root o
// SYSTEM) y de su grupo, no de cualquiera que use la máquina. Un archivo que se le manda a una
// máquina puede ser un contrato o una clave: ante la duda, cerrado. En Windows los permisos los
// hereda la ACL de ProgramData y estos bits no aplican.
const (
	PermisoCarpeta = 0o750
	PermisoArchivo = 0o640
)

// info es lo que contesta /fleet/files/agent/info.
type info struct {
	ID      string `json:"id"`
	Sentido string `json:"sentido"`
	Nombre  string `json:"nombre"`
	Tamano  int64  `json:"tamano"`
	SHA256  string `json:"sha256"`
}

// Resultado es cómo terminó, para el resultado del comando.
type Resultado struct {
	Nombre string
	Tamano int64
	SHA256 string
}

// Atender hace UNA transferencia de punta a punta y siempre intenta avisarle al cerebro cómo
// terminó (done). Devuelve error si no se completó.
func Atender(ctx context.Context, cli *http.Client, base, token, op, id, carpeta string) (Resultado, error) {
	if u, err := uuid.Parse(id); err != nil || u.String() != id {
		return Resultado{}, fmt.Errorf("id de transferencia inválido")
	}
	var sentido fleet.SentidoArchivo
	switch op {
	case fleet.OpArchivoPoner:
		sentido = fleet.ArchivoPoner
	case fleet.OpArchivoTraer:
		sentido = fleet.ArchivoTraer
	default:
		return Resultado{}, fmt.Errorf("operación de archivo desconocida: %q", op)
	}
	h := &hablador{ctx: ctx, cli: cli, base: strings.TrimSuffix(base, "/"), token: token, id: id}
	in, err := h.info()
	if err != nil {
		return Resultado{}, err // sin info no hay a quién cerrarle nada: la transferencia vence sola
	}
	res, err := atender(h, in, sentido, carpeta)
	if err != nil {
		_ = h.terminar(false, "", err.Error())
		return res, err
	}
	if err := h.terminar(true, res.SHA256, ""); err != nil {
		return res, fmt.Errorf("el archivo quedó bien pero el cerebro no aceptó el cierre: %w", err)
	}
	return res, nil
}

func atender(h *hablador, in info, sentido fleet.SentidoArchivo, carpeta string) (Resultado, error) {
	if fleet.SentidoArchivo(in.Sentido) != sentido {
		return Resultado{}, fmt.Errorf("el cerebro dice %q y la operación es %q", in.Sentido, sentido)
	}
	ruta, err := rutaEnCarpeta(carpeta, in.Nombre)
	if err != nil {
		return Resultado{}, err
	}
	if sentido == fleet.ArchivoPoner {
		return poner(h, in, carpeta, ruta)
	}
	return traer(h, in, ruta)
}

// rutaEnCarpeta valida el nombre OTRA VEZ: el agente no le cree al cerebro.
func rutaEnCarpeta(carpeta, nombre string) (string, error) {
	nombre, err := fleet.ValidarNombreArchivo(nombre)
	if err != nil {
		return "", err
	}
	// ValidarNombreArchivo ya rechaza toda barra y todo `..`: con eso el Join no puede salirse,
	// y una segunda comprobación sólo taparía a la primera ante cualquier prueba.
	return filepath.Join(filepath.Clean(carpeta), nombre), nil
}

// ErrYaExiste dice que en la carpeta ya hay algo con ese nombre. Mandar nunca pisa: pisar en
// silencio es perder el archivo que estaba, y el que lo dejó no se entera.
var ErrYaExiste = errors.New("ya hay un archivo con ese nombre en la carpeta de entrega: no se pisa")

func poner(h *hablador, in info, carpeta, ruta string) (Resultado, error) {
	esperada, err := fleet.ValidarSHA256(in.SHA256)
	if err != nil {
		return Resultado{}, err
	}
	if in.Tamano <= 0 || in.Tamano > fleet.ArchivoMaxBytes {
		return Resultado{}, fmt.Errorf("el cerebro declara %d bytes: fuera del tope", in.Tamano)
	}
	if err := os.MkdirAll(carpeta, PermisoCarpeta); err != nil {
		return Resultado{}, fmt.Errorf("no se pudo crear la carpeta de entrega: %w", err)
	}
	cuerpo, err := h.bajarContenido()
	if err != nil {
		return Resultado{}, err
	}
	defer cuerpo.Close()

	tmp, err := os.CreateTemp(carpeta, ".musubi-entrega-*.parcial")
	if err != nil {
		return Resultado{}, fmt.Errorf("no se pudo crear el temporal: %w", err)
	}
	defer os.Remove(tmp.Name())
	_ = tmp.Chmod(PermisoArchivo)
	hs := sha256.New()
	n, err := io.Copy(io.MultiWriter(tmp, hs), io.LimitReader(cuerpo, fleet.ArchivoMaxBytes+1))
	if cerr := tmp.Close(); err == nil {
		err = cerr
	}
	if err != nil {
		return Resultado{}, fmt.Errorf("se cortó la bajada: %w", err)
	}
	huella := hex.EncodeToString(hs.Sum(nil))
	if n != in.Tamano || huella != esperada {
		return Resultado{}, fmt.Errorf("lo que llegó (%d bytes) no es lo que se mandó (%d bytes): la huella no coincide", n, in.Tamano)
	}
	// EL ENLACE DURO FALLA SI EL NOMBRE YA EXISTE —archivo o enlace simbólico—, que es justo lo
	// que hace falta, y sin carrera entre mirar y escribir. Un rename pisaría.
	if err := os.Link(tmp.Name(), ruta); err != nil {
		if errors.Is(err, os.ErrExist) {
			return Resultado{}, ErrYaExiste
		}
		return Resultado{}, fmt.Errorf("no se pudo dejar el archivo: %w", err)
	}
	return Resultado{Nombre: in.Nombre, Tamano: n, SHA256: huella}, nil
}

func traer(h *hablador, in info, ruta string) (Resultado, error) {
	fi, err := os.Lstat(ruta)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return Resultado{}, fmt.Errorf("no hay un archivo %q en la carpeta de entrega", in.Nombre)
		}
		return Resultado{}, err
	}
	if !fi.Mode().IsRegular() {
		return Resultado{}, fmt.Errorf("%q no es un archivo común (un enlace o una carpeta no se bajan)", in.Nombre)
	}
	if fi.Size() == 0 {
		return Resultado{}, fleet.ErrArchivoVacio
	}
	if fi.Size() > fleet.ArchivoMaxBytes {
		return Resultado{}, fleet.ErrArchivoGrande
	}
	f, err := os.Open(ruta)
	if err != nil {
		return Resultado{}, err
	}
	defer f.Close()
	abierto, err := f.Stat()
	if err != nil || !os.SameFile(fi, abierto) {
		return Resultado{}, fmt.Errorf("%q cambió entre mirarlo y abrirlo: no se baja", in.Nombre)
	}
	hs := sha256.New()
	n, err := io.Copy(hs, io.LimitReader(f, fleet.ArchivoMaxBytes+1))
	if err != nil {
		return Resultado{}, err
	}
	if n > fleet.ArchivoMaxBytes {
		return Resultado{}, fleet.ErrArchivoGrande
	}
	huella := hex.EncodeToString(hs.Sum(nil))
	if _, err := f.Seek(0, io.SeekStart); err != nil {
		return Resultado{}, err
	}
	// Se sube EXACTAMENTE lo que se midió: si el archivo creció mientras tanto, lo de más no
	// viaja, y si cambió, el cerebro recalcula la huella y lo rechaza.
	if err := h.subir(io.LimitReader(f, n), n, huella); err != nil {
		return Resultado{}, err
	}
	return Resultado{Nombre: in.Nombre, Tamano: n, SHA256: huella}, nil
}

// ── El cable ────────────────────────────────────────────────────────────────────────────────

type hablador struct {
	ctx   context.Context
	cli   *http.Client
	base  string
	token string
	id    string
}

func (h *hablador) pedido(metodo, ruta string, cuerpo io.Reader) (*http.Request, error) {
	req, err := http.NewRequestWithContext(h.ctx, metodo, h.base+ruta+"?id="+h.id, cuerpo)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+h.token)
	return req, nil
}

func (h *hablador) hacer(req *http.Request, quiero int) (*http.Response, error) {
	resp, err := h.cli.Do(req)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode != quiero {
		msg, _ := io.ReadAll(io.LimitReader(resp.Body, 512))
		resp.Body.Close()
		return nil, fmt.Errorf("%s %s: HTTP %d %s", req.Method, req.URL.Path, resp.StatusCode, strings.TrimSpace(string(msg)))
	}
	return resp, nil
}

func (h *hablador) info() (info, error) {
	req, err := h.pedido(http.MethodGet, fleet.RutaArchivoAgenteInfo, nil)
	if err != nil {
		return info{}, err
	}
	resp, err := h.hacer(req, http.StatusOK)
	if err != nil {
		return info{}, err
	}
	defer resp.Body.Close()
	var in info
	if err := json.NewDecoder(io.LimitReader(resp.Body, 8<<10)).Decode(&in); err != nil {
		return info{}, fmt.Errorf("info ilegible: %w", err)
	}
	if in.ID != h.id {
		return info{}, fmt.Errorf("el cerebro contestó por otra transferencia")
	}
	return in, nil
}

func (h *hablador) bajarContenido() (io.ReadCloser, error) {
	req, err := h.pedido(http.MethodGet, fleet.RutaArchivoAgenteContenido, nil)
	if err != nil {
		return nil, err
	}
	resp, err := h.hacer(req, http.StatusOK)
	if err != nil {
		return nil, err
	}
	return resp.Body, nil
}

func (h *hablador) subir(r io.Reader, n int64, huella string) error {
	req, err := h.pedido(http.MethodPut, fleet.RutaArchivoAgenteSubir, r)
	if err != nil {
		return err
	}
	req.ContentLength = n
	req.Header.Set(fleet.CabeceraHuella, huella)
	req.Header.Set("Content-Type", "application/octet-stream")
	resp, err := h.hacer(req, http.StatusNoContent)
	if err != nil {
		return err
	}
	resp.Body.Close()
	return nil
}

func (h *hablador) terminar(ok bool, huella, motivo string) error {
	cuerpo, _ := json.Marshal(map[string]any{"ok": ok, "sha256": huella, "error": fleet.RecortarRunas(motivo, 400)})
	req, err := h.pedido(http.MethodPost, fleet.RutaArchivoAgenteTerminar, bytes.NewReader(cuerpo))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := h.hacer(req, http.StatusNoContent)
	if err != nil {
		return err
	}
	resp.Body.Close()
	return nil
}
