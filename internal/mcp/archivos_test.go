package mcp

// Pruebas de PASAR ARCHIVOS POR LA FLOTA (panel de la flota 4c, C1). Cada guarda que importa
// tiene su sabotaje: si alguien la afloja, una de estas se pone roja.

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"musubi/internal/embedding"
	"musubi/internal/fleet"
)

const tokenOp = "el-token-de-op"

type bancoDeArchivos struct {
	t     *testing.T
	s     *McpServer
	h     http.Handler
	d     fleet.Device
	token string // el del agente
	op    *Principal
}

// nuevoBanco enrola una máquina Tier A con las capacidades pedidas, le pone el contrato del agente
// que sabe de archivos, y arma un registro con UNA persona que tiene `concede` sobre todas.
func nuevoBanco(t *testing.T, capsDelAparato []string, concede ...fleet.Cap) *bancoDeArchivos {
	t.Helper()
	s := newTestServer(t, embedding.NoopProvider{})
	s.projectPath = t.TempDir()
	res, e := call(t, s, "musubi_fleet_enroll", map[string]any{
		"name": "pc-gio", "tier": "A", "caps": capsDelAparato, "project": "casa", "os": "linux",
	})
	if e != nil {
		t.Fatalf("enroll: %+v", e)
	}
	tok, _ := jsonOf(t, res)["token"].(string)
	d, _, _ := s.engine.DevicePorNombre("casa", "pc-gio")
	if err := s.engine.ActualizarCapver(d.ID, fleet.CapverArchivos); err != nil {
		t.Fatal(err)
	}
	grants := map[fleet.Cap][]string{}
	for _, c := range concede {
		grants[c] = []string{"*"}
	}
	op := Principal{Name: "op", Role: RoleWriter, Read: ReadOwn, Write: WriteOwn, ProjectID: "casa",
		Fleet: grants, hash: hashToken(tokenOp)}
	reg := registroDePrueba(op)
	b := &bancoDeArchivos{t: t, s: s, d: d, token: tok, op: &op,
		h: s.HTTPHandler(httpOptions{reqTimeout: 5 * time.Second, registry: reg})}
	b.releer()
	return b
}

func (b *bancoDeArchivos) releer() {
	d, _, _ := b.s.engine.DevicePorID(b.d.ID)
	b.d = d
}

func (b *bancoDeArchivos) pedir(metodo, ruta, token string, cuerpo []byte, cabeceras ...string) *httptest.ResponseRecorder {
	var r *http.Request
	if cuerpo != nil {
		r = httptest.NewRequest(metodo, ruta, bytes.NewReader(cuerpo))
	} else {
		r = httptest.NewRequest(metodo, ruta, nil)
	}
	if token != "" {
		r.Header.Set("Authorization", "Bearer "+token)
	}
	for i := 0; i+1 < len(cabeceras); i += 2 {
		r.Header.Set(cabeceras[i], cabeceras[i+1])
	}
	w := httptest.NewRecorder()
	b.h.ServeHTTP(w, r)
	return w
}

func (b *bancoDeArchivos) mandar(nombre string, contenido []byte) (int, map[string]any) {
	w := b.pedir(http.MethodPut, archivoMandarPath+"?device=pc-gio&name="+nombre, tokenOp, contenido)
	var out map[string]any
	_ = json.Unmarshal(w.Body.Bytes(), &out)
	return w.Code, out
}

func (b *bancoDeArchivos) cola() []fleet.Comando {
	cs, err := b.s.engine.TomarComandos(b.d.ID, time.Now(), 50)
	if err != nil {
		b.t.Fatal(err)
	}
	return cs
}

func huellaDe(x []byte) string {
	h := sha256.Sum256(x)
	return hex.EncodeToString(h[:])
}

func todasLasCapsDeArchivo() []string {
	return []string{"metrics", string(fleet.CapFilesPut), string(fleet.CapFilesGet)}
}

// EL CAMINO ENTERO, EN LOS DOS SENTIDOS. Es el control positivo de todo lo demás: si esto no
// pasa, las pruebas de «se rechaza» podrían estar pasando con una puerta que rechaza a todos.
func TestUnArchivoVaYVuelvePorElCanal(t *testing.T) {
	b := nuevoBanco(t, todasLasCapsDeArchivo(), fleet.CapFilesPut, fleet.CapFilesGet)
	contenido := []byte("hola, esto es el informe")

	// MANDAR.
	code, out := b.mandar("informe.txt", contenido)
	if code != http.StatusAccepted || out["estado"] != string(fleet.ArchivoPendiente) {
		t.Fatalf("mandar: %d %v", code, out)
	}
	id, _ := out["transfer_id"].(string)
	cola := b.cola()
	if len(cola) != 1 || len(cola[0].Argv) != 2 || cola[0].Argv[0] != fleet.OpArchivoPoner || cola[0].Argv[1] != id {
		t.Fatalf("lo encolado: %+v", cola)
	}
	if cola[0].Clasificacion != fleet.HechoCanalArchivoPoner {
		t.Fatalf("la op se encoló como %q", cola[0].Clasificacion)
	}
	w := b.pedir(http.MethodGet, archivoAgenteInfo+"?id="+id, b.token, nil)
	if w.Code != 200 || !strings.Contains(w.Body.String(), `"nombre":"informe.txt"`) || !strings.Contains(w.Body.String(), "/var/lib/musubi/entrega") {
		t.Fatalf("info: %d %s", w.Code, w.Body)
	}
	w = b.pedir(http.MethodGet, archivoAgenteBajar+"?id="+id, b.token, nil)
	if w.Code != 200 || !bytes.Equal(w.Body.Bytes(), contenido) {
		t.Fatalf("el agente bajó %d %q", w.Code, w.Body)
	}
	w = b.pedir(http.MethodPost, archivoAgenteTermin+"?id="+id, b.token, []byte(`{"ok":true,"sha256":"`+huellaDe(contenido)+`"}`))
	if w.Code != http.StatusNoContent {
		t.Fatalf("terminar: %d %s", w.Code, w.Body)
	}
	tr, _, _ := b.s.engine.Transferencia(id)
	if tr.Estado != fleet.ArchivoTerminado || !tr.Borrado {
		t.Fatalf("después de mandar: %+v", tr)
	}
	if ruta, _ := b.s.rutaContenido(id); fileExists(ruta) {
		t.Fatal("el cerebro se quedó con una copia de lo que ya llegó")
	}

	// TRAER.
	res, e := callAsPrincipal(t, b.s, b.op, "musubi_fleet_file_get", map[string]any{"device": "pc-gio", "name": "foto.jpg"})
	if e != nil {
		t.Fatalf("file_get: %+v", e)
	}
	id2, _ := jsonOf(t, res)["transfer_id"].(string)
	cola = b.cola()
	if len(cola) != 1 || cola[0].Argv[0] != fleet.OpArchivoTraer || cola[0].Argv[1] != id2 {
		t.Fatalf("lo encolado para traer: %+v", cola)
	}
	foto := bytes.Repeat([]byte{0xff, 0xd8, 0x00}, 5000)
	w = b.pedir(http.MethodPut, archivoAgenteSubir+"?id="+id2, b.token, foto, cabeceraHuella, huellaDe(foto))
	if w.Code != http.StatusNoContent {
		t.Fatalf("subir: %d %s", w.Code, w.Body)
	}
	w = b.pedir(http.MethodPost, archivoAgenteTermin+"?id="+id2, b.token, []byte(`{"ok":true,"sha256":"`+huellaDe(foto)+`"}`))
	if w.Code != http.StatusNoContent {
		t.Fatalf("terminar traer: %d %s", w.Code, w.Body)
	}
	w = b.pedir(http.MethodGet, archivoBajarPath+"?id="+id2, tokenOp, nil)
	if w.Code != 200 || !bytes.Equal(w.Body.Bytes(), foto) {
		t.Fatalf("la persona bajó %d (%d bytes)", w.Code, w.Body.Len())
	}
	if cd := w.Header().Get("Content-Disposition"); !strings.Contains(cd, "attachment") || !strings.Contains(cd, "foto.jpg") {
		t.Fatalf("Content-Disposition: %q", cd)
	}

	// Y LA BITÁCORA tiene las dos.
	res, e = callAsPrincipal(t, b.s, b.op, "musubi_fleet_files", map[string]any{"device": "pc-gio"})
	if e != nil {
		t.Fatalf("files: %+v", e)
	}
	if n, _ := jsonOf(t, res)["total"].(float64); n != 2 {
		t.Fatalf("la bitácora tiene %v filas", jsonOf(t, res)["total"])
	}
}

func fileExists(p string) bool {
	_, err := os.Stat(p)
	return err == nil
}

// LOS DOS CANDADOS (decisión 4c-5): hace falta la capacidad en la MÁQUINA y en la CREDENCIAL.
// Con una sola de las dos, nada.
//
// Sabotaje que la hace fallar: que la puerta mire sólo si la máquina existe.
// arnes: archivo="internal/mcp/archivos.go"
// arnes: de="\tif !existe || !PuedeSobreDevice(p, d, capNecesaria) {"
// arnes: a="\tif !existe {"
func TestSinLosDosCandadosNoSePasaUnArchivo(t *testing.T) {
	// La máquina no tiene files:put; la credencial sí.
	sinAparato := nuevoBanco(t, []string{"metrics", string(fleet.CapFilesGet)}, fleet.CapFilesPut, fleet.CapFilesGet)
	if code, out := sinAparato.mandar("a.txt", []byte("x")); code != http.StatusForbidden {
		t.Fatalf("sin el candado del APARATO se mandó igual: %d %v", code, out)
	}
	// La máquina sí; la credencial sólo tiene BAJAR (mandar y bajar son permisos distintos).
	sinCredencial := nuevoBanco(t, todasLasCapsDeArchivo(), fleet.CapFilesGet)
	if code, out := sinCredencial.mandar("a.txt", []byte("x")); code != http.StatusForbidden {
		t.Fatalf("sin el candado de la CREDENCIAL se mandó igual: %d %v", code, out)
	}
	if _, e := callAsPrincipal(t, sinCredencial.s, sinCredencial.op, "musubi_fleet_file_get",
		map[string]any{"device": "pc-gio", "name": "a.txt"}); e != nil {
		t.Fatalf("con files:get, bajar tendría que andar: %+v", e)
	}
	if len(sinAparato.cola())+len(sinCredencial.cola()) != 1 {
		t.Fatal("se encoló algo que no debía")
	}
}

// UNA MÁQUINA NO TOCA LA TRANSFERENCIA DE OTRA: ni la baja, ni le sube, ni la cierra.
//
// Sabotaje que la hace fallar: sacar la comparación de la máquina en transferenciaDelAgente.
// arnes: archivo="internal/mcp/archivos.go"
// arnes: de="\tif !hay || t.DeviceID != d.ID || t.EstadoActual(time.Now()) != fleet.ArchivoPendiente || !d.Permite(c) {"
// arnes: a="\tif !hay || t.EstadoActual(time.Now()) != fleet.ArchivoPendiente || !d.Permite(c) {"
func TestOtraMaquinaNoTocaUnaTransferenciaAjena(t *testing.T) {
	b := nuevoBanco(t, todasLasCapsDeArchivo(), fleet.CapFilesPut, fleet.CapFilesGet)
	res, e := call(t, b.s, "musubi_fleet_enroll", map[string]any{
		"name": "intrusa", "tier": "A", "caps": todasLasCapsDeArchivo(), "project": "casa", "os": "linux",
	})
	if e != nil {
		t.Fatal(e)
	}
	intrusa, _ := jsonOf(t, res)["token"].(string)
	secreto := []byte("contrato-firmado")
	_, out := b.mandar("contrato.pdf", secreto)
	id, _ := out["transfer_id"].(string)

	if w := b.pedir(http.MethodGet, archivoAgenteBajar+"?id="+id, intrusa, nil); w.Code != http.StatusNotFound || bytes.Contains(w.Body.Bytes(), secreto) {
		t.Fatalf("FUGA: otra máquina bajó un archivo ajeno (%d)", w.Code)
	}
	if w := b.pedir(http.MethodPost, archivoAgenteTermin+"?id="+id, intrusa, []byte(`{"ok":false,"error":"x"}`)); w.Code != http.StatusNotFound {
		t.Fatalf("otra máquina cerró una transferencia ajena (%d)", w.Code)
	}
	if tr, _, _ := b.s.engine.Transferencia(id); tr.Estado != fleet.ArchivoPendiente {
		t.Fatalf("la transferencia cambió: %q", tr.Estado)
	}
	// Control positivo: la dueña sí.
	if w := b.pedir(http.MethodGet, archivoAgenteBajar+"?id="+id, b.token, nil); w.Code != 200 {
		t.Fatalf("la dueña no pudo bajar su archivo: %d", w.Code)
	}
}

// LO QUE QUEDÓ EN LA MÁQUINA TIENE QUE SER LO QUE SE MANDÓ: con otra huella, la transferencia
// falla en vez de darse por buena.
//
// Sabotaje que la hace fallar: no comparar la huella al terminar.
// arnes: archivo="internal/mcp/archivos.go"
// arnes: de="\t\t\tcase err != nil || huella != t.SHA256:"
// arnes: a="\t\t\tcase err != nil || huella == \"nunca\":"
func TestUnaHuellaQueNoCoincideNoSeDaPorBuena(t *testing.T) {
	b := nuevoBanco(t, todasLasCapsDeArchivo(), fleet.CapFilesPut, fleet.CapFilesGet)
	_, out := b.mandar("a.txt", []byte("lo bueno"))
	id, _ := out["transfer_id"].(string)
	w := b.pedir(http.MethodPost, archivoAgenteTermin+"?id="+id, b.token, []byte(`{"ok":true,"sha256":"`+huellaDe([]byte("otra cosa"))+`"}`))
	if w.Code != http.StatusNoContent {
		t.Fatalf("terminar: %d", w.Code)
	}
	if tr, _, _ := b.s.engine.Transferencia(id); tr.Estado != fleet.ArchivoFallido {
		t.Fatalf("una huella distinta quedó como %q", tr.Estado)
	}
	// Y al subir: lo que llega con otra huella no se guarda.
	res, _ := callAsPrincipal(t, b.s, b.op, "musubi_fleet_file_get", map[string]any{"device": "pc-gio", "name": "b.txt"})
	id2, _ := jsonOf(t, res)["transfer_id"].(string)
	if w := b.pedir(http.MethodPut, archivoAgenteSubir+"?id="+id2, b.token, []byte("cortado"), cabeceraHuella, huellaDe([]byte("cortado-entero"))); w.Code != http.StatusUnprocessableEntity {
		t.Fatalf("una subida con otra huella dio %d", w.Code)
	}
	if tr, _, _ := b.s.engine.Transferencia(id2); tr.SHA256 != "" {
		t.Fatal("se guardó una subida con la huella equivocada")
	}
}

// `pide` PREGUNTA Y ESPERA: no se encola nada hasta el sí, y con el sí sí (decisión 4c-4).
//
// Sabotaje que la hace fallar: que el camino de archivos ignore `pide`.
// arnes: archivo="internal/mcp/archivos.go"
// arnes: de="\tpide := d.ConsentimientoEfectivo() == fleet.ConsentimientoPide"
// arnes: a="\tpide := false"
func TestEnPideUnArchivoEsperaElSi(t *testing.T) {
	b := nuevoBanco(t, todasLasCapsDeArchivo(), fleet.CapFilesPut, fleet.CapFilesGet)
	if _, err := b.s.engine.FijarConsentimiento(b.d.ID, fleet.ConsentimientoPide); err != nil {
		t.Fatal(err)
	}
	if err := b.s.engine.FijarCapacidadDePreguntar(b.d.ID, true); err != nil {
		t.Fatal(err)
	}
	code, out := b.mandar("a.txt", []byte("x"))
	if code != http.StatusAccepted || out["estado"] != string(fleet.ArchivoEsperandoPermiso) {
		t.Fatalf("en pide: %d %v", code, out)
	}
	id, _ := out["transfer_id"].(string)
	cola := b.cola()
	if len(cola) != 1 || cola[0].Argv[0] != comandoPreguntar || cola[0].Argv[1] != id {
		t.Fatalf("en pide se encoló %+v; esperaba sólo la pregunta", cola)
	}
	if !strings.Contains(cola[0].Argv[2], "op") || !strings.Contains(cola[0].Argv[2], "a.txt") {
		t.Fatalf("la pregunta no nombra a quién ni qué: %q", cola[0].Argv[2])
	}
	// El agente no puede tomarla todavía.
	if w := b.pedir(http.MethodGet, archivoAgenteBajar+"?id="+id, b.token, nil); w.Code != http.StatusNotFound {
		t.Fatalf("se bajó antes del sí: %d", w.Code)
	}
	// La persona dice que sí.
	b.s.registrarRespuestaDePermiso(b.d.ID, cuerpoResultado{ComandoID: cola[0].ID, Stdout: prefijoRespuestaPermiso + string(fleet.RespuestaConcedida)})
	cola = b.cola()
	if len(cola) != 1 || cola[0].Argv[0] != fleet.OpArchivoPoner || cola[0].Argv[1] != id {
		t.Fatalf("después del sí se encoló %+v", cola)
	}
	if w := b.pedir(http.MethodGet, archivoAgenteBajar+"?id="+id, b.token, nil); w.Code != 200 {
		t.Fatalf("después del sí no se pudo bajar: %d", w.Code)
	}
}

// LO QUE LA PUERTA RECHAZA ANTES DE GUARDAR NADA: prohibido, cuatro ojos, un agente viejo, un
// nombre que es una ruta, y una credencial sin nombre.
func TestLoQueSeRechazaAntesDeGuardar(t *testing.T) {
	casos := []struct {
		que     string
		preparo func(b *bancoDeArchivos)
		nombre  string
		token   string
	}{
		{"prohibido", func(b *bancoDeArchivos) { _, _ = b.s.engine.FijarConsentimiento(b.d.ID, fleet.ConsentimientoProhibido) }, "a.txt", tokenOp},
		{"cuatro ojos", func(b *bancoDeArchivos) {
			if _, err := b.s.engine.FijarAprobacion(b.d.ID, true); err != nil {
				t.Fatal(err)
			}
		}, "a.txt", tokenOp},
		{"agente viejo", func(b *bancoDeArchivos) { _ = b.s.engine.ActualizarCapver(b.d.ID, fleet.CapverArchivos-1) }, "a.txt", tokenOp},
		{"ruta", func(*bancoDeArchivos) {}, "..%2Fetc%2Fpasswd", tokenOp},
		{"sin credencial", func(*bancoDeArchivos) {}, "a.txt", "otro-token"},
	}
	for _, c := range casos {
		b := nuevoBanco(t, todasLasCapsDeArchivo(), fleet.CapFilesPut, fleet.CapFilesGet)
		c.preparo(b)
		w := b.pedir(http.MethodPut, archivoMandarPath+"?device=pc-gio&name="+c.nombre, c.token, []byte("x"))
		if w.Code < 400 {
			t.Errorf("%s: se aceptó (%d %s)", c.que, w.Code, w.Body)
		}
		if n := len(b.cola()); n != 0 {
			t.Errorf("%s: se encolaron %d comandos", c.que, n)
		}
		if ents, _ := os.ReadDir(b.s.dirArchivos()); len(ents) != 0 {
			t.Errorf("%s: quedó contenido guardado en el cerebro", c.que)
		}
	}
}

// El modo de un solo token no tiene nombre para la bitácora: no se pasan archivos así.
//
// Sabotaje que la hace fallar: aceptar el principal vacío.
// arnes: archivo="internal/mcp/archivos.go"
// arnes: de="\tif p == nil {\n\t\thttp.Error(w, \"pasar archivos exige una credencial con nombre (registro de principals)\", http.StatusForbidden)"
// arnes: a="\tif false {\n\t\thttp.Error(w, \"pasar archivos exige una credencial con nombre (registro de principals)\", http.StatusForbidden)"
func TestSinIdentidadNoSePasanArchivos(t *testing.T) {
	b := nuevoBanco(t, todasLasCapsDeArchivo(), fleet.CapFilesPut, fleet.CapFilesGet)
	h := b.s.HTTPHandler(httpOptions{reqTimeout: 5 * time.Second, token: "legacy"})
	r := httptest.NewRequest(http.MethodPut, archivoMandarPath+"?device=pc-gio&name=a.txt", strings.NewReader("x"))
	r.Header.Set("Authorization", "Bearer legacy")
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	if w.Code != http.StatusForbidden {
		t.Fatalf("con el token legacy dio %d", w.Code)
	}
}

// El id de la URL nunca se vuelve una ruta: sólo un UUID.
//
// Sabotaje que la hace fallar: aceptar cualquier id.
// arnes: archivo="internal/mcp/archivos.go"
// arnes: de="\tif err != nil || u.String() != id {\n\t\treturn \"\", false\n\t}"
// arnes: a="\tif err != nil && u.String() == \"nunca\" {\n\t\treturn \"\", false\n\t}"
func TestElIdDeUnArchivoNuncaEsUnaRuta(t *testing.T) {
	s := newTestServer(t, embedding.NoopProvider{})
	s.projectPath = t.TempDir()
	for _, malo := range []string{"../../etc/passwd", "a/b", "", "00000000-0000-0000-0000-00000000000G"} {
		if _, ok := s.rutaContenido(malo); ok {
			t.Errorf("%q se aceptó como id", malo)
		}
	}
	if _, ok := s.rutaContenido("3b241101-e2bb-4255-8caf-4136c566a962"); !ok {
		t.Fatal("un UUID válido se rechazó")
	}
}
