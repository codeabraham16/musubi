package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// cerebroDeFlotaFalso levanta un central que responde tools/call con los textos dados por tool.
func cerebroDeFlotaFalso(t *testing.T, porTool map[string]string) *httptest.Server {
	t.Helper()
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") == "" {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		var sobre struct {
			Params struct {
				Name string `json:"name"`
			} `json:"params"`
		}
		_ = json.NewDecoder(r.Body).Decode(&sobre)
		texto, hay := porTool[sobre.Params.Name]
		if !hay {
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"jsonrpc":"2.0","id":1,"error":{"message":"tool no disponible"}}`))
			return
		}
		resp := map[string]any{"jsonrpc": "2.0", "id": 1,
			"result": map[string]any{"content": []map[string]any{{"type": "text", "text": texto}}}}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(resp)
	}))
	t.Cleanup(ts.Close)
	return ts
}

func pedirFlota(t *testing.T, relay *relayVivo) flotaRespuesta {
	t.Helper()
	rec := httptest.NewRecorder()
	handlerFlota(relay)(rec, httptest.NewRequest(http.MethodGet, "/api/flota", nil))
	var out flotaRespuesta
	if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
		t.Fatalf("respuesta no es JSON: %v (%s)", err, rec.Body.String())
	}
	return out
}

// EL ESTADO ES LO PRIMERO QUE SE MIRA. Una flota vacía puede significar CINCO cosas distintas, y
// las cinco se dibujan igual si lo único que viaja es la lista.
//
// Sabotaje que la hace fallar: colapsar los estados en «devolver la lista vacía».
// arnes: archivo="cmd/musubi/flota.go"
// arnes: de="\t\tif len(equipos) == 0 {\n"
// arnes: a="\t\tif false {\n"
func TestUnaFlotaVaciaDistingueSusCincoCausas(t *testing.T) {
	// 1 · sin enlace al central.
	if got := pedirFlota(t, nil); got.Estado != "apagado" || !strings.Contains(got.Detalle, "MUSUBI_BRAIN_URL") {
		t.Errorf("sin relay: estado=%q detalle=%q", got.Estado, got.Detalle)
	}

	// 2 · el central no responde.
	muerto := cerebroDeFlotaFalso(t, nil)
	base := muerto.URL
	muerto.Close()
	if got := pedirFlota(t, &relayVivo{base: base, token: "tok"}); got.Estado != "caido" {
		t.Errorf("central caído: estado=%q", got.Estado)
	}

	// 3 · la credencial no ve ninguna máquina.
	sinPermiso := cerebroDeFlotaFalso(t, map[string]string{
		"musubi_fleet_list": `{"project_id":"casa","total":0,"devices":[],"sin_permiso":3}`})
	got := pedirFlota(t, &relayVivo{base: sinPermiso.URL, token: "tok"})
	if got.Estado != "sin_permiso" {
		t.Errorf("sin concesiones: estado=%q", got.Estado)
	}
	if got.SinPermiso != 3 || !strings.Contains(got.Detalle, "principals.yaml") {
		t.Errorf("no dice cuántas ni dónde arreglarlo: %+v", got)
	}

	// 4 · no hay máquinas enroladas — que NO es lo mismo que lo anterior.
	vacio := cerebroDeFlotaFalso(t, map[string]string{
		"musubi_fleet_list": `{"project_id":"casa","total":0,"devices":[]}`})
	got4 := pedirFlota(t, &relayVivo{base: vacio.URL, token: "tok"})
	if got4.Estado != "vacio" || !strings.Contains(got4.Detalle, "fleet_enroll") {
		t.Errorf("flota vacía: estado=%q detalle=%q", got4.Estado, got4.Detalle)
	}

	// 5 · hay flota.
	viva := cerebroDeFlotaFalso(t, map[string]string{
		"musubi_fleet_list": `{"devices":[{"name":"pc","online":true,"caps":["metrics"],"puedo":["metrics"]}]}`})
	if got := pedirFlota(t, &relayVivo{base: viva.URL, token: "tok"}); got.Estado != "vivo" {
		t.Errorf("con flota: estado=%q", got.Estado)
	}
}

// I5 — el panel NO inventa permisos: pregunta por las MISMAS tools. Lo que la compuerta no deja
// ver, el panel no lo ve.
//
// Sabotaje: agregar un endpoint «para el panel» que se saltee la compuerta.
// arnes: archivo="cmd/musubi/flota.go"
// arnes: de="relay.base+\"/mcp\""
// arnes: a="relay.base+\"/panel/flota\""
func TestElPanelPreguntaPorLasMismasToolsYNoInventaUnaRutaAparte(t *testing.T) {
	var pedidas []string
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !strings.HasSuffix(r.URL.Path, "/mcp") {
			t.Errorf("el panel pidió a %q en vez de a /mcp: hay una segunda ruta de datos", r.URL.Path)
		}
		var sobre struct {
			Params struct {
				Name string `json:"name"`
			} `json:"params"`
		}
		_ = json.NewDecoder(r.Body).Decode(&sobre)
		pedidas = append(pedidas, sobre.Params.Name)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"jsonrpc":"2.0","id":1,"result":{"content":[{"type":"text","text":"{\"devices\":[{\"name\":\"pc\"}]}"}]}}`))
	}))
	defer ts.Close()

	pedirFlota(t, &relayVivo{base: ts.URL, token: "tok"})
	// LA LISTA ES EXHAUSTIVA EN LAS DOS DIRECCIONES, y por eso hay que tocarla al agregar una
	// llamada: no sólo prohíbe pedir algo raro, también EXIGE que se pidan las cuatro. Agregar
	// una llamada al panel sin declararla acá lo rompe, que es lo que se busca — una ruta de
	// datos nueva no puede entrar sin que alguien la mire.
	quiero := map[string]bool{
		"musubi_fleet_list":     true,
		"musubi_fleet_metrics":  true,
		"musubi_fleet_services": true,
		// Las sesiones: quién está adentro de cada máquina. Es lo que el plano de ENTRAR
		// construyó y ninguna pantalla mostraba.
		"musubi_fleet_sessions": true,
	}
	for _, p := range pedidas {
		if !quiero[p] {
			t.Errorf("el panel llamó a %q, que no es una de las tools de flota", p)
		}
		delete(quiero, p)
	}
	if len(quiero) != 0 {
		t.Errorf("el panel no pidió %v", quiero)
	}
}

// El token NUNCA sale hacia el navegador: viaja del panel al cerebro y nada más.
//
// Sabotaje: incluir el token en flotaRespuesta «para que la página pueda refrescar sola».
// arnes: archivo="cmd/musubi/flota.go"
// arnes: de="Destino: relay.host(), Equipos: equipos,"
// arnes: a="Destino: relay.token, Equipos: equipos,"
func TestElTokenNoViajaAlNavegador(t *testing.T) {
	ts := cerebroDeFlotaFalso(t, map[string]string{
		"musubi_fleet_list": `{"devices":[{"name":"pc","online":true}]}`})
	rec := httptest.NewRecorder()
	handlerFlota(&relayVivo{base: ts.URL, token: "SECRETO-DEL-CEREBRO"})(rec, httptest.NewRequest(http.MethodGet, "/api/flota", nil))
	if strings.Contains(rec.Body.String(), "SECRETO-DEL-CEREBRO") {
		t.Fatalf("el token viajó al navegador:\n%s", rec.Body.String())
	}
}

// Si las MÉTRICAS fallan, la tabla se dibuja igual con el inventario: perder los números es
// molesto, perder la lista de máquinas es quedarse a oscuras.
//
// Sabotaje: propagar el error de fleet_metrics → un problema de permisos de métricas borra la
// flota entera de la pantalla.
// arnes: archivo="cmd/musubi/flota.go"
// arnes: de="\t\tif met, err := llamarToolDelCerebro(r, cli, relay, \"musubi_fleet_metrics\", map[string]any{}); err == nil {"
// arnes: a="\t\tif met, err := llamarToolDelCerebro(r, cli, relay, \"musubi_fleet_metrics\", map[string]any{}); err != nil {\n\t\t\tresponder(flotaRespuesta{Estado: \"caido\", Destino: relay.host(), Detalle: err.Error()})\n\t\t\treturn\n\t\t} else {"
func TestSiFallanLasMetricasIgualSeVeLaFlota(t *testing.T) {
	// Sólo responde fleet_list; fleet_metrics devuelve error.
	ts := cerebroDeFlotaFalso(t, map[string]string{
		"musubi_fleet_list": `{"devices":[{"name":"pc-gio","online":true,"caps":["metrics"],"puedo":[]}]}`})
	got := pedirFlota(t, &relayVivo{base: ts.URL, token: "tok"})
	if got.Estado != "vivo" || len(got.Equipos) != 1 {
		t.Fatalf("sin métricas se perdió la flota: %+v", got)
	}
	if got.Equipos[0]["con_metricas"] != false {
		t.Errorf("no se marca que la máquina va sin métricas: %+v", got.Equipos[0])
	}
	// Y NO se inventan ceros para los campos que no vinieron.
	for _, campo := range []string{"cpu_pct", "mem_pct"} {
		if v, hay := got.Equipos[0][campo]; hay && v != nil {
			t.Errorf("se inventó %s=%v sin haberlo medido", campo, v)
		}
	}
}

// Una máquina que está en el inventario y NO en las métricas se marca como tal, en vez de
// dibujarse con ceros. Es la compuerta funcionando, no un error.
func TestUnaMaquinaSinMetricasSeDistingueDeUnaEnCero(t *testing.T) {
	ts := cerebroDeFlotaFalso(t, map[string]string{
		"musubi_fleet_list":    `{"devices":[{"name":"con","online":true},{"name":"sin","online":true}]}`,
		"musubi_fleet_metrics": `{"devices":[{"name":"con","cpu_pct":42.5,"mem_pct":10}]}`})
	got := pedirFlota(t, &relayVivo{base: ts.URL, token: "tok"})
	if len(got.Equipos) != 2 {
		t.Fatalf("equipos = %d", len(got.Equipos))
	}
	por := map[string]map[string]any{}
	for _, e := range got.Equipos {
		por[e["name"].(string)] = e
	}
	if por["con"]["con_metricas"] != true || por["con"]["cpu_pct"] != 42.5 {
		t.Errorf("la máquina CON métricas no las trajo: %+v", por["con"])
	}
	if por["sin"]["con_metricas"] != false {
		t.Errorf("la máquina SIN métricas no se marcó: %+v", por["sin"])
	}
	if v, hay := por["sin"]["cpu_pct"]; hay && v != nil {
		t.Errorf("se inventó un cpu_pct para la máquina sin métricas: %v", v)
	}
}

// La página no lleva NI UNA línea de three.js, y no toca el bundle que la CI compara byte a byte.
func TestLaPaginaDeFlotaNoDependeDelBundleWebGL(t *testing.T) {
	pagina, err := dashboardAssets.ReadFile("assets/flota.html")
	if err != nil {
		t.Fatalf("la página no está embebida: %v", err)
	}
	html := string(pagina)
	for _, prohibido := range []string{"three", "dashboard.bundle.js", "webgl", "WebGL"} {
		if strings.Contains(strings.ToLower(html), strings.ToLower(prohibido)) &&
			!strings.Contains(html, "sin una línea de three.js") &&
			!strings.Contains(html, "bundle WebGL") {
			t.Errorf("la página de flota depende de %q", prohibido)
		}
	}
	// Y el principio del track llega hasta el píxel: hay un camino para «no medido».
	if !strings.Contains(html, "const ND") {
		t.Error("la página no tiene una representación para lo NO MEDIDO: dibujaría ceros")
	}
	if !strings.Contains(html, "sin_permiso") {
		t.Error("la página no distingue «no podés ver» de «no hay»")
	}
}

// ── S9b · A21 + A23: se llega, se vuelve, y se ve lo automático ─────────────────────────────

// A21 — A LA FLOTA SE TIENE QUE PODER LLEGAR SIN SABERSE LA URL.
//
// Hasta acá `/flota` existía y no había un solo enlace hacia ella: se llegaba escribiendo la
// dirección. Una pantalla a la que sólo se llega de memoria es una pantalla que nadie mira — y
// desde S10 esa pantalla es donde se ve qué máquinas tienen algo que actúa solo.
//
// EL ENLACE VA EN LA CÁSCARA (dashboard.html), NO EN EL BUNDLE, y ésa es la mitad interesante:
// la CI reconstruye dashboard.bundle.js desde src/ y exige que no cambie ni un byte, así que
// tocarlo para agregar un `<a>` habría sido un riesgo gratuito. La cáscara no entra en esa
// verificación. (El motivo que este cabo tenía anotado en ABIERTO.md —«habría que tocar el
// bundle»— era simplemente incorrecto.)
//
// Sabotaje que la hace fallar: sacar el enlace de dashboard.html.
// arnes: archivo="cmd/musubi/assets/dashboard.html"
// arnes: de="class=\"pill nav\" href=\"/flota\""
// arnes: a="class=\"pill nav\""
func TestSePuedeLlegarALaFlotaYVolverSinEscribirLaURL(t *testing.T) {
	ida := string(assetsFS(t, "assets/dashboard.html"))
	if !strings.Contains(ida, `href="/flota"`) {
		t.Error("el panel del cerebro no enlaza a /flota: a la pantalla de la flota sólo se llega escribiendo la URL")
	}
	vuelta := string(assetsFS(t, "assets/flota.html"))
	if !strings.Contains(vuelta, `href="/"`) {
		t.Error("el panel de flota no vuelve al del cerebro: un enlace de ida sin vuelta deja a alguien usando el botón del navegador para algo que la página tendría que ofrecer")
	}
}

// El bundle WebGL NO se toca para nada de esto. La CI ya lo verifica reconstruyéndolo, pero esta
// prueba corre en cada `go test` y falla en el momento, no veinte minutos después en el pipeline.
//
// Sabotaje que la hace fallar: meterle al bundle un fetch a `/api/flota`.
//
// «METER LA NAVEGACIÓN» NO LA ENCIENDE, y se midió el 2026-09-20 al mecanizarla: esta guarda es
// NEGATIVA y mira dos literales, `/api/flota` y `politicas_activas`. Un enlace de navegación puro
// mete `/flota` y no `/api/flota`, así que pasa por debajo. Lo que la guarda custodia de verdad no
// es que el bundle no NAVEGUE a la flota, es que no hable con su RUTA DE DATOS.
//
// El ancla es el cierre del IIFE, `})();`, que aparece una sola vez en el bundle. La anterior,
// `requestAnimationFrame(u_);})();`, llevaba un nombre MINIFICADO y dejó de existir en cuanto una
// reconstrucción (la del latido) renombró `u_`: cualquier cambio en src/ puede mover esos nombres.
// arnes: archivo="cmd/musubi/assets/dashboard.bundle.js"
// arnes: de="})();"
// arnes: a="})();\nfetch(\"/api/flota\").then(r=>r.json());"
func TestElBundleWebGLNoSabeNadaDeLaFlota(t *testing.T) {
	b := string(assetsFS(t, "assets/dashboard.bundle.js"))
	if strings.Contains(b, "/api/flota") || strings.Contains(b, "politicas_activas") {
		t.Error("el bundle WebGL menciona la flota: la navegación y la tabla van en HTML plano, fuera del bundle cuyos bytes compara la CI")
	}
}

// A23 — la página dibuja lo que S10 volvió necesario ver, y distingue los tres estados.
//
// Sabotaje que la hace fallar: dibujar la columna sin distinguir la política inerte.
// arnes: archivo="cmd/musubi/assets/flota.html"
// arnes: de="    const clase = p.puede_actuar ? 'auto' : 'auto inerte';\n"
// arnes: a="    const clase = 'auto';\n"
func TestLaPaginaDeFlotaDibujaLoAutomaticoYMarcaLoInerte(t *testing.T) {
	p := string(assetsFS(t, "assets/flota.html"))
	for _, quiero := range []struct{ frag, porque string }{
		{"politicas_activas", "sin el conteo no se distingue una máquina con auto-heal de una sin él"},
		{"puede_actuar", "una política inerte se ve idéntica a una que funciona si esto no se dibuja"},
		{"function esc(", "el nombre y el argv de una política salen de un archivo de configuración y se interpolan en un atributo"},
	} {
		if !strings.Contains(p, quiero.frag) {
			t.Errorf("flota.html no contiene %q: %s", quiero.frag, quiero.porque)
		}
	}
	// Una sola fuente para la columna: si el `⚙` apareciera suelto en el HTML además de en la
	// función, habría dos formas de dibujar lo mismo y una se quedaría vieja.
	// `inerte` NO SE BUSCA EN TODO EL ARCHIVO, y es la diferencia entre una guarda que caza y una
	// que no puede fallar: aparece 4 veces —una regla CSS y dos ramas de pantalla()— así que una
	// comprobación sobre el archivo entero la satisface un VECINO aunque automatico() deje de marcar
	// lo inerte, que es exactamente el defecto que este test dice custodiar. Medido: acotado al
	// cuerpo queda 1 sola ocurrencia, y sacarla pone el test en rojo.
	//
	// Y SE BUSCA LA CLASE, NO LA PALABRA. Acotado al cuerpo, «inerte» volvió a tener vecinos: el
	// motivo que se le muestra a la persona lee `p.inerte_por` e `INERTE_POR`, y con eso la guarda
	// pasaba aunque la clase de la columna fuera siempre 'auto' (el arnés nocturno la midió hueca el
	// 2026-12-20). Lo que distingue a la política inerte en la pantalla es la clase `auto inerte`.
	if i := strings.Index(p, "function automatico("); i >= 0 {
		cuerpo := p[i:]
		if fin := strings.Index(cuerpo, "\nfunction "); fin > 0 {
			cuerpo = cuerpo[:fin]
		}
		if !strings.Contains(cuerpo, "'auto inerte'") {
			t.Error("automatico() no marca lo inerte: una política que no puede actuar se dibuja igual que una que sí")
		}
	}
	if n := strings.Count(p, "function automatico("); n != 1 {
		t.Errorf("hay %d definiciones de automatico(): tiene que haber exactamente una", n)
	}
}

// assetsFS lee un asset embebido, para que estas pruebas miren EXACTAMENTE lo que se sirve y no
// una copia del disco que podría no estar embebida.
func assetsFS(t *testing.T, ruta string) []byte {
	t.Helper()
	b, err := dashboardAssets.ReadFile(ruta)
	if err != nil {
		t.Fatalf("no se pudo leer el asset embebido %q: %v", ruta, err)
	}
	return b
}

// A13 — el panel dibuja si el id de pantalla es de fiar.
//
// Sabotaje que la hace fallar: dibujar el id sin distinguir el caso ambiguo.
// arnes: archivo="cmd/musubi/assets/flota.html"
// arnes: de="  if (e.rustdesk_id_ambiguo) {\n"
// arnes: a="  if (false) {\n"
func TestLaPaginaDeFlotaDistingueUnIdDePantallaAmbiguo(t *testing.T) {
	p := string(assetsFS(t, "assets/flota.html"))
	for _, quiero := range []struct{ frag, porque string }{
		{"rustdesk_id_ambiguo", "sin esto, una máquina con id duplicado se ve igual que una sana"},
		{"rustdesk_id_cambio", "un id que cambió merece verse: o se reinstaló la máquina, o alguien miente"},
		{"moneda al aire", "el aviso tiene que decir POR QUÉ importa, no sólo que pasa algo"},
	} {
		if !strings.Contains(p, quiero.frag) {
			t.Errorf("flota.html no contiene %q: %s", quiero.frag, quiero.porque)
		}
	}
	if n := strings.Count(p, "function pantalla("); n != 1 {
		t.Errorf("hay %d definiciones de pantalla(): tiene que haber exactamente una", n)
	}
	// El id y el nombre de la máquina que colisiona vienen del reporte de una MÁQUINA, o sea que
	// son texto ajeno interpolado en un atributo: tienen que pasar por esc().
	if !strings.Contains(p, "esc(e.rustdesk_id)") {
		t.Error("el id de RustDesk se interpola sin escapar, y ese dato lo reporta la propia máquina")
	}
}

// A18 — EL PANEL NO PUEDE DECIR OTRA COSA QUE EL INVENTARIO.
//
// La trampa concreta: un Tier C no tiene rustdesk_id, así que caía en el `—` de «sin dato» y se
// leía como un Tier A al que todavía no le llegó el id — o sea, «ya va a aparecer». Y no va a
// aparecer nunca: es otro motor. La rama tiene que ir ANTES de ese `—`.
//
// Sabotaje: quitar la rama de pantalla_sin_motor, o ponerla después del `if (!e.rustdesk_id)`.
// arnes: archivo="cmd/musubi/assets/flota.html"
// arnes: de="  if (e.pantalla_sin_motor) {\n"
// arnes: a="  if (false) {\n"
func TestLaPaginaDeFlotaDistingueUnaPantallaSinMotor(t *testing.T) {
	p := string(assetsFS(t, "assets/flota.html"))
	if !strings.Contains(p, "pantalla_sin_motor") {
		t.Fatal("flota.html no dibuja pantalla_sin_motor: una capacidad inerte se ve igual que una viva")
	}
	if !strings.Contains(p, "scrcpy") {
		t.Error("el aviso no dice cuál es el motor que falta, que es lo único que vuelve accionable el dato")
	}
	cuerpo := p[strings.Index(p, "function pantalla("):]
	iMotor := strings.Index(cuerpo, "pantalla_sin_motor")
	iSinID := strings.Index(cuerpo, "if (!e.rustdesk_id)")
	if iMotor < 0 || iSinID < 0 || iMotor > iSinID {
		t.Error("la rama de `sin motor` va DESPUÉS del `—` de «sin id», así que un Tier C nunca la alcanza: se dibuja como «todavía no llegó el id»")
	}
}

// ── S12 · los SERVICIOS en el panel ─────────────────────────────────────────────────────────

// SI FALLA LA TOOL DE SERVICIOS, LA FLOTA SE SIGUE VIENDO.
//
// Molde de TestSiFallanLasMetricasIgualSeVeLaFlota, y por el mismo motivo: propagar este error
// haría que un problema de permisos sobre los servicios borre la FLOTA entera de la pantalla.
//
// Sabotaje que la hace fallar: propagar el error de la tercera llamada desde handlerFlota.
// arnes: archivo="cmd/musubi/flota.go"
// arnes: de="\t\tif svc, err := llamarToolDelCerebro(r, cli, relay, \"musubi_fleet_services\", map[string]any{}); err == nil {"
// arnes: a="\t\tif svc, err := llamarToolDelCerebro(r, cli, relay, \"musubi_fleet_services\", map[string]any{}); err != nil {\n\t\t\tresponder(flotaRespuesta{Estado: \"caido\", Destino: relay.host(), Detalle: err.Error()})\n\t\t\treturn\n\t\t} else {"
func TestSiFallaLaToolDeServiciosIgualSeVeLaFlota(t *testing.T) {
	// El cerebro responde list y metrics; fleet_services devuelve error.
	ts := cerebroDeFlotaFalso(t, map[string]string{
		"musubi_fleet_list":    `{"devices":[{"name":"pc-gio","online":true,"caps":["metrics"],"puedo":["metrics"]}]}`,
		"musubi_fleet_metrics": `{"devices":[{"name":"pc-gio","cpu_pct":10}]}`})
	got := pedirFlota(t, &relayVivo{base: ts.URL, token: "tok"})
	if got.Estado != "vivo" || len(got.Equipos) != 1 {
		t.Fatalf("sin la tool de servicios se perdió la flota: %+v", got)
	}
	// Y la ausencia se DECLARA: sin `con_servicios`, la página dibuja «—» y no «0 servicios».
	if v, hay := got.Equipos[0]["con_servicios"]; hay && v != false {
		t.Errorf("con_servicios = %v tras un error: la máquina se dibujaría como «0 servicios», que es un dato que nadie midió", v)
	}
	if v, hay := got.Equipos[0]["servicios"]; hay && v != nil {
		t.Errorf("se inventaron servicios sin haberlos consultado: %v", v)
	}
}

// LOS SERVICIOS SE AGRUPAN POR MÁQUINA, Y «SIN NINGUNO» NO ES «NO SABEMOS».
//
// Son los dos casos que la página dibuja distinto: una máquina que la tool contestó con cero
// servicios lleva `con_servicios: true` y una lista vacía; una que no vino en la respuesta lleva
// lo mismo (la tool contestó, esa máquina no tiene nada). Lo que NO puede pasar es que un error
// de la tool se confunda con «cero», y eso lo cubre la prueba de arriba.
//
// Sabotaje: agrupar por el `name` del servicio en vez de por su `device` — los servicios de una
// máquina aparecen colgados de la otra.
// arnes: archivo="cmd/musubi/flota.go"
// arnes: de="if n, _ := sv[\"device\"].(string); n != \"\" {"
// arnes: a="if n, _ := sv[\"nombre\"].(string); n != \"\" {"
func TestLosServiciosSeAgrupanPorSuMaquina(t *testing.T) {
	ts := cerebroDeFlotaFalso(t, map[string]string{
		"musubi_fleet_list": `{"devices":[{"name":"nas","online":true},{"name":"pc-gio","online":true}]}`,
		"musubi_fleet_services": `{"services":[
			{"nombre":"postgres","device":"nas","estado":"corriendo","fresco":true},
			{"nombre":"redis","device":"nas","estado":"fallado","fresco":true}]}`})
	got := pedirFlota(t, &relayVivo{base: ts.URL, token: "tok"})
	por := map[string]map[string]any{}
	for _, e := range got.Equipos {
		por[e["name"].(string)] = e
	}
	svs, _ := por["nas"]["servicios"].([]any)
	if len(svs) != 2 {
		t.Fatalf("`nas` quedó con %d servicios de 2: %+v", len(svs), por["nas"])
	}
	if por["nas"]["con_servicios"] != true {
		t.Error("no se marcó que `nas` tiene datos de servicios")
	}
	// La otra máquina: la tool contestó y ella no tiene ninguno. Eso ES un dato, y es distinto de
	// que la tool no haya contestado.
	if por["pc-gio"]["con_servicios"] != true {
		t.Error("`pc-gio` no quedó marcada: la tool contestó, así que «no tiene ninguno» es un dato")
	}
	if svs, _ := por["pc-gio"]["servicios"].([]any); len(svs) != 0 {
		t.Errorf("`pc-gio` quedó con servicios ajenos: %+v", svs)
	}
}

// LA PÁGINA DISTINGUE A SIMPLE VISTA UN SERVICIO SANO DE UNO QUE NO REPORTA HACE RATO, Y NUNCA
// DIBUJA UN `desconocido` COMO `detenido`.
//
// Es el invariante del slice llegando hasta el píxel. Tres cosas que la columna tiene que separar:
// «no sabemos» (el guion), «cero servicios» (un dato) y el estado de cada uno — con el FRESCOR
// como eje aparte del estado, porque un «corriendo» de hace dos días no es un «corriendo».
//
// Sabotaje que la hace fallar: usar la misma marca (o la misma clase CSS) para `desconocido` y
// `detenido`; o sacar el `if (!e.con_servicios) return ND` y dibujar 0.
// arnes: archivo="cmd/musubi/assets/flota.html"
// arnes: de="  if (!e.con_servicios) return ND;\n"
// arnes: a=""
func TestLaPaginaDeFlotaNoDibujaUnServicioDesconocidoComoDetenido(t *testing.T) {
	p := string(assetsFS(t, "assets/flota.html"))
	for _, quiero := range []struct{ frag, porque string }{
		{"con_servicios", "sin esta llave, «la tool no contestó» y «no corre nada» se dibujan igual"},
		{"if (!e.con_servicios) return ND", "la ausencia de datos tiene que dar un guion, no un cero"},
		{"s.fresco", "un «corriendo» de hace dos días no es un «corriendo»: el frescor es un eje aparte"},
		{"rancio", "«sin noticias» necesita su propia marca visual, distinta de sana y de fallada"},
		{"esc(s.nombre)", "el nombre del servicio lo reporta la propia máquina y las filas se arman con innerHTML"},
	} {
		if !strings.Contains(p, quiero.frag) {
			t.Errorf("flota.html no contiene %q: %s", quiero.frag, quiero.porque)
		}
	}
	// UNA sola fuente para la columna: dos formas de dibujar lo mismo dejan una vieja.
	if n := strings.Count(p, "function servicios("); n != 1 {
		t.Errorf("hay %d definiciones de servicios(): tiene que haber exactamente una", n)
	}
	// LAS MARCAS POR ESTADO SE VERIFICAN EN `TestCadaEstadoDeServicioTieneSuMarcaEnElPanel`
	// (flota_marcas_test.go), derivadas de la fuente del enum. Acá había una lista de CUATRO
	// escrita a mano y un `len(glifos) != 4`: cuando nació `ocioso` esta guarda no se enteró, el
	// panel lo dibujó como `?` durante semanas, y al arreglarlo ESTA guarda se puso roja — o sea
	// que defendía el número viejo, no el invariante.
	// Y NINGÚN BOTÓN: el invariante I4 del panel sigue en pie en un slice de visualización.
	if strings.Contains(p, "<button") || strings.Contains(p, "onclick") {
		t.Error("la página de flota ganó un botón: reiniciar un servicio se hace con musubi_fleet_exec, que deja su línea en la bitácora")
	}
}

// LA PÁGINA DIBUJA EL EJE DE ACCESO, Y LO DISTINGUE DE «qué puedo hacer yo».
//
// Son dos preguntas distintas y la columna `puedo` sólo contesta la primera. Sin la de acceso, un
// operador ve que PUEDE abrir una pantalla y no ve que la máquina la tiene PROHIBIDA — y se entera
// cuando la sesión no abre.
//
// Las tres cosas que la página tiene que distinguir, y que son fáciles de colapsar en una:
//
//	declarado y efectivo iguales   → el grado, a secas
//	declarado ≠ efectivo           → el efectivo CON marca: se endureció, y hay que poder verlo antes
//	nada declarado                 → el default, marcado como heredado: no es lo mismo que decidirlo
//
// Sabotaje que la hace fallar: dibujar sólo `consentimiento` (el declarado), que es nil en la
// mayoría de las máquinas y dejaría la columna vacía justo donde el default está rigiendo.
// arnes: archivo="cmd/musubi/assets/flota.html"
// arnes: de="  const ef = e.consentimiento_efectivo;\n"
// arnes: a="  const ef = e.consentimiento;\n"
func TestLaPaginaDeFlotaDibujaElEjeDeAcceso(t *testing.T) {
	b, err := os.ReadFile("assets/flota.html")
	if err != nil {
		t.Fatalf("falta la página de flota: %v", err)
	}
	html := string(b)

	if !strings.Contains(html, "<th>acceso</th>") {
		t.Error("la tabla no tiene columna de acceso: se ve qué podés hacer vos y no qué se le " +
			"debe a quien usa la máquina")
	}
	// El EFECTIVO es lo que rige; dibujar sólo el declarado dejaría la columna vacía en toda
	// máquina donde nadie decidió nada, que hoy son todas.
	if !strings.Contains(html, "consentimiento_efectivo") {
		t.Error("la página no mira el consentimiento EFECTIVO: dibujaría vacío donde rige el default")
	}
	// Y tiene que poder marcar la diferencia entre declarado y efectivo, que es cuando un `pide`
	// se endureció a `prohibido`.
	if !strings.Contains(html, "declarado !== ef") {
		t.Error("la página no distingue el declarado del efectivo: un `pide` endurecido a " +
			"`prohibido` se vería igual que un `prohibido` decidido, y la degradación se " +
			"descubriría el día que una sesión no abre")
	}
	// La versión del agente, que es lo que distingue «binario viejo» de «enumerador roto».
	if !strings.Contains(html, "<th>agente</th>") || !strings.Contains(html, "e.agent_version") {
		t.Error("la página no muestra la versión del agente: una máquina en línea con cero " +
			"servicios tiene dos causas opuestas y no se distinguen sin este dato")
	}
	// El pie NO puede seguir diciendo sólo «sólo lectura» sin explicar el eje nuevo: una columna
	// que aparece sin explicación se ignora.
	if !strings.Contains(html, "musubi_fleet_consent") {
		t.Error("el pie no dice cómo se cambia la política de acceso")
	}
}

// EL SUB-PANEL POR MÁQUINA: TODO LO DE UNA MÁQUINA EN UN LUGAR.
//
// Es lo que la tabla no puede mostrar sin volverse ilegible, y contesta tres preguntas que hasta
// ahora vivían en tres tools distintas: cómo está, qué corre adentro, y quién puede entrar.
//
// Las cuatro decisiones que se custodian, y las cuatro tienen un modo de fallo real:
//
//  1. Se abre DEBAJO de la fila, no en un modal. Una máquina no se mira sola, se mira contra las
//     otras; un modal esconde la tabla justo cuando alguien compara.
//  2. Se pueden tener VARIOS abiertos. Cerrar el anterior al abrir el siguiente convierte una
//     comparación en un ejercicio de memoria.
//  3. Los servicios se agrupan POR CLASE y lo roto va primero. Cincuenta y cuatro en una lista
//     plana no se leen.
//  4. «No se pudo consultar» se dibuja distinto de «no hay». Un panel mudo que se ve tranquilo es
//     el peor resultado posible.
//
// Sabotaje que la hace fallar: cerrar los otros cajones al abrir uno; dibujar los servicios sin
// agrupar; colapsar la ausencia de dato con el cero.
// arnes: archivo="cmd/musubi/assets/flota.html"
// arnes: de="  for (const s of svs) (porClase[s.clase || 'sin clase'] ??= []).push(s);\n"
// arnes: a=""
func TestElSubPanelPorMaquinaMuestraTodoEnUnLugar(t *testing.T) {
	b, err := os.ReadFile("assets/flota.html")
	if err != nil {
		t.Fatal(err)
	}
	html := string(b)

	if !strings.Contains(html, "function cajon(e)") {
		t.Fatal("no hay sub-panel por máquina")
	}
	// Las tres secciones contestan tres preguntas distintas y por eso están separadas.
	for _, fn := range []string{"seccionVitales", "seccionServicios", "seccionAcceso"} {
		if !strings.Contains(html, "function "+fn) {
			t.Errorf("falta la sección %s", fn)
		}
	}
	// SE ABRE DEBAJO DE LA FILA: la fila de detalle es un <tr> hermano, no un modal.
	if !strings.Contains(html, `<tr class="det"`) {
		t.Error("el detalle no es una fila hermana: si es un modal, esconde la tabla justo cuando " +
			"alguien está comparando dos máquinas")
	}
	// VARIOS A LA VEZ: el clic ALTERNA el suyo y no toca los demás. Un `hidden = true` sobre
	// todos los otros sería el sabotaje.
	if !strings.Contains(html, "det.hidden = !det.hidden") {
		t.Error("el detalle no alterna sólo el suyo: cerrar el anterior al abrir el siguiente " +
			"convierte una comparación en un ejercicio de memoria")
	}
	// Los servicios agrupados por clase, y lo roto primero.
	// SE MIRA LA AGRUPACIÓN, NO EL NOMBRE DE LA VARIABLE. Buscar `porClase` a secas dejaba
	// pasar un borrado parcial: la variable seguía nombrada más abajo y el sabotaje quedaba en
	// verde. Lo que hay que exigir es la línea que AGRUPA.
	if !strings.Contains(html, "porClase[s.clase") {
		t.Error("los servicios no se agrupan por su clase: 54 en una lista plana no se leen, y " +
			"agrupados por quién los corre se leen de un vistazo")
	}
	if !strings.Contains(html, "'fallado'") || !strings.Contains(html, "'detenido'") {
		t.Error("los servicios no priorizan lo roto: es la fila que uno vino a buscar")
	}
	// «No se pudo consultar» distinto de «no hay», en las tres secciones que pueden faltar.
	for _, guarda := range []string{"e.con_metricas", "e.con_servicios", "e.con_sesiones"} {
		if !strings.Contains(html, guarda) {
			t.Errorf("el sub-panel no distingue «no se pudo consultar» de «no hay» en %s: "+
				"un panel mudo se leería como uno tranquilo", guarda)
		}
	}
}

// EL PANEL PIDE LAS SESIONES, QUE ES LO QUE EL PLANO DE ENTRAR CONSTRUYÓ Y NADIE MOSTRABA.
//
// Y su error se ignora, igual que el de métricas y servicios: un problema de permisos sobre el
// plano de entrar no puede borrar la FLOTA de la pantalla. Es el mismo bug que la decisión de las
// métricas ya evitó, y que se repite con cada llamada nueva si nadie lo cuida.
//
// Sabotaje que la hace fallar: propagar el error de fleet_sessions al estado de la respuesta.
// arnes: archivo="cmd/musubi/flota.go"
// arnes: de="\t\tif ses, err := llamarToolDelCerebro(r, cli, relay, \"musubi_fleet_sessions\", map[string]any{}); err == nil {"
// arnes: a="\t\tses, err := llamarToolDelCerebro(r, cli, relay, \"musubi_fleet_sessions\", map[string]any{})\n\t\tif err != nil {\n\t\t\tresponder(flotaRespuesta{Estado: \"caido\", Destino: relay.host(), Detalle: err.Error()})\n\t\t\treturn\n\t\t}\n\t\t{"
func TestElPanelPideLasSesionesYSuErrorNoBorraLaFlota(t *testing.T) {
	b, err := os.ReadFile("flota.go")
	if err != nil {
		t.Fatal(err)
	}
	src := string(b)
	if !strings.Contains(src, `"musubi_fleet_sessions"`) {
		t.Error("el panel no pide las sesiones: quién está adentro de cada máquina no se ve en ningún lado")
	}
	// La llave se pone SIEMPRE que la tool haya contestado, incluso vacía: «nadie adentro» es un
	// dato y «no se pudo preguntar» es otro.
	if !strings.Contains(src, `e["con_sesiones"] = true`) {
		t.Error("no se marca que la consulta de sesiones respondió: una lista vacía y una consulta " +
			"fallida se dibujarían igual")
	}
	// El error NO se propaga: se pide dentro de un `if ... err == nil`.
	if !strings.Contains(src, `if ses, err := llamarToolDelCerebro(r, cli, relay, "musubi_fleet_sessions"`) {
		t.Error("el error de las sesiones no está acotado: podría borrar la flota entera de la pantalla")
	}
}

// A38 — los dos campos que U1 absorbió y el panel no dibujaba.
//
// `num_procesos` y `mem_libre` llegan a `musubi_fleet_metrics` y a Prometheus desde U1, y el panel
// —que es donde alguien los mira— no los tenía. Es el patrón que este track viene persiguiendo:
// datos guardados que ninguna interfaz muestra.
//
// Sabotaje que la hace fallar: sacar la fila de `procesos`/`RAM libre` de seccionVitales.
// arnes: archivo="cmd/musubi/assets/flota.html"
// arnes: de="num(e.num_procesos"
// arnes: a="num(null"
// Sabotaje que la hace fallar: dibujar `mem_libre` con num() en vez de bytes() (un GiB se vería
// como 1073741824).
// arnes: archivo="cmd/musubi/assets/flota.html"
// arnes: de="bytes(e.mem_libre)"
// arnes: a="num(e.mem_libre, \"\", 0)"
func TestElPanelDibujaLosProcesosYLaMemoriaLibre(t *testing.T) {
	p := string(assetsFS(t, "assets/flota.html"))
	for _, quiero := range []struct{ frag, porque string }{
		{"e.num_procesos", "el conteo de procesos llega desde U1 y no se dibujaba en ningún lado"},
		{"bytes(e.mem_libre)", "la RAM libre son bytes crudos: sin formatear se lee 1073741824 y nadie la mira"},
		{"function bytes(", "el formateo de bytes tiene que existir una sola vez, no repetido en cada celda"},
	} {
		if !strings.Contains(p, quiero.frag) {
			t.Errorf("flota.html no contiene %q: %s", quiero.frag, quiero.porque)
		}
	}
	// EL NULL NO PUEDE DIBUJARSE COMO CERO, que es la regla central del track llevada al panel:
	// `mem_libre` no existe en Windows ni en macOS. Si `bytes()` no chequea null, un Windows
	// mostraría «0 B» de RAM libre — que se lee como una máquina a punto de morir.
	i := strings.Index(p, "function bytes(")
	if i < 0 {
		t.Fatal("no hay función bytes(): el chequeo de abajo no mira nada")
	}
	cuerpo := p[i:]
	if fin := strings.Index(cuerpo, "\nfunction "); fin > 0 {
		cuerpo = cuerpo[:fin]
	}
	if !strings.Contains(cuerpo, "=== null") || !strings.Contains(cuerpo, "ND") {
		t.Errorf("bytes() no devuelve el marcador de «sin dato» ante un null: un Windows sin "+
			"MemFree dibujaría 0 B, que se lee como una máquina sin RAM libre.\n%s", cuerpo)
	}
	// Y el 0 MEDIDO sí se dibuja: un disco lleno tiene 0 disponibles de verdad. Si bytes()
	// tratara el 0 como ausencia, taparía justo el número por el que suena la alarma.
	if strings.Contains(cuerpo, "if (!v)") || strings.Contains(cuerpo, "n === 0") {
		t.Error("bytes() trata el 0 como ausencia: un 0 medido es un dato, y es el que más importa")
	}
}

// Fase 4 — el panel dibuja el RENDIMIENTO, que para un bot es lo único que importa.
//
// Un bot puede tener su proceso perfectamente vivo mientras contesta mal todas las consultas: el
// estado del supervisor dice «corriendo» y no está sano. Si el panel no lo dibuja, el dato queda
// guardado y nadie lo ve — el patrón exacto que este track persigue.
//
// Sabotaje que la hace fallar: sacar rendimientoTexto del título del chip.
// arnes: archivo="cmd/musubi/assets/flota.html"
// arnes: de="${rendimientoTexto(s.rendimiento)}"
// arnes: a=""
// Sabotaje que la hace fallar: sacar la marca de tasa alta del chip.
// arnes: archivo="cmd/musubi/assets/flota.html"
// arnes: de="tasaAlta(s.rendimiento)"
// arnes: a="false"
func TestElPanelDibujaElRendimientoDeUnServicio(t *testing.T) {
	p := string(assetsFS(t, "assets/flota.html"))
	for _, quiero := range []struct{ frag, porque string }{
		{"function rendimientoTexto(", "sin la función el rendimiento no se dibuja en ningún lado"},
		{"rendimientoTexto(s.rendimiento)", "la función tiene que estar ENGANCHADA al chip, no sólo definida"},
		{"function tasaAlta(", "un servicio que corre y falla la mitad de las veces no está sano, y el estado del supervisor no lo dice"},
		{"tasaAlta(s.rendimiento)", "la marca tiene que estar enganchada al chip"},
		{"TASA_ERROR_ALTA", "el umbral tiene que estar nombrado, no metido a mano en una comparación"},
	} {
		if !strings.Contains(p, quiero.frag) {
			t.Errorf("flota.html no contiene %q: %s", quiero.frag, quiero.porque)
		}
	}

	// EL CERO SE DIBUJA Y EL AUSENTE NO. Es al revés que el resto del panel y es lo que sostiene
	// todo el diseño del colector: `atendidas: 0` significa «miré y no pasó nada» —el latido que
	// distingue un bot callado de un colector muerto— y tiene que verse. `rendimiento` ausente
	// significa «no se midió», que es lo normal en un servicio de systemd.
	i := strings.Index(p, "function rendimientoTexto(")
	cuerpo := p[i:]
	if fin := strings.Index(cuerpo, "\nfunction "); fin > 0 {
		cuerpo = cuerpo[:fin]
	}
	if !strings.Contains(cuerpo, "if (!r) return") {
		t.Errorf("rendimientoTexto no distingue el ausente: un servicio de systemd sin rendimiento "+
			"dibujaría un texto vacío o «undefined».\n%s", cuerpo)
	}
	if strings.Contains(cuerpo, "if (!r.atendidas)") || strings.Contains(cuerpo, "r.atendidas === 0 ? ''") {
		t.Errorf("rendimientoTexto trata el 0 como ausencia: ese cero es el latido del colector, "+
			"y sin él «el bot no tuvo consultas» y «el colector murió» se ven igual.\n%s", cuerpo)
	}
	// La tasa viene del SERVIDOR y puede ser null. Recalcularla acá repetiría en un segundo lugar
	// la decisión de que sobre cero atendidas no hay tasa — y ahí es donde se olvida.
	if strings.Contains(cuerpo, "r.fallidas / r.atendidas") || strings.Contains(cuerpo, "r.fallidas/r.atendidas") {
		t.Errorf("el panel recalcula la tasa de error en vez de usar la del servidor: sobre cero "+
			"atendidas no hay tasa, y esa decisión no puede vivir en dos lados.\n%s", cuerpo)
	}
}

// TODO CAMPO QUE LA PÁGINA DIBUJA TIENE ORIGEN DECLARADO.
//
// ═════════════════════════════════════════════════════════════════════════════════════════════
// ESTA PRUEBA EXISTE PORQUE A38 SE DIO POR CERRADO Y NO LO ESTABA, Y SU PROPIA PRUEBA LO CERTIFICÓ
//
// A38 decía: «`num_procesos` y `mem_libre` llegan a musubi_fleet_metrics y a Prometheus desde U1, y
// el panel —que es donde alguien los mira— no los tenía. Es el patrón que este track viene
// persiguiendo: datos guardados que ninguna interfaz muestra». El diagnóstico era exacto. El
// arreglo tocó SÓLO el HTML, y TestElPanelDibujaLosProcesosYLaMemoriaLibre verifica que el archivo
// CONTENGA las cadenas `e.num_procesos` y `bytes(e.mem_libre)` — nunca que el dato LLEGUE.
//
// Y no llegaba: el proxy de este mismo paquete copia del resultado de métricas una LISTA BLANCA de
// campos, y esos dos no estaban. O sea que la página los dibujaba como «no medido» SIEMPRE, en las
// tres plataformas, anulando el trabajo que el cerebro hace con enteroONull justamente para
// distinguir un cero medido de un no-medido. A38 quedó abierto con una prueba en verde encima.
//
// Es la misma forma que el resto de la noche: una prueba que NOMBRA una cosa y EJERCITA otra.
// Por eso ésta no mira texto: pasa por el handler de verdad, con un cerebro falso que manda los
// campos, y exige que salgan del otro lado.
// ═════════════════════════════════════════════════════════════════════════════════════════════
//
// Sabotaje que la hace fallar: sacar "mem_libre" o "num_procesos" de la lista blanca del proxy.
// arnes: archivo="cmd/musubi/flota.go"
// arnes: de="\t\t\t\t\t\"antiguedad_s\", \"num_cpu\", \"mem_libre\", \"num_procesos\",\n"
// arnes: a="\t\t\t\t\t\"antiguedad_s\", \"num_cpu\",\n"
func TestElProxyDelPanelEntregaLasMetricasQueElCerebroMando(t *testing.T) {
	ts := cerebroDeFlotaFalso(t, map[string]string{
		"musubi_fleet_list": `{"devices":[{"name":"pc","online":true}]}`,
		"musubi_fleet_metrics": `{"devices":[{"name":"pc","cpu_pct":42.5,"mem_pct":10,"disco_pct":3,` +
			`"temp_c":50,"load1":1.5,"uptime_seg":99,"antiguedad_s":2,"num_cpu":8,` +
			`"mem_libre":1073741824,"num_procesos":317}]}`})
	got := pedirFlota(t, &relayVivo{base: ts.URL, token: "tok"})
	if len(got.Equipos) != 1 {
		t.Fatalf("equipos = %d", len(got.Equipos))
	}
	e := got.Equipos[0]
	for campo, esperado := range map[string]any{
		"cpu_pct": 42.5, "mem_pct": 10.0, "disco_pct": 3.0, "temp_c": 50.0, "load1": 1.5,
		"uptime_seg": 99.0, "antiguedad_s": 2.0, "num_cpu": 8.0,
		"mem_libre": 1.073741824e9, "num_procesos": 317.0,
	} {
		if e[campo] != esperado {
			t.Errorf("el proxy no entregó %q: got %v (%T), esperaba %v — el cerebro lo mandó y "+
				"la página lo dibuja; si no lo copia, se ve «no medido» siempre", campo, e[campo], e[campo], esperado)
		}
	}
}

// origenDeclaradoDeLosCampos dice de dónde sale cada campo que la página lee. No es documentación:
// es lo que hace que agregar una celda nueva obligue a decidir quién la llena.
var origenDeclaradoDeLosCampos = map[string]string{
	// De musubi_fleet_list, que el proxy pasa entero.
	"name": "fleet_list", "tier": "fleet_list", "os": "fleet_list", "arch": "fleet_list",
	"address": "fleet_list", "online": "fleet_list", "caps": "fleet_list", "puedo": "fleet_list",
	"agent_version": "fleet_list", "consentimiento": "fleet_list",
	"consentimiento_efectivo": "fleet_list", "politicas": "fleet_list",
	"politicas_activas": "fleet_list", "pantalla_sin_motor": "fleet_list",
	"rustdesk_id": "fleet_list", "rustdesk_id_previo": "fleet_list",
	"rustdesk_id_cambio": "fleet_list", "rustdesk_id_ambiguo": "fleet_list",
	"rustdesk_id_tambien_en": "fleet_list", "rustdesk_id_fuera_de_alcance": "fleet_list",
	// El silencio de una máquina que no late (punto 32): fleet_list los manda desde siempre
	// (methods_fleet.go, junto a `last_seen`) y la página no los dibujaba.
	"silencio_segundos": "fleet_list", "nunca_latio": "fleet_list",
	// Los pone el proxy para distinguir «no hay» de «no se pudo preguntar».
	"con_metricas": "proxy", "con_servicios": "proxy", "con_sesiones": "proxy",
	"servicios": "proxy", "sesiones": "proxy",
}

// NINGUNA CELDA DE LA TABLA SE LLENA SOLA.
//
// La prueba de arriba cubre los campos de métricas ejercitando el camino; ésta cubre la clase: un
// `e.campo_nuevo` en la página que nadie copia se dibuja como «no medido» para siempre, y en verde,
// porque no hay error ni log — es exactamente lo que le pasó a A38 durante todo un track.
//
// Sabotaje que la hace fallar: agregar un `${e.lo_que_sea}` a flota.html sin tocar nada más.
// arnes: archivo="cmd/musubi/assets/flota.html"
// arnes: de="${seccionVitales(e)}"
// arnes: a="${seccionVitales(e)}\n    ${e.lo_que_sea}"
func TestNingunaCeldaDelPanelSeLlenaSola(t *testing.T) {
	pagina := string(assetsFS(t, "assets/flota.html"))
	// La lista blanca del proxy, leída del código en vez de repetida acá: si se repitiera, esta
	// prueba pasaría mirando su propia copia mientras el proxy hace otra cosa.
	src := string(leerFuente(t, "flota.go"))
	i := strings.Index(src, `for _, campo := range []string{`)
	if i < 0 {
		t.Fatal("no se encontró la lista blanca del proxy: esta prueba no está mirando nada")
	}
	blanca := src[i : i+strings.Index(src[i:], "}")]

	re := regexp.MustCompile(`\be\.([a-z_0-9]+)`)
	vistos := map[string]bool{}
	for _, m := range re.FindAllStringSubmatch(pagina, -1) {
		campo := m[1]
		if vistos[campo] {
			continue
		}
		vistos[campo] = true
		if origenDeclaradoDeLosCampos[campo] != "" {
			continue
		}
		if strings.Contains(blanca, `"`+campo+`"`) {
			continue
		}
		t.Errorf("la página dibuja e.%s y nadie lo llena: no está en la lista blanca del proxy ni "+
			"en origenDeclaradoDeLosCampos. Un campo así se ve «no medido» SIEMPRE, sin error y "+
			"sin log — decidí de dónde sale y anotalo", campo)
	}
	if len(vistos) < 20 {
		t.Fatalf("se encontraron %d campos en la página; son bastantes más — ¿la regex dejó de matchear?", len(vistos))
	}
}

// objetosDeLaPagina son las OTRAS variables que la página desestructura, además del equipo.
//
// EL HERMANO QUE FALTABA. La guarda de arriba mira `e.campo` y nada más: los campos del EQUIPO.
// Pero la página dibuja cuatro objetos más —un servicio, su rendimiento, una política y la
// respuesta entera— con 35 claves que no custodiaba nadie. Un `${s.lo_que_sea}` nuevo se dibuja
// como vacío para siempre, en verde, sin error y sin log: exactamente el modo de falla que la
// guarda de `e.` existe para prohibir, en los cuatro caminos donde nadie la copió.
var objetosDeLaPagina = map[string]string{
	"s": "un servicio o una sesión",
	"r": "el rendimiento de un servicio",
	"p": "una política de auto-curación",
	"d": "la respuesta entera de /api/flota",
}

// TODA CLAVE QUE LA PÁGINA DIBUJA TIENE QUE EXISTIR DEL LADO DE GO.
//
// NO SE COMPARA CONTRA UNA LISTA ESCRITA A MANO, y eso es deliberado: una lista es una copia, y
// una copia se queda vieja — la guarda pasaría mirándose al espejo mientras el productor hace
// otra cosa. Se compara contra el CÓDIGO que arma la respuesta. Si una clave no aparece en
// ningún lado de Go, nadie la llena y la celda se dibuja vacía para siempre.
func TestNingunaClaveDeServicioNiDeRendimientoSeLlenaSola(t *testing.T) {
	pagina := sinComentariosDeHTMLyJS(string(assetsFS(t, "assets/flota.html")))

	// El código que puede llenar una clave: el proxy del panel y las tools del cerebro.
	var fuente strings.Builder
	for _, dir := range []string{".", "../../internal/mcp", "../../internal/fleet"} {
		entradas, err := os.ReadDir(dir)
		if err != nil {
			t.Fatalf("no pude listar %s: %v", dir, err)
		}
		for _, e := range entradas {
			if e.IsDir() || !strings.HasSuffix(e.Name(), ".go") || strings.HasSuffix(e.Name(), "_test.go") {
				continue
			}
			b, err := os.ReadFile(filepath.Join(dir, e.Name()))
			if err != nil {
				continue
			}
			fuente.Write(b)
		}
	}
	goSrc := fuente.String()
	if len(goSrc) < 100_000 {
		t.Fatalf("sólo se juntaron %d bytes de fuente Go: la enumeración quedó corta y un corpus "+
			"chico hace pasar TODAS las claves sin que nadie las haya buscado", len(goSrc))
	}

	claves := regexp.MustCompile(`\b([a-z]{1,3})\.([a-z_][a-z_0-9]*)\b`)
	vistas := map[string]bool{}
	revisadas := 0
	for _, m := range claves.FindAllStringSubmatch(pagina, -1) {
		obj, campo := m[1], m[2]
		que, esNuestro := objetosDeLaPagina[obj]
		if !esNuestro || vistas[obj+"."+campo] {
			continue
		}
		vistas[obj+"."+campo] = true
		// Los métodos y propiedades de JavaScript no son claves de datos.
		if propiedadDeJavaScript[campo] {
			continue
		}
		revisadas++
		// LAS DOS FORMAS. Un tag de struct puede traer opciones —`json:"equipos,omitempty"`— y
		// buscar sólo `"equipos"` con su comilla de cierre no lo encuentra. Lo descubrió esta
		// misma guarda al primer intento, marcando `d.equipos` como huérfano cuando la llena
		// `flotaRespuesta.Equipos`. Una guarda que grita en falso se aprende a ignorar.
		if strings.Contains(goSrc, `"`+campo+`"`) || strings.Contains(goSrc, `"`+campo+`,`) {
			continue
		}
		t.Errorf("la página dibuja %s.%s (%s) y esa clave NO APARECE en ningún lado de Go.\n"+
			"  Nadie la llena: la celda se va a dibujar vacía SIEMPRE, sin error y sin log, que es\n"+
			"  el modo de falla que este panel ya tuvo durante un track entero.\n"+
			"  Decidí de dónde sale y hacela viajar, o sacala de la página.", obj, campo, que)
	}

	// EL CONTROL. Con la regex rota, o con la página movida, esto pasaría sin haber mirado una
	// sola clave — y ese verde diría «están todas bien» en vez de «no encontré ninguna».
	if revisadas < 25 {
		t.Fatalf("sólo se revisaron %d claves de servicio/rendimiento/política y son al menos 25: "+
			"¿cambió la forma de la página o la regex dejó de matchear?", revisadas)
	}
}

// propiedadDeJavaScript son nombres del lenguaje, no claves de datos: nadie del lado de Go los
// tiene que llenar.
var propiedadDeJavaScript = map[string]bool{
	"length": true, "map": true, "filter": true, "join": true, "push": true, "forEach": true,
	"toFixed": true, "slice": true, "split": true, "trim": true, "value": true, "checked": true,
	"then": true, "catch": true, "json": true, "ok": true, "status": true, "textContent": true,
	"innerHTML": true, "style": true, "classList": true, "dataset": true, "target": true,
	"sort": true, "find": true, "some": true, "every": true, "includes": true, "indexOf": true,
	"replace": true, "toLowerCase": true, "toUpperCase": true, "keys": true, "entries": true,
	"reduce": true, "concat": true, "add": true, "remove": true, "toggle": true, "preventDefault": true,
}

// sinComentariosDeHTMLyJS blanquea `<!-- … -->` y las líneas `//` de los bloques de script.
//
// Sin esto, un `e.campo` que quedó NOMBRADO en un comentario cuenta como dibujado — y entonces la
// guarda pide que alguien llene una clave que la página no usa. Una guarda que grita en falso se
// aprende a ignorar, y ahí deja de servir para el caso real.
func sinComentariosDeHTMLyJS(texto string) string {
	var b strings.Builder
	dentro := false
	for i := 0; i < len(texto); {
		if !dentro && strings.HasPrefix(texto[i:], "<!--") {
			dentro, i = true, i+4
			continue
		}
		if dentro && strings.HasPrefix(texto[i:], "-->") {
			dentro, i = false, i+3
			continue
		}
		if !dentro {
			b.WriteByte(texto[i])
		} else if texto[i] == '\n' {
			b.WriteByte('\n')
		}
		i++
	}
	var limpio strings.Builder
	for _, linea := range strings.Split(b.String(), "\n") {
		if d := strings.TrimSpace(linea); strings.HasPrefix(d, "//") {
			limpio.WriteByte('\n')
			continue
		}
		limpio.WriteString(linea)
		limpio.WriteByte('\n')
	}
	return limpio.String()
}

// leerFuente lee un archivo .go de este paquete. La prueba de arriba necesita el TEXTO de la lista
// blanca, no una copia suya: una copia se desincroniza y la prueba pasaría mirándose al espejo.
func leerFuente(t *testing.T, nombre string) []byte {
	t.Helper()
	b, err := os.ReadFile(nombre)
	if err != nil {
		t.Fatalf("no se pudo leer %s: %v", nombre, err)
	}
	return b
}

// EL AVISO DE RECORTE LLEGA HASTA DONDE ALGUIEN LO VE.
//
// El cerebro recorta el barrido de proyectos y lo DICE —`proyectos_truncados`— con la razón escrita
// al lado: «un barrido recortado se DICE. Un panel que muestra 64 proyectos de 80 sin avisar enseña
// a creer que ésos son todos». El panel es literalmente el lector que ese comentario nombra, y era
// el único que no lo recibía: el proxy no copiaba el campo y la página no lo dibujaba. La tabla
// salía corta, sin una palabra, en verde.
//
// Es el mismo argumento que `SinPermiso` ya tenía escrito en flotaRespuesta —«sin este número, una
// tabla corta se lee como hay pocas máquinas en vez de hay varias que no podés ver»— entendido para
// un caso y no para el otro. Los dos avisos se acumulan porque las dos causas pueden darse juntas.
//
// CUALQUIERA de las cuatro consultas puede venir recortada, así que se prueban las cuatro: cubrir
// sólo `fleet_list` dejaría tres caminos por los que el panel vuelve a mentir en silencio.
//
// Sabotaje que la hace fallar: sacar el Truncado de la respuesta, o dejar de acumularlo de
// cualquiera de las cuatro tools.
// arnes: archivo="cmd/musubi/flota.go"
// arnes: de="\t\ttruncado := inv[\"proyectos_truncados\"] == true\n"
// arnes: a="\t\ttruncado := false\n"
func TestElPanelDiceCuandoLaListaVieneRecortada(t *testing.T) {
	base := map[string]string{
		"musubi_fleet_list":     `{"devices":[{"name":"pc","online":true}]}`,
		"musubi_fleet_metrics":  `{"devices":[]}`,
		"musubi_fleet_services": `{"services":[]}`,
		"musubi_fleet_sessions": `{"sesiones":[]}`,
	}
	// El control NEGATIVO primero: sin recorte, el panel NO tiene que avisar nada. Sin esto, un
	// `Truncado: true` fijo pasaría las cuatro comprobaciones de abajo.
	if got := pedirFlota(t, &relayVivo{base: cerebroDeFlotaFalso(t, base).URL, token: "tok"}); got.Truncado {
		t.Fatal("avisó recorte sin que ninguna tool lo reportara: el aviso sería ruido permanente")
	}
	for tool, cuerpo := range map[string]string{
		"musubi_fleet_list":     `{"devices":[{"name":"pc","online":true}],"proyectos_truncados":true}`,
		"musubi_fleet_metrics":  `{"devices":[],"proyectos_truncados":true}`,
		"musubi_fleet_services": `{"services":[],"proyectos_truncados":true}`,
		"musubi_fleet_sessions": `{"sesiones":[],"proyectos_truncados":true}`,
	} {
		t.Run(tool, func(t *testing.T) {
			respuestas := map[string]string{}
			for k, v := range base {
				respuestas[k] = v
			}
			respuestas[tool] = cuerpo
			ts := cerebroDeFlotaFalso(t, respuestas)
			got := pedirFlota(t, &relayVivo{base: ts.URL, token: "tok"})
			if !got.Truncado {
				t.Errorf("%s reportó el recorte y el panel no lo pasó: la tabla sale corta sin "+
					"decirlo, que es lo que el cerebro escribió que no hay que hacer", tool)
			}
		})
	}
	// Y QUE VIAJE NO ALCANZA SI NADIE LO DIBUJA, que es la mitad que A38 dejó afuera del otro
	// campo: un flag que llega y no se pinta es el mismo silencio un paso más adelante.
	pagina := string(assetsFS(t, "assets/flota.html"))
	if !strings.Contains(pagina, "d.truncado") {
		t.Error("la página no lee d.truncado: el aviso llega hasta el navegador y muere ahí")
	}
	if !strings.Contains(pagina, "recortada") {
		t.Error("la página no dice que la lista está recortada con ninguna palabra que se entienda")
	}
}

// LA MÁQUINA QUE NO LATE VIAJA CON NOMBRE, Y SÓLO ELLA (punto 32).
//
// El dato estaba en cada fila —`online`, `silencio_segundos`— y ningún lado lo decía en voz alta:
// una máquina que no late hace dos días era una fila más con el punto rojo. Las dos exclusiones
// son la mitad de la prueba: una revocada no late porque se la dio de baja, y una fila SIN `online`
// es «no se sabe», no «no late». Avisar de cualquiera de las dos sería ruido, y con ruido el aviso
// de la de verdad deja de leerse.
//
// Sabotaje que la hace fallar: no juntar ninguna.
// arnes: archivo="cmd/musubi/flota.go"
// arnes: de="sinLatir = append(sinLatir, n)"
// arnes: a="sinLatir = append(sinLatir[:0], n)[:0]"
// Sabotaje que la hace fallar: contar también la revocada.
// arnes: archivo="cmd/musubi/flota.go"
// arnes: de="&& e[\"revoked\"] != true {"
// arnes: a="&& e[\"revoked\"] != \"nunca\" {"
// Sabotaje que la hace fallar: leer un `online` ausente como «no late».
// arnes: archivo="cmd/musubi/flota.go"
// arnes: de="if e[\"online\"] == false && "
// arnes: a="if e[\"online\"] != true && "
func TestUnaMaquinaQueNoLateSeAvisaArriba(t *testing.T) {
	// EL CONTROL NEGATIVO PRIMERO: con todas en línea la clave no viaja. Sin esto, una lista fija
	// pasaría la comprobación de abajo.
	ts := cerebroDeFlotaFalso(t, map[string]string{
		"musubi_fleet_list": `{"devices":[{"name":"pc","online":true}]}`})
	rec := httptest.NewRecorder()
	handlerFlota(&relayVivo{base: ts.URL, token: "tok"})(rec, httptest.NewRequest(http.MethodGet, "/api/flota", nil))
	if strings.Contains(rec.Body.String(), "sin_latir") {
		t.Fatalf("avisó máquinas sin latir con todas en línea: el aviso sería ruido permanente\n%s", rec.Body.String())
	}

	ts = cerebroDeFlotaFalso(t, map[string]string{
		"musubi_fleet_list": `{"devices":[` +
			`{"name":"pc","online":true},` +
			`{"name":"gio","online":false,"silencio_segundos":167000,"last_seen":"2026-09-23T01:52:32Z"},` +
			`{"name":"baja","online":false,"revoked":true},` +
			`{"name":"sin-dato"}]}`})
	got := pedirFlota(t, &relayVivo{base: ts.URL, token: "tok"})
	if strings.Join(got.SinLatir, ",") != "gio" {
		t.Errorf("sin_latir = %q, esperaba sólo [gio]: la revocada no late a propósito y la fila sin "+
			"`online` es un no-sé", got.SinLatir)
	}
	// Y LA FILA SIGUE TRAYENDO EL SILENCIO, que es lo que la página dibuja al lado del nombre.
	for _, e := range got.Equipos {
		if e["name"] == "gio" && e["silencio_segundos"] != float64(167000) {
			t.Errorf("la fila de gio perdió `silencio_segundos` en el proxy: %v", e["silencio_segundos"])
		}
	}
}

// Y LO QUE VIAJA SE DIBUJA, PRIMERO Y EN LA FILA.
//
// Es la mitad que `truncado` ya enseñó (TestElPanelDiceCuandoLaListaVieneRecortada): un dato que
// llega y no se pinta es el mismo silencio un paso más adelante. El orden importa: los otros dos
// avisos hablan de lo que NO se ve; éste, de algo que se está cayendo ahora. Y el título de la edad
// del dato decía «la máquina late pero…» también de la que no late.
//
// Sabotaje que la hace fallar: no pintar el aviso.
// arnes: archivo="cmd/musubi/assets/flota.html"
// arnes: de="  if (d.sin_latir && d.sin_latir.length) {\n"
// arnes: a="  if (false) {\n"
// Sabotaje que la hace fallar: pintarlo detrás de los otros avisos.
// arnes: archivo="cmd/musubi/assets/flota.html"
// arnes: de="avisos.unshift("
// arnes: a="avisos.push("
// Sabotaje que la hace fallar: sacar el «sin latir hace …» de la fila.
// arnes: archivo="cmd/musubi/assets/flota.html"
// arnes: de="<span class=\"viejo\">${sinLatirHace(e)}</span>"
// arnes: a="<span class=\"viejo\"></span>"
// Sabotaje que la hace fallar: decir «late pero…» también de la que no late.
// arnes: archivo="cmd/musubi/assets/flota.html"
// arnes: de="const porque = online ? "
// arnes: a="const porque = true ? "
// Sabotaje que la hace fallar: que el aviso de arriba nombre las máquinas y no diga desde cuándo.
// arnes: archivo="cmd/musubi/assets/flota.html"
// arnes: de="${esc(n)}: ${sinLatirHace(porNombre.get(n))}"
// arnes: a="${esc(n)}"
func TestLaPaginaDeFlotaPoneLasMaquinasSinLatirPrimero(t *testing.T) {
	pagina := sinComentariosDeHTMLyJS(string(assetsFS(t, "assets/flota.html")))

	i := strings.Index(pagina, "if (d.sin_latir && d.sin_latir.length) {")
	if i < 0 {
		t.Fatal("la página no lee d.sin_latir: el proxy manda las máquinas que no laten y el aviso " +
			"muere en el navegador")
	}
	bloque := pagina[i:]
	if j := strings.Index(bloque, "\n  }\n"); j > 0 {
		bloque = bloque[:j]
	}
	if !strings.Contains(bloque, "avisos.unshift(") {
		t.Errorf("el aviso de máquinas sin latir no va PRIMERO (unshift): queda detrás de los de "+
			"máquinas ocultas y lista recortada, que hablan de lo que no se ve.\n%s", bloque)
	}
	// Y DICE DESDE CUÁNDO, no sólo cuáles: «gio» a secas no distingue un minuto de dos días, que
	// es justo lo que la fila ya dice. Sin esto la revisión le sacó el `sinLatirHace` al aviso y
	// esta prueba siguió en verde.
	if !strings.Contains(bloque, "sinLatirHace(") {
		t.Errorf("el aviso de máquinas sin latir nombra cuáles y no dice desde cuándo (sinLatirHace):\n%s", bloque)
	}

	k := strings.Index(pagina, "cuerpo.innerHTML = equipos.map(e =>")
	if k < 0 {
		t.Fatal("no encontré dónde se arma la fila: esta prueba no está mirando nada")
	}
	fila := pagina[k:]
	if j := strings.Index(fila, "</tr>"); j > 0 {
		fila = fila[:j]
	}
	if !strings.Contains(fila, "sinLatirHace(e)") {
		t.Error("la fila de una máquina que no late no dice desde cuándo: el punto rojo solo no " +
			"distingue un minuto de dos días")
	}

	if !strings.Contains(pagina, "const porque = online ? 'la máquina late pero") {
		t.Error("el título «la máquina late pero su última medición es vieja» ya no depende de " +
			"`online`: fleet_metrics incluye las que no laten, y a ésas les dice lo contrario de lo que pasa")
	}
	if n := strings.Count(pagina, "edad(e.antiguedad_s, e.con_metricas, e.online)"); n != 2 {
		t.Errorf("edad() se llama %d vez/veces con `e.online` y son dos (la fila y el cajón): el que "+
			"no lo pasa vuelve a decir «late pero…» de una máquina que no late", n)
	}
}
