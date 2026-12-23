package mcp

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"testing"
	"time"

	"musubi/internal/embedding"
	"musubi/internal/fleet"
	"musubi/internal/memory"
	"musubi/internal/memory/memtest"
)

// read_surface_class_test.go SELLA POR CONTRATO la clase "superficie de lectura aislada por
// proyecto" (Track 19). La leccion de tres auditorias: scopear tool-por-tool siempre deja una
// hermana federada (detect_changes, telemetria, resolve_skills aparecieron una por auditoria). En
// vez de perseguirlas de a una, este archivo:
//   1. BARRE todas las superficies de lectura sobre tablas con project_id con datos cross-tenant
//      sembrados y falla si el marcador del otro tenant aparece (TestReadSurfaceClassIsolation).
//   2. Exige que TODA tool readOnly registrada este CLASIFICADA (cubierta por el barrido, o en la
//      allowlist de "no lee tablas scopeadas") — asi una tool de lectura nueva NO puede colarse sin
//      que un humano decida si necesita scope (TestEveryReadOnlyToolClassified).

// seedVictim siembra datos del proyecto "web" con marcadores distintivos en cada tabla scopeada.
func seedVictim(t *testing.T, e *memory.DbEngine) {
	t.Helper()
	if err := e.SaveObservationTypedFrom("web", "", "web-obs-1", "web/topic", "VICTIMOBS sobre shared/auth.go", 1.0, "semantic", "local", nil); err != nil {
		t.Fatal(err)
	}
	if err := e.SaveTelemetryLogFrom("web", "shared/auth.go", "VICTIMTELEM boom", "fix"); err != nil {
		t.Fatal(err)
	}
	if err := e.SaveSkillDecisionFrom("web", "web-skill", "WebSkill", "rejected", "r"); err != nil {
		t.Fatal(err)
	}
	if err := e.SaveCodeMemoryFrom("web", memory.CodeMemory{Path: "shared/auth.go", Gist: "VICTIMGIST", Fingerprint: "h", Tokens: 1}); err != nil {
		t.Fatal(err)
	}
	if _, err := e.SaveFactFrom("web", "SharedEntity", "relates_to", "VICTIMFACT", "", nil); err != nil {
		t.Fatal(err)
	}
	// Flota de web (track «Control de flota», S2): el INVENTARIO DE MÁQUINAS de otro proyecto
	// —cuántas tiene, cómo se llaman, en qué IP viven— es reconocimiento puro. Que se filtre es
	// peor que una fuga de memoria: le dibuja a un tenant el mapa de la infraestructura de otro.
	if victima, err := e.AltaDevice(fleet.Device{
		Name: "VICTIMDEVICE", ProjectID: "web", Tier: fleet.TierAgente,
		// La máquina víctima admite metrics, exec, screen Y shell: el barrido cubre las cuatro
		// superficies, y sin la capacidad en el DEVICE la compuerta cortaría por C5 (el aparato)
		// antes que por la tenencia — probando otra vez la defensa equivocada.
		Caps: []fleet.Cap{fleet.CapMetrics, fleet.CapExec, fleet.CapScreen, fleet.CapShell, fleet.CapFilesPut, fleet.CapFilesGet}, OS: "VICTIMOS",
	}, "token-del-device-victima"); err != nil {
		t.Fatal(err)
	} else {
		// Y su TELEMETRÍA (S4). El uso de recursos de la infraestructura de otro proyecto dice
		// más de su negocio que el nombre de las máquinas: cuántos servidores, qué tan cargados,
		// a qué hora. El marker va en `os`, que es lo del device que llega a la fila de métricas.
		if _, err := e.LatirDevice(victima.ID, time.Now(), `{"tomada":"2026-08-26T12:00:00Z","num_cpu":64,"load1":42.5,"mem_total":999,"mem_usada":1}`); err != nil {
			t.Fatal(err)
		}
		// Y su BITÁCORA DE EJECUCIÓN (S5). Qué comandos corre otro equipo en su infraestructura
		// es lo más revelador de todo el track: nombres de servicios, rutas, scripts internos.
		if _, err := e.EncolarComando(fleet.Comando{
			DeviceID: victima.ID, ProjectID: "web", Principal: "alguien",
			Argv: []string{"/opt/VICTIMSCRIPT.sh"}, Timeout: 30 * time.Second,
		}); err != nil {
			t.Fatal(err)
		}
		// Y su bitácora de PANTALLA (S6). Quién mira la pantalla de qué máquina en otro tenant
		// es información de personas, no sólo de infraestructura.
		if _, err := e.AbrirSesionPantalla(fleet.SesionPantalla{
			DeviceID: victima.ID, ProjectID: "web", Principal: "VICTIMMIRON",
		}); err != nil {
			t.Fatal(err)
		}
		// Y su bitácora de SHELL (S5b). Quién tuvo un PROMPT en una máquina ajena es lo más
		// revelador de las tres bitácoras: no dice qué comando corrió, dice que pudo correr
		// cualquiera. El marker va en `principal`, que es lo que llega a la fila.
		if _, err := e.AbrirSesionShell(fleet.SesionShell{
			DeviceID: victima.ID, ProjectID: "web", Principal: "VICTIMPROMPT",
		}); err != nil {
			t.Fatal(err)
		}
		// Y su INVENTARIO DE SERVICIOS (S12). Qué corre adentro de las máquinas de otro equipo
		// —qué base de datos, qué bot, qué puente— es reconocimiento del mismo orden que la
		// bitácora de comandos: nombra el software interno de otro tenant.
		if _, err := e.AltaServicio(fleet.Servicio{
			Nombre: "VICTIMSERVICIO", DeviceID: victima.ID, Clase: "systemd",
		}); err != nil {
			t.Fatal(err)
		}
		// Y su bitácora de ARCHIVOS (4c). Qué documentos entran y salen de las máquinas de otro
		// equipo nombra su trabajo. El marker va en el NOMBRE del archivo.
		if _, err := e.AltaTransferencia(fleet.Transferencia{
			DeviceID: victima.ID, ProjectID: "web", Principal: "alguien",
			Sentido: fleet.ArchivoTraer, Nombre: "VICTIMARCHIVO.pdf",
		}); err != nil {
			t.Fatal(err)
		}
	}
	// Ledger de uso de web (F0): el patrón de uso de OTRO proyecto —qué herramientas usa y con
	// qué frecuencia— es información de negocio y no debe cruzarse. El marker va en la columna
	// `tool`, que es lo único del ledger que llega a la respuesta.
	if err := e.RecordToolInvocations(context.Background(), []memory.ToolInvocation{
		{Tool: "VICTIMTOOL", Outcome: memory.OutcomeOK, ProjectID: "web"},
	}); err != nil {
		t.Fatal(err)
	}
	// Contadores del arsenal de web (§7 «Forja global»): qué skills usa OTRO equipo y con qué
	// frecuencia es el mismo tipo de información de negocio que el ledger de tools. El marker va
	// en `skill`, y llega a la respuesta porque las skills con contadores que ya no están
	// instaladas se listan POR NOMBRE en vez de contarse como un número.
	if err := e.RecordSkillEvents(context.Background(), []memory.SkillEvent{
		{Skill: "VICTIMSKILL", ProjectID: "web", Evidence: memory.EvidenciaGlob, Kind: memory.UsoResuelta},
	}); err != nil {
		t.Fatal(err)
	}
	// Grafo de código de web (Track 20 F2): VictimCaller --CALLS--> VictimCallee. Los markers son
	// el EXTREMO OPUESTO al que se consulta (así no se filtran por el eco del arg): code_graph pide
	// VictimCaller y el marker es VictimCallee; impact pide VictimCallee y el marker es VictimCaller.
	if err := e.UpsertPackageGraphFrom("web", []string{"shared/auth.go"},
		[]memory.GraphNode{
			{Key: "shared/auth.go#func:VictimCaller", Kind: "func", Name: "VictimCaller", Path: "shared/auth.go", SrcFingerprint: "h"},
			{Key: "shared/auth.go#func:VictimCallee", Kind: "func", Name: "VictimCallee", Path: "shared/auth.go", SrcFingerprint: "h"},
		},
		[]memory.GraphEdge{
			{FromKey: "shared/auth.go#func:VictimCaller", ToKey: "shared/auth.go#func:VictimCallee", Kind: "CALLS", Confidence: 1, Provenance: "EXTRACTED", SrcPath: "shared/auth.go", SrcFingerprint: "h"},
		}); err != nil {
		t.Fatal(err)
	}
}

// readSweepCase es una superficie de lectura y el marcador del tenant "web" que NO debe filtrar.
type readSweepCase struct {
	tool   string
	args   map[string]any
	marker string // string distintivo del tenant web que un atacante NO debe ver
}

// readSweepCases enumera las superficies de lectura marker-in-response cubiertas por el barrido.
// AGREGAR aca toda tool de lectura nueva que consulte una tabla con project_id (ver el guard de
// completitud abajo, que falla si una readOnly nueva no esta clasificada).
func readSweepCases() []readSweepCase {
	return []readSweepCase{
		{"musubi_recall", map[string]any{"query": "shared auth"}, "VICTIMOBS"},
		{"musubi_search_keyword", map[string]any{"query_text": "VICTIMOBS"}, "VICTIMOBS"},
		{"musubi_memory_expand", map[string]any{"ids": []string{"web-obs-1"}}, "VICTIMOBS"},
		{"musubi_recall_facts", map[string]any{"entity": "SharedEntity"}, "VICTIMFACT"},
		{"musubi_entity_context", map[string]any{"entity": "SharedEntity"}, "VICTIMFACT"},
		{"musubi_recall_code", map[string]any{"path": "shared/auth.go"}, "VICTIMGIST"},
		{"musubi_insights", map[string]any{}, "shared/auth.go"}, // hotspot file_path de la telemetria de web
		{"musubi_resolve_skills", map[string]any{"modified_files": []string{"auth.go"}}, "VICTIMTELEM"},
		{"musubi_code_graph", map[string]any{"symbol": "shared/auth.go#func:VictimCaller"}, "VictimCallee"},
		{"musubi_impact", map[string]any{"symbol": "shared/auth.go#func:VictimCallee"}, "VictimCaller"},
		{"musubi_map", map[string]any{}, "Victim"},
		{"musubi_tool_usage", map[string]any{}, "VICTIMTOOL"},
		{"musubi_skill_usage", map[string]any{}, "VICTIMSKILL"},
		// code_context: el weld deriva explained_by de la obs de web (topic_key web/topic) por el path.
		{"musubi_code_context", map[string]any{"symbol": "shared/auth.go#func:VictimCaller"}, "web/topic"},
		// grafos renderizables completos (Track 20): brain_graph lee observations (marker VICTIMOBS),
		// code_graph_viz lee code_graph_nodes (marker el nombre de nodo de web).
		{"musubi_brain_graph", map[string]any{}, "VICTIMOBS"},
		{"musubi_code_graph_viz", map[string]any{}, "VictimCaller"},
		// El inventario de la flota. Se pasa `project` a propósito: es el caso HOSTIL —el
		// atacante DECLARA el tenant ajeno— y fleetReadScopeFor tiene que ignorarlo por ser
		// read=own, mientras el admin federado (read=all) sí puede mirarlo.
		{"musubi_fleet_list", map[string]any{"project": "web"}, "VICTIMDEVICE"},
		// La telemetría del tenant ajeno. El caso hostil es el mismo: el atacante DECLARA el
		// proyecto de la víctima y la compuerta tiene que ignorarlo.
		{"musubi_fleet_metrics", map[string]any{"project": "web"}, "VICTIMOS"},
		// La bitácora del tenant ajeno. Mismo caso hostil: el atacante DECLARA el proyecto.
		{"musubi_fleet_log", map[string]any{"project": "web"}, "VICTIMSCRIPT"},
		// Las concesiones por máquina del tenant ajeno: lee `devices` (con project_id) para saber
		// sobre qué máquinas contestar. Mismo caso hostil: el atacante DECLARA el proyecto.
		{"musubi_fleet_grants", map[string]any{"project": "web"}, "VICTIMDEVICE"},
		{"musubi_fleet_sessions", map[string]any{"project": "web"}, "VICTIMMIRON"},
		// La bitácora de SHELL del tenant ajeno. Entra al barrido desde que la tool se marcó
		// readOnly: lee `shell_sessions`, que tiene project_id, así que la clasificación que
		// exige el guard de completitud es ésta y no la allowlist de "no lee tablas scopeadas".
		{"musubi_fleet_shell_log", map[string]any{"project": "web"}, "VICTIMPROMPT"},
		// La bitácora de ARCHIVOS de una máquina ajena: el atacante DECLARA el proyecto y nombra
		// la máquina de la víctima.
		{"musubi_fleet_files", map[string]any{"device": "VICTIMDEVICE", "project": "web"}, "VICTIMARCHIVO"},
		// El inventario de servicios del tenant ajeno. Mismo caso HOSTIL: el atacante DECLARA el
		// proyecto de la víctima. Va al barrido y NO a noScopedRead, que es la salida falsa: la
		// tabla `services` SÍ tiene project_id, y meterla en la allowlist apagaría la guarda de
		// aislamiento sobre ella y quedaría verde para siempre mientras la fuga existe.
		{"musubi_fleet_services", map[string]any{"project": "web"}, "VICTIMSERVICIO"},
		// La CRONOLOGÍA de una máquina ajena (fase 5 · S11). Mismo caso HOSTIL: el atacante
		// DECLARA el proyecto de la víctima Y el nombre de su máquina.
		//
		// EL MARCADOR ES `VICTIMSCRIPT` Y NO `VICTIMDEVICE` A PROPÓSITO: el nombre de la máquina
		// es el ARGUMENTO que manda el atacante, así que un eco suyo en el mensaje de error se
		// vería como fuga sin serlo — y peor, taparía la fuga de verdad detrás de un falso
		// positivo permanente. El marcador tiene que ser algo que SÓLO se puede saber leyendo el
		// dato ajeno, y el argv de un comando de web lo es.
		{"musubi_fleet_cronologia", map[string]any{"device": "VICTIMDEVICE", "project": "web"}, "VICTIMSCRIPT"},
		// Fase 5 · S14 · el CRUCE con la memoria del tenant ajeno, que es el caso más peligroso de
		// todo el barrido: esta tool sale del plano de flota y va a leer `observations`. Si el
		// scope de memoria se derivara del alcance de QUIEN PREGUNTA en vez del proyecto de la
		// MÁQUINA, un atacante con una máquina propia se llevaría la memoria ajena por una puerta
		// que ninguna de las guardas de recall vigila.
		//
		// El marcador es `VICTIMOBS` —una observación de web—, y el admin federado la ve por el
		// enlace `ventana`: se sembró recién y la ventana default son 24 h.
		{"musubi_fleet_contexto", map[string]any{"device": "VICTIMDEVICE", "project": "web"}, "VICTIMOBS"},
	}
}

func TestReadSurfaceClassIsolation(t *testing.T) {
	engine, err := memory.NewDbEngine(memtest.DirSembrado(t))
	if err != nil {
		t.Fatal(err)
	}
	defer engine.Close()
	engine.SetProjectID("")
	s := NewMcpServer(engine, t.TempDir(), embedding.NoopProvider{})
	seedVictim(t, engine)

	respText := func(tool string, args map[string]any, p *Principal) string {
		raw, _ := json.Marshal(args)
		params, _ := json.Marshal(CallToolRequest{Name: tool, Arguments: raw})
		out, rpcErr := s.handleToolsCall(withPrincipal(context.Background(), p), params)
		// UN ERROR TAMBIÉN ES UNA RESPUESTA, Y TAMBIÉN PUEDE FILTRAR. Antes esto abortaba el
		// test, lo que dejaba fuera del barrido a toda tool que le NIEGUE el pedido al atacante
		// en vez de devolverle una lista vacía —que es la forma más correcta de negar, y la que
		// usa la cronología—. O sea que la conducta mejor era la que no se podía verificar.
		//
		// Se devuelve el texto del error para que la misma aserción de marcador corra sobre él:
		// un mensaje que dijera «no existe ninguna máquina VICTIMDEVICE en el proyecto web»
		// filtraría igual que una fila.
		if rpcErr != nil {
			return fmt.Sprintf("%+v", rpcErr)
		}
		return out.(CallToolResponse).Content[0].Text
	}

	// AL ATACANTE SE LE DA LA CAPACIDAD DE FLOTA A PROPÓSITO, y es la diferencia entre un test
	// que prueba lo que dice y uno que pasa por la razón equivocada.
	//
	// Las tools de flota tienen DOS defensas encima: la tenencia (este barrido) y la compuerta
	// de capacidades de S3. Si el atacante no tuviera `metrics`, la compuerta lo frenaría
	// primero y el barrido quedaría verde AUNQUE la tenencia estuviera rota — probando la
	// defensa equivocada. Con `metrics: ["*"]` en la mano, lo único que se interpone entre él y
	// la telemetría de `web` es el aislamiento por proyecto, que es lo que este barrido existe
	// para custodiar.
	//
	// El admin federado necesita las mismas concesiones por el otro lado: sin ellas el control
	// («el dato existe y el filtro no rompe legacy») no podría verlo nunca. El rol admin NO
	// otorga capacidades de flota — ésa es la valla C1 del track — así que hay que declararlas.
	grantsDeFlota := map[fleet.Cap][]string{
		fleet.CapMetrics: {"*"}, fleet.CapExec: {"*"}, fleet.CapScreen: {"*"}, fleet.CapShell: {"*"},
		// `audit` también, por lo mismo: musubi_fleet_grants y las bitácoras la aceptan como
		// llave, y sin ella el atacante quedaría frenado por la compuerta y no por la tenencia.
		fleet.CapAudit: {"*"},
	}
	crm := &Principal{Name: "alice", Role: RoleWriter, ProjectID: "crm", Fleet: grantsDeFlota} // atacante: otro proyecto
	admin := &Principal{Name: "root", Role: RoleAdmin, Fleet: grantsDeFlota}                   // federado: control

	for _, tc := range readSweepCases() {
		// El atacante (crm) NUNCA debe ver el marcador de web.
		if got := respText(tc.tool, tc.args, crm); strings.Contains(got, tc.marker) {
			t.Errorf("FUGA cross-tenant en %s: un writer/crm vio el marcador %q de web\nrespuesta: %s", tc.tool, tc.marker, got)
		}
		// El admin federado SÍ debe verlo (prueba que el dato existe y el filtro no rompe legacy).
		if got := respText(tc.tool, tc.args, admin); !strings.Contains(got, tc.marker) {
			t.Errorf("%s: el admin federado deberia ver el marcador %q de web (seed/legacy roto)\nrespuesta: %s", tc.tool, tc.marker, got)
		}
	}
}

// TestEveryReadOnlyToolClassified es el GUARD DE COMPLETITUD: toda tool readOnly registrada debe
// estar cubierta por el barrido de aislamiento, o declarada explicitamente como "no lee tablas
// scopeadas". Asi una tool de lectura nueva NO puede agregarse sin que alguien decida si necesita
// scope de proyecto — cierra el whack-a-mole por contrato, no por vigilancia.
func TestEveryReadOnlyToolClassified(t *testing.T) {
	engine, err := memory.NewDbEngine(memtest.DirSembrado(t))
	if err != nil {
		t.Fatal(err)
	}
	defer engine.Close()
	s := NewMcpServer(engine, t.TempDir(), embedding.NoopProvider{})

	// Cubiertas por el barrido de aislamiento (leen tablas con project_id).
	swept := map[string]bool{}
	for _, tc := range readSweepCases() {
		swept[tc.tool] = true
	}
	// Cubiertas por barrido/aislamiento en OTROS tests dedicados (por args especiales).
	for _, name := range []string{
		"musubi_search_semantic", // scope a nivel motor (scope_isolation_test); necesita embedder
		"musubi_conflicts",       // conflicts_isolation_test (JOIN a observations)
		"musubi_detect_changes",  // methods_detect_test (necesita git runner)
		"musubi_search_skills",   // behavior-bleed via GetSkillDecisionsCtx (Track 19); no marker-in-text
		"musubi_sync_pull",       // aislamiento por credencial verificado en sync_pull_test (TestToolSyncPullScoped)
		// musubi_sync_pull_ab baja las filas de decididor_ab (tabla con project_id) acotadas al
		// proyecto de la credencial, igual que sync_pull. NO entra al barrido por marcador porque
		// devuelve agregados A/B (contadores por brazo), no texto del dato. Su aislamiento cross-tenant
		// está en su test dedicado, TestToolSyncPullABAcotadoAlProyecto (sync_pull_ab_test).
		"musubi_sync_pull_ab",
		// musubi_sync_status cuenta observaciones —el outbox, «lo que no viaja», las enviadas en 24 h—
		// y el outbox trae además el TEXTO del último error: todo va acotado al proyecto de la
		// credencial. Son agregados, así que no entra al barrido por marcador. Sus tests dedicados
		// (TestSyncStatusAcotadoAlProyecto y TestSyncStatusNoMuestraElOutboxAjeno, sync_viajes_test)
		// exigen ceros para el tenant vecino y el dato para el admin federado.
		"musubi_sync_status",
		// readiness_medido_test (TestReadinessAcotadaAlProyecto). NO entra al barrido por marcador
		// porque no devuelve NINGÚN texto del dato: sólo agregados. Eso no la exime — filtrar
		// «cuántas veces invocó el otro equipo» es la misma información de negocio que filtrar QUÉ
		// invocó —, así que su test dedicado usa este mismo seedVictim y exige que las cuatro
		// dimensiones scopeadas den CERO para el tenant vecino y NO cero para el admin federado.
		"musubi_readiness",
		// musubi_design lee la tabla observations pero con scope FIJO al acervo COMPARTIDO
		// `musubi-design`, nunca al proyecto del caller — como el arsenal de skills, es un pozo de
		// conocimiento compartido a propósito, así que no hay dato por-tenant que aislar. NO entra al
		// barrido por marcador porque un admin federado tampoco vería el marker de web (el scope es
		// fijo, no federado): su test dedicado (TestDesignBriefTraeNucleoYAcervoScopeado) siembra un
		// señuelo en otro tenant y exige que el corpus salga SÓLO de `musubi-design`.
		"musubi_design",
		// musubi_spec_coverage es la 1ª spec-tool que LEE TABLAS SCOPEADAS por proyecto
		// (code_graph_nodes/_edges) para resolver anclas y medir el blast —a diferencia de las otras
		// cinco spec-tools de lectura, que son filesystem-scoped y viven en noScopedRead—. NO entra al
		// barrido por marcador porque su dirección forward necesita una SPEC EN DISCO con un ancla que
		// apunte a un nodo del grafo, montaje que readSweepCases no arma. Su aislamiento cross-tenant
		// está en su test dedicado, TestSpecCoverageCrossTenantIsolation (D8). Si algún día dejara de
		// leer tablas scopeadas, MOVERLA a noScopedRead; si se volviera marker-sweepable, a readSweepCases.
		"musubi_spec_coverage",
	} {
		swept[name] = true
	}
	// readOnly que NO leen ninguna tabla con project_id (catalogo remoto, estado, salud, etc.):
	// no necesitan scope de proyecto. Si una de estas empieza a leer datos scopeados, MOVERLA arriba.
	noScopedRead := map[string]bool{
		"musubi_discover_skills": true, // catalogo remoto/marketplace
		"musubi_detect_stack":    true, // inspecciona el filesystem del proyecto local
		// Lee .musubi/skills/*.yaml del disco, igual que detect_stack. El arsenal del central es
		// COMPARTIDO a proposito (arsenal de empresa), asi que no hay dato de tenant que aislar. Lo
		// que si es por-proyecto son las DECISIONES sobre skills, y esta tool no las mira: si algun
		// dia filtrara por ellas, hay que MOVERLA al barrido de aislamiento.
		"musubi_list_skills": true,
		"musubi_tokens":      true, // ledger de la sesion
		"musubi_phase":       true, // pipeline de fases de la sesion
		"musubi_whoami":      true, // identidad del propio principal (nunca datos de otro tenant)
		// Contadores EN MEMORIA del proceso (F5): no lee ninguna tabla, así que no hay nada que
		// scopear. Y por invariante D5 nunca contiene un secreto, sólo conteos y TIPOS.
		"musubi_cognition_stats": true,
		// Las cinco tools de LECTURA del spec-graph leen los SPEC.md del árbol de trabajo del
		// proyecto local (grep sobre su texto, recall rankeándolo por significado/keyword, get de
		// uno, el DAG, validar colgantes/ciclos/ids): filesystem, NUNCA una tabla con project_id.
		// recall además embebe el query, pero eso es una llamada al PROVEEDOR de embeddings, no la
		// lectura de una tabla scopeada —el vector vive en el cache en memoria del Recaller—, así que
		// sigue siendo filesystem-scoped como detect_stack y el aislamiento por tenant no aplica. Si
		// alguna empezara a leer una tabla scopeada, MOVERLA al barrido de arriba. (create/update/
		// delete son write, no readOnly: no entran acá.)
		"musubi_spec_grep":     true,
		"musubi_spec_recall":   true,
		"musubi_spec_get":      true,
		"musubi_spec_graph":    true,
		"musubi_spec_validate": true,
	}

	for i := range s.tools {
		tl := &s.tools[i]
		if !tl.readOnly {
			continue
		}
		if swept[tl.Name] || noScopedRead[tl.Name] {
			continue
		}
		t.Errorf("tool readOnly %q SIN clasificar: agregala al barrido de aislamiento (readSweepCases) si lee una tabla con project_id, o a noScopedRead si no", tl.Name)
	}
}

// TestSpecCoverageCrossTenantIsolation custodia que musubi_spec_coverage —la 9ª spec-tool, la 1ª que
// lee tablas SCOPEADAS por proyecto (code_graph_nodes/_edges) en vez del árbol de SPEC.md— no filtre el
// grafo de un tenant a otro. Tiene test propio y NO entra al barrido por marcador (readSweepCases)
// porque su dirección forward necesita una SPEC EN DISCO con un ancla que apunte a un nodo del grafo,
// montaje que el barrido genérico no arma (D8).
//
// Reusa los markers del grafo de web: VictimCaller --CALLS--> VictimCallee. La spec ancla a
// VictimCallee, cuyo único caller transitivo es VictimCaller, que SÓLO existe en el grafo de web. El
// tenant crm tiene su PROPIO nodo (CrmCallee) en el mismo archivo, para que su grafo cuente como
// indexado y el handler recorra el camino REAL —stats → resolución por archivo → blast— en vez del
// atajo graph_not_indexed, y AUN ASÍ no alcance VictimCallee (es de web) ni su caller.
//
// Qué custodia cada aserción, para NO sobre-prometer (la versión vieja decía "cualquiera de los tres
// cruces", y es falso: un strip de UNA sola lectura no mueve el marcador de texto):
//   - El marcador "VictimCaller" sobre crm caza el strip TOTAL del scope del forward: es lo que muta la
//     directiva de abajo, el único s.scopedCtx(ctx) del que cuelgan las tres lecturas. Sin scope, el
//     blast de crm traería VictimCaller del grafo de web.
//   - crm .Resolution==no_resuelto + nodeKeys vacío + blast 0 caza el strip de la lectura de RESOLUCIÓN
//     por archivo aislada (X4): sin scope ahí, el ancla VictimCallee resolvería contra el nodo de web,
//     y el marcador de texto NO lo vería (el nodeKey es VictimCallee, no VictimCaller).
//   - vacio (tenant sin grafo propio) .Resolution==graph_not_indexed caza el strip de la lectura de
//     STATS aislada (X5): sin scope ahí, GraphStatsCtx vería el grafo global como indexado y vacio
//     saltaría a la resolución en vez del atajo.
//
// Queda FUERA el strip de la lectura de IMPACT aislada (X6): en este montaje el ancla de crm no resuelve,
// así que GraphImpactCtx nunca corre para el atacante y ninguna aserción lo observa. Cazarlo pediría un
// símbolo homónimo en ambos tenants con un caller cross-tenant; es endurecimiento de un plan siguiente, y
// el código entregado usa el mismo `scoped` en las tres (la reserva del juez de seguridad, no un bug).
//
// Sabotaje que lo pone en ROJO: quitarle el scope a la lectura del grafo (s.scopedCtx(ctx) -> ctx), con
// lo que el forward del atacante lee el grafo GLOBAL y el blast de crm arrastra VictimCaller del tenant
// web; el assert de aislamiento cae.
// arnes: archivo="internal/mcp/methods_spec_coverage.go"
// arnes: de="s.specCoverageForward(s.scopedCtx(ctx), specID, args.MaxDepth)"
// arnes: a="s.specCoverageForward(ctx, specID, args.MaxDepth)"
func TestSpecCoverageCrossTenantIsolation(t *testing.T) {
	engine, err := memory.NewDbEngine(memtest.DirSembrado(t))
	if err != nil {
		t.Fatal(err)
	}
	defer engine.Close()
	engine.SetProjectID("")
	dir := t.TempDir()
	s := NewMcpServer(engine, dir, embedding.NoopProvider{})

	// El archivo en disco: lo necesita el create de la spec para validar el ancla y fijar su baseline.
	escribirCodigo(t, dir, "shared/auth.go",
		"package shared\n\nfunc VictimCallee() {}\nfunc VictimCaller() { VictimCallee() }\n")

	// La spec vive en DISCO (no es un dato por-tenant): se crea federada y ambos principales la ven. Lo
	// único scopeado es el GRAFO que la tool consulta para resolver el ancla y medir el blast.
	if _, e := call(t, s, "musubi_spec_create", map[string]interface{}{
		"path": "specs/spec-iso/SPEC.md", "id": "spec-iso", "type": "task-spec", "title": "spec-iso",
		"anchors": []string{"shared/auth.go#VictimCallee"},
	}); e != nil {
		t.Fatalf("create spec-iso: %+v", e)
	}

	// Grafo de WEB: el caller transitivo de VictimCallee es VictimCaller, el marker que NO debe cruzar.
	if err := engine.UpsertPackageGraphFrom("web", []string{"shared/auth.go"},
		[]memory.GraphNode{
			{Key: "shared/auth.go#func:VictimCaller", Kind: "func", Name: "VictimCaller", Path: "shared/auth.go", SrcFingerprint: "h"},
			{Key: "shared/auth.go#func:VictimCallee", Kind: "func", Name: "VictimCallee", Path: "shared/auth.go", SrcFingerprint: "h"},
		},
		[]memory.GraphEdge{
			{FromKey: "shared/auth.go#func:VictimCaller", ToKey: "shared/auth.go#func:VictimCallee", Kind: "CALLS", Confidence: 1, Provenance: "EXTRACTED", SrcPath: "shared/auth.go", SrcFingerprint: "h"},
		}); err != nil {
		t.Fatal(err)
	}
	// Grafo de CRM: un nodo propio en el MISMO archivo. Fuerza graphIndexed=true para crm (hay nodos en
	// su scope) y el camino de resolución por archivo —ListGraphNodesForFileCtx(crm, "shared/auth.go")—,
	// que debe devolver SÓLO CrmCallee y por lo tanto no resolver el ancla VictimCallee del tenant web.
	if err := engine.UpsertPackageGraphFrom("crm", []string{"shared/auth.go"},
		[]memory.GraphNode{
			{Key: "shared/auth.go#func:CrmCallee", Kind: "func", Name: "CrmCallee", Path: "shared/auth.go", SrcFingerprint: "h"},
		}, nil); err != nil {
		t.Fatal(err)
	}

	respText := func(p *Principal) string {
		raw, _ := json.Marshal(map[string]any{"spec_id": "spec-iso"})
		params, _ := json.Marshal(CallToolRequest{Name: "musubi_spec_coverage", Arguments: raw})
		out, rpcErr := s.handleToolsCall(withPrincipal(context.Background(), p), params)
		// Un error también es respuesta y también puede filtrar: se devuelve su texto para que la
		// misma aserción de marcador corra sobre él (mismo criterio que TestReadSurfaceClassIsolation).
		if rpcErr != nil {
			return fmt.Sprintf("%+v", rpcErr)
		}
		return out.(CallToolResponse).Content[0].Text
	}

	// respForward parsea la respuesta exitosa a su DTO. Las aserciones de ESTADO (no sólo de texto) son
	// las que cazan un strip de scope de UNA sola lectura: ese no cambia el marcador pero sí el ancla.
	respForward := func(p *Principal) specCoverageForwardOut {
		txt := respText(p)
		var out specCoverageForwardOut
		if err := json.Unmarshal([]byte(txt), &out); err != nil {
			t.Fatalf("parse forward (%s): %v\nrespuesta: %s", p.ProjectID, err, txt)
		}
		return out
	}

	crm := &Principal{Name: "alice", Role: RoleWriter, ProjectID: "crm"}
	admin := &Principal{Name: "root", Role: RoleAdmin}
	vacio := &Principal{Name: "carol", Role: RoleWriter, ProjectID: "vacio"}

	// El atacante (crm) NUNCA debe ver el caller del grafo de web (caza el strip TOTAL del forward).
	if got := respText(crm); strings.Contains(got, "VictimCaller") {
		t.Errorf("FUGA cross-tenant en musubi_spec_coverage: crm vio VictimCaller (grafo de web)\nrespuesta: %s", got)
	}
	// El admin federado SÍ: prueba que el ancla resuelve y el blast se mide cuando el scope corresponde
	// (si no lo viera, el montaje estaría roto y el caso del atacante pasaría por la razón equivocada).
	if got := respText(admin); !strings.Contains(got, "VictimCaller") {
		t.Errorf("el admin federado debería ver VictimCaller (ancla resuelta + blast); montaje roto\nrespuesta: %s", got)
	}

	// X4 — el ancla de web NO debe resolver bajo crm. El marcador de texto no lo caza (el nodeKey sería
	// VictimCallee, no VictimCaller); el estado del ancla sí.
	fcrm := respForward(crm)
	if len(fcrm.Anchors) != 1 {
		t.Fatalf("crm: esperaba 1 ancla, dio %d: %+v", len(fcrm.Anchors), fcrm.Anchors)
	}
	if fcrm.Anchors[0].Resolution != "no_resuelto" {
		t.Errorf("crm no debe resolver un ancla del grafo de web: esperaba no_resuelto, dio %q", fcrm.Anchors[0].Resolution)
	}
	if len(fcrm.Anchors[0].NodeKeys) != 0 {
		t.Errorf("crm no debe matchear nodos de web: esperaba nodeKeys vacío, dio %v", fcrm.Anchors[0].NodeKeys)
	}
	if fcrm.Anchors[0].BlastCount != 0 {
		t.Errorf("crm no debe medir blast de web: esperaba blastCount 0, dio %d", fcrm.Anchors[0].BlastCount)
	}

	// X5 — un tenant SIN grafo propio ve su scope vacío ⇒ graph_not_indexed, no la resolución del grafo
	// global. Caza el strip de la lectura de stats.
	fvac := respForward(vacio)
	if len(fvac.Anchors) != 1 {
		t.Fatalf("vacio: esperaba 1 ancla, dio %d: %+v", len(fvac.Anchors), fvac.Anchors)
	}
	if fvac.Anchors[0].Resolution != "graph_not_indexed" {
		t.Errorf("un tenant sin grafo debe dar graph_not_indexed, dio %q", fvac.Anchors[0].Resolution)
	}
}
