package entrega

// Pruebas del agente contra un cerebro FALSO que intenta engañarlo. Las de punta a punta contra el
// cerebro de verdad están en internal/mcp/archivos_agente_test.go.

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"musubi/internal/fleet"
)

const idDePrueba = "3b241101-e2bb-4255-8caf-4136c566a962"

// cerebroFalso contesta info con lo que se le diga y sirve `contenido`. Anota si le cerraron la
// transferencia y cómo.
type cerebroFalso struct {
	in        info
	contenido []byte
	cierre    map[string]any
}

func (c *cerebroFalso) servir(t *testing.T) *httptest.Server {
	t.Helper()
	mux := http.NewServeMux()
	mux.HandleFunc(fleet.RutaArchivoAgenteInfo, func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(c.in)
	})
	mux.HandleFunc(fleet.RutaArchivoAgenteContenido, func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write(c.contenido)
	})
	mux.HandleFunc(fleet.RutaArchivoAgenteTerminar, func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewDecoder(r.Body).Decode(&c.cierre)
		w.WriteHeader(http.StatusNoContent)
	})
	ts := httptest.NewServer(mux)
	t.Cleanup(ts.Close)
	return ts
}

func huella(b []byte) string {
	h := sha256.Sum256(b)
	return hex.EncodeToString(h[:])
}

// EL AGENTE NO LE CREE AL CEREBRO EL NOMBRE: aunque el cerebro mande un nombre que esconde su
// extensión, el agente lo rechaza y no escribe nada.
//
// Sabotaje que la hace fallar: no volver a validar el nombre del lado del agente.
// arnes: archivo="internal/fleet/entrega/entrega.go"
// arnes: de="\tnombre, err := fleet.ValidarNombreArchivo(nombre)\n\tif err != nil {\n\t\treturn \"\", err\n\t}\n"
// arnes: a=""
func TestElAgenteNoLeCreeAlCerebroElNombre(t *testing.T) {
	carpeta := t.TempDir()
	cont := []byte("MZ binario")
	c := &cerebroFalso{in: info{ID: idDePrueba, Sentido: "poner", Nombre: "factura\u202efdp.exe", Tamano: int64(len(cont)), SHA256: huella(cont)}, contenido: cont}
	ts := c.servir(t)
	if _, err := Atender(context.Background(), ts.Client(), ts.URL, "tok", fleet.OpArchivoPoner, idDePrueba, carpeta); err == nil {
		t.Fatal("el agente aceptó un nombre que esconde su extensión")
	}
	if ents, _ := os.ReadDir(carpeta); len(ents) != 0 {
		t.Fatalf("quedó algo escrito en la carpeta: %v", ents)
	}
	if c.cierre == nil || c.cierre["ok"] != false {
		t.Fatalf("no se le avisó al cerebro que falló: %v", c.cierre)
	}
}

// LO QUE QUEDA EN LA MÁQUINA ES LO QUE SE MANDÓ: con el mismo tamaño y otra huella, no se deja
// nada.
//
// Sabotaje que la hace fallar: comparar sólo el tamaño.
// arnes: archivo="internal/fleet/entrega/entrega.go"
// arnes: de="\tif n != in.Tamano || huella != esperada {"
// arnes: a="\tif n != in.Tamano || huella == \"nunca\" || esperada == \"nunca\" {"
func TestElAgenteNoDejaUnArchivoConOtraHuella(t *testing.T) {
	carpeta := t.TempDir()
	c := &cerebroFalso{in: info{ID: idDePrueba, Sentido: "poner", Nombre: "a.txt", Tamano: 4, SHA256: huella([]byte("hola"))}, contenido: []byte("chau")}
	ts := c.servir(t)
	if _, err := Atender(context.Background(), ts.Client(), ts.URL, "tok", fleet.OpArchivoPoner, idDePrueba, carpeta); err == nil {
		t.Fatal("se aceptó un contenido con otra huella")
	}
	if _, err := os.Stat(filepath.Join(carpeta, "a.txt")); err == nil {
		t.Fatal("el archivo con la huella equivocada quedó en la carpeta")
	}
	if ents, _ := os.ReadDir(carpeta); len(ents) != 0 {
		t.Fatalf("quedó un temporal: %v", ents)
	}
}

// El sentido lo dice la operación encolada; si el cerebro contesta otro, no se hace nada.
func TestElAgenteNoCambiaDeSentido(t *testing.T) {
	carpeta := t.TempDir()
	c := &cerebroFalso{in: info{ID: idDePrueba, Sentido: "traer", Nombre: "a.txt"}}
	ts := c.servir(t)
	if _, err := Atender(context.Background(), ts.Client(), ts.URL, "tok", fleet.OpArchivoPoner, idDePrueba, carpeta); err == nil {
		t.Fatal("se atendió un poner que el cerebro describe como traer")
	}
	if _, err := Atender(context.Background(), ts.Client(), ts.URL, "tok", fleet.OpArchivoPoner, "../no-es-un-id", carpeta); err == nil {
		t.Fatal("se aceptó un id que no es un UUID")
	}
}
