package mcp

// El AGENTE DE VERDAD (internal/fleet/entrega) contra el CEREBRO DE VERDAD, por HTTP: lo que el
// cerebro encola es lo que el agente sabe atender, y las rutas, cabeceras y respuestas casan. Una
// prueba de cada lado con su propio doble no lo garantiza: cada uno podría estar de acuerdo con
// su doble y no con el otro.

import (
	"bytes"
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"musubi/internal/fleet"
	agente "musubi/internal/fleet/entrega"
)

func (b *bancoDeArchivos) agente(carpeta string, c fleet.Comando) (agente.Resultado, error) {
	b.t.Helper()
	ts := httptest.NewServer(b.h)
	b.t.Cleanup(ts.Close)
	if len(c.Argv) != 2 {
		b.t.Fatalf("lo encolado no es una op de archivo: %+v", c)
	}
	return agente.Atender(context.Background(), ts.Client(), ts.URL, b.token, c.Argv[0], c.Argv[1], carpeta)
}

func TestElAgenteDeVerdadAtiendeLosDosSentidos(t *testing.T) {
	b := nuevoBanco(t, todasLasCapsDeArchivo(), fleet.CapFilesPut, fleet.CapFilesGet)
	carpeta := filepath.Join(t.TempDir(), "entrega") // todavía no existe: la crea el agente
	contenido := []byte("contrato firmado")

	code, out := b.mandar("contrato.pdf", contenido)
	if code != http.StatusAccepted {
		t.Fatalf("mandar: %d %v", code, out)
	}
	id, _ := out["transfer_id"].(string)
	if _, err := b.agente(carpeta, b.cola()[0]); err != nil {
		t.Fatalf("el agente no atendió el poner: %v", err)
	}
	if got, err := os.ReadFile(filepath.Join(carpeta, "contrato.pdf")); err != nil || !bytes.Equal(got, contenido) {
		t.Fatalf("en la máquina quedó %q (%v)", got, err)
	}
	if tr, _, _ := b.s.engine.Transferencia(id); tr.Estado != fleet.ArchivoTerminado {
		t.Fatalf("el cerebro no la dio por terminada: %+v", tr)
	}

	foto := bytes.Repeat([]byte{0xff, 0xd8, 0x01}, 7000)
	if err := os.WriteFile(filepath.Join(carpeta, "foto.jpg"), foto, 0o640); err != nil {
		t.Fatal(err)
	}
	res, e := callAsPrincipal(t, b.s, b.op, "musubi_fleet_file_get", map[string]any{"device": "pc-gio", "name": "foto.jpg"})
	if e != nil {
		t.Fatalf("file_get: %+v", e)
	}
	id2, _ := jsonOf(t, res)["transfer_id"].(string)
	if _, err := b.agente(carpeta, b.cola()[0]); err != nil {
		t.Fatalf("el agente no atendió el traer: %v", err)
	}
	w := b.pedir(http.MethodGet, archivoBajarPath+"?id="+id2, tokenOp, nil)
	if w.Code != 200 || !bytes.Equal(w.Body.Bytes(), foto) {
		t.Fatalf("la persona bajó %d (%d bytes)", w.Code, w.Body.Len())
	}
}

// MANDAR NUNCA PISA (decisión 4c-1): si ya hay un archivo con ese nombre, el de la máquina queda
// intacto y la transferencia falla con el motivo.
//
// Sabotaje que la hace fallar: publicar con rename, que pisa.
// arnes: archivo="internal/fleet/entrega/entrega.go"
// arnes: de="\tif err := os.Link(tmp.Name(), ruta); err != nil {"
// arnes: a="\tif err := os.Rename(tmp.Name(), ruta); err != nil {"
func TestMandarNoPisaLoQueYaEstaEnLaMaquina(t *testing.T) {
	b := nuevoBanco(t, todasLasCapsDeArchivo(), fleet.CapFilesPut, fleet.CapFilesGet)
	carpeta := t.TempDir()
	viejo := []byte("lo que ya estaba")
	if err := os.WriteFile(filepath.Join(carpeta, "notas.txt"), viejo, 0o640); err != nil {
		t.Fatal(err)
	}
	_, out := b.mandar("notas.txt", []byte("lo nuevo"))
	id, _ := out["transfer_id"].(string)
	if _, err := b.agente(carpeta, b.cola()[0]); err == nil {
		t.Fatal("el agente pisó un archivo que ya estaba")
	}
	if got, _ := os.ReadFile(filepath.Join(carpeta, "notas.txt")); !bytes.Equal(got, viejo) {
		t.Fatalf("el archivo de la máquina cambió: %q", got)
	}
	if tr, _, _ := b.s.engine.Transferencia(id); tr.Estado != fleet.ArchivoFallido {
		t.Fatalf("la transferencia quedó %q y no fallida", tr.Estado)
	}
	if ents, _ := os.ReadDir(carpeta); len(ents) != 1 {
		t.Fatalf("quedó un temporal en la carpeta: %v", ents)
	}
}

// TRAER NO SIGUE UN ENLACE: un enlace simbólico en la carpeta que apunta afuera (a la clave de la
// máquina, digamos) no se sube aunque el nombre sea válido.
//
// Sabotaje que la hace fallar: mirar el archivo con Stat, que sigue el enlace.
// arnes: archivo="internal/fleet/entrega/entrega.go"
// arnes: de="\tfi, err := os.Lstat(ruta)\n"
// arnes: a="\tfi, err := os.Stat(ruta)\n"
func TestTraerNoSigueUnEnlaceQueSaleDeLaCarpeta(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("crear un enlace simbólico en Windows pide un privilegio que el runner no tiene")
	}
	b := nuevoBanco(t, todasLasCapsDeArchivo(), fleet.CapFilesPut, fleet.CapFilesGet)
	afuera := filepath.Join(t.TempDir(), "secreto")
	if err := os.WriteFile(afuera, []byte("la clave de la máquina"), 0o600); err != nil {
		t.Fatal(err)
	}
	carpeta := t.TempDir()
	if err := os.Symlink(afuera, filepath.Join(carpeta, "informe.txt")); err != nil {
		t.Fatal(err)
	}
	res, e := callAsPrincipal(t, b.s, b.op, "musubi_fleet_file_get", map[string]any{"device": "pc-gio", "name": "informe.txt"})
	if e != nil {
		t.Fatalf("file_get: %+v", e)
	}
	id, _ := jsonOf(t, res)["transfer_id"].(string)
	if _, err := b.agente(carpeta, b.cola()[0]); err == nil {
		t.Fatal("el agente subió lo que apunta un enlace simbólico")
	}
	if ruta, _ := b.s.rutaContenido(id); fileExists(ruta) {
		t.Fatal("el cerebro guardó el contenido de afuera de la carpeta")
	}
	if tr, _, _ := b.s.engine.Transferencia(id); tr.Estado != fleet.ArchivoFallido {
		t.Fatalf("la transferencia quedó %q y no fallida", tr.Estado)
	}
}
