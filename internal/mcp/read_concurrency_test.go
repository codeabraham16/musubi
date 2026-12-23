package mcp

// Tests de la clasificación read/write del dispatch (Track 4 / T4.5). La corrección de
// la concurrencia depende de que SOLO tools verificadas como pura-lectura estén
// marcadas readOnly: marcar una tool que muta (bumpAccess, ledger, DB) sería un bug de
// read-modify-write bajo concurrencia que -race NO detecta. Este test congela la
// clasificación.

import (
	"context"
	"sync"
	"testing"

	"musubi/internal/embedding"
)

func TestToolReadOnlyClassification(t *testing.T) {
	s := NewMcpServer(nil, "", nil)

	// El conjunto EXACTO de tools de solo-lectura (verificadas: sin DB write, sin
	// bumpAccess, sin LedgerAdd ni en el handler ni en el método del motor).
	wantReadOnly := map[string]bool{
		"musubi_search_semantic": true,
		"musubi_search_keyword":  true,
		"musubi_recall_facts":    true,
		"musubi_entity_context":  true,
		"musubi_conflicts":       true,
		"musubi_detect_stack":    true,
		"musubi_search_skills":   true,
		"musubi_discover_skills": true,
		"musubi_insights":        true,
		"musubi_detect_changes":  true,
		"musubi_sync_status":     true,
		"musubi_sync_pull":       true,
		"musubi_sync_pull_ab":    true,
		"musubi_code_graph":      true,
		"musubi_impact":          true,
		"musubi_map":             true,
		"musubi_code_context":    true,
		"musubi_code_graph_viz":  true,
		"musubi_brain_graph":     true,
		"musubi_whoami":          true,
		// Contadores en memoria del proceso; no toca la DB ni bumpea nada (F5, invariante D8).
		"musubi_cognition_stats": true,
		// Lee el ledger de uso y no escribe nada: sin bumpAccess, sin ledger de tokens (F0).
		"musubi_tool_usage": true,
		// Agrega ledger, conflictos, memoria y grafo para puntuar la instalación: cinco lecturas
		// y ninguna escritura — no bumpea acceso ni marca nada (F3 · madurez medida).
		"musubi_readiness": true,
		// Lee .musubi/skills/*.yaml del disco: no toca la DB, no bumpea, no escribe (F5.1).
		"musubi_list_skills": true,
		// Lee los contadores del arsenal y el disco (§7 «Forja global»). Los conteos que las
		// otras tools provocan no se escriben en el handler: van al buffer del ledger y bajan
		// desde otra goroutine, justamente para no escribir con dispatchMu tomado.
		"musubi_skill_usage": true,
		// El motor de diseño: arma un brief leyendo el acervo `musubi-design` con SearchObservations/
		// FTS (búsquedas puras, sin bumpAccess ni ledger). No muta nada; por eso es readOnly y la
		// puede llamar una cabina (F1 · Lienzo como capacidad del cerebro).
		"musubi_design": true,
		// Inventario de la flota (track «Control de flota», S2): lee la tabla `devices` y no
		// escribe nada. El campo `online` se CALCULA al servir (no hay columna ni UPDATE), así
		// que listar la flota no muta ni una fila. readOnly ⇒ la puede llamar una cabina, que es
		// justo el caso de uso: el panel que muestra las máquinas no escribe en ninguna.
		"musubi_fleet_list": true,
		// Telemetría de la flota (S4): lee la columna `last_sample` de `devices` y deriva los
		// porcentajes al servir. No escribe: la muestra la estampa el LATIDO, por la otra puerta.
		"musubi_fleet_metrics": true,
		// La bitácora de ejecución remota (S5): lee device_commands y no escribe. Quien ESCRIBE
		// es musubi_fleet_exec (que encola) y el agente por la otra puerta (que reporta).
		"musubi_fleet_log": true,
		// Las concesiones por máquina (etapa 2 del panel de la flota): lee `devices` y el registro
		// de credenciales EN MEMORIA, y no escribe nada. Ver quién puede qué exige `audit`.
		"musubi_fleet_grants": true,
		// La bitácora de sesiones de pantalla (S6): lee screen_sessions y no escribe. Quien
		// ESCRIBE es musubi_fleet_screen (que abre la sesión) y el agente por la otra puerta.
		"musubi_fleet_sessions": true,
		// La bitácora de sesiones de SHELL (S5b): lee shell_sessions y no escribe. El
		// vencimiento se DERIVA al servir (quien lo estampa es el barrido de flota, por la otra
		// puerta) y quien ESCRIBE la fila es musubi_fleet_shell. Estaba sin marcar mientras sus
		// siete hermanas de flota sí lo estaban, y como readOnly gobierna la AUTORIZACIÓN, una
		// cabina write=none veía la bitácora de comandos y no la de shells.
		"musubi_fleet_shell_log": true,
		// La bitácora de ARCHIVOS (panel de la flota 4c): lee device_files y no escribe; el
		// vencimiento se deriva al servir. Quien ESCRIBE es musubi_fleet_file_get y las puertas
		// HTTP de mandar y del agente.
		"musubi_fleet_files": true,
		// El inventario de SERVICIOS de la flota (S12): lee la tabla `services` y deriva el
		// estado y el frescor al servir (no hay columna de estado ni UPDATE). Quien ESCRIBE es el
		// LATIDO, por la puerta del dispositivo, y musubi_fleet_service_declare — que NO es
		// readOnly y por eso está en mustWrite.
		"musubi_fleet_services": true,
		// La CRONOLOGÍA de una máquina (fase 5 · S11): lee las TRES bitácoras append-only
		// (device_commands, screen_sessions, shell_sessions) y no escribe ninguna. El
		// vencimiento de una sesión de pantalla se DERIVA al servir, igual que en
		// musubi_fleet_sessions: no hay UPDATE que lo estampe. readOnly ⇒ la puede llamar una
		// cabina, que es el caso de uso — investigar qué le pasó a un server no muta el server.
		"musubi_fleet_cronologia": true,
		// Fase 5 · S14 · el CRUCE con la memoria. Lee cinco superficies —las tres bitácoras,
		// `services`, `observations` y `code_memory`— y no escribe ninguna. En particular NO
		// bumpea acceso ni deja ledger sobre las observaciones que devuelve: es una lectura de
		// correlación, no un recall, y contarla como uso inflaría la señal de «esta nota se
		// usa» con cada investigación de una máquina.
		"musubi_fleet_contexto": true,
		// Subsistema spec-graph (F1/F3-A): las CINCO lecturas del grafo de specs. No tocan la DB ni
		// bumpean nada; por dentro consultan el cache del Index (y recall, el cache de vectores del
		// Recaller), cada uno con su PROPIO sync.Mutex —no dispatchMu—, así que son readOnly por su
		// EFECTO sobre el repo, que es nulo. recall es además lockSelf porque embebe el query (red),
		// pero eso es concurrencia, no autorización: sigue siendo readOnly. Las TRES escrituras
		// (musubi_spec_create/update/delete) mutan archivos SPEC.md y quedan fuera de este mapa en su
		// cero (readOnly=false), como corresponde a un candado exclusivo.
		"musubi_spec_grep":     true,
		"musubi_spec_recall":   true,
		"musubi_spec_get":      true,
		"musubi_spec_graph":    true,
		"musubi_spec_validate": true,
		// spec-graph F3-B · el cross-link spec↔código. A diferencia de las cinco de arriba, LEE el
		// grafo de código (tablas code_graph_*, scopeadas por proyecto) para resolver anclas y medir el
		// blast; sigue siendo readOnly porque su efecto sobre el repo es nulo. Su aislamiento por tenant
		// lo custodia TestSpecCoverageCrossTenantIsolation, no este mapa de concurrencia.
		"musubi_spec_coverage": true,
	}
	for i := range s.tools {
		name := s.tools[i].Name
		if s.tools[i].readOnly != wantReadOnly[name] {
			t.Errorf("tool %q readOnly=%v, esperaba %v", name, s.tools[i].readOnly, wantReadOnly[name])
		}
	}

	// Guard de regresión: estas tools MUTAN estado y NUNCA deben marcarse readOnly
	// (recall/memory_expand hacen bumpAccess; recall_code hace LedgerAdd).
	mustWrite := []string{
		"musubi_recall", "musubi_memory_expand", "musubi_recall_code",
		"musubi_save_observation", "musubi_maintain", "musubi_judge", "musubi_tokens",
		// Federación del arsenal: promote escribe en el CENTRAL, install escribe en el disco
		// del proyecto. Marcarlas readOnly las metería en la clase de lectura aislada, que es
		// justo lo que no son.
		"musubi_promote_skill", "musubi_install_skill",
		// A64 — renombrar ESCRIBE la columna `name`. Marcarla readOnly la metería en la clase de
		// lectura concurrente, que es justo lo que no es: dos renames a la vez sobre la misma
		// máquina se pisarían.
		"musubi_fleet_rename",
		// S12 — declarar un servicio a mano ESCRIBE en la tabla `services`. Marcarla readOnly la
		// metería en la clase de lectura aislada, que es justo lo que no es.
		"musubi_fleet_service_declare",
		"musubi_save_fact", "musubi_work", "musubi_workflow", "musubi_phase",
		// El destilador y el afilador (Musubi Renaissance) escriben tarjetas + aristas en el acervo:
		// jamás readOnly. Son lockSelf (I/O externa) pero eso es concurrencia, no autorización.
		"musubi_distill", "musubi_sharpen",
		// musubi_sdd hace un RMW del blob del run (CompleteWorkflowStep) + persiste el
		// artefacto: su corrección depende del Lock exclusivo de dispatchMu. Marcarla readOnly
		// la pondría bajo RLock y reintroduciría el lost-update del complete (auditoría #5).
		"musubi_sdd",
	}
	for _, name := range mustWrite {
		if s.toolReadOnly[name] {
			t.Errorf("tool %q marcada readOnly pero MUTA estado (riesgo lost-update RMW)", name)
		}
	}
}

// TestConcurrentReadDispatch dispara muchas tools de solo-lectura en paralelo vía
// Dispatch: deben correr concurrentes (RLock) sin deadlock ni error. Bajo -race (CI)
// también valida que no haya carreras de memoria en el camino de lectura.
func TestConcurrentReadDispatch(t *testing.T) {
	s := newTestServer(t, embedding.NoopProvider{})
	// Semilla mínima para que las búsquedas tengan algo que mirar.
	s.Dispatch(context.Background(), mkReq(0, "tools/call", callReqJSON("musubi_save_observation", map[string]interface{}{
		"topic_key": "ro/seed", "content": "semilla para concurrencia de lectura",
	})))

	reads := []JsonRpcRequest{
		mkReq(1, "tools/call", callReqJSON("musubi_search_keyword", map[string]interface{}{"query_text": "semilla"})),
		mkReq(2, "tools/call", callReqJSON("musubi_recall_facts", map[string]interface{}{"entity": "x"})),
		mkReq(3, "tools/call", callReqJSON("musubi_conflicts", map[string]interface{}{})),
		mkReq(4, "tools/list", nil),
		// Las 5 lecturas del grafo de specs: todas pasan por s.specIndex.Graph()/ContentEntries(),
		// que construye el cache bajo el Mutex interno del Index. Dispararlas desde 32 goroutines con
		// dispatchMu en RLock las hace converger sobre ese cache a la vez: si al Index le faltara su
		// candado, -race acusaría la escritura concurrente del map del grafo también por acá. (get
		// resuelve a not-found sobre el índice vacío del temp dir, y recall —con NoopProvider, camino
		// keyword— devuelve cero hits: respuestas válidas; lo que se ejercita es el camino de LECTURA
		// compartido sobre ContentEntries, no el resultado.)
		mkReq(5, "tools/call", callReqJSON("musubi_spec_grep", map[string]interface{}{"pattern": "x"})),
		mkReq(6, "tools/call", callReqJSON("musubi_spec_get", map[string]interface{}{"id": "x"})),
		mkReq(7, "tools/call", callReqJSON("musubi_spec_graph", map[string]interface{}{"root": "x", "direction": "subtree"})),
		mkReq(8, "tools/call", callReqJSON("musubi_spec_validate", map[string]interface{}{})),
		mkReq(9, "tools/call", callReqJSON("musubi_spec_recall", map[string]interface{}{"query": "x"})),
		// coverage inverso: resuelve las specs que cubren un símbolo. Sobre el temp dir vacío devuelve
		// specs=[] (respuesta válida), y por dentro consulta el grafo de código bajo scopedCtx —otro
		// camino de lectura compartido que -race vigila desde 32 goroutines—.
		mkReq(10, "tools/call", callReqJSON("musubi_spec_coverage", map[string]interface{}{"symbol": "x#Y"})),
	}

	var wg sync.WaitGroup
	for w := 0; w < 32; w++ {
		wg.Add(1)
		go func(w int) {
			defer wg.Done()
			req := reads[w%len(reads)]
			if resp, ok := s.Dispatch(context.Background(), req); !ok || resp.JsonRpc != "2.0" {
				t.Errorf("dispatch de lectura concurrente falló: ok=%v", ok)
			}
		}(w)
	}
	wg.Wait()
}
