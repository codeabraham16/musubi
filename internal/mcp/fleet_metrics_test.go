package mcp

// Pruebas del slice S4: la telemetría del host, su viaje y su compuerta.

import (
	"io"
	"net/http"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"musubi/internal/embedding"
	"musubi/internal/fleet"
)

func muestraDePrueba() *fleet.Muestra {
	cpu := 42.5
	libre := uint64(1 << 30)
	return &fleet.Muestra{
		Tomada: time.Now().UTC(), CPUPct: &cpu, NumCPU: 8,
		MemTotal: 8 << 30, MemUsada: 3 << 30,
		// mem_libre NO es «total menos usada» (serían 5 GiB): sale de MemFree y el page cache vive
		// en el medio. El fixture lo refleja a propósito, para que ninguna prueba pueda pasar
		// derivando uno del otro.
		MemLibre:   &libre,
		DiscoTotal: 500 << 30, DiscoUsado: 100 << 30, DiscoDisponible: 375 << 30,
		Load1: f64ptr(1.5), UptimeSeg: 3600, NumProcesos: 312,
	}
}

func cuerpoConMuestra(t *testing.T, m *fleet.Muestra) string {
	t.Helper()
	txt, err := m.Serializar()
	if err != nil {
		t.Fatal(err)
	}
	return `{"muestra":` + txt + `}`
}

// D5 — el cuerpo trae MEDICIONES y nunca IDENTIDAD. Un `device_id` en el cuerpo no tiene dónde
// aterrizar: la muestra se atribuye a la máquina del TOKEN.
// Sabotaje: leer un campo de identidad del cuerpo y guardar la muestra en esa máquina. Va en
// leerCuerpoDelLatido porque es la única función que tiene el cuerpo CRUDO: desde que la lectura
// se partió en dos (A133), aplicarCuerpoDelLatido recibe el cuerpo ya decodificado y el sabotaje
// escrito allí no compilaba —medía «sin veredicto», no la guarda—.
// arnes: archivo="internal/mcp/fleet_http.go"
// arnes: de="\treturn json, notaMuestra, notaServicios, notaProtocolo, cuerpo.EnviadoMs\n"
// arnes: a="\tvar identidadDelCuerpo struct {\n\t\tDeviceID string `json:\"device_id\"`\n\t}\n\tif json != \"\" && jsonpkg.Unmarshal(crudo, &identidadDelCuerpo) == nil && identidadDelCuerpo.DeviceID != \"\" {\n\t\t_, _ = s.engine.LatirDevice(identidadDelCuerpo.DeviceID, time.Now(), json)\n\t}\n\treturn json, notaMuestra, notaServicios, notaProtocolo, cuerpo.EnviadoMs\n"
func TestLaMuestraSeAtribuyeAlTokenYNoAlCuerpo(t *testing.T) {
	s, ts, tokenDevice, _ := servidorConFlota(t)
	otroToken := enrolarDePrueba(t, s, "casa", "servidor-critico")
	otro, _, _ := s.engine.DevicePorToken(otroToken)

	cuerpo := `{"device_id":"` + otro.ID + `","name":"servidor-critico","muestra":` +
		strings.TrimPrefix(strings.TrimSuffix(cuerpoConMuestra(t, muestraDePrueba()), "}"), `{"muestra":`) + `}`
	if code, _ := postCon(t, ts.URL+fleetHeartbeatPath, tokenDevice, cuerpo); code != http.StatusOK {
		t.Fatalf("status %d", code)
	}

	// La muestra quedó en pc-gio, no en servidor-critico.
	pcGio, _, _ := s.engine.DevicePorToken(tokenDevice)
	if pcGio.UltimaMuestra == nil {
		t.Fatal("la máquina del token no recibió la muestra")
	}
	otroDespues, _, _ := s.engine.DevicePorToken(otroToken)
	if otroDespues.UltimaMuestra != nil {
		t.Fatal("la muestra se atribuyó a la máquina que declaró el CUERPO")
	}
}

// D6 — un cuerpo que pasa el tope se RECHAZA, y el latido sigue valiendo.
func TestUnCuerpoDemasiadoGrandeSeRechazaSinTumbarElLatido(t *testing.T) {
	_, ts, tokenDevice, _ := servidorConFlota(t)

	gigante := `{"muestra":{"tomada":"2026-08-26T12:00:00Z","num_cpu":1,"basura":"` +
		strings.Repeat("A", fleet.MuestraMaxBytes+100) + `"}}`
	code, resp := postCon(t, ts.URL+fleetHeartbeatPath, tokenDevice, gigante)
	// D7 — el latido SIGUE valiendo; lo que se descarta es la medición.
	if code != http.StatusOK {
		t.Fatalf("un cuerpo gigante tumbó el latido (status %d): estar viva y saber medirse son cosas distintas", code)
	}
	if !strings.Contains(resp, "demasiado grande") {
		t.Errorf("no se rechazó por tamaño: %s", resp)
	}
}

// D6 — EL SERVIDOR NO LEE EL CUERPO ENTERO A MEMORIA.
//
// La primera versión de esta prueba NO sabía fallar, y vale dejar por qué. Mandaba un cuerpo
// grande y esperaba el rechazo; pasaba con LimitReader y SIN él, porque el chequeo de tamaño
// (`len(crudo) > MuestraMaxBytes`) rechaza igual. O sea: el chequeo es lo que RECHAZA, y el
// LimitReader es lo que evita LEER megabytes a memoria — dos cosas distintas, y la prueba sólo
// cubría la primera.
//
// Ésta cuenta cuántos bytes logra ESCRIBIR el cliente antes de que el otro lado deje de leer,
// que es el reflejo observable de lo mismo. Medido: con el LimitReader el cliente coloca ~1,3 MiB
// (lo que entra en los buffers del socket) y ahí se corta; sin él, el servidor se traga los 20
// MiB enteros. La separación entre los dos casos es de un orden de magnitud, así que el techo
// puede ser generoso sin volverse frágil.
//
// Un agente corre en la superficie más expuesta de la flota: un cuerpo sin tope es un DoS con
// forma de telemetría, y el techo general del transporte (4 MiB) es demasiado alto para esta
// puerta.
//
// Sabotaje que la hace fallar: cambiar io.LimitReader(r.Body, ...) por r.Body.
// arnes: archivo="internal/mcp/fleet_http.go"
// arnes: de="io.LimitReader(r.Body, latidoMaxBytes+1)"
// arnes: a="r.Body"
func TestElServidorNoLeeElCuerpoEnteroAMemoria(t *testing.T) {
	_, ts, tokenDevice, _ := servidorConFlota(t)

	const tam = 20 << 20 // 20 MiB
	contador := &lectorQueCuenta{restante: tam}

	req, _ := http.NewRequest(http.MethodPost, ts.URL+fleetHeartbeatPath, contador)
	req.Header.Set("Authorization", "Bearer "+tokenDevice)
	req.ContentLength = tam
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("POST: %v", err)
	}
	resp.Body.Close()

	escritos := contador.Leidos()
	// Techo con margen de sobra: medido, el caso bueno coloca ~1,3 MiB y el malo 20 MiB.
	const techo int64 = 5 << 20
	if escritos > techo {
		t.Errorf("el cliente colocó %d bytes de %d: el servidor siguió leyendo, así que el tope sólo rechaza DESPUÉS de tragarse el cuerpo entero",
			escritos, tam)
	}
	t.Logf("de %d bytes ofrecidos, el otro lado aceptó %d", tam, escritos)
}

// lectorQueCuenta entrega bytes y lleva la cuenta de cuántos le pidieron.
//
// EL CONTADOR ES ATÓMICO Y NO ES UN LUJO (A48). Quien llama a Read no es la goroutine de la
// prueba: es el `writeLoop` de net/http, que sigue mandando el cuerpo DESPUÉS de que `Do()`
// volvió — `Do()` vuelve con los headers de respuesta, no cuando terminó de escribir. Leer
// `leidos` con un `int` común es una carrera de las de verdad, y `go test -race ./...` —el job
// canónico de la CI— la reportaba en 3 de 3 corridas. La suite sin `-race` pasaba entera, así que
// el rojo vivía en un job que nadie miraba.
//
// `restante` NO necesita candado: lo toca sólo Read, siempre desde la misma goroutine del
// writeLoop. Ponerle atómico también sugeriría que alguien más lo mira, y no es cierto.
type lectorQueCuenta struct {
	restante int
	leidos   atomic.Int64
}

func (l *lectorQueCuenta) Read(p []byte) (int, error) {
	if l.restante <= 0 {
		return 0, io.EOF
	}
	n := len(p)
	if n > l.restante {
		n = l.restante
	}
	for i := 0; i < n; i++ {
		p[i] = 'A'
	}
	l.restante -= n
	l.leidos.Add(int64(n))
	return n, nil
}

// Leidos es el único camino de lectura del contador: obliga a pasar por el atómico y deja la
// carrera imposible de reintroducir por distracción.
func (l *lectorQueCuenta) Leidos() int64 { return l.leidos.Load() }

// D7 — un cuerpo inválido descarta la MEDICIÓN, no el LATIDO.
// Sabotaje: devolver 400 ante un JSON roto → un agente con el colector roto desaparece del
// inventario, que es justo cuando más querés verlo.
// arnes: archivo="internal/mcp/fleet_http.go"
// arnes: de="\t\tmuestraJSON, notaMuestra, notaServicios, notaProtocolo, enviadoMs := s.leerCuerpoDelLatido(r, d)\n"
// arnes: a="\t\tmuestraJSON, notaMuestra, notaServicios, notaProtocolo, enviadoMs := s.leerCuerpoDelLatido(r, d)\n\t\tif strings.Contains(notaMuestra, \"JSON inválido\") {\n\t\t\thttp.Error(w, notaMuestra, http.StatusBadRequest)\n\t\t\treturn\n\t\t}\n"
func TestUnCuerpoInvalidoNoTumbaElLatido(t *testing.T) {
	s, ts, tokenDevice, _ := servidorConFlota(t)

	casos := []struct{ nombre, cuerpo, espera string }{
		{"JSON roto", `{"muestra": {roto`, "JSON inválido"},
		{"cpu imposible", `{"muestra":{"tomada":"2026-08-26T12:00:00Z","cpu_pct":900,"num_cpu":1}}`, "cpu_pct fuera de rango"},
		{"memoria imposible", `{"muestra":{"tomada":"2026-08-26T12:00:00Z","mem_total":10,"mem_usada":99}}`, "mem_usada"},
		{"load negativo", `{"muestra":{"tomada":"2026-08-26T12:00:00Z","load1":-5}}`, "load1 negativo"},
	}
	for _, c := range casos {
		code, resp := postCon(t, ts.URL+fleetHeartbeatPath, tokenDevice, c.cuerpo)
		if code != http.StatusOK {
			t.Errorf("%s: status %d, el latido debería seguir valiendo", c.nombre, code)
		}
		if !strings.Contains(resp, c.espera) {
			t.Errorf("%s: la respuesta no explica el descarte (%q): %s", c.nombre, c.espera, resp)
		}
	}
	// Y pese a todos los rechazos, la máquina figura viva.
	d, _, _ := s.engine.DevicePorToken(tokenDevice)
	if d.LastSeen.IsZero() {
		t.Error("tras cuatro cuerpos inválidos, la máquina no figura como viva")
	}
	if d.UltimaMuestra != nil {
		t.Error("se guardó una muestra inválida")
	}
}

// D8 — sin la capacidad `metrics`, la máquina late pero su muestra se descarta.
// Sabotaje: quitar la guarda `d.Permite(fleet.CapMetrics)` → conceder capacidades sería un gesto
// sin efecto.
// arnes: archivo="internal/mcp/fleet_http.go"
// arnes: de="\tif !d.Permite(fleet.CapMetrics) {\n\t\treturn \"\", \"descartada: esta máquina no tiene concedida la capacidad `metrics`\", notaServicios, notaProtocolo\n\t}\n"
// arnes: a=""
func TestSinLaCapacidadMetricsLaMuestraSeDescarta(t *testing.T) {
	s := newTestServer(t, embedding.NoopProvider{})
	// Una máquina a la que SÓLO se le concedió exec.
	res, e := call(t, s, "musubi_fleet_enroll", map[string]any{
		"name": "solo-exec", "tier": "A", "caps": []string{"exec"}, "project": "casa",
	})
	if e != nil {
		t.Fatal(e)
	}
	token, _ := jsonOf(t, res)["token"].(string)
	ts := servidorHTTP(t, s)

	code, resp := postCon(t, ts.URL+fleetHeartbeatPath, token, cuerpoConMuestra(t, muestraDePrueba()))
	if code != http.StatusOK {
		t.Fatalf("el latido debería valer igual: status %d", code)
	}
	if !strings.Contains(resp, "no tiene concedida la capacidad") {
		t.Errorf("la respuesta no explica por qué se descartó: %s", resp)
	}
	d, _, _ := s.engine.DevicePorToken(token)
	if d.UltimaMuestra != nil {
		t.Fatal("se guardó la muestra de una máquina sin `metrics`: la capacidad sería decorativa")
	}
	if d.LastSeen.IsZero() {
		t.Error("la máquina no figura viva: latir no depende de poder medirse")
	}
}

// D9 — leer las métricas exige la capacidad, POR MÁQUINA. Primer consumidor real de la
// compuerta de S3.
// Sabotaje: quitar el PuedeSobreDevice del filtro de toolFleetMetrics.
// arnes: archivo="internal/mcp/methods_fleet.go"
// arnes: de="\t\t\tif !PuedeSobreDevice(p, d, fleet.CapMetrics) {\n\t\t\t\tsinPermiso++\n\t\t\t\tcontinue\n\t\t\t}\n"
// arnes: a=""
func TestLeerMetricasExigeLaCapacidadPorMaquina(t *testing.T) {
	s := newTestServer(t, embedding.NoopProvider{})
	ts := servidorHTTP(t, s)

	// Dos máquinas con métricas reportadas.
	for _, n := range []string{"pc-gio", "servidor"} {
		tok := enrolarDePrueba(t, s, "casa", n)
		if code, _ := postCon(t, ts.URL+fleetHeartbeatPath, tok, cuerpoConMuestra(t, muestraDePrueba())); code != http.StatusOK {
			t.Fatalf("%s: el latido con muestra falló", n)
		}
	}

	// Un principal con metrics sobre UNA sola.
	acotado := &Principal{
		Name: "op", Role: RoleReader, Read: ReadOwn, ProjectID: "casa",
		Fleet: map[fleet.Cap][]string{fleet.CapMetrics: {"pc-gio"}},
	}
	res, e := callAsPrincipal(t, s, acotado, "musubi_fleet_metrics", map[string]any{})
	if e != nil {
		t.Fatal(e)
	}
	out := jsonOf(t, res)
	devs, _ := out["devices"].([]any)
	if len(devs) != 1 {
		t.Fatalf("esperaba 1 máquina visible, obtuve %d", len(devs))
	}
	if fila, _ := devs[0].(map[string]any); fila["name"] != "pc-gio" {
		t.Fatalf("vio la máquina equivocada: %v", fila["name"])
	}
	// Y SE DICE cuántas quedaron fuera: una lista corta sin explicación se lee como «no hay más».
	if out["sin_permiso"] == nil {
		t.Error("no se informa cuántas máquinas quedaron fuera por permiso")
	}

	// Sin concesiones: lista vacía. No es un error, es la compuerta.
	sinNada := &Principal{Name: "nadie", Role: RoleReader, Read: ReadOwn, ProjectID: "casa"}
	res2, e2 := callAsPrincipal(t, s, sinNada, "musubi_fleet_metrics", map[string]any{})
	if e2 != nil {
		t.Fatal(e2)
	}
	if devs2, _ := jsonOf(t, res2)["devices"].([]any); len(devs2) != 0 {
		t.Fatalf("un principal sin concesiones vio %d máquinas", len(devs2))
	}
}

// D1/D3 — lo desconocido viaja como null, nunca como 0, hasta la respuesta de la tool.
// Sabotaje: reemplazar los nil por 0 en filaDeMetricas.
// arnes: archivo="internal/mcp/methods_fleet.go"
// arnes: de="\tfila[\"cpu_pct\"] = m.CPUPct\n"
// arnes: a="\tif m.CPUPct != nil {\n\t\tfila[\"cpu_pct\"] = *m.CPUPct\n\t} else {\n\t\tfila[\"cpu_pct\"] = 0.0\n\t}\n"
func TestLoDesconocidoViajaComoNullHastaLaRespuesta(t *testing.T) {
	s := newTestServer(t, embedding.NoopProvider{})
	ts := servidorHTTP(t, s)
	tok := enrolarDePrueba(t, s, "casa", "pc-gio")

	// Una muestra SIN cpu_pct ni temp_c: exactamente la primera de un agente recién arrancado.
	sinCPU := &fleet.Muestra{Tomada: time.Now().UTC(), NumCPU: 4, MemTotal: 100, MemUsada: 25}
	if code, _ := postCon(t, ts.URL+fleetHeartbeatPath, tok, cuerpoConMuestra(t, sinCPU)); code != http.StatusOK {
		t.Fatal("el latido falló")
	}

	res, e := call(t, s, "musubi_fleet_metrics", map[string]any{"project": "casa"})
	if e != nil {
		t.Fatal(e)
	}
	crudo := textOf(t, res)
	if !strings.Contains(crudo, `"cpu_pct":null`) {
		t.Errorf("cpu_pct no viajó como null: %s", crudo)
	}
	if !strings.Contains(crudo, `"temp_c":null`) {
		t.Errorf("temp_c no viajó como null: %s", crudo)
	}
	// I11 — LOS DOS CAMPOS NUEVOS, y el de procesos es el que necesita traducción explícita:
	// NumProcesos es un `int`, así que copiarlo crudo publica un 0 que se lee como «esta máquina
	// no tiene procesos» en todo macOS y en todo agente viejo.
	//
	// Sabotaje: poner `fila["num_procesos"] = m.NumProcesos` en filaDeMetricas (aparece
	// `"num_procesos":0`); o `fila["mem_libre"] = *m.MemLibre` con un nil-check que devuelva 0.
	// arnes: prueba="TestLoDesconocidoViajaComoNullHastaLaRespuesta"
	// arnes: archivo="internal/mcp/methods_fleet.go"
	// arnes: de="\tfila[\"num_procesos\"] = enteroONull(m.NumProcesos)\n"
	// arnes: a="\tfila[\"num_procesos\"] = m.NumProcesos\n"
	if !strings.Contains(crudo, `"num_procesos":null`) {
		t.Errorf("num_procesos no viajó como null: un 0 crudo se lee como «esta máquina no tiene procesos»: %s", crudo)
	}
	if strings.Contains(crudo, `"num_procesos":0`) {
		t.Errorf("num_procesos viajó como 0: %s", crudo)
	}
	if !strings.Contains(crudo, `"mem_libre":null`) {
		t.Errorf("mem_libre no viajó como null: %s", crudo)
	}
	// Y lo que SÍ se midió sale derivado.
	if !strings.Contains(crudo, `"mem_pct":25`) {
		t.Errorf("mem_pct no se derivó: %s", crudo)
	}

	// EL CAMINO POSITIVO, sobre otra máquina: lo que SÍ se midió llega con su número y no con
	// null. Sin esta mitad, la prueba pasaría con un filaDeMetricas que devuelve null siempre.
	tok2 := enrolarDePrueba(t, s, "casa", "servidor")
	if code, _ := postCon(t, ts.URL+fleetHeartbeatPath, tok2, cuerpoConMuestra(t, muestraDePrueba())); code != http.StatusOK {
		t.Fatal("el latido de la máquina medida falló")
	}
	res2, e2 := call(t, s, "musubi_fleet_metrics", map[string]any{"project": "casa", "device": "servidor"})
	if e2 != nil {
		t.Fatal(e2)
	}
	medido := textOf(t, res2)
	if !strings.Contains(medido, `"num_procesos":312`) {
		t.Errorf("num_procesos medido no llegó a la respuesta: %s", medido)
	}
	if !strings.Contains(medido, `"mem_libre":1073741824`) {
		t.Errorf("mem_libre medido no llegó a la respuesta: %s", medido)
	}
}

// Un latido SIN muestra no borra la anterior: un colector que se rompe no puede hacer
// desaparecer la última medición buena.
// Sabotaje: escribir la columna siempre en LatirDevice.
// arnes: archivo="internal/memory/devices.go"
// arnes: de="last_sample = CASE WHEN ?"
// arnes: a="last_sample = CASE WHEN 1 = 0 AND ?"
func TestUnLatidoSinMuestraNoBorraLaAnterior(t *testing.T) {
	s, ts, tokenDevice, _ := servidorConFlota(t)

	if code, _ := postCon(t, ts.URL+fleetHeartbeatPath, tokenDevice, cuerpoConMuestra(t, muestraDePrueba())); code != http.StatusOK {
		t.Fatal("primer latido con muestra falló")
	}
	if code, _ := postCon(t, ts.URL+fleetHeartbeatPath, tokenDevice, ""); code != http.StatusOK {
		t.Fatal("segundo latido sin muestra falló")
	}
	d, _, _ := s.engine.DevicePorToken(tokenDevice)
	if d.UltimaMuestra == nil {
		t.Fatal("un latido SIN muestra borró la anterior: un colector roto haría desaparecer la última medición buena")
	}
	if d.UltimaMuestra.NumCPU != 8 {
		t.Errorf("la muestra conservada no es la que se guardó: %+v", d.UltimaMuestra)
	}
}

// CABO CERRADO — el agente reporta lo que sabe de SÍ MISMO (versión y dirección), y eso NO
// contradice B4/D5: el invariante es que no puede decir QUIÉN ES, no que no pueda decir CÓMO
// ESTÁ. La fila que toca es la del token presentado y ninguna otra.
//
// Sabotaje que la hace fallar: AGREGAR una segunda llamada a ActualizarAutoreporte con un
// `device_id` sacado del cuerpo, conservando la del token.
//
// REDIRIGIR LA ÚNICA LLAMADA ENCIENDE LA ASERCIÓN EQUIVOCADA — medido el 2026-09-20. Con el
// `device_id` del cuerpo EN LUGAR del token, el rojo llega por el control positivo de más abajo
// («la máquina del token no recibió su autorreporte»), que es el cabo cerrado y no el invariante.
// El invariante es que NO se toque la fila ajena, así que el sabotaje tiene que AGREGAR la
// escritura prohibida y dejar la legítima en pie.
//
// EL ANCLA VA DONDE ESTÁ EL CUERPO CRUDO, no al lado de la llamada legítima. El `device_id` no es
// un campo de `fleet.CuerpoLatido` —ése es justamente el invariante—, así que el sabotaje sólo lo
// puede sacar de los bytes, y los bytes viven en `leerCuerpoDelLatido`. A133 (#706, 2026-09-27)
// partió esa función en dos: la llamada se mudó a `aplicarCuerpoDelLatido`, el ancla se mudó con
// ella y `crudo` se quedó del otro lado. Desde entonces el sabotaje no compilaba («undefined:
// crudo»), y `-validar` seguía en verde porque mira que el `de` exista, no que el `a` compile. Un
// rojo de compilación no es el rojo de esta aserción. Medido el 2026-09-29.
// arnes: archivo="internal/mcp/fleet_http.go"
// arnes: de="\tjson, notaMuestra, notaServicios, notaProtocolo = s.aplicarCuerpoDelLatido(d, cuerpo)\n"
// arnes: a="\tjson, notaMuestra, notaServicios, notaProtocolo = s.aplicarCuerpoDelLatido(d, cuerpo)\n\tvar identidadReportada struct {\n\t\tDeviceID string `json:\"device_id\"`\n\t}\n\tif jsonpkg.Unmarshal(crudo, &identidadReportada) == nil && identidadReportada.DeviceID != \"\" {\n\t\t_ = s.engine.ActualizarAutoreporte(identidadReportada.DeviceID, cuerpo.Version, cuerpo.Direccion)\n\t}\n"
func TestElAutorreporteSoloTocaLaFilaDelToken(t *testing.T) {
	s, ts, tokenDevice, _ := servidorConFlota(t)
	otroToken := enrolarDePrueba(t, s, "casa", "servidor-critico")
	otro, _, _ := s.engine.DevicePorToken(otroToken)

	// pc-gio reporta su versión declarando ser el otro.
	cuerpo := `{"device_id":"` + otro.ID + `","name":"servidor-critico","version":"v9.9.9","direccion":"100.1.2.3"}`
	if code, _ := postCon(t, ts.URL+fleetHeartbeatPath, tokenDevice, cuerpo); code != http.StatusOK {
		t.Fatal("el latido falló")
	}

	pcGio, _, _ := s.engine.DevicePorToken(tokenDevice)
	if pcGio.AgentVer != "v9.9.9" || pcGio.Address != "100.1.2.3" {
		t.Fatalf("la máquina del token no recibió su autorreporte: ver=%q dir=%q", pcGio.AgentVer, pcGio.Address)
	}
	otroDespues, _, _ := s.engine.DevicePorToken(otroToken)
	if otroDespues.AgentVer != "" || otroDespues.Address != "" {
		t.Fatalf("el autorreporte tocó la fila de OTRA máquina: ver=%q dir=%q", otroDespues.AgentVer, otroDespues.Address)
	}
}

// Un campo vacío no pisa lo que había: un agente viejo que no reporta versión no puede borrar la
// que quedó registrada.
func TestElAutorreporteVacioNoBorraLoAnterior(t *testing.T) {
	s, ts, tokenDevice, _ := servidorConFlota(t)
	postCon(t, ts.URL+fleetHeartbeatPath, tokenDevice, `{"version":"v1.2.3","direccion":"100.9.9.9"}`)
	postCon(t, ts.URL+fleetHeartbeatPath, tokenDevice, `{"version":"","direccion":""}`)

	d, _, _ := s.engine.DevicePorToken(tokenDevice)
	if d.AgentVer != "v1.2.3" || d.Address != "100.9.9.9" {
		t.Fatalf("un autorreporte vacío borró lo anterior: ver=%q dir=%q", d.AgentVer, d.Address)
	}
}

// El autorreporte NO depende de `metrics`: saber qué build corre una máquina es inventario, no
// telemetría. Una máquina sin esa capacidad igual se identifica.
func TestElAutorreporteNoDependeDeLaCapacidadMetrics(t *testing.T) {
	s := newTestServer(t, embedding.NoopProvider{})
	res, e := call(t, s, "musubi_fleet_enroll", map[string]any{
		"name": "solo-exec", "tier": "A", "caps": []string{"exec"}, "project": "casa",
	})
	if e != nil {
		t.Fatal(e)
	}
	token, _ := jsonOf(t, res)["token"].(string)
	ts := servidorHTTP(t, s)

	postCon(t, ts.URL+fleetHeartbeatPath, token, `{"version":"v2.0.0"}`)
	d, _, _ := s.engine.DevicePorToken(token)
	if d.AgentVer != "v2.0.0" {
		t.Fatalf("una máquina sin `metrics` no pudo identificarse: %q", d.AgentVer)
	}
	if d.UltimaMuestra != nil {
		t.Error("y su muestra sigue descartándose, como debe")
	}
}

// Un texto absurdo del device no llena la fila del inventario: la versión se guarda con techo.
//
// MIRA EL TECHO DE LO QUE SE GUARDA, NO DE LO QUE SE COMPARA. La prueba de punta a punta de A138
// pasa una versión que termina en `-sucio`, y ésa da «difiere» se guarde recortada o cruda: no
// nota que el latido compare una cosa y escriba otra. Ésta sí. Lo midió la revisión de A138 el
// 2026-09-29.
//
// Sabotaje que la hace fallar: que el latido compare la versión recortada y guarde la CRUDA.
// arnes: archivo="internal/mcp/fleet_http.go"
// arnes: de="ActualizarAutoreporte(d.ID, version, direccion)"
// arnes: a="ActualizarAutoreporte(d.ID, cuerpo.Version, direccion)"
// arnes: colision_ok="TestUnAgenteQueSeActualizoSiEscribeSuVersionNueva"
func TestElAutorreporteSeRecorta(t *testing.T) {
	s, ts, tokenDevice, _ := servidorConFlota(t)
	largo := strings.Repeat("v", 500)
	postCon(t, ts.URL+fleetHeartbeatPath, tokenDevice, `{"version":"`+largo+`"}`)

	d, _, _ := s.engine.DevicePorToken(tokenDevice)
	if len(d.AgentVer) > 64 {
		t.Errorf("la versión no se recortó: %d caracteres", len(d.AgentVer))
	}
}

// f64ptr construye un *float64 para las muestras de prueba.
func f64ptr(v float64) *float64 { return &v }

// ── A39 · La tabla y el gráfico tienen que coincidir en qué es «no medido» ───────────────────

// paresDeSuperficie ata cada serie del exportador de Prometheus con SU campo en la fila de la
// tool. Las dos leen la MISMA muestra, así que tienen que decidir lo mismo sobre cada campo.
//
// DOS SUPERFICIES QUE NO COINCIDEN ES PEOR QUE UNA SOLA EQUIVOCADA: el gráfico muestra un hueco,
// la tabla muestra un 0, y no hay forma de saber cuál miente. Fue exactamente lo que pasó con
// `num_cpu` y `uptime_seg` (A39): el exportador los compuertaba con `> 0` desde siempre y la tool
// los copiaba crudos.
var paresDeSuperficie = []struct{ serie, campo string }{
	{"musubi_fleet_device_cpu_percent", "cpu_pct"},
	{"musubi_fleet_device_cpus", "num_cpu"},
	{"musubi_fleet_device_memory_total_bytes", "mem_total"},
	{"musubi_fleet_device_memory_used_bytes", "mem_usada"},
	{"musubi_fleet_device_memory_free_bytes", "mem_libre"},
	{"musubi_fleet_device_disk_total_bytes", "disco_total"},
	{"musubi_fleet_device_disk_used_bytes", "disco_usado"},
	{"musubi_fleet_device_disk_available_bytes", "disco_libre"},
	{"musubi_fleet_device_load1", "load1"},
	{"musubi_fleet_device_load5", "load5"},
	{"musubi_fleet_device_load15", "load15"},
	{"musubi_fleet_device_uptime_seconds", "uptime_seg"},
	{"musubi_fleet_device_temperature_celsius", "temp_c"},
	{"musubi_fleet_device_processes", "num_procesos"},
}

// Sabotaje que la hace fallar: copiar `m.NumCPU` crudo a la fila (o `m.UptimeSeg`).
// arnes: archivo="internal/mcp/methods_fleet.go"
// arnes: de="enteroONull(m.NumCPU)"
// arnes: a="m.NumCPU"
// Sabotaje que la hace fallar: cambiar `siMedido(hayDisco, ...)` por `enteroONull(...)` — un disco
// LLENO tiene `disco_libre: 0` medido, y el exportador sí emite ese punto.
// arnes: prueba="TestLaTablaYElExportadorCoincidenEnQueEsNoMedido"
// arnes: archivo="internal/mcp/methods_fleet.go"
// arnes: de="siMedido(hayDisco, m.DiscoDisponible)"
// arnes: a="enteroONull(m.DiscoDisponible)"
func TestLaTablaYElExportadorCoincidenEnQueEsNoMedido(t *testing.T) {
	ahora := time.Now().UTC()
	d := fleet.Device{Name: "x", Tier: fleet.TierAgente, OS: "linux", ProjectID: "casa", LastSeen: ahora}

	// Cada caso es una máquina real que existe en la flota de gio o que el track ya midió.
	casos := []struct {
		nombre  string
		muestra fleet.Muestra
	}{
		{"nada medido (el agente late y no mide)", fleet.Muestra{Tomada: ahora}},
		{"un Linux completo", muestraSana(40, ahora)},
		{"un disco LLENO: los ceros de acá son MEDIDOS", fleet.Muestra{
			Tomada: ahora, NumCPU: 8, UptimeSeg: 3600, NumProcesos: 210,
			MemTotal: 8 << 30, MemUsada: 7 << 30,
			DiscoTotal: 500 << 30, DiscoUsado: 500 << 30, DiscoDisponible: 0,
		}},
		{"un Windows: sin carga y sin mem_libre", fleet.Muestra{
			Tomada: ahora, NumCPU: 8, UptimeSeg: 7200, NumProcesos: 180,
			MemTotal: 34 << 30, MemUsada: 16 << 30,
			DiscoTotal: 900 << 30, DiscoUsado: 800 << 30, DiscoDisponible: 80 << 30,
		}},
	}

	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			if err := c.muestra.Valida(); err != nil {
				t.Fatalf("el fixture no es una muestra válida y nunca llegaría a la fila: %v", err)
			}
			fila := filaDeMetricas(d, c.muestra, ahora, umbralEnLineaDefault)

			// Qué series emitiría el exportador para esta misma muestra.
			emite := map[string]bool{}
			for _, serie := range seriesDeFlota(ahora, 5*time.Minute, versionDePrueba, nil) {
				_, ok := serie.Valor(d, &c.muestra)
				emite[serie.Nombre] = ok
			}

			for _, par := range paresDeSuperficie {
				serieEmite, conocida := emite[par.serie]
				if !conocida {
					t.Fatalf("la serie %q no existe: el par quedó colgado y esta prueba dejó de "+
						"mirar el campo %q", par.serie, par.campo)
				}
				valor, presente := fila[par.campo]
				if !presente {
					t.Errorf("la fila no trae %q: el hueco tiene que ser visible (null), no ausente", par.campo)
					continue
				}
				filaTiene := valor != nil && !esNilTipado(valor)
				if filaTiene != serieEmite {
					t.Errorf("desacuerdo en %q: el exportador %s y la tabla %s (valor %#v). "+
						"Un gráfico con hueco y una tabla con número no se pueden reconciliar.",
						par.campo,
						map[bool]string{true: "SÍ emite", false: "NO emite"}[serieEmite],
						map[bool]string{true: "trae valor", false: "manda null"}[filaTiene],
						valor)
				}
			}
		})
	}
}

// esNilTipado reconoce un puntero nil guardado en un interface{} — que NO es igual a nil y es
// justo la forma en que `mem_libre`, `cpu_pct` y las cargas viajan cuando no se midieron.
func esNilTipado(v interface{}) bool {
	switch p := v.(type) {
	case *float64:
		return p == nil
	case *uint64:
		return p == nil
	case *int:
		return p == nil
	}
	return false
}
