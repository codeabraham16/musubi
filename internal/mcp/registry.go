package mcp

// Registro de tools map-based: ÚNICA fuente de verdad del catálogo MCP.
//
// Antes, agregar una tool exigía tocar tres lugares desincronizables (el schema en
// la lista de tools/list, un `case` en el switch de tools/call, y un conteo manual
// en los tests). Ahora cada tool es una sola `toolEntry` que liga su schema y su
// handler; tools/list itera el registro (orden determinista) y tools/call resuelve
// por mapa en O(1). Agregar una tool = una entrada acá. El conteo es derivado.

import (
	"context"
	"encoding/json"
	"os"
	"strings"
)

// toolHandler es la firma uniforme de todo handler de tool. Recibe el contexto del
// request (con su timeout) y los argumentos crudos; devuelve el resultado o un error
// JSON-RPC.
type toolHandler func(ctx context.Context, raw json.RawMessage) (interface{}, *RpcError)

// lockClass es cómo el dispatcher toma el candado de despacho para una tool.
//
// EXISTE PORQUE `readOnly` GOBERNABA DOS EJES QUE NO TIENEN POR QUÉ COINCIDIR: la concurrencia
// (¿RLock o Lock?) y la autorización (¿un principal reader puede llamarla?). Pegados en un
// booleano forzaban un canje falso — destrabar `musubi_recall` exigía marcarla `readOnly`, y eso
// además le abría la tool a los readers. Acá se separan: `readOnly` queda como eje de
// AUTORIZACIÓN y sigue siendo el default del candado, pero ahora es un default que se puede pisar.
type lockClass int

const (
	// lockFromReadOnly es el comportamiento histórico: el candado se deriva de readOnly (RLock si
	// es de sólo lectura, Lock exclusivo si no). Es el CERO DE GO a propósito, así las tools que no
	// hacen I/O externa no se editan: lo que cambia es exactamente lo que se declara.
	lockFromReadOnly lockClass = iota
	// lockSelf: el dispatcher NO toma ningún candado; el handler acota su propia sección crítica
	// con withReadLock. Reservado para handlers que hacen I/O EXTERNA (motor LLM, embedder), donde
	// sostener el candado del despacho durante una llamada de red serializa el servidor entero.
	lockSelf
)

// roClass dice si una tool sirve cuando la base NO se puede escribir (escalón de sólo lectura).
//
// ES UN CUARTO EJE, Y NACE DEL MISMO PROBLEMA QUE lockClass: `readOnly` ya gobernaba autorización
// y candado, y usarlo también para esto forzaba un canje falso. `musubi_recall` NO es readOnly a
// propósito —escribe: refuerza el acceso de lo que devolvió— y marcarla readOnly para destrabar el
// modo sólo-lectura además se la abriría a los principales `reader`, que es justo lo que el repo
// ya decidió que no.
//
// Pero su escritura es INCIDENTAL: telemetría de refuerzo, no parte de la respuesta. Medido sobre
// el registro, son sólo TRES las tools con esa forma —`musubi_recall` y `musubi_memory_expand`
// (bumpAccess) y `musubi_recall_code` (LedgerAdd)—, y sin ellas el escalón de sólo lectura sería
// teatro: rechazaría la tool de lectura principal.
type roClass int

const (
	// roDesdeReadOnly es el cero de Go: sirve en sólo lectura si y sólo si es readOnly. Fail-safe
	// —una tool nueva no entra al modo sin que alguien lo afirme— y no obliga a tocar las 80.
	roDesdeReadOnly roClass = iota
	// roLeeConEscrituraIncidental: sirve en sólo lectura aunque no sea readOnly, porque lo único
	// que escribe es telemetría que la propia capa de memoria omite en ese modo. Marcarla acá sin
	// que esa omisión exista haría fallar la tool desde SQLite, no desde el despacho.
	roLeeConEscrituraIncidental
)

// toolEntry liga el schema público de una tool (lo que ve tools/list) con su handler
// (lo que ejecuta tools/call). Es la unidad atómica del registro.
//
// readOnly marca las tools que NO mutan estado (ni DB, ni índice, ni ledger, ni bumpAccess). Decide
// la AUTORIZACIÓN (un principal reader sólo puede llamar tools de lectura, ver Principal.canCall) y
// es además el DEFAULT del candado de despacho. El default es false = se asume que muta y corre
// bajo Lock exclusivo (fail-safe: una tool nueva es segura por defecto; recién marcás readOnly tras
// VERIFICAR que es pura lectura).
//
// lock pisa ese default SÓLO para la concurrencia. No toca la autorización: una tool en lockSelf no
// queda por eso llamable por un reader.
//
// dormant es un TERCER eje —la VISIBILIDAD— y no toca ni la autorización ni la capacidad. Una tool
// dormida sigue implementada, testeada y DESPACHABLE por tools/call; lo único que pierde es el
// lugar que ocupaba en tools/list. Existe porque el catálogo se paga por sesión: medido sobre
// testdata/toolslist.golden.json —que congela la salida real— tools/list pesa 93.037 caracteres
// en JSON compacto (~25.000 tokens) sobre 75 tools visibles, y cada tool que nadie invoca
// se lo cobra igual a todos los repos, en cada arranque. Dormir NO es retirar: retirar borra
// trabajo y capacidad, dormir sólo deja de proponer. Es reversible por tool con un booleano, y
// MUSUBI_TOOLS_ALL=1 las devuelve todas al listado sin recompilar.
type toolEntry struct {
	Tool
	handler  toolHandler
	readOnly bool
	lock     lockClass
	ro       roClass
	dormant  bool
	// accionesDeLectura: para una tool que NO es readOnly pero tiene acciones que sólo leen
	// (musubi_work status), cuáles son. Abre esas acciones a un principal write=none con read=all
	// (la cabina) y a nadie más: ver autorizaPorAccion. No toca el candado ni el escalón de sólo
	// lectura, que siguen saliendo de readOnly.
	accionesDeLectura []string
}

// noCtx adapta un handler que no usa el contexto del request a la firma uniforme
// toolHandler, sin tocar el cuerpo del handler.
func noCtx(h func(json.RawMessage) (interface{}, *RpcError)) toolHandler {
	return func(_ context.Context, raw json.RawMessage) (interface{}, *RpcError) {
		return h(raw)
	}
}

// handleInitialize responde el handshake MCP (initialize), y es el ÚNICO lugar del protocolo
// donde este binario puede decir quién es antes de que le pidan nada.
//
// ANTES ACÁ HABÍA UN LITERAL. `serverInfo.version` decía "1.0.0" desde siempre, mientras
// `s.version` —la versión real, inyectada por WithVersion desde main— existía y no se usaba. Con
// tres builds distintos hablándose en la malla, eso convertía la única pregunta útil («¿cuál de
// estas dos descripciones de la misma tool es la vieja?») en una que nadie podía contestar.
//
// EL OBJETO COMPLETO VA EN `_meta` Y NO DENTRO DE serverInfo: la forma de serverInfo la fija el
// spec de MCP y meterle campos propios es donde un cliente estricto se rompe. `_meta` es el
// sobre que el propio spec reserva para extensiones, así que un cliente que no lo entiende lo
// ignora y sigue viendo el serverInfo de siempre, ahora con la versión de verdad.
func (s *McpServer) handleInitialize() interface{} {
	id := s.Identity()
	version := id.Version
	if version == "" {
		// Un servidor construido sin WithVersion —los tests, y nada más— no sabe qué versión es.
		// Decirlo es correcto; inventar un número sería la falla que esta pieza vino a arreglar.
		version = "unknown"
	}
	meta := map[string]interface{}{
		"musubi/identity": id,
	}
	// Un servidor sin memoria lo DICE en el handshake, no recién cuando alguien intenta usarlo.
	// La clave no aparece en un servidor sano: su ausencia es la señal de que todo está bien.
	if deg := s.metaDegradacion(); deg != nil {
		meta["musubi/degraded"] = deg
	}
	// Y si tiene memoria pero no la puede escribir, también lo dice acá. Las dos claves son
	// excluyentes en la práctica —un servidor degradado no tiene engine que consultar— pero no se
	// las escribe como un if/else: son dos hechos independientes, y atarlos haría que agregar un
	// tercer estado obligue a reescribir esta rama.
	if ro := s.metaSoloLectura(); ro != nil {
		meta["musubi/readonly"] = ro
	}
	res := map[string]interface{}{
		"protocolVersion": "2024-11-05",
		"capabilities": map[string]interface{}{
			"tools": map[string]interface{}{},
		},
		"serverInfo": map[string]string{
			"name":    "musubi-core",
			"version": version,
		},
		"_meta": meta,
	}
	// Lo que el agente lee en su system prompt (ver agente.go). La clave NO va vacía: un servidor que
	// no le habla al agente —el central, el relé, los tests— no la manda, y así su handshake queda
	// byte a byte como antes.
	if texto := s.instruccionesParaElAgente(); texto != "" {
		res["instructions"] = texto
	}
	return res
}

// handleToolsList construye la respuesta de tools/list iterando el registro en orden, SALTEANDO
// las tools dormidas (ver toolEntry.dormant). Es el único lugar donde `dormant` tiene efecto: el
// índice de despacho las conserva, así que una dormida sigue respondiendo si alguien la nombra.
//
// Las tools que las instrucciones nombran salen además con `_meta["anthropic/alwaysLoad"]`, para
// que el agente las reciba cargadas (ver nucleoDelAgente). La marca se pone sobre una COPIA y no en
// s.tools: Dispatch se llama concurrentemente (transporte HTTP) porque no escribe estado
// compartido, y escribir el registro desde acá lo convertiría en una carrera.
func (s *McpServer) handleToolsList() interface{} {
	todas := toolsAllEnabled()
	nucleo := s.nucleoDelAgente()
	tools := make([]Tool, 0, len(s.tools))
	for i := range s.tools {
		if s.tools[i].dormant && !todas {
			continue
		}
		t := s.tools[i].Tool
		if nucleo[t.Name] {
			t.Meta = map[string]interface{}{metaAlwaysLoad: true}
		}
		// readOnlyHint se deriva de los ejes que el registro YA declara: readOnly (no muta nada) o
		// ro==roLeeConEscrituraIncidental (su única escritura es incidental —p.ej. musubi_recall, que
		// refuerza el acceso de lo que devuelve—). Se setea en la copia local t, no en el spec: así
		// huellaDelCatalogo, que marshalea el spec crudo, no la ve y catalog_sha256 no se mueve.
		if s.tools[i].readOnly || s.tools[i].ro == roLeeConEscrituraIncidental {
			t.Annotations = &ToolAnnotations{ReadOnlyHint: true}
		}
		tools = append(tools, t)
	}
	return map[string]interface{}{"tools": tools}
}

// toolsAllEnabled indica si se pidió el catálogo COMPLETO, dormidas incluidas (MUSUBI_TOOLS_ALL).
// Es la salida de emergencia para que dormir una tool no la vuelva indescubrible: un agente que
// necesite el catálogo entero lo pide por env, sin recompilar ni tocar el registro.
func toolsAllEnabled() bool {
	switch strings.ToLower(strings.TrimSpace(os.Getenv("MUSUBI_TOOLS_ALL"))) {
	case "1", "true", "yes", "on":
		return true
	}
	return false
}

// buildRegistry devuelve el catálogo ordenado de tools. El ORDEN define la salida de
// tools/list (congelado por TestToolsListGolden). Para agregar una tool: agregá su
// toolEntry acá (schema + handler) y nada más.
func (s *McpServer) buildRegistry() []toolEntry {
	entries := []toolEntry{
		{
			Tool: Tool{
				Name:        "musubi_save_observation",
				Description: "Guarda una observación persistente o lección de aprendizaje. Si hay un proveedor de embeddings configurado, indexa el contenido para búsqueda semántica.",
				InputSchema: InputSchema{
					Type: "object",
					Properties: map[string]Property{
						"topic_key":  {Type: "string", Description: "Clave de agrupación temática (ej. architecture/auth)"},
						"content":    {Type: "string", Description: "Contenido completo de la observación o lección"},
						"id":         {Type: "string", Description: "Identificador único opcional; si se omite se genera un UUID y se deduplica por contenido"},
						"importance": {Type: "number", Description: "Peso opcional (>0, default 1.0) que prioriza la observación en el recall"},
						"mem_type":   {Type: "string", Description: "Tipo de memoria opcional: 'semantic' (hechos/conocimiento estable), 'episodic' (eventos puntuales, se olvidan antes) o 'procedural' (cómo hacer algo, más durable). Modula el olvido. Vacío/desconocido = sin tipo (olvido neutro)."},
						// El handler YA leía project_id y lo pasaba por writeOriginFor desde siempre; lo que
						// faltaba era declararlo, así que el parámetro existía y no se podía invocar. Se
						// destapó queriendo escribir en el acervo compartido `musubi-design` y encontrando
						// que la única puerta era musubi_ingest_url, que necesita una URL.
						"project_id": {Type: "string", Description: "Opcional: tenant DESTINO de la escritura, para sembrar un acervo compartido (ej. 'musubi-design'). Es un ORIGEN DECLARADO que sólo respeta una credencial write=any; una write=own lo ignora y escribe en el suyo, así que no abre la muralla entre proyectos. Vacío ⇒ el proyecto de la credencial."},
						"origin_paths": {
							Type:        "array",
							Description: "Opcional: de qué habla esta observación, como 'ruta/al/archivo.go' o —mejor— 'ruta/al/archivo.go#NombreDelSimbolo'. Se guarda el fingerprint del contenido y el recall lo re-deriva del disco: si cambió, la observación se devuelve MARCADA como posiblemente rancia. Sirve para notas de estado ('X está pendiente', 'Y funciona así') que se vencen cuando el código se mueve. PREFERÍ EL SÍMBOLO: un archivo grande cambia todo el tiempo por motivos ajenos a la nota y la marca se vuelve ruido, mientras que el símbolo cambia cuando cambia lo que la nota describe (y aguanta que se le desplacen las líneas). PARA UN MÉTODO, USÁ LA FORMA CALIFICADA 'archivo.go#Tipo.Metodo' — es la MISMA clave que devuelve musubi_code_graph (sin el prefijo 'method:'), y es la que distingue métodos homónimos: 'archivo.go#Close' a secas cubre TODOS los Close del archivo, así que la marca salta por cambios que la nota no describe. La COBERTURA no es pareja y conviene saberlo antes de anclar: en Go se extraen consts, funcs, métodos, tipos y vars, con el calificador de método; en TS/JS/Python se extraen sólo las clases y las funciones de nivel superior —no los métodos de una clase, ni interface/type/enum, ni una función asignada a una const, ni `async def`—; y en cualquier otro lenguaje NO se extrae ninguno, así que anclar a un símbolo ahí siempre da error. Para esos casos anclá al ARCHIVO, que sí funciona en todos. Máximo 10; anclar a una ruta o un símbolo inexistente es error.",
							Items:       &Property{Type: "string"},
						},
					},
					Required: []string{"topic_key", "content"},
				},
			},
			handler: s.countingSaveCtx(s.toolSaveObservation),
			// lockSelf: el handler embebe (llamada de red) ANTES de tocar la base y acota su
			// propio tramo con withWriteLock. Medido con el embebedor colgado, bajo el candado
			// del despacho esta tool congelaba el servidor entero 8,006 s.
			lock: lockSelf,
		},
		{
			Tool: Tool{
				Name:        "musubi_recall",
				Description: "Recall por PRESUPUESTO de tokens (model-free). Devuelve los GISTS más útiles para la consulta que entren en token_budget, rankeados por relevancia + recencia + frecuencia + importancia. Para traer el contenido completo de un item, usá musubi_memory_expand con su id. Es la forma eficiente de recuperar memoria. Corrige tipeos de una letra antes de buscar y lo dice en `correcciones` ([{tipeado, buscado}]).",
				InputSchema: InputSchema{
					Type: "object",
					Properties: map[string]Property{
						"query":          {Type: "string", Description: "Texto de la consulta"},
						"token_budget":   {Type: "number", Description: "Cuántos tokens de GISTS traer; acota la selección, no el payload final. used_tokens informa el costo real y puede superarlo. Opcional; default de la config."},
						"rerank":         {Type: "boolean", Description: "Somete el tope del ranking al juez de pertinencia (un LLM) SÓLO en esta consulta. Medido 2026-08-10 contra la memoria real: pone lo correcto primero (+114 % en el primer resultado) y CUESTA ~8,5 s. Usalo cuando una persona está esperando la respuesta; no en sondeos ni en bucles. Ausente = decide la config del servidor; false lo apaga aunque el servidor esté en turbo. Cuando el juez corre, la respuesta trae `reranked: true` y los items del tope vienen SIN `score`: el orden pasa a ser del juez, y re-ordenar por el puntaje model-free deshace su trabajo."},
						"modified_files": {Type: "array", Description: "Opcional. Archivos que toca la tarea; si uno casa el glob de una skill, el decididor no gasta el motor.", Items: &Property{Type: "string", Description: "ruta de archivo"}},
						"phase":          {Type: "string", Description: "Opcional. Fase declarada (ej. 'phase:implementing'); si casa el alcance de una skill, no gasta el motor."},
						"task":           {Type: "string", Description: "Opcional. Tarea declarada (ej. 'task:audit'). Igual que phase."},
					},
					Required: []string{"query"},
				},
			},
			ro:      roLeeConEscrituraIncidental,
			handler: s.toolRecall,
			// El juez read-time (rerankIfEnabled) llama al motor por red desde adentro de este
			// handler. Con el candado del despacho tomado, una sola llamada lenta deja al servidor
			// sin atender a nadie hasta 120 s. El handler acota su propia sección crítica.
			lock: lockSelf,
		},
		{
			Tool: Tool{
				Name:        "musubi_ask",
				Description: "Cognición A-DEMANDA (3er pilar, OPT-IN): responde una pregunta en lenguaje natural SINTETIZANDO la memoria relevante y citando los ids que la respaldan (RAG). A diferencia de musubi_recall (gists crudos, model-free, siempre disponible), acá un LLM redacta la respuesta — tolera latencia, invocala cuando querés una respuesta razonada, no en cada búsqueda. Requiere cognition.provider configurado; si no, usá musubi_recall. Como musubi_recall, busca la memoria con los tipeos de la pregunta corregidos y lo dice en `correcciones`; al LLM le llega la pregunta como vino.",
				InputSchema: InputSchema{
					Type: "object",
					Properties: map[string]Property{
						"question":     {Type: "string", Description: "La pregunta a responder con la memoria del proyecto"},
						"token_budget": {Type: "number", Description: "Techo de tokens de memoria a recuperar como contexto (opcional)"},
					},
					Required: []string{"question"},
				},
			},
			handler: s.toolAsk,
			// Mismo motivo que musubi_recall: la síntesis llama al motor por red. Medido en el
			// central, un ask real tardó 25 s con el candado exclusivo tomado.
			//
			// NO se marca readOnly aunque no escriba al libro mayor: eso cambiaría la AUTORIZACIÓN
			// (un principal reader podría gastar la suscripción del motor), que es otro eje y otro
			// spec. Acá sólo se corrige la concurrencia.
			lock: lockSelf,
		},
		{
			Tool: Tool{
				Name:        "musubi_memory_expand",
				Description: "Hidrata el contenido completo de observaciones por id (hidratación perezosa tras un musubi_recall). Solo traé lo que realmente necesitás para ahorrar tokens. Si la observación es una ficha destilada del acervo trae `salio_de` (sus fuentes crudas); si es material ingerido trae `destilado_en` (las fichas que salieron de él). Expandir esos ids baja o sube un nivel.",
				InputSchema: InputSchema{
					Type: "object",
					Properties: map[string]Property{
						"ids": {
							Type:        "array",
							Description: "Lista de ids de observaciones a expandir",
							Items:       &Property{Type: "string", Description: "id de observación"},
						},
						"max_tokens": {Type: "integer", Description: "Techo opcional de tokens a hidratar; recorta para no desbordar el contexto (0 = sin límite)"},
					},
					Required: []string{"ids"},
				},
			},
			ro:      roLeeConEscrituraIncidental,
			handler: s.toolMemoryExpand,
		},
		{
			Tool: Tool{
				Name:        "musubi_maintain",
				Description: "DISPARADOR: corré esto DESPUÉS de una carga masiva —un ingest grande, una importación, una tanda de capturas— sin esperar al ciclo automático de 24 h. Ése es el único momento en que el ciclo automático llega tarde: la consolidación es lo que evita que el recall se llene de casi-duplicados justo cuando acabás de meter mucho. Fuera de ese caso no hace falta invocarla. Auto-mantenimiento de la memoria (model-free): fusiona observaciones casi-duplicadas y archiva las memorias frías de baja saliencia para mantener el recall filoso. Throttled: si el último mantenimiento fue hace poco devuelve un no-op (skipped) en vez de re-correr el ciclo (consolidación + VACUUM). Pasá force=true para ignorar el throttle. Devuelve un resumen.",
				InputSchema: InputSchema{
					Type: "object",
					Properties: map[string]Property{
						"force": {Type: "boolean", Description: "Si es true, corre el ciclo aunque el throttle indique que no toca todavía."},
					},
				},
			},
			handler: s.toolMaintain,
		},
		{
			Tool: Tool{
				Name:        "musubi_save_fact",
				Description: "Guarda un HECHO estructurado como tripleta (subject, predicate, object) en el grafo de conocimiento. Las entidades se deduplican por nombre. Recuperar hechos cuesta muchísimos menos tokens que recuperar prosa: registrá hechos atómicos (ej. 'auth' 'usa' 'JWT'). El grafo es BI-TEMPORAL: para un predicado FUNCIONAL (single-valued: trabaja_en, estado_actual, vive_en…) guardar un nuevo objeto INVALIDA automáticamente el anterior (model-free, por cardinalidad) en vez de acumular contradicciones; el hecho viejo no se borra, se cierra su ventana (consultable con recall_facts as_of). Re-afirmar un hecho invalidado lo revive.",
				InputSchema: InputSchema{
					Type: "object",
					Properties: map[string]Property{
						"subject":    {Type: "string", Description: "Entidad sujeto (ej. 'auth')"},
						"predicate":  {Type: "string", Description: "Relación (ej. 'usa', 'depende_de')"},
						"object":     {Type: "string", Description: "Entidad objeto (ej. 'JWT')"},
						"valid_from": {Type: "string", Description: "Opcional: marca ISO desde la cual el hecho es verdad (ej. '2026-01-15'). Ausente/ inválido → ahora. No se infieren fechas de texto libre."},
					},
					Required: []string{"subject", "predicate", "object"},
				},
			},
			handler: s.countingSaveCtx(s.toolSaveFact),
			// DESPERTADA (2026-09-25). Estuvo dormida por cero invocaciones, pero es la ÚNICA salida
			// de la cuarentena de hechos: musubi_propose_facts le dice al agente que corrobore con
			// ésta. Dormida, lo propuesto no tenía salida (en el central, los 1.377 hechos del
			// extractor nocturno tenían 0 corroborados, medido 2026-09-25). Lo que el agente DEDUCE
			// va a propose_facts; ésta es para corroborar.
		},
		{
			Tool: Tool{
				Name:        "musubi_propose_facts",
				Description: "PROPONE hechos (tripletas) que VOS (el agente-LLM) extrajiste, al grafo, en CUARENTENA: entran con procedencia 'llm-extract:*', NO son autoritativos, NO aparecen en recall_facts por default y NO invalidan nada. Es cognición 'caller-borrowed': Musubi no llama a ningún LLM, vos aportás las tripletas. Para volver autoritativa una propuesta, corroborála con musubi_save_fact (el mismo triple); para revisarlas, usá recall_facts con include_proposed=true.",
				InputSchema: InputSchema{
					Type: "object",
					Properties: map[string]Property{
						"facts": {Type: "array", Description: "Lote de tripletas propuestas (al menos una). Cada ítem es un objeto {subject, predicate, object, valid_from?} con los mismos significados que musubi_save_fact.", Items: &Property{Type: "object", Description: "tripleta {subject, predicate, object, valid_from?}"}},
						"model": {Type: "string", Description: "Opcional: id del modelo que extrajo las tripletas, para la procedencia (ej. 'claude-opus-4-8'). Vacío → 'caller'."},
					},
					Required: []string{"facts"},
				},
			},
			handler: s.countingSaveCtx(s.toolProposeFacts),
		},
		{
			Tool: Tool{
				Name:        "musubi_cognition_stats",
				Description: "Contadores del pilar de Cognición: hits/misses del caché y su tasa de acierto, cuántas veces actuó el portero de privacidad y qué TIPOS de secreto tapó (nunca los valores), escaladas del router de flota y qué circuitos están abiertos. Read-only: leer no resetea nada. Con la cognición apagada devuelve enabled=false, que es un estado normal y no un error. Sirve para responder con datos si el caché rinde, si el portero actúa seguido o nunca, y qué motor de la flota se está cayendo.",
				InputSchema: InputSchema{Type: "object", Properties: map[string]Property{}},
			},
			handler:  noCtx(s.toolCognitionStats),
			readOnly: true,
		},
		{
			Tool: Tool{
				Name:        "musubi_tool_usage",
				Description: "Qué herramientas de Musubi se usan DE VERDAD: invocaciones, errores, rechazos, latencia media y p95 por tool, en una ventana de días. Sale del ledger persistente, así que sobrevive a los reinicios (a diferencia de los contadores de /metrics, que se resetean y ni siquiera existen en modo stdio). Read-only. Sirve para decidir con datos qué maquinaria gana su lugar y cuál nadie invoca — y para ver dónde se va la latencia.",
				InputSchema: InputSchema{
					Type: "object",
					Properties: map[string]Property{
						"days": {Type: "number", Description: "Ventana en días hacia atrás (default 30)."},
					},
				},
			},
			handler:  s.toolToolUsage,
			readOnly: true,
		},
		{
			Tool: Tool{
				Name:        "musubi_readiness",
				Description: "Qué tan lista está ESTA instalación, medido por lo que HIZO y no por lo que alguien declara. Cinco dimensiones, todas sacadas de datos que el cerebro ya registra: si lo invocan de verdad (ledger de uso), si esas invocaciones salen bien (errores y rechazos), si hay memoria viva y se la mantiene, si las contradicciones detectadas se arbitran o sólo se acumulan, y si el código está indexado. LA REGLA QUE LO HACE ÚTIL: una señal NO OBSERVADA puntúa CERO y no se saltea — no medir no puede subir el puntaje, que es como un indicador se convierte en una medalla. Cada dimensión devuelve la EVIDENCIA cruda con la que se calculó, y dice por qué puntuó cero cuando no hay dato: los umbrales son convenciones discutibles, los números no. Read-only y acotada al proyecto de la credencial. Sirve para responder «¿esto ya sirve?» con datos, y para comparar proyectos dentro del cerebro central.",
				InputSchema: InputSchema{
					Type: "object",
					Properties: map[string]Property{
						"days": {Type: "number", Description: "Ventana en días para las dimensiones que salen del ledger (default 30)."},
					},
				},
			},
			handler:  s.toolReadiness,
			readOnly: true,
		},
		{
			Tool: Tool{
				Name:        "musubi_skill_usage",
				Description: "Qué pasó con cada skill del arsenal cuando se activó: cuántas veces matcheó, por qué evidencia (alcance declarado, glob real o comodín '*'), cuántas veces viajó su cuerpo y cuántas se lo pidieron por nombre. Marca tres patrones —muerta, candidata a retiro, candidata a alcance declarado— pero no retira ni apaga nada. No recibe parámetros. Read-only. OJO: mide activación y pedido; si una skill SIRVIÓ no se puede medir sin juicio, y esta tool no lo finge.",
				InputSchema: InputSchema{
					Type:       "object",
					Properties: map[string]Property{},
				},
			},
			handler:  s.toolSkillUsage,
			readOnly: true,
		},
		{
			Tool: Tool{
				Name:        "musubi_propose_observation",
				Description: "PROPONE una observación al libro mayor en CUARENTENA. Usala para TODO contenido generado por un LLM — incluida una respuesta de musubi_ask que quieras conservar. Entra con procedencia 'llm:<modelo>', NO aparece en ningún recall, NO se puede promover a 'shared' y NO viaja al cerebro central. Para volverla visible hay que corroborarla con musubi_corroborate, que CONSERVA el sello de procedencia. Si el contenido lo decidió una persona o lo derivó código sin modelo, no uses esta tool: usá musubi_save_observation.",
				InputSchema: InputSchema{
					Type: "object",
					Properties: map[string]Property{
						"topic_key":  {Type: "string", Description: "Clave de agrupación temática, igual que en musubi_save_observation (ej. architecture/auth)."},
						"content":    {Type: "string", Description: "El contenido propuesto."},
						"model":      {Type: "string", Description: "Opcional: id del modelo que generó el contenido, para la procedencia (ej. 'claude-opus-4-8'). Vacío → 'caller'."},
						"confidence": {Type: "number", Description: "Opcional (default 0.5): cuánta confianza le tenés, en [0,1]. Fuera de rango se RECHAZA, no se recorta. Mandá 0 explícito si no le creés nada."},
						"mem_type":   {Type: "string", Description: "Opcional: 'semantic' | 'episodic' | 'procedural', igual que en musubi_save_observation."},
					},
					Required: []string{"topic_key", "content"},
				},
			},
			handler: s.countingSaveCtx(s.toolProposeObservation),
		},
		{
			Tool: Tool{
				Name:        "musubi_corroborate",
				Description: "Saca de CUARENTENA una observación propuesta con musubi_propose_observation, y la vuelve visible al recall. Es la única salida: nada sale de cuarentena solo, ni por antigüedad ni por accesos. CONSERVA el sello de procedencia — corroborar no convierte una inferencia de un LLM en una nota humana, sólo la hace visible. OJO: no es lo mismo que promover a 'shared', que es otro eje (local → shared, o sea si viaja al cerebro central).",
				InputSchema: InputSchema{
					Type: "object",
					Properties: map[string]Property{
						"id": {Type: "string", Description: "ID de la observación en cuarentena (el que devolvió musubi_propose_observation)."},
					},
					Required: []string{"id"},
				},
			},
			handler: s.countingSaveCtx(s.toolCorroborate),
		},
		{
			Tool: Tool{
				Name:        "musubi_discard_proposal",
				Description: "DESCARTA una observación en CUARENTENA (propuesta con musubi_propose_observation) que no merece salir: la reemplaza otra propuesta más nueva del mismo tema (pasá superseded_by con su id), repite una nota visible, o es falsa y nunca fue cierta. Queda ARCHIVADA, invisible al recall y con su sello, y la purga la borra después de su gracia. Sólo actúa sobre una propuesta viva en cuarentena: una nota visible no se descarta por acá. Es el veredicto opuesto a musubi_corroborate.",
				InputSchema: InputSchema{
					Type: "object",
					Properties: map[string]Property{
						"id":            {Type: "string", Description: "ID de la propuesta en cuarentena."},
						"superseded_by": {Type: "string", Description: "Opcional: el id de la observación que la reemplaza (p. ej. el estado más nuevo del mismo tema)."},
					},
					Required: []string{"id"},
				},
			},
			handler: s.countingSaveCtx(s.toolDiscardProposal),
		},
		{
			Tool: Tool{
				Name:        "musubi_recall_facts",
				Description: "Recupera HECHOS del grafo alrededor de una entidad. Devuelve tripletas compactas (no prosa), ideal para reconstruir contexto con muy pocos tokens. Por defecto devuelve sólo la VERDAD ACTUAL (los hechos invalidados por cardinalidad quedan fuera); pasá as_of para una consulta point-in-time. rank elige el ranking: por defecto BFS hasta max_hops; rank='pagerank' hace recall ASOCIATIVO (Personalized PageRank) que prioriza los hechos más relevantes multi-hop a la entidad.",
				InputSchema: InputSchema{
					Type: "object",
					Properties: map[string]Property{
						"entity":           {Type: "string", Description: "Entidad desde la que recorrer el grafo"},
						"max_hops":         {Type: "number", Description: "Profundidad del recorrido BFS (opcional; usa el default de la config). Ignorado con rank='pagerank'."},
						"as_of":            {Type: "string", Description: "Opcional: marca ISO para consulta point-in-time (devuelve los hechos válidos en ese instante). Inválido → verdad actual."},
						"rank":             {Type: "string", Description: "Opcional: '' o 'bfs' (default, recorrido en anchura) | 'pagerank' (recall asociativo: rankea por relevancia multi-hop a la entidad). Compone con as_of (PageRank point-in-time)."},
						"to":               {Type: "string", Description: "Opcional: si se indica, devuelve el CAMINO más corto (cadena de hechos) entre entity y esta entidad ('¿cómo se conectan?') en vez de la vecindad. Compone con as_of (camino point-in-time)."},
						"include_proposed": {Type: "boolean", Description: "Opcional (default false): incluye las aristas PROPUESTAS por un LLM ('llm-extract:*'), que por default están en cuarentena. Para revisar propuestas antes de corroborarlas con musubi_save_fact."},
					},
					Required: []string{"entity"},
				},
			},
			handler:  s.toolRecallFacts,
			readOnly: true,
		},
		{
			Tool: Tool{
				Name:        "musubi_entity_context",
				Description: "Ensambla TODO el contexto de una entidad en una sola consulta barata en tokens: sus HECHOS del grafo + los GISTS de las observaciones (prosa) que la mencionan. Es el puente grafo<->prosa; para el contenido completo de una observación usá musubi_memory_expand.",
				InputSchema: InputSchema{
					Type: "object",
					Properties: map[string]Property{
						"entity":   {Type: "string", Description: "Entidad cuyo contexto se quiere reconstruir"},
						"max_hops": {Type: "number", Description: "Profundidad del grafo (opcional; usa el default de la config)"},
					},
					Required: []string{"entity"},
				},
			},
			handler:  s.toolEntityContext,
			readOnly: true,
		},
		{
			Tool: Tool{
				Name:        "musubi_search_semantic",
				Description: "Busca observaciones por similitud semántica. Recibe TEXTO; el servidor genera el embedding. Requiere un proveedor de embeddings configurado. Devuelve gists (titulares) por id; hidratá el contenido completo con musubi_recall o musubi_memory_expand.",
				InputSchema: InputSchema{
					Type: "object",
					Properties: map[string]Property{
						"query": {Type: "string", Description: "Texto de consulta a buscar semánticamente"},
						"limit": {Type: "number", Description: "Número máximo de resultados (por defecto 5)"},
					},
					Required: []string{"query"},
				},
			},
			handler:  s.toolSearchSemantic,
			readOnly: true,
			// lockSelf: el handler embebe la consulta (llamada de red, techo 30 s) y acota su
			// lectura con withReadLock. `readOnly` tomaba el candado COMPARTIDO, que deja pasar
			// otros lectores pero bloquea a todo escritor — y la captura de memoria escribe.
			lock: lockSelf,
		},
		{
			Tool: Tool{
				Name:        "musubi_search_keyword",
				Description: "Busca observaciones por texto completo (FTS5 de SQLite). Funciona siempre, sin necesidad de embeddings. Devuelve gists (titulares) por id; hidratá el contenido completo con musubi_recall o musubi_memory_expand.",
				InputSchema: InputSchema{
					Type: "object",
					Properties: map[string]Property{
						"query_text": {Type: "string", Description: "Texto o palabras clave a buscar"},
						"limit":      {Type: "number", Description: "Número máximo de resultados (por defecto 5)"},
					},
					Required: []string{"query_text"},
				},
			},
			handler:  s.toolSearchKeyword,
			readOnly: true,
		},
		{
			Tool: Tool{
				Name:        "musubi_log_error",
				Description: "Registra un error de compilación o testeo capturado para el bucle de telemetría.",
				InputSchema: InputSchema{
					Type: "object",
					Properties: map[string]Property{
						"file_path":       {Type: "string", Description: "Ruta del archivo que causó el error"},
						"error_message":   {Type: "string", Description: "Detalle completo del compilador o linter"},
						"suggested_patch": {Type: "string", Description: "Parche correctivo sugerido (opcional)"},
					},
					Required: []string{"file_path", "error_message"},
				},
			},
			handler: s.toolLogError,
			// DESPERTADA (2026-09-25). Estuvo dormida por cero invocaciones, pero la fase VERIFY de
			// SDD le pide al agente registrar los fallos con esta tool: dormida, esa instrucción era
			// un callejón que el agente no podía recorrer.
		},
		{
			Tool: Tool{
				Name:        "musubi_resolve_telemetry",
				Description: "Marca un log de telemetría como resuelto una vez corregido el error.",
				InputSchema: InputSchema{
					Type: "object",
					Properties: map[string]Property{
						"id": {Type: "number", Description: "ID del log de telemetría a marcar como resuelto"},
					},
					Required: []string{"id"},
				},
			},
			handler: s.toolResolveTelemetry,
			// lockSelf: el handler tiene la red EN EL MEDIO (resolver el log → embeber el par
			// error→fix → guardar la observación), así que acota dos tramos con withWriteLock y
			// deja el embed afuera. Ver el comentario del handler: partir el candado es seguro acá
			// porque las dos escrituras tocan filas independientes.
			lock: lockSelf,
			// DESPERTADA junto con musubi_log_error (2026-09-25): dormía por arrastre, y el aviso de
			// «errores conocidos» del precheck le dice al agente que resuelva con ésta.
		},
		{
			Tool: Tool{
				Name:        "musubi_resolve_skills",
				Description: "Resuelve las skills activas para lo que estás por hacer, junto con la telemetría sin resolver. Se puede preguntar por ARCHIVOS (skills atadas a un tipo de archivo) y/o declarando la FASE o la FORMA de la tarea (skills que se activan por el momento del trabajo, no por el archivo: planificar, revisar, auditar, orquestar). Al menos uno de los tres es obligatorio.",
				InputSchema: InputSchema{
					Type: "object",
					Properties: map[string]Property{
						"modified_files": {
							Type:        "array",
							Description: "Listado de archivos que van a ser modificados o leídos",
							Items:       &Property{Type: "string", Description: "Ruta o nombre del archivo"},
						},
						"phase": {
							Type:        "string",
							Description: "Fase del trabajo, declarada por vos: 'phase:planning' (antes de tocar nada), 'phase:implementing' (escribiendo el cambio) o 'phase:reviewing' (cerrándolo)",
						},
						"task": {
							Type:        "string",
							Description: "Forma de la tarea, declarada por vos: 'task:audit' (auditar un codebase o un área) o 'task:orchestration' (tarea grande y paralelizable)",
						},
						"detail": {
							Type:        "string",
							Description: "Cuánto cuerpo traer. 'auto' (default): el cuerpo viaja sólo con las skills que matchearon por un glob real o por el alcance que declaraste; las que entraron sólo por su comodín '*' llegan con nombre, descripción y 'cuando'. 'full': todos los cuerpos. 'summary': ninguno. Para pedir un cuerpo omitido usá musubi_list_skills con query:\"<nombre>\"",
						},
					},
				},
			},
			handler: s.toolResolveSkills,
			// DORMIDA (2026-08-14). Cero invocaciones en 90 días en los DOS ledgers, y la causa no es
			// que no sirva: el harness ya resuelve skills por su cuenta. `musubi setup` escribe la
			// misma skill en `.musubi/skills/*.yaml` Y en `.claude/skills/*/SKILL.md`, y Claude Code
			// lee la segunda de forma nativa y la ofrece por trigger. Esta tool es el camino paralelo
			// al que el agente ya no necesita llegar. Sigue despachable si alguien la nombra.
			dormant: true,
		},
		{
			Tool: Tool{
				Name:        "musubi_detect_stack",
				Description: "Detecta el stack/ecosistema del proyecto actual (lenguajes y frameworks) inspeccionando archivos de manifiesto. No recibe parámetros. Devuelve JSON para que el agente investigue mejores prácticas oficiales y luego guarde skills con musubi_save_skill.",
				InputSchema: InputSchema{
					Type:       "object",
					Properties: map[string]Property{},
				},
			},
			handler:  noCtx(s.toolDetectStack),
			readOnly: true,
			// DORMIDA (2026-08-14). Cero invocaciones en 90 días, y tiene un duplicado que SÍ corre
			// solo: el hook de `SessionStart` ejecuta `musubi detect --hook-mode`, que detecta el
			// stack e inyecta el resultado al arrancar la sesión. Pedirlo otra vez por tool es
			// repetir un trabajo que ya está hecho antes del primer turno.
			dormant: true,
		},
		{
			Tool: Tool{
				Name:        "musubi_save_skill",
				Description: "Guarda una skill generada como {name}.yaml en .musubi/skills/ y crea el sentinel para no re-generar. IMPORTANTE: usar solo después de confirmar las reglas con el usuario. Por defecto NO sobrescribe skills existentes (pasa overwrite=true para forzar).",
				InputSchema: InputSchema{
					Type: "object",
					Properties: map[string]Property{
						"name":           {Type: "string", Description: "Nombre slug de la skill (solo letras minúsculas, números y guiones)"},
						"description":    {Type: "string", Description: "Descripción breve de la skill (opcional)"},
						"triggers":       {Type: "array", Description: "Globs que activan la skill (ej. '*.go')", Items: &Property{Type: "string"}},
						"capabilities":   {Type: "array", Description: "Herramientas requeridas en PATH (opcional)", Items: &Property{Type: "string"}},
						"rules":          {Type: "string", Description: "Reglas de la skill en texto plano (mínimo 20 caracteres)"},
						"always_because": {Type: "string", Description: "Sólo si un trigger es '*': POR QUÉ la skill aplica siempre (ej. 'se activa por tipo de tarea, no por archivo'). Sin esto, un '*' no se puede promover al arsenal compartido."},
						"overwrite":      {Type: "boolean", Description: "Si es true, sobrescribe una skill existente (por defecto false)"},
					},
					Required: []string{"name", "triggers", "rules"},
				},
			},
			handler: noCtx(s.toolSaveSkill),
		},
		{
			Tool: Tool{
				Name:        "musubi_search_skills",
				Description: "Busca skills aplicables al proyecto actual desde el catálogo remoto. Filtra por ecosistema, dependencias, triggers y capabilities, y EXCLUYE las skills que el usuario ya rechazó (aprende de musubi_log_skill_decision). Devuelve candidatos con evidencia de aplicabilidad.",
				InputSchema: InputSchema{
					Type: "object",
					Properties: map[string]Property{
						"query": {Type: "string", Description: "Texto libre para filtrar candidatos por nombre o descripción (opcional)"},
						"stack": {Type: "string", Description: "Filtrar por ecosistema específico (ej. 'Go', 'Node.js') (opcional)"},
						"limit": {Type: "number", Description: "Cantidad máxima de resultados (usa MaxCandidates de la config por defecto)"},
					},
				},
			},
			handler:  s.toolSearchSkills,
			readOnly: true,
		},
		{
			Tool: Tool{
				Name:        "musubi_discover_skills",
				Description: "Descubre Agent Skills (SKILL.md) de la comunidad, filtradas por el stack del proyecto. Si no se pasa 'query', la deriva del stack detectado. Lee un catálogo curado y estático por default (cero rate limit) y cae a la API del marketplace en vivo si el catálogo no está disponible. Devuelve candidatos con su 'githubUrl' para que el usuario los REVISE e instale: Musubi NO instala ni ejecuta nada (contenido no confiable). Opt-in (sourcing.marketplace_enabled); degrada con gracia si está deshabilitado o la red cae.",
				InputSchema: InputSchema{
					Type: "object",
					Properties: map[string]Property{
						"query": {Type: "string", Description: "Texto de búsqueda (opcional; por defecto se deriva del stack del proyecto)"},
						"limit": {Type: "number", Description: "Cantidad máxima de resultados (1-100, por defecto 20)"},
					},
				},
			},
			handler:  noCtx(s.toolDiscoverSkills),
			readOnly: true,
			// DORMIDA (2026-08-14). Cero invocaciones en 90 días. Ya era opt-in
			// (`sourcing.marketplace_enabled`), o sea que en la mayoría de las instalaciones ni
			// siquiera responde — y aun así se cobraba su esquema en cada tools/list. La superficie
			// que descubre skills de afuera es la solapa Comunidad del cuerpo, y ésa llama a
			// `musubi_search_skills`, que queda expuesta.
			dormant: true,
		},
		{
			Tool: Tool{
				Name:        "musubi_list_skills",
				Description: "Lista skills guardadas. Con source=local (default) las de este proyecto (.musubi/skills/); con source=central el ARSENAL del cerebro, marcando cada una con installed:true|false; con source=all las locales más las del arsenal que falten. Es el paso previo a musubi_install_skill, que exige el nombre exacto. Distinta de musubi_search_skills, que puntúa un catálogo REMOTO para recomendar. Devuelve un array (vacío si no hay ninguna); una skill con YAML inválido se saltea sin tumbar el resto.",
				InputSchema: InputSchema{
					Type: "object",
					Properties: map[string]Property{
						"query":  {Type: "string", Description: "Filtra por subcadena en nombre o descripción, sin distinguir mayúsculas (opcional)"},
						"limit":  {Type: "number", Description: "Máximo de resultados; ausente o ≤ 0 devuelve todas (opcional)"},
						"source": {Type: "string", Description: "De dónde listar: 'local' (default, el disco de este proyecto), 'central' (el arsenal) o 'all' (ambas, sin duplicar lo ya instalado). 'central' y 'all' requieren sync.central_url configurado y fallan explícitamente si no lo está"},
					},
				},
			},
			handler:  s.toolListSkills,
			readOnly: true,
			// LA RED VA AFUERA DEL CANDADO DEL DESPACHO. Con source=central o source=all este handler
			// le pide el catálogo al cerebro por HTTP (`ListArsenal`), y lo hacía con el candado del
			// despacho tomado: el servidor entero esperando a que conteste el central.
			//
			// ES LA ÚNICA DE LAS SIETE QUE DECLARA `readOnly`, o sea la única que sostenía el
			// COMPARTIDO y no el exclusivo. No la salva: un escritor que espera bloquea también a los
			// lectores NUEVOS, así que el servidor se frena igual — sólo que un instante después.
			//
			// `readOnly` NO SE TOCA. Gobierna la AUTORIZACIÓN —un principal reader puede llamarla— y
			// eso no cambia acá; `lock` pisa el default sólo para la concurrencia.
			//
			// La sección crítica es una sola y es de lectura: `LoadSkills` lee el disco, y hasta ahora
			// el RLock del despacho la excluía de los escritores. `writeSkillFile` —quien escribe esos
			// mismos .yaml— toma el exclusivo, así que esa exclusión hay que conservarla a mano con
			// withReadLock. Lo mide TestListarElArsenalNoCongelaElServidor.
			lock: lockSelf,
		},
		{
			Tool: Tool{
				Name:        "musubi_promote_skill",
				Description: "Sube una skill LOCAL al arsenal del cerebro central, para que quede disponible al arrancar cualquier otro proyecto. Explícita a propósito: nada sube solo, la curaduría es del dueño. Requiere sync.central_url configurado.",
				InputSchema: InputSchema{
					Type: "object",
					Properties: map[string]Property{
						"name":      {Type: "string", Description: "Slug de la skill local a promover"},
						"overwrite": {Type: "boolean", Description: "Reemplaza la del arsenal si ya existe (default false)"},
					},
					Required: []string{"name"},
				},
			},
			handler: noCtx(s.toolPromoteSkill),
			// LA RED VA AFUERA DEL CANDADO DEL DESPACHO. Este handler lee las skills del DISCO y
			// empuja la elegida al central por HTTP: no toca la base, así que no necesita acotar
			// ninguna sección crítica con withReadLock/withWriteLock — le alcanza con que el
			// despachador NO le tome el candado.
			//
			// Sin esto tomaba el EXCLUSIVO (es la única de las siete que no declara `readOnly`),
			// así que el servidor entero quedaba sin atender a nadie durante el POST al central,
			// hasta el timeout de sync. Lo mide TestPromoverUnaSkillNoCongelaElServidor.
			lock: lockSelf,
		},
		{
			Tool: Tool{
				Name:        "musubi_install_skill",
				Description: "Baja una skill del arsenal del cerebro central y la escribe en este proyecto, marcada como adoptada. Pasa por el mismo gate de calidad y la misma guarda de rutas que musubi_save_skill. Requiere sync.central_url configurado.",
				InputSchema: InputSchema{
					Type: "object",
					Properties: map[string]Property{
						"name":      {Type: "string", Description: "Slug exacto de la skill en el arsenal"},
						"overwrite": {Type: "boolean", Description: "Reemplaza la local si ya existe (default false)"},
					},
					Required: []string{"name"},
				},
			},
			handler: noCtx(s.toolInstallSkill),
			// LA RED VA AFUERA DEL CANDADO DEL DESPACHO. Este handler baja la skill del central por
			// HTTP (`FetchSkill`) y recién después escribe: el fetch no puede sostener el candado.
			//
			// Y lo que sostenía era el EXCLUSIVO: no declara `readOnly`, así que el despacho tomaba
			// Lock y no RLock. El servidor entero quedaba serializado hasta el timeout de sync.
			//
			// A DIFERENCIA DE promote_skill, ÉSTA SÍ TOCA LA BASE —`writeSkillFile` estampa el
			// fingerprint del stack con `SetMeta`— así que no alcanza con declarar la clase: el
			// handler acota su propia sección crítica con withWriteLock, y mete adentro el chequeo de
			// existencia junto con la escritura. Lo mide TestInstalarUnaSkillNoCongelaElServidor.
			lock: lockSelf,
		},
		{
			Tool: Tool{
				Name:        "musubi_log_skill_decision",
				Description: "Registra una decisión de skill (aceptada o rechazada) en el log persistente de SQLite. Útil para auditar qué skills se adoptaron y por qué.",
				InputSchema: InputSchema{
					Type: "object",
					Properties: map[string]Property{
						"skill_id": {Type: "string", Description: "Identificador slug de la skill (ej. 'go-gin')"},
						"name":     {Type: "string", Description: "Nombre legible de la skill (opcional si se provee skill_id)"},
						"decision": {Type: "string", Description: "Decisión tomada: 'accepted' o 'rejected'"},
						"reason":   {Type: "string", Description: "Justificación de la decisión (opcional)"},
					},
					Required: []string{"skill_id", "decision"},
				},
			},
			handler: s.toolLogSkillDecision,
		},
		{
			Tool: Tool{
				Name:        "musubi_conflicts",
				Description: "Lista las relaciones semánticas entre observaciones que esperan tu veredicto (status pending). Úsalo para revisar posibles contradicciones y luego resolvé con musubi_judge. SIN ARGUMENTOS devuelve la cola COMPLETA, que en una memoria grande son centenas de relaciones: si sólo querés el número para un panel, pedí count_only=true — medido en el cerebro central, la lista entera pesa 77 KB, y bajarla para leer un contador es el desperdicio más caro de esta tool. `count` es SIEMPRE el total que matchea los filtros aunque `limit` recorte la lista, y si se recortó viene `truncated:true`. OJO CON min_confidence: en una relación PENDIENTE la confianza es max(léxico, coseno), y el coseno entre documentos SIN relación ya llega a 0,88 — así que un umbral alto NO trae «las contradicciones más seguras» sino las más PARECIDAS. Sirve para acotar el payload, no como ranking de gravedad. Desde la v27 cada relación trae las DOS señales por separado (`lex` y `cosine`), y `min_lex` filtra por la léxica sola, que es la que significa algo estable. Las relaciones detectadas ANTES de la v27 no tienen el desglose: vienen sin esos campos, que es «no se sabe» y no «cero».",
				InputSchema: InputSchema{
					Type: "object",
					Properties: map[string]Property{
						"count_only":     {Type: "boolean", Description: "true = devolvé sólo el conteo, sin las relaciones. Para paneles que muestran un número."},
						"limit":          {Type: "number", Description: "Tope de relaciones devueltas (0 = sin tope). NO afecta a `count`, que sigue siendo el total."},
						"min_confidence": {Type: "number", Description: "Descarta las de confianza menor, entre 0 y 1. Acota el payload; no es un ranking de gravedad (ver la descripción de la tool). Para TRIAR usá min_lex."},
						"min_lex":        {Type: "number", Description: "Filtra por el SOLAPE LÉXICO solo (0 a 1): comparten trigramas. Es la señal estable y el filtro que sirve para triar, a diferencia de min_confidence. Descarta las relaciones detectadas antes de la v27, que no guardan el desglose — no se puede afirmar que superan un umbral que nadie midió."},
						"order":          {Type: "string", Description: "recent (default, más nuevas primero) | confidence (mayor confianza primero) | oldest (FIFO, la pendiente más vieja primero). SI VAS A DRENAR LA COLA CON UN `limit`, USÁ oldest: los otros dos órdenes son ESTABLES, así que pedir siempre las primeras N devuelve siempre las mismas N y el fondo de la cola queda inalcanzable por construcción. Cuando eso pasa, la respuesta te lo avisa con `oldest_pending_at` y `tail_hint`."},
					},
				},
			},
			handler:  s.toolConflicts,
			readOnly: true,
		},
		{
			Tool: Tool{
				Name:        "musubi_judge",
				Description: "Emite el veredicto de una relación entre dos observaciones (resolución de conflictos model-free). relation ∈ {related, compatible, scoped, conflicts_with, supersedes, not_conflict}. Si es 'supersedes', la observación target queda oculta del recall.",
				InputSchema: InputSchema{
					Type: "object",
					Properties: map[string]Property{
						"relation_id": {Type: "string", Description: "ID de la relación a juzgar (de musubi_conflicts o de la respuesta de save)"},
						"relation":    {Type: "string", Description: "Veredicto: related | compatible | scoped | conflicts_with | supersedes | not_conflict"},
						"reason":      {Type: "string", Description: "Justificación breve (opcional)"},
					},
					Required: []string{"relation_id", "relation"},
				},
			},
			handler: s.toolJudge,
		},
		{
			Tool: Tool{
				Name:        "musubi_doctor",
				Description: "Diagnostica y repara la base de memoria (integridad SQLite, índice FTS, digests, relaciones huérfanas, esquema). Sin args: diagnóstico completo. Con 'deep: false': pulso de salud barato, sin las pasadas caras. Con 'check': corre ese check. Con 'repair: true' y 'check': repara (mode plan|dry-run|apply; default dry-run). 'apply' hace un backup previo.",
				InputSchema: InputSchema{
					Type: "object",
					Properties: map[string]Property{
						"check":  {Type: "string", Description: "Código del check (ej. fts_consistency, missing_digests, orphan_relations). Opcional."},
						"repair": {Type: "boolean", Description: "Si es true, repara el check indicado (requiere 'check')."},
						"mode":   {Type: "string", Description: "Modo de reparación: plan | dry-run | apply (default dry-run)."},
						"deep":   {Type: "boolean", Description: "false = pulso rápido: saltea db_integrity, fts_consistency y stale_gists (las tres pasadas caras, ~675 ms). Ausente o true = diagnóstico completo. Usá false para sondeos periódicos; true cuando el resultado se va a creer."},
					},
				},
			},
			handler: s.toolDoctor,
		},
		{
			Tool: Tool{
				Name:        "musubi_phase",
				Description: "Pipeline por fases del loop dirigido (model-free): Musubi secuencia la tarea por fases (explore→plan→code→verify) y te recuerda la fase actual en cada turno. action ∈ {status, start, advance, set, clear}. 'start' requiere 'task'; 'set' requiere 'phase'. Llamá action=advance al terminar cada fase.",
				InputSchema: InputSchema{
					Type: "object",
					Properties: map[string]Property{
						"action": {Type: "string", Description: "status | start | advance | set | clear (default status)"},
						"task":   {Type: "string", Description: "Nombre de la tarea (requerido para start)"},
						"phase":  {Type: "string", Description: "Fase destino dentro de la secuencia (requerido para set)"},
					},
				},
			},
			handler: noCtx(s.toolPhase),
		},
		{
			Tool: Tool{
				Name:        "musubi_work",
				Description: "Pizarra compartida para orquestar SUB-AGENTES en paralelo (model-free). Protocolo: 1) el principal descompone y postea unidades con action=plan; 2) lanza N sub-agentes (tool Agent; nombrá en el prompt de cada uno las tools de Musubi, que les llegan diferidas); cada uno hace action=claim (toma una unidad atómicamente con un LEASE), la ejecuta y action=complete con su result; 3) el principal monitorea con action=status y consolida al estar todas done. El claim devuelve la unidad + fencing_token; el sub-agente DEBE renovar con action=heartbeat (id, agent, fencing_token) o la unidad se recicla al vencer el lease (at-least-once: el trabajo debe ser idempotente). action=savings estima los tokens ahorrados por delegar. CONTRACT-NET (cuando los agentes difieren en aptitud): action=bid (id, agent, bid=score MAYOR es mejor, note opcional) → el principal ve action=bids y adjudica con action=award (id) al mejor; el ganador queda claimed (con lease/fencing). AUTONOMÍA DECLARADA: cada unidad lleva su techo en `autonomy` (L1 = sólo reporta · L2 = arregla pero el cierre necesita la firma de OTRO · L3 = desatendido; ausente ⇒ L3, el comportamiento de siempre) y al cerrar el agente declara `effect` (report = no cambié nada | apply = cambié algo; ausente ⇒ apply). Cerrar con effect=apply exige L3, o L2 con una firma VIGENTE puesta por action=approve (id, reviewer ≠ dueño) sobre ESE intento: si a la unidad le vence el lease y la retoma otro, la firma se invalida sola y el trabajo nuevo no cierra amparado por la revisión del viejo. Cerrar como failed nunca se frena. action ∈ {plan, claim, heartbeat, complete, approve, status, savings, clear, bid, award, bids}.",
				InputSchema: InputSchema{
					Type: "object",
					Properties: map[string]Property{
						"action":        {Type: "string", Description: "plan | claim | heartbeat | complete | approve | status | savings | clear | bid | award | bids"},
						"batch":         {Type: "string", Description: "ID del batch (plan: opcional, se genera; claim/status/clear: el batch objetivo; claim vacío toma de cualquiera)"},
						"units":         {Type: "array", Description: "Para plan: lista de unidades [{title, spec, autonomy}] a postear. `autonomy` (L1|L2|L3) es el techo de lo que el sub-agente puede hacer solo; ausente ⇒ L3", Items: &Property{Type: "object", Description: "unidad de trabajo {title, spec, autonomy}"}},
						"agent":         {Type: "string", Description: "Para claim/heartbeat/complete: etiqueta del sub-agente (dueño del lease)"},
						"id":            {Type: "string", Description: "Para heartbeat/complete/approve/bid/award/bids: ID de la unidad"},
						"result":        {Type: "string", Description: "Para complete: resultado/resumen producido por el sub-agente"},
						"status":        {Type: "string", Description: "Para complete: done | failed (default done)"},
						"effect":        {Type: "string", Description: "Para complete: qué HIZO el agente — report (no cambié nada: diagnóstico, hallazgos) | apply (cambié algo). Ausente ⇒ apply, que es fail-closed: quien no declara se trata como quien tocó. Una unidad L1 rechaza apply; una L2 lo exige firmado"},
						"reviewer":      {Type: "string", Description: "Para approve: quién firma la revisión. NO puede ser el dueño de la unidad — el que hace no puede ser el que aprueba"},
						"fencing_token": {Type: "number", Description: "Para heartbeat/complete: el fencing_token que devolvió el claim/award (defiende contra un agente expropiado que revive)"},
						"bid":           {Type: "number", Description: "Para bid: score de la oferta del agente (MAYOR = mejor aptitud/confianza para la unidad)"},
						"note":          {Type: "string", Description: "Para bid: nota opcional que justifica la oferta"},
					},
				},
			},
			handler: noCtx(s.toolWork),
			// status, bids y savings sólo leen la pizarra: la cabina (reader read=all) puede verla.
			accionesDeLectura: []string{"status", "bids", "savings"},
		},
		{
			Tool: Tool{
				Name:        "musubi_debate",
				Description: "Debate multi-agente (Society of Minds), andamiaje EJECUTABLE y DETERMINISTA model-free: Musubi NO razona — estructura las rondas, PERSISTE las posturas atribuidas y CUENTA los votos; los sub-agentes (LLM) producen posturas, críticas y votos. Protocolo: 1) action=open (topic, rounds, quorum opcional) → debate_id; 2) lanzás N sub-agentes (tool Agent; nombrá en el prompt de cada uno las tools de Musubi, que les llegan diferidas); cada uno postea con action=post (id, agent, stance); 3) action=advance (id) cierra la ronda y devuelve las posturas previas ('previous_postures') que pasás como material de CRÍTICA a la ronda siguiente; repetís post→advance hasta agotar rondas; 4) cada agente action=vote (id, agent, choice); 5) action=tally (id) recuenta DETERMINISTA: gana el choice con máximo ESTRICTO que alcance el quórum → cierra con ese winner; empate/bajo quórum/sin votos ⇒ no_consensus (sigue open: advance+re-votar, o deferí a musubi_judge). action=status (id) da el estado completo. El juicio SEMÁNTICO se queda en el LLM. MODEL Y EVIDENCE SON OBLIGATORIOS en post y vote. `model`: qué modelo produjo la postura o el voto —dos jueces del MISMO modelo no son dos opiniones, y sin esta columna la frase «esto lo revisaron tres modelos distintos» es inverificable a posteriori—. ⚠️ NO lo codifiques dentro de `agent` (seguridad@sonnet): `agent` es la clave ÚNICA de las dos tablas, así que un lente que cambia de modelo entre rondas deja de ser el mismo votante y su voto se SUMA en vez de reemplazar, inflando el total en silencio. `evidence` ∈ {deterministica (corrió las comprobaciones y tiene la salida), inferida (leyó y razonó, sin ejecutar), ninguna (no pudo comprobar nada — es una respuesta válida)}. En open, `gated_choice` opcional: el choice que NO puede ganar sin al menos un voto con evidencia deterministica. Con gated_choice=<tu veredicto aprobatorio>, un panel que opinó sin correr nada no cierra y el tally devuelve gated=true. Rechazar NUNCA lleva compuerta —un panel que no pudo verificar nada tiene que poder rechazar igual— y UN solo voto deterministico la desarma, sin reemplazar al quórum. Sin gated_choice, el comportamiento es el de siempre. Límite honesto: la clase de evidencia es una DECLARACION, no una prueba; detecta al panel que no verificó, no al que miente. action ∈ {open, post, advance, vote, tally, status}.",
				InputSchema: InputSchema{
					Type: "object",
					Properties: map[string]Property{
						"action":       {Type: "string", Description: "open | post | advance | vote | tally | status"},
						"id":           {Type: "string", Description: "Para post/advance/vote/tally/status: ID del debate (lo devuelve open)"},
						"topic":        {Type: "string", Description: "Para open: la pregunta/tema del debate"},
						"rounds":       {Type: "number", Description: "Para open: tope de rondas de debate (>=1)"},
						"quorum":       {Type: "number", Description: "Para open (opcional): mínimo de votos que el ganador debe alcanzar (0 = sin piso, gana la mayoría estricta)"},
						"agent":        {Type: "string", Description: "Para post/vote: etiqueta del sub-agente participante"},
						"stance":       {Type: "string", Description: "Para post: la postura/argumento del agente en la ronda actual (puede criticar las posturas previas)"},
						"choice":       {Type: "string", Description: "Para vote: la opción por la que vota el agente (una etiqueta consensuada, ej. el nombre de una postura ganadora)"},
						"model":        {Type: "string", Description: "Para post/vote (OBLIGATORIO): el modelo que produjo la postura o el voto. No lo metas dentro de 'agent'"},
						"evidence":     {Type: "string", Description: "Para post/vote (OBLIGATORIO): deterministica | inferida | ninguna"},
						"gated_choice": {Type: "string", Description: "Para open (opcional): el choice que no puede ganar sin al menos un voto con evidencia deterministica"},
					},
				},
			},
			handler: noCtx(s.toolDebate),
			// DESPERTADA (2026-09-25). Estuvo dormida con sus tres tablas en cero, pero la skill
			// adversarial-review que Musubi instala la llama cinco veces y el gate de revisión la
			// nombra: dormida, la revisión se cortaba justo en el paso que la cierra. Con Claude Code
			// las tools llegan diferidas, así que despertarla cuesta el nombre, no los ~575 tokens.
		},
		{
			Tool: Tool{
				Name:        "musubi_workflow",
				Description: "Motor de orquestación DAG model-free: Musubi NO ejecuta los steps — define el grafo, persiste el run en SQLite (resumible entre sesiones) y devuelve qué steps están ready; VOS ejecutás y reportás. Loop: action=start (run_id + `workflow` id de .musubi/workflows/<id>.yaml, o `definition` YAML inline) → ready; ejecutás y action=complete (run_id, step, result[, status done|failed, idempotency_key]) → nuevos ready; action=next reconsulta; action=status estado completo; action=resume retoma en otra sesión. Un step queda ready cuando sus `needs` están done/skipped; puede llevar `when` (gate condicional, se salta si es falsa) y `repeat_while`+`max_iterations` (loop). Features avanzadas activadas por el YAML del step, que la RESPUESTA te va guiando cuando el run se pausa: SAGA (`compensate` → action=rollback devuelve el plan LIFO; reportás cada undo con action=compensated); HITL (`await` pausa el run en waiting_input → action=provide con input y status); verificación Reflexion (`verify`: complete deja el step en `verifying` hasta action=verify con verdict pass|fail — fail reabre para reintentar hasta max_iterations; el candidato queda CONGELADO: no podés re-completar un step en `verifying`, y con `verify_target` (globs de archivos, soporta `**`) Musubi deriva la identidad del DISCO al congelar y la RE-DERIVA al emitir el veredicto — si los archivos cambiaron, tu pass no se aplica y el gate se reabre, porque revisaste otra cosa); auditoría con action=journal (traza append-only) y action=otel (export OTLP). Si un step failed bloquea todo progreso, el run pasa a `failed`; action=abort lo cierra a `aborted` (ambos aún compensables con rollback). action=validate valida sin correr; action=list lista runs. action ∈ {start, next, complete, status, resume, validate, list, journal, otel, rollback, abort, compensated, provide, verify}. Las respuestas incrementales omiten `definition` (inmutable tras start); usá status/resume para el snapshot completo.",
				InputSchema: InputSchema{
					Type: "object",
					Properties: map[string]Property{
						"action":          {Type: "string", Description: "start | next | complete | status | resume | validate | list | journal | otel | rollback | abort | compensated | provide | verify"},
						"workflow":        {Type: "string", Description: "Para start: id del workflow en .musubi/workflows/<id>.yaml"},
						"definition":      {Type: "string", Description: "Para start: definición YAML inline (alternativa a 'workflow')"},
						"run_id":          {Type: "string", Description: "Identificador del run (lo elegís vos; persiste y permite resume)"},
						"step":            {Type: "string", Description: "Para complete: id del step que terminaste"},
						"result":          {Type: "string", Description: "Para complete: resultado/resumen del step"},
						"status":          {Type: "string", Description: "Para complete: done | failed (default done)"},
						"idempotency_key": {Type: "string", Description: "Para complete (opcional): clave de idempotencia; reintentar con la misma clave es un no-op seguro"},
						"input":           {Type: "string", Description: "Para provide (HITL): la decisión/dato del humano que resuelve el gate en espera"},
						"verdict":         {Type: "string", Description: "Para verify: pass (la verificación pasó → done) | fail (falló → reflexión + reintento). La reflexión va en 'result'"},
						"target_digest":   {Type: "string", Description: "Para verify (opcional): digest del candidato que verificaste, tal como vino en el step_verifying del journal. Ata el veredicto a ESOS bytes: si el candidato cambió, el veredicto se rechaza en vez de dar por bueno algo que nadie revisó"},
					},
				},
			},
			handler: noCtx(s.toolWorkflow),
			// DORMIDA, y es la tool MÁS CARA del catálogo: 3.582 caracteres (~995 tokens), el 6,3 %
			// de tools/list, con cero invocaciones. OJO al falso positivo: la tabla workflow_runs
			// tiene 68 filas, pero todas son 'sdd-*' y las crea musubi_sdd (8 llamadas), no esta.
			dormant: true,
		},
		{
			Tool: Tool{
				Name:        "musubi_tokens",
				Description: "Ledger de tokens (model-free): cuántos tokens inyectó Musubi en el contexto, por superficie (arranque, por turno, PreToolUse, hidratación). Devuelve total, desglose ordenado por gasto, y —si hay presupuesto— restante, % usado y estado (ok | watch | over). action ∈ {status, reset}. ⚠️ MIRÁ `session_id` ANTES DE INTERPRETAR EL TOTAL: quien marca el corte de sesión son los hooks, y el camino MCP llama con session_id VACÍO. Con `session_id` vacío el total es un ACUMULADO DE POR VIDA del proceso —en un servidor always-on como el cerebro central el ledger no rota nunca— y NO se compara contra el techo: ahí un `pct_used` de miles por ciento y un `status: over` permanente son lo esperado, no una alarma. El techo además es BLANDO: no recorta nada, así que `over` NUNCA es una orden de achicar el contexto. El ledger lleva UNA CUENTA POR SESIÓN: el reporte es de la sesión escrita más recientemente, que con varias terminales abiertas puede no ser la tuya — `sesiones` lista todas con su `session_id`, su total, su orden y la hora de su última escritura (la que escribió recién es la tuya). `reset` pone en cero UNA sola sesión: la de `session_id`; sin él, sólo si hay una única sesión — con más de una SE NIEGA y lista las sesiones, porque «la última que escribió» suele ser otra terminal.",
				InputSchema: InputSchema{
					Type: "object",
					Properties: map[string]Property{
						"action":     {Type: "string", Description: "status | reset (default status)"},
						"session_id": {Type: "string", Description: "Sesión a reportar o a poner en cero. Opcional para status (sin ella, la escrita más recientemente); obligatoria para reset cuando hay más de una sesión. Los ids están en `sesiones`."},
					},
				},
			},
			handler: noCtx(s.toolTokens),
		},
		{
			Tool: Tool{
				Name:        "musubi_save_code",
				Description: "Memoria de CÓDIGO: guardá un gist (titular) + símbolos clave de un archivo que acabás de leer, para no tener que re-leerlo entero después (el mayor costo en tokens de una sesión es re-leer archivos). Musubi calcula un fingerprint del contenido para saber si el gist sigue fresco. Llamala tras leer un archivo grande. Requiere path y gist; symbols opcional. Aparte, el índice del grafo mantiene SOLO un gist automático de cada .go de producción con comentario de cabecera (lleva la marca '[auto · cabecera] '): el tuyo nunca lo pisa, y la marca se le saca a lo que mandes.",
				InputSchema: InputSchema{
					Type: "object",
					Properties: map[string]Property{
						"path":    {Type: "string", Description: "Ruta del archivo, relativa a la raíz del proyecto (una absoluta sirve si cae DENTRO del proyecto; apuntar a otro árbol se rechaza)"},
						"gist":    {Type: "string", Description: "Resumen corto de qué hace el archivo"},
						"symbols": {Type: "string", Description: "Símbolos clave y sus líneas, p.ej. 'Load() L10; parse() L42' (opcional, para lecturas dirigidas luego)"},
					},
					Required: []string{"path", "gist"},
				},
			},
			handler: s.countingSaveCtx(s.toolSaveCode),
		},
		{
			Tool: Tool{
				Name:        "musubi_recall_code",
				Description: "Recuerda el gist + símbolos de un archivo ya leído (memoria de código), para evitar re-leerlo. Llamala ANTES de leer un archivo grande. Mirá `freshness`, que tiene TRES estados y no dos: 'fresh' = el archivo no cambió, usá el gist; 'stale' = cambió, conviene re-leerlo; 'unknown' = nadie pudo mirarlo — el gist puede seguir sirviendo, pero nadie lo verificó. El cerebro CENTRAL, que no tiene el archivo, lo juzga contra el grafo que el proyecto publicó; da 'unknown' si el archivo no tiene nodo ahí. `freshness_ref` dice contra qué se juzgó: 'llamador', 'disco' o 'grafo'. El booleano `fresh` se conserva por compatibilidad y sólo es true con identidad verificada, así que por sí solo no distingue 'stale' de 'unknown'. `origen` dice quién lo escribió: 'agente' (musubi_save_code) o 'cabecera' (el índice lo sacó del comentario de cabecera y lo mantiene solo). Un gist de agente se conserva aunque esté rancio, y si el servidor tiene el archivo, `cabecera` trae al lado lo que la cabecera dice HOY.",
				InputSchema: InputSchema{
					Type: "object",
					Properties: map[string]Property{
						"path":        {Type: "string", Description: "Ruta del archivo a recordar"},
						"fingerprint": {Type: "string", Description: "Opcional: sha256 en hex del contenido ACTUAL del archivo. Sirve para que un servidor que no ve tu disco (el cerebro central) pueda igual decirte si el gist está fresco, en vez de responder 'unknown'. Es para llamadores PROGRAMÁTICOS (hooks, puentes, otro daemon) que ya tienen el contenido en la mano: si sos un agente y tendrías que leer el archivo para hashearlo, no lo mandes — leer el archivo es justo lo que esta tool viene a evitar."},
					},
					Required: []string{"path"},
				},
			},
			ro:      roLeeConEscrituraIncidental,
			handler: s.toolRecallCode,
		},
		{
			Tool: Tool{
				Name:        "musubi_insights",
				Description: "Resumen de observabilidad activa (model-free): estado de la memoria (observaciones totales/activas/archivadas), hotspots de archivos con más errores no resueltos, decisiones de skills (aceptadas/rechazadas por su decisión más reciente), último mantenimiento y salud del ciclo. Sin parámetros. Útil para ver de un vistazo qué aprendió Musubi del proyecto.",
				InputSchema: InputSchema{
					Type:       "object",
					Properties: map[string]Property{},
				},
			},
			handler:  s.toolInsights,
			readOnly: true,
		},
		{
			Tool: Tool{
				Name:        "musubi_sdd",
				Description: "Flujo SDD guiado (Spec-Driven Development) sobre el motor DAG, model-free. Arma el workflow canónico de un cambio —proposal→spec→design→tasks→implement→verify→archive— sin escribir YAML y te guía fase por fase (devuelve la directiva + la plantilla en .musubi/templates/sdd/). Al cerrar una fase con action=complete persiste su CONTRATO (summary + artifacts + risks + next_recommended) en memoria bajo sdd/<change>/<phase>, que las fases siguientes recuperan con musubi_recall en vez de releer archivos. Resumible entre sesiones. Protocolo: action=start (change) → fase activa; action=complete (change, phase, summary[, artifacts, risks, next_recommended]) → siguiente fase; action=next/status reconsulta. action ∈ {start, next, complete, status}.",
				InputSchema: InputSchema{
					Type: "object",
					Properties: map[string]Property{
						"action":           {Type: "string", Description: "start | next | complete | status"},
						"change":           {Type: "string", Description: "Nombre del cambio/feature (identifica el flujo; se normaliza a slug)"},
						"phase":            {Type: "string", Description: "Para complete: fase que cerrás (proposal|spec|design|tasks|implement|verify|archive)"},
						"summary":          {Type: "string", Description: "Para complete: resumen ejecutivo del resultado de la fase (obligatorio)"},
						"artifacts":        {Type: "array", Description: "Para complete: artefactos producidos (rutas/ids)", Items: &Property{Type: "string"}},
						"risks":            {Type: "array", Description: "Para complete: riesgos detectados", Items: &Property{Type: "string"}},
						"next_recommended": {Type: "string", Description: "Para complete: siguiente paso recomendado"},
						"status":           {Type: "string", Description: "Para complete: done | failed (default done)"},
					},
				},
			},
			handler: noCtx(s.toolSDD),
			// lockSelf: el handler embebe el artefacto de la fase (llamada de red, techo 30 s).
			// El embed se calcula ANTES de tocar la base —su contenido se deriva sólo de los
			// argumentos— así que las dos escrituras siguen en UN tramo serializado y la
			// atomicidad paso↔artefacto de la auditoría #23 queda intacta.
			lock: lockSelf,
		},
		{
			Tool: Tool{
				Name:        "musubi_author_skill",
				Description: "Creación AVANZADA de skills (model-free): valida una skill contra las best-practices de Agent Skills (description disparadora en 3ª persona ≤1024 chars, name sin reservadas, triggers acotados, rules concisas con ejemplo, sin anti-patrones) y devuelve un REPORTE SCOREADO (0-100 + errores que bloquean + warnings + fixes) SIN guardar (save=false, default) para iterar; con save=true guarda SOLO si pasa el gate. Derivá las rules de FUENTES CONFIABLES (doc oficial + repos reputados: anthropics/skills, awesome-cursorrules); pasá source_url y su tier (official>curated>community). Usalo antes de musubi_save_skill.",
				InputSchema: InputSchema{
					Type: "object",
					Properties: map[string]Property{
						"name":           {Type: "string", Description: "Nombre slug de la skill (minúsculas, números y guiones; gerundio recomendado, ej. 'processing-go-files')"},
						"description":    {Type: "string", Description: "Description en TERCERA persona que dice QUÉ hace + CUÁNDO usarla (cláusula 'Use when …'); es el disparador. ≤1024 chars."},
						"triggers":       {Type: "array", Description: "Globs acotados que activan la skill (ej. '*.go'); evitá '*' (dispara siempre). Si de verdad aplica siempre, poné '*' Y declaralo en always_because.", Items: &Property{Type: "string"}},
						"capabilities":   {Type: "array", Description: "Herramientas requeridas en PATH (opcional)", Items: &Property{Type: "string"}},
						"rules":          {Type: "string", Description: "Reglas concisas y accionables, idealmente con un ejemplo (bloque de código). Derivalas de doc oficial del stack."},
						"source_url":     {Type: "string", Description: "URL de la fuente de la que derivaste la skill (para el tier de confiabilidad; opcional)"},
						"always_because": {Type: "string", Description: "Sólo si un trigger es '*': POR QUÉ la skill aplica siempre (mínimo 20 caracteres). Declararlo apaga el warning 'triggers_over_broad' y es lo único que permite promoverla al arsenal compartido."},
						"save":           {Type: "boolean", Description: "Si es true, guarda la skill si pasa el gate; si es false (default) solo devuelve el reporte de calidad"},
					},
					Required: []string{"name", "rules"},
				},
			},
			handler: noCtx(s.toolAuthorSkill),
		},
		{
			Tool: Tool{
				Name:        "musubi_detect_changes",
				Description: "DISPARADOR: ANTES de cerrar un cambio —al abrir el PR, o en la fase verify de SDD— para saber QUÉ verificar y QUÉ decisión guardada pudo quedar obsoleta. No es una tool de exploración: se invoca sobre un diff que ya existe. Inteligencia de cambios de código (model-free): corre `git diff` y, para cada archivo tocado, RE-DERIVA sus símbolos del contenido ACTUAL (go/ast para .go; escáner liviano para ts/js/py) — nunca de datos guardados, así el diff y los símbolos nunca se desalinean. Devuelve, por archivo: change_type, los símbolos afectados por los hunks, si su gist de memoria de código quedó stale (fingerprint), y qué observaciones/decisiones lo referencian. Es la forma de acotar QUÉ verificar y QUÉ decisión quedó potencialmente obsoleta tras un cambio (útil en la fase verify de SDD). Devuelve ADEMAS `revision`: cuanta revision pide el cambio, DERIVADA del cambio mismo y no del criterio de nadie — siete senales enteras (archivos, lineas, simbolos, paquetes, callers y paquetes en el radio de impacto, y si el cambio SACA codigo -un archivo borrado entero, o uno que saca mas de lo que pone: modificar una linea NO cuenta-) puntuadas por escalones 0-2 sobre un total de 13, CALIBRADOS contra los PRs reales de este repo, con su desglose para que la cuenta se pueda rehacer a mano. De ahi sale el panel del debate: minima 1 juez/1 ronda/quorum 1, estandar 3/2/2, profunda 5/2/3, critica 5/2/3 + firma humana (>=11 puntos: el recuento automatico no alcanza, una persona firma; hoy es un aviso, el bloqueo duro esta diferido). Usalo para dimensionar `musubi_debate` en vez de pedir siempre el mismo panel. OJO con `radio_ciego`: si el grafo no cubre algun archivo o simbolo de CODIGO tocado, el nivel NO puede bajar a minima y el motivo va escrito, porque un radio 0 sin cobertura no dice «no arrastra a nadie» sino «no puedo saberlo». Un README o un YAML no cuentan: no son codigo cuyo radio quedo sin medir, son archivos sin radio. Solo-lectura. ref opcional (base de comparación; default working tree vs HEAD); staged opcional (compara el índice).",
				InputSchema: InputSchema{
					Type: "object",
					Properties: map[string]Property{
						"ref":    {Type: "string", Description: "Base de comparación del diff (ej. 'HEAD~1', 'main'); opcional, default working tree vs HEAD"},
						"staged": {Type: "boolean", Description: "Si es true, compara el índice (git diff --staged); opcional"},
					},
				},
			},
			handler:  s.toolDetectChanges,
			readOnly: true,
		},
		{
			Tool: Tool{
				Name:        "musubi_promote",
				Description: "Promueve una observación LOCAL (privada del proyecto) a SHARED, marcándola como candidata a la memoria central del cerebro híbrido. Es idempotente: promover una ya compartida es un no-op exitoso. Requiere el id de la observación (el que devuelve musubi_save_observation o un recall). No sincroniza nada por sí solo: sólo cambia el scope.",
				InputSchema: InputSchema{
					Type: "object",
					Properties: map[string]Property{
						"id": {Type: "string", Description: "ID de la observación a promover a 'shared'"},
					},
					Required: []string{"id"},
				},
			},
			handler: s.countingSaveCtx(s.toolPromote),
			// DORMIDA porque el modo en que se usa Musubi la volvió innecesaria: con team_mode:true
			// —el default de los repos activos— save_observation ya escribe 'shared' de entrada
			// (1.238 de 1.371 en este repo, 230 de 230 en altura-erp). Promover a mano quedó como
			// la salida para el caso raro de una nota que nació local; sigue despachable.
			dormant: true,
		},
		{
			Tool: Tool{
				Name:        "musubi_sync_status",
				Description: "Salud del sync saliente del cerebro híbrido (F2): cuántas observaciones 'shared' están pendientes de enviar al cerebro central, cuántas ya se enviaron, cuántas quedaron en dead-letter, la antigüedad de la más vieja pendiente y el último error. Read-only, sin parámetros.",
				InputSchema: InputSchema{
					Type:       "object",
					Properties: map[string]Property{},
				},
			},
			handler:  s.toolSyncStatus,
			readOnly: true,
		},
		{
			Tool: Tool{
				Name:        "musubi_sync_requeue",
				Description: "Reintenta el envío de las observaciones que quedaron en dead-letter del sync saliente (F2): las devuelve a la cola de envío al cerebro central. Útil tras un corte del central o de la VPN. Sin parámetros; devuelve cuántas re-encoló.",
				InputSchema: InputSchema{
					Type:       "object",
					Properties: map[string]Property{},
				},
			},
			handler: noCtx(s.toolSyncRequeue),
		},
		{
			Tool: Tool{
				Name:        "musubi_sync_pull",
				Description: "Sync ENTRANTE del cerebro híbrido (C5.3): devuelve un lote de la memoria 'shared' del proyecto de la credencial (aislado por tenant) con rowid mayor a after_rowid, para que un cliente en team mode la baje e ingiera localmente y su recall la surfacee sola. Read-only. Parámetros: after_rowid (cursor, 0 = desde el principio), limit (tope del lote, default 200). Devuelve {items, next_cursor}.",
				InputSchema: InputSchema{
					Type: "object",
					Properties: map[string]Property{
						"after_rowid": {Type: "integer", Description: "cursor: solo devuelve observaciones con rowid mayor a este (0 = desde el principio)"},
						"limit":       {Type: "integer", Description: "tope de observaciones en el lote (default 200)"},
					},
				},
			},
			handler:  s.toolSyncPull,
			readOnly: true,
		},
		{
			Tool: Tool{
				Name:        "musubi_sync_pull_ab",
				Description: "Sync ENTRANTE del A/B del decididor de skills: devuelve el snapshot de la tabla decididor_ab del proyecto de la credencial (aislado por tenant), para que un cliente en team mode lo baje y lo mergee localmente. Trae el DENOMINADOR (oportunidades/exigencias), que nace sólo en el central, a la base donde se cuenta el numerador (cargadas), y así el lift se vuelve medible en la máquina. Read-only, sin parámetros, sin cursor (la tabla tiene a lo sumo dos filas por proyecto). Devuelve {rows}.",
				InputSchema: InputSchema{
					Type:       "object",
					Properties: map[string]Property{},
				},
			},
			handler:  s.toolSyncPullAB,
			readOnly: true,
		},
		{
			Tool: Tool{
				Name:        "musubi_codegraph_index",
				Description: "Indexa el GRAFO DE CÓDIGO del proyecto (Track 20): deriva del AST (model-free) los símbolos y aristas (IMPORTS/CONTAINS/CALLS) y los persiste, para consultarlos SIN leer archivos. mode='full' (default) re-deriva TODOS los paquetes: corré esto la primera vez. mode='incremental' reconcilia BARATO con el working tree — sólo re-deriva los paquetes con archivos modificados/nuevos, PODA los de archivos borrados y salta lo sin cambios (ideal tras editar unos pocos archivos). Salta .git/.musubi/vendor/testdata. Devuelve {packages, nodes, edges} (incremental agrega pruned y skipped).",
				InputSchema: InputSchema{
					Type: "object",
					Properties: map[string]Property{
						"mode": {Type: "string", Description: "'full' (default): re-deriva todo el repo. 'incremental': sólo lo cambiado desde el último índice (más barato)."},
					},
				},
			},
			handler: s.toolCodegraphIndex,
			// LA RED VA AFUERA DEL CANDADO DEL DESPACHO. Este handler empuja el grafo al central por
			// HTTP y además lanza un PROCESO (`commitDeHEAD` corre `git rev-parse`): la regla de
			// server.go no distingue entre red y subproceso, ningún candado del despacho puede cruzar
			// ninguna de las dos.
			//
			// No declara `readOnly` —indexa, o sea escribe—, así que lo que sostenía era el EXCLUSIVO:
			// el servidor entero sin atender a nadie mientras esperaba al cerebro.
			//
			// El handler acota con withWriteLock los dos tramos que tocan la base (el índice, y el
			// sello del head vía sellarHeadDelIndice). Lo mide TestIndexarElGrafoNoCongelaElServidor.
			lock: lockSelf,
		},
		{
			Tool: Tool{
				Name:        "musubi_codegraph_push",
				Description: "Federación del grafo de código (Track 20 · F6): RECIBE el grafo (nodos + aristas + gists) que un proyecto empuja tras indexar y REEMPLAZA lo de ESE proyecto en el cerebro central, scopeado por el project_id de la credencial (aislamiento por tenant: un write=own no puede plantar el grafo en otro proyecto; sólo write=any puede declarar destino). Lo llama el daemon local automáticamente tras codegraph_index; no es para uso manual. Parámetros: nodes, edges (arrays del grafo), gists (opcional; OMITIRLO deja intactos los guardados, mandarlo vacío los borra; el daemon lo omite cuando no tiene gists, así una máquina sin gists no borra los del central), project_id (opcional, sólo lo respeta write=any), head y head_at (el commit indexado y su fecha de commit: el central NO acepta un grafo de un árbol más viejo que el publicado, ni uno sin commit si el publicado lo tiene, y contesta -32006), huella (opcional: sha256 del contenido; el mismo head con otra huella se acepta con un `aviso`). Contesta lo recibido (nodes, edges, gists), lo GUARDADO (guardados) y la publicación (publicado: head, head_at, por, huella).",
				InputSchema: InputSchema{
					Type: "object",
					Properties: map[string]Property{
						"nodes":      {Type: "array", Description: "nodos del grafo de código a federar", Items: &Property{Type: "object"}},
						"edges":      {Type: "array", Description: "aristas del grafo de código a federar", Items: &Property{Type: "object"}},
						"gists":      {Type: "array", Description: "gists de archivo (memoria de código) a federar. OMITIRLO deja intactos los que ya haya en el central; mandarlo vacío los reemplaza por nada. El daemon lo omite cuando no tiene gists", Items: &Property{Type: "object"}},
						"project_id": {Type: "string", Description: "proyecto destino (opcional; sólo lo respeta una credencial write=any; un write=own usa siempre el suyo)"},
						"head":       {Type: "string", Description: "commit del árbol indexado (opcional; sin él, el push no puede pisar un grafo publicado con commit)"},
						"head_at":    {Type: "string", Description: "fecha de COMMIT de head en RFC3339 (obligatoria si va head): es lo que se compara contra lo publicado"},
						"huella":     {Type: "string", Description: "sha256 del contenido del grafo (node_key y aristas), calculado por el emisor (opcional): con el mismo head y otra huella el push se acepta con un aviso"},
					},
					Required: []string{"nodes", "edges"},
				},
			},
			handler: s.toolCodegraphPush,
		},
		{
			Tool: Tool{
				Name:        "musubi_code_graph",
				Description: "Consulta el grafo de código SIN leer archivos (Track 20). Con 'symbol' (node_key 'path#kind:name') devuelve el nodo + sus callees (a quién llama), callers (quién lo llama) e imports de su archivo. Con 'path' devuelve los símbolos que contiene el archivo + sus imports. Marca 'stale' si el archivo cambió desde que se indexó (conviene re-indexar). Salida compacta (claves, no cuerpos): la forma barata en tokens de navegar el código. Si NO encuentra lo pedido, dice POR QUÉ ('hint'): si el archivo está indexado y qué símbolos sí tiene, si existe en disco, y de qué commit es el índice ('indexed_head') — un miss en otra rama no es un grafo roto.",
				InputSchema: InputSchema{
					Type: "object",
					Properties: map[string]Property{
						"symbol": {Type: "string", Description: "node_key del símbolo, formato 'path#kind:name' (ej. 'internal/mcp/methods.go#func:toolSaveCode')"},
						"path":   {Type: "string", Description: "Ruta de un archivo (alternativa a symbol): devuelve sus símbolos e imports"},
					},
				},
			},
			handler:  s.toolCodeGraph,
			readOnly: true,
		},
		{
			Tool: Tool{
				Name:        "musubi_code_graph_viz",
				Description: "Grafo de CÓDIGO renderizable en UNA llamada (Track 20): nodos (símbolos, con key/kind/name/path/degree) + aristas (CALLS/IMPORTS/CONTAINS), scopeado al proyecto. Es la fuente para dibujar el grafo de código (a diferencia de musubi_code_graph, que es vecindad-por-símbolo). Read-only. ⚠️ EL LARGO DE LOS ARRAYS NO ES EL TOTAL: devuelve los top-N nodos por grado (default 400, parámetro `limit`) y sólo las aristas con AMBOS extremos entre ellos, así que se recortan mucho más que los nodos — con 400 de 8193 nodos pueden quedar 1149 aristas de 17661. Leé `total_nodes`/`truncated`, `total_edges`/`edges_truncated` y `total_modules` para el tamaño real.",
				InputSchema: InputSchema{
					Type: "object",
					Properties: map[string]Property{
						"limit": {Type: "number", Description: "Máximo de nodos (default 400)"},
					},
				},
			},
			handler:  s.toolCodeGraphViz,
			readOnly: true,
		},
		{
			Tool: Tool{
				Name:        "musubi_brain_graph",
				Description: "Grafo de MEMORIA renderizable en UNA llamada: neuronas (observaciones, con id/topic/domain/author/importance/heat/gist) + sinapsis (relaciones related/compatible/supersedes/conflicts_with…). Es el gemelo de memoria de musubi_code_graph_viz — la fuente para dibujar el grafo del cerebro. Read-only. ⚠️ EL LARGO DE LOS ARRAYS NO ES EL TOTAL: devuelve las top-N neuronas por saliencia (default 300, parámetro `limit`) y sólo las sinapsis con AMBOS extremos entre ellas, así que las aristas se recortan MUCHÍSIMO más que los nodos — con 300 de 3660 neuronas pueden quedar 486 sinapsis de 3620. Para saber el tamaño real leé `total_neurons`/`truncated` y `total_synapses`/`synapses_truncated`; NO concluyas de un `synapses` corto o vacío que la memoria no tiene relaciones.",
				InputSchema: InputSchema{
					Type: "object",
					Properties: map[string]Property{
						"limit": {Type: "number", Description: "Máximo de neuronas (default 300)"},
					},
				},
			},
			handler:  s.toolBrainGraph,
			readOnly: true,
		},
		{
			Tool: Tool{
				Name:        "musubi_impact",
				Description: "'¿Qué se rompe si cambio esto?' (Track 20): devuelve el cierre TRANSITIVO de callers de un símbolo (quién lo llama directa o indirectamente), recorriendo el grafo de CALLS hacia atrás (BFS acotado, model-free). Útil antes de modificar una función para dimensionar el blast radius. Requiere que el grafo esté indexado (musubi_codegraph_index).",
				InputSchema: InputSchema{
					Type: "object",
					Properties: map[string]Property{
						"symbol":    {Type: "string", Description: "node_key del símbolo a analizar ('path#kind:name')"},
						"max_depth": {Type: "number", Description: "Profundidad máxima del recorrido (opcional, default 5)"},
					},
					Required: []string{"symbol"},
				},
			},
			handler:  s.toolImpact,
			readOnly: true,
		},
		{
			Tool: Tool{
				Name:        "musubi_map",
				Description: "Panorama del proyecto desde el grafo de código (Track 20), sin leer archivos: conteo de nodos y aristas por tipo, los 'god-nodes' (símbolos con más llamadas incidentes), los entry points (funcs/métodos que nadie llama internamente: main, handlers, exports), ordenados por cuántas llamadas SALEN de cada uno —lo que separa un root de verdad de una función cuyo llamador el grafo no capturó— con 'total_entry_points' y 'entry_points_truncated' al lado, porque la lista viene recortada y la salud del índice: 'stale' (cambiaron desde el índice), 'ghosts' (están en el grafo pero ya no en disco) y 'missing' (indexables en disco y SIN UN SOLO NODO, o sea que el grafo no los vio nunca — `missing`>0 significa que cualquier respuesta de alcance está incompleta y no puede saberlo). Si alguno es >0 conviene correr musubi_codegraph_index. Requiere el grafo indexado. Con el flag opt-in 'coverage' agrega, por módulo, qué directorios de código tienen al menos una spec anclada dentro (F3-B); sin el flag la salida no cambia.",
				InputSchema: InputSchema{
					Type: "object",
					Properties: map[string]Property{
						"coverage": {Type: "boolean", Description: "Opt-in: agrega un overlay de cobertura de specs por módulo (qué directorios de código tienen al menos una spec anclada dentro, cuáles no). Sin el flag la salida es byte-idéntica a la de siempre."},
					},
				},
			},
			handler:  s.toolMap,
			readOnly: true,
		},
		{
			Tool: Tool{
				Name:        "musubi_code_context",
				Description: "El puente código↔memoria (Track 20): dado un símbolo (node_key 'path#kind:name') devuelve su ESTRUCTURA (nodo + callees/callers) Y su PORQUÉ — las decisiones/gotchas guardadas en la memoria que mencionan ese símbolo o su archivo ('explained_by', topic_keys). Es el análogo de musubi_entity_context para el código: 'qué es, a qué llama, quién lo llama, y por qué es así / qué cuidado tiene'. El weld se deriva al consultar (no hay aristas escritas a mano). Expandí el detalle con musubi_recall/memory_expand. Si el archivo del símbolo tiene gist en la memoria de código, 'file_gist' lo trae con la misma forma que musubi_recall_code (frescura, origen y cabecera al día).",
				InputSchema: InputSchema{
					Type: "object",
					Properties: map[string]Property{
						"symbol": {Type: "string", Description: "node_key del símbolo, formato 'path#kind:name' (ej. 'internal/memory/codemem.go#func:SaveCodeMemory')"},
					},
					Required: []string{"symbol"},
				},
			},
			handler:  s.toolCodeContext,
			readOnly: true,
		},
		{
			Tool: Tool{
				Name:        "musubi_whoami",
				Description: "Devuelve la IDENTIDAD del principal autenticado: nombre (persona), proyecto y capacidades (read: own|all, write: none|own|any). Read-only; cualquier principal puede llamarla (incluida la cabina write=none). La usa el cuerpo (musubi-body) para mostrar con qué identidad está conectado al cerebro de empresa. La identidad se deriva server-side del token, nunca del cliente. En stdio local (sin token) devuelve authenticated=false.",
				InputSchema: InputSchema{
					Type:       "object",
					Properties: map[string]Property{},
				},
			},
			handler:  s.toolWhoami,
			readOnly: true,
		},
		{
			Tool: Tool{
				Name:        "musubi_token_new",
				Description: "ADMIN. Da de alta un miembro del cerebro central y devuelve su token UNA SOLA vez (el registro sólo guarda su SHA-256). name identifica a la persona (clave de cuota + atribución). ALCANCE y AUTORIDAD son ejes independientes: read = own|all (ve su proyecto | ve todos) y write = none|own|any (no muta | muta sólo lo suyo | muta cualquiera declarándolo). role (reader|writer|admin, default writer) es sólo el atajo para los pares comunes; read/write declarados mandan. project es obligatorio salvo cabina (write=none). Requiere principal admin: la usa el panel de administración del cuerpo para no mintear por terminal. Surte efecto en ≤10s (recarga en caliente).",
				InputSchema: InputSchema{
					Type: "object",
					Properties: map[string]Property{
						"name":    {Type: "string", Description: "Nombre del miembro (identidad de la persona; único)"},
						"project": {Type: "string", Description: "project_id que se le atribuye (aísla su recall). Obligatorio salvo cabina (write=none)"},
						"role":    {Type: "string", Description: "Atajo: reader | writer | admin (default writer). Fija los defaults de read/write"},
						"read":    {Type: "string", Description: "Alcance de LECTURA: own | all (default: del rol). all = ve todos los proyectos"},
						"write":   {Type: "string", Description: "Autoridad de ESCRITURA: none | own | any (default: del rol)"},
					},
					Required: []string{"name"},
				},
			},
			handler: s.toolTokenNew,
		},
		{
			Tool: Tool{
				Name:        "musubi_token_list",
				Description: "ADMIN. Lista los miembros del cerebro central SIN los tokens: name, proyecto, rol y capacidades EFECTIVAS (read: own|all, write: none|own|any). Requiere principal admin. La usa el panel de administración del cuerpo para mostrar quién tiene acceso y con qué poder.",
				InputSchema: InputSchema{
					Type:       "object",
					Properties: map[string]Property{},
				},
			},
			// readOnly=false a propósito: aunque NO muta, es ADMIN-ONLY en todos sus caminos (a
			// diferencia de doctor, que deja el diagnóstico a un reader). readOnly gobierna la
			// AUTORIZACIÓN — marcarla true dejaría a un reader llegar al dispatch. El costo de correr
			// bajo Lock exclusivo es nulo: es una llamada rara de administración.
			handler: s.toolTokenList,
		},
		{
			Tool: Tool{
				Name:        "musubi_fleet_enroll",
				Description: "ADMIN. Da de alta una MÁQUINA en el plano de control y devuelve su token UNA SOLA vez (el registro sólo guarda su SHA-256). tier decide qué se le puede pedir: A = agente nativo (metrics, exec, screen) · B = por protocolo SSH/SNMP/MQTT, sin binario en el device (metrics, exec — NO screen: un router no tiene framebuffer) · C = móvil (metrics, screen — NO exec). Conceder una capacidad que el tier no sabe honrar FALLA acá, no cuando alguien la use. El proyecto sale de tu credencial, no de lo que declares (salvo write=any). IMPORTANTE: el token que devuelve sirve ÚNICAMENTE para POST /fleet/heartbeat; NO autentica en /mcp, para que comprometer una máquina de la flota no entregue la memoria del equipo.",
				InputSchema: InputSchema{
					Type: "object",
					Properties: map[string]Property{
						"name":    {Type: "string", Description: "Nombre del dispositivo (único dentro del proyecto; es la clave humana para dirigirle comandos)"},
						"tier":    {Type: "string", Description: "A|agente (nativo) · B|protocolo (SSH/SNMP/MQTT/Redfish) · C|movil"},
						"caps":    {Type: "array", Description: "Capacidades concedidas: metrics, exec, screen. Vacío = ninguna (fail-closed)"},
						"os":      {Type: "string", Description: "linux | windows | darwin | android | ios"},
						"arch":    {Type: "string", Description: "amd64 | arm64 | ..."},
						"address": {Type: "string", Description: "Dirección por la que se lo alcanza (normalmente la IP del tailnet)"},
						"tags":    {Type: "array", Description: "Etiquetas libres para agrupar (sala, cliente, criticidad)"},
						"project": {Type: "string", Description: "project_id del dispositivo. Sólo lo respeta un principal write=any; uno acotado enrola en el suyo"},
					},
					Required: []string{"name", "tier"},
				},
			},
			handler: s.toolFleetEnroll,
		},
		{
			Tool: Tool{
				Name:        "musubi_fleet_list",
				Description: "Lista la FLOTA del proyecto: qué máquinas hay, de qué tier, con qué capacidades y cuáles están en línea. `online` se DERIVA de la última señal de vida con un umbral (default 90 s = 3 latidos), no es un estado guardado: una máquina que muere de golpe no puede dejar un booleano en true. Devuelve también silencio_segundos y nunca_latio. Un principal acotado ve su proyecto; sólo read=all puede pedir el de otro.",
				InputSchema: InputSchema{
					Type: "object",
					Properties: map[string]Property{
						"project":         {Type: "string", Description: "project_id a listar. Sólo lo respeta un principal read=all"},
						"include_revoked": {Type: "boolean", Description: "Incluir las máquinas dadas de baja (default false)"},
						"umbral_segundos": {Type: "number", Description: "Cuánto silencio se tolera antes de dar una máquina por caída (default 90)"},
					},
				},
			},
			handler:  s.toolFleetList,
			readOnly: true,
		},
		{
			Tool: Tool{
				Name:        "musubi_fleet_metrics",
				Description: "Telemetría de la FLOTA: CPU, RAM (usada Y libre, que no son complementarias), procesos, disco, carga, uptime y temperatura de cada máquina, tal como reportó en su último latido. Sólo aparecen las máquinas donde TU credencial tiene concedida la capacidad `metrics` (ver la sección `fleet:` de principals.yaml): ver el inventario y ver el estado son permisos distintos. Los campos que no se pudieron medir viajan como null, NUNCA como 0 — un cero inventado es indistinguible de uno medido. `cpu_pct` es null en el primer latido de un agente (el porcentaje es una derivada y hace falta una lectura anterior). El disco trae usado Y libre porque no suman el total: el kernel reserva ~5 % para root. `mem_usada` sale de MemAvailable y `mem_libre` es MemFree: NO son complementarias y en un Linux sano difieren en varios GB, porque el page cache vive en el medio. `num_procesos` cuenta PROCESOS, no hilos. Lo que no se midió viaja como null en TODOS los campos, y las dos superficies coinciden en cuáles: `mem_libre` (ausente en Windows y macOS), `num_procesos` (ausente en macOS), `num_cpu` y `uptime_seg`, y los pares de memoria y disco, que se compuertan por SU TOTAL y no por su propio valor — `disco_libre: 0` en un disco lleno es un cero MEDIDO y sale como 0, que es justo el número por el que suena la alarma. Devuelve además cuántas máquinas quedaron fuera por permiso y cuántas aún no reportaron.",
				InputSchema: InputSchema{
					Type: "object",
					Properties: map[string]Property{
						"project": {Type: "string", Description: "project_id a consultar. Sólo lo respeta un principal read=all"},
						"device":  {Type: "string", Description: "Nombre de una máquina concreta. Vacío = todas las que puedas ver"},
					},
				},
			},
			handler:  s.toolFleetMetrics,
			readOnly: true,
		},
		{
			Tool: Tool{
				Name:        "musubi_fleet_exec",
				Description: "Ejecuta un comando en una MÁQUINA de la flota y espera el resultado. Requiere que tu credencial tenga la capacidad `exec` SOBRE ESA MÁQUINA (sección `fleet:` de principals.yaml): ser admin de la memoria NO alcanza. Se pasa un ARGV, no una cadena: [\"systemctl\",\"restart\",\"nginx\"], y si querés una shell la pedís explícita con [\"sh\",\"-c\",\"...\"] — así el comando registrado en la bitácora es exactamente el comando corrido. TODO pedido queda auditado desde ANTES de ejecutarse, con quién lo pidió. El comando vence si el agente no lo levanta en 15 min (no se ejecuta una semana después), tiene timeout obligatorio, y su salida se acota a 64 KiB con marca de truncado. exit_code viaja null mientras no haya terminado: 'todavía no' y 'terminó con 0' son cosas distintas.",
				InputSchema: InputSchema{
					Type: "object",
					Properties: map[string]Property{
						"device":      {Type: "string", Description: "Nombre de la máquina"},
						"argv":        {Type: "array", Description: "El comando como lista: [\"ls\",\"-la\",\"/tmp\"]. NO una cadena"},
						"timeout_seg": {Type: "number", Description: "Segundos antes de matar el comando (default 30, máximo 600)"},
						"project":     {Type: "string", Description: "project_id. Sólo lo respeta un principal read=all"},
						"no_wait":     {Type: "boolean", Description: "Encolar y volver sin esperar el resultado"},
					},
					Required: []string{"device", "argv"},
				},
			},
			handler: s.toolFleetExec,
			// LA RED VA AFUERA DEL CANDADO DEL DESPACHO, Y ACÁ SON DOS ESPERAS, NO UNA.
			//
			// Sin declarar nada, el despacho le daba el candado EXCLUSIVO (no declara `readOnly`) y
			// lo sostenía sobre TODO el handler. Eso son dos cuelgues distintos, con dos techos
			// distintos, y sólo uno de los dos es una llamada de red:
			//
			//	Tier B  `EjecutarPorSSH` hace `cmd.Run()` —espera de verdad— hasta
			//	        ComandoTimeoutMax, que son DIEZ MINUTOS con el servidor entero serializado.
			//	Tier A  `esperarComando` relee la bitácora cada 250 ms hasta `esperaMaxExec` (45 s).
			//	        NO es red: es un bucle contra la propia base, y por eso la guarda estructural
			//	        —que busca salidas del paquete fleet— no podía verlo. Congela igual.
			//
			// EL CANDADO DEL LATIDO Y DEL RESULTADO VA DENTRO DE `correrPorSSH` y no acá, porque esa
			// función tiene DOS llamadores: esta tool y el barrido de políticas (politicas.go:373,
			// auto-heal por temporizador). Puesto en el handler, el camino automático escribiría sin
			// candado y nadie lo notaría — el mismo agujero que `sondearUno` tenía con su segundo
			// llamador. Es seguro porque ninguno de los dos llega con dispatchMu tomado:
			// scheduler_flota.go:273 lo dice por escrito y el censo del paquete lo confirma.
			//
			// LO QUE NO SE TOCÓ, A PROPÓSITO: `encolarAvisoDeAcceso` (methods_pantalla.go) lo
			// comparten exec, shell, pantalla y el barrido. Shell y pantalla NO declaran `lockSelf`,
			// así que entran ahí CON el exclusivo del despacho ya tomado; meterle el candado adentro
			// sería un deadlock en producción para esas dos. El candado va en los llamadores que no
			// lo tienen, y ésta es deliberadamente una guarda en N-1 de N caminos.
			//
			// Lo miden TestEjecutarEnUnTierBNoCongelaElServidor (la red) y
			// TestEsperarElResultadoNoCongelaElServidor (el bucle).
			lock: lockSelf,
		},
		{
			Tool: Tool{
				Name:        "musubi_fleet_shell",
				Description: "Abre una SHELL INTERACTIVA (pty) en una máquina de la flota y devuelve cómo hablarle. Requiere la capacidad `shell` SOBRE ESA MÁQUINA, que es una capacidad APARTE de `exec` y NO se deriva de ella: quien obtiene un prompt corre lo que quiera, así que gatearla con `exec` volvería decoración la allowlist de comandos. Hoy funciona en Tier B (por SSH). La sesión tiene DOS techos que aplica el cerebro: vida máxima (2 h) e inactividad (15 min), y una sola sesión viva por persona y máquina. Queda auditada desde ANTES de conectar: quién, dónde, cuándo y por cuánto. El CONTENIDO no se graba. El session_id NO es un token: cada request del stream exige tu bearer y se re-autoriza, así que revocarte corta el prompt abierto. ⚠ LA SHELL CORRE COMO EL USUARIO QUE EJECUTA EL AGENTE (Tier A) O COMO EL USUARIO SSH (Tier B): si el agente corre como un servicio de systemd, es una shell de root. Conceder `shell` sobre una máquina es conceder ese usuario, entero. EL CONSENTIMIENTO SÍ SE CONSULTA desde A75 (2026-09-03): una máquina en `prohibido` no abre el prompt, y en `avisa` se le notifica a quien la está usando. Y si la máquina está marcada con musubi_fleet_require_approval, la sesión exige CUATRO OJOS: un segundo principal, con `shell` sobre esa misma máquina y distinto de vos, tiene que aprobarla con musubi_fleet_approve. El primer intento devuelve un id de solicitud y NO abre nada; nadie recibe una notificación, así que avisale vos a quien pueda aprobarla.",
				InputSchema: InputSchema{
					Type: "object",
					Properties: map[string]Property{
						"device":   {Type: "string", Description: "Nombre de la máquina"},
						"project":  {Type: "string", Description: "project_id. Sólo lo respeta un principal read=all"},
						"motivo":   {Type: "string", Description: "Para qué necesitás la sesión. SÓLO se usa si la máquina exige cuatro ojos: es lo único que va a leer quien apruebe, y sin esto decide a ciegas"},
						"filas":    {Type: "number", Description: "Alto de la terminal (default 24). Se fija al abrir y no se redimensiona"},
						"columnas": {Type: "number", Description: "Ancho de la terminal (default 80)"},
					},
					Required: []string{"device"},
				},
			},
			handler: s.toolFleetShell,
		},
		{
			Tool: Tool{
				Name:        "musubi_fleet_file_get",
				Description: "Pide BAJAR un archivo de la CARPETA DE ENTREGA de una máquina de la flota (Linux /var/lib/musubi/entrega, Windows C:\\ProgramData\\Musubi\\entrega). Sólo de esa carpeta: `name` es un NOMBRE, nunca una ruta. Tope 100 MB. Requiere `files:get` en la máquina Y en tu credencial (dos candados; MANDAR es otro permiso, `files:put`). Sigue la regla de consentimiento de la consola: `prohibido` rechaza, `avisa` le avisa a quien usa la máquina, `pide` le pregunta y espera el sí. Una máquina con cuatro ojos se rechaza (todavía no hay aprobación de archivos). Devuelve un transfer_id; cuando quede `terminado`, se descarga por GET /fleet/files/download?id=<id> con tu mismo bearer. Para MANDAR un archivo: PUT /fleet/files/send?device=<nombre>&name=<nombre> con el archivo como cuerpo.",
				InputSchema: InputSchema{
					Type: "object",
					Properties: map[string]Property{
						"device":  {Type: "string", Description: "Nombre de la máquina"},
						"project": {Type: "string", Description: "project_id. Sólo lo respeta un principal read=all"},
						"name":    {Type: "string", Description: "Nombre del archivo dentro de la carpeta de entrega (sin carpetas)"},
					},
					Required: []string{"device", "name"},
				},
			},
			handler: s.toolFleetFileGet,
		},
		{
			Tool: Tool{
				Name:        "musubi_fleet_files",
				Description: "La BITÁCORA de archivos de una máquina: qué se le mandó y qué se bajó, quién, cuándo, cuánto pesa, su sha256 y cómo terminó. Cada fila la ve quien tiene la capacidad de su sentido (`files:put` o `files:get`) o `audit`. Una bajada terminada trae `descarga`, la ruta para llevársela (sólo con `files:get`). El vencimiento se deriva al leer.",
				InputSchema: InputSchema{
					Type: "object",
					Properties: map[string]Property{
						"device":  {Type: "string", Description: "Nombre de la máquina"},
						"project": {Type: "string", Description: "project_id. Sólo lo respeta un principal read=all"},
						"limite":  {Type: "number", Description: "Cuántas devolver (default 20, máximo 200)"},
					},
					Required: []string{"device"},
				},
			},
			handler: s.toolFleetFiles,
			// readOnly: SELECT sobre device_files; el vencimiento se deriva y no escribe nada.
			readOnly: true,
		},
		{
			Tool: Tool{
				Name:        "musubi_fleet_shell_log",
				Description: "La BITÁCORA de sesiones de shell interactiva: quién tuvo un prompt, en qué máquina, cuándo y por cuánto tiempo. Sólo muestra las máquinas sobre las que tenés `shell`. Registra QUE hubo acceso, nunca QUÉ se tecleó: grabar el contenido de una terminal ajena es una decisión legal que nadie tomó. El estado se DERIVA al leer, así que una sesión que venció aparece como vencida aunque nadie la haya ido a marcar.",
				InputSchema: InputSchema{
					Type: "object",
					Properties: map[string]Property{
						"project": {Type: "string", Description: "project_id. Sólo lo respeta un principal read=all"},
						"device":  {Type: "string", Description: "Filtrar por una máquina, por su NOMBRE (el que muestra musubi_fleet_list), no por su id"},
						"limite":  {Type: "number", Description: "Cuántas sesiones devolver (default 20, máximo 200)"},
					},
				},
			},
			handler: s.toolFleetShellLog,
			// readOnly: es pura lectura (SELECT sobre shell_sessions; el vencimiento se DERIVA al
			// leer y no escribe nada), igual que sus hermanas musubi_fleet_log y
			// musubi_fleet_sessions. Sin esto una cabina write=none veía la bitácora de comandos y
			// no la de shells: dos mitades de la misma auditoría separadas por un olvido.
			readOnly: true,
		},
		{
			Tool: Tool{
				Name:        "musubi_fleet_log",
				Description: "La BITÁCORA de ejecución remota: quién ejecutó qué, en qué máquina, cuándo y cómo salió. Sólo muestra los comandos de máquinas sobre las que tenés `exec` — saber qué se corrió en un servidor es casi tan revelador como poder correrlo. La bitácora es PERMANENTE; la salida (stdout/stderr) caduca y se poda, porque puede traer secretos. Informa cuántas entradas quedaron ocultas por permiso.",
				InputSchema: InputSchema{
					Type: "object",
					Properties: map[string]Property{
						"project": {Type: "string", Description: "project_id. Sólo lo respeta un principal read=all"},
						"device":  {Type: "string", Description: "Filtrar por una máquina, por su NOMBRE (el que muestra musubi_fleet_list), no por su id"},
						"limite":  {Type: "number", Description: "Cuántas entradas devolver (default 20, máximo 200)"},
					},
				},
			},
			handler:  s.toolFleetLog,
			readOnly: true,
		},
		{
			Tool: Tool{
				Name:        "musubi_fleet_grants",
				Description: "QUÉ PUEDE CADA CREDENCIAL SOBRE CADA MÁQUINA: por máquina, la lista de credenciales vigentes con sus capacidades EFECTIVAS (metrics, exec, screen:view, screen, shell, audit). Sólo muestra las máquinas sobre las que tenés `audit` —saber quién puede correr comandos en un servidor es sensible por sí solo— y cuenta las demás en `ocultas` sin nombrarlas. No devuelve tokens, hashes ni prefijos: sólo el nombre de cada credencial y, si se declaró en principals.yaml (`vive_en`), en qué máquina corre quien la usa.",
				InputSchema: InputSchema{
					Type: "object",
					Properties: map[string]Property{
						"project": {Type: "string", Description: "project_id. Sólo lo respeta un principal read=all"},
					},
				},
			},
			handler:  s.toolFleetGrants,
			readOnly: true,
		},
		{
			Tool: Tool{
				Name:        "musubi_fleet_screen",
				Description: "Abre una SESIÓN DE PANTALLA sobre una máquina (RustDesk self-hosted) y devuelve la contraseña UNA SOLA VEZ. Requiere la capacidad `screen` sobre ESA máquina — que es un permiso distinto de `exec`: mirar y tocar no son lo mismo. La contraseña se acuña por sesión, dura poco (default 30 min, máximo 4 h) y viaja a la máquina dentro del comando `musubi:pantalla` de la cola: queda en la fila de ese comando SÓLO hasta que el agente lo levanta —en ese mismo instante se tapa en la base, conservando el id de sesión— y ninguna bitácora ni superficie de lectura la muestra. La tabla de sesiones no tiene dónde guardarla, ni en claro ni hasheada. El vencimiento lo aplica el AGENTE, así que la sesión se cierra aunque el cerebro se caiga. Un dispositivo de Tier B (por protocolo) nunca tiene pantalla. IMPORTANTE: el consentimiento del usuario sentado frente a la máquina lo aplica RustDesk con su propia configuración, no Musubi. ⚠ ESTA SESIÓN LE CUESTA A LA MÁQUINA SU CONTRASEÑA DE RUSTDESK: el cliente tiene UNA sola ranura de contraseña permanente y Musubi la usa de borrador. Al vencer la sesión se reemplaza por una al azar que nadie conoce —dejarla vacía abriría la máquina— así que la contraseña que haya puesto el dueño se pierde y hay que volver a ponerla a mano. Musubi NO la guarda ni la puede restituir hoy (A84). En una máquina ajena, decilo antes de abrir la sesión: desde la silla de esa persona es indistinguible de «RustDesk me cambia la contraseña solo».",
				InputSchema: InputSchema{
					Type: "object",
					Properties: map[string]Property{
						"device":  {Type: "string", Description: "Nombre de la máquina"},
						"motivo":  {Type: "string", Description: "Para qué necesitás la sesión. SÓLO se usa si la máquina exige cuatro ojos: es lo único que va a leer quien apruebe, y sin esto decide a ciegas"},
						"minutos": {Type: "number", Description: "Cuánto vale la sesión (default 30, máximo 240)"},
						"project": {Type: "string", Description: "project_id. Sólo lo respeta un principal read=all"},
					},
					Required: []string{"device"},
				},
			},
			handler: s.toolFleetScreen,
		},
		{
			Tool: Tool{
				Name:        "musubi_fleet_sessions",
				Description: "Quién estuvo ADENTRO de tus máquinas y por dónde: pantallas y shells en UNA sola lista, más nuevas primero. `modalidad` es `pantalla` o `shell` y cambia qué significa todo lo demás — una shell abierta y una pantalla abierta no son el mismo riesgo. `abierta` es DERIVADO y no el estado guardado: una sesión puede figurar `activa` habiendo vencido sin que nadie la marcara, y dibujar el estado crudo mostraría gente adentro de máquinas de las que ya salió. LA COMPUERTA ES POR MODALIDAD: las pantallas piden `screen:view` sobre esa máquina y las shells piden `shell`. No se generaliza a una sola capacidad a propósito — usar `screen` para las dos dejaría ver quién tuvo un prompt a alguien que no puede abrir uno. Devuelve cuántas quedaron fuera por permiso, sin nombrarlas. NO guarda lo que pasó adentro de la sesión: eso es contenido, y esta es la bitácora de accesos.",
				InputSchema: InputSchema{
					Type: "object",
					Properties: map[string]Property{
						"project": {Type: "string", Description: "project_id. Sólo lo respeta un principal read=all"},
						"device":  {Type: "string", Description: "Filtrar por una máquina, por su NOMBRE (el que muestra musubi_fleet_list), no por su id"},
						"limite":  {Type: "number", Description: "Cuántas devolver (default 20, máximo 200)"},
					},
				},
			},
			handler:  s.toolFleetSessions,
			readOnly: true,
		},
		{
			Tool: Tool{
				Name:        "musubi_fleet_cronologia",
				Description: "QUÉ LE PASÓ A UNA MÁQUINA en una ventana de tiempo: comandos, sesiones de pantalla y sesiones de shell CRUZADOS en una sola línea de tiempo, del más nuevo al más viejo. Es la pregunta que se hace de verdad cuando algo anda mal («¿qué le hicimos a este server el martes?») y que hoy exige llamar a tres bitácoras distintas y ordenarlas a mano. LA COMPUERTA ES POR HECHO Y NO POR LA LISTA: cada línea pide SU capacidad —`exec` los comandos, `screen:view` las pantallas, `shell` las shells—, así que dos personas distintas ven dos cronologías distintas de la misma máquina y ninguna de las dos ve de más. Un hecho que esta versión no sabe clasificar NO SE MUESTRA A NADIE y se cuenta aparte: el default es no mostrar. LAS POLÍTICAS APARECEN COMO LO QUE SON: su acción se encola en la misma bitácora que la de una persona (I16) y ahora se DISTINGUE al leer — `origen` es `persona` o `politica`, y `automatico` es el booleano que se pregunta de verdad. LOS DOS VIAJAN EN NULL CUANDO NO SE SABE, jamás como `persona`: los comandos anteriores a la migración 41 no dicen quién los originó, y dibujarlos como manuales le atribuiría a alguien cada disparo automático viejo. LO QUE ESTA LISTA NO CONTIENE VIAJA EN LA RESPUESTA (`no_visto`), y hay que leerlo antes de concluir nada: no hay serie temporal (Musubi guarda el presente; la historia la guarda Prometheus), no hay logs del host, no hay historial de salud de servicios ni de disparos de política que no encolaron comando, y no hay contenido de sesiones. Una cronología vacía significa «no pasó nada DE LO QUE YO MIRO», no «no pasó nada». Los tres contadores se leen distinto: `truncado` = hubo más adentro de la ventana (subí `limite`), `ocultos_por_permiso` = hubo más y no los podés ver (pedí la capacidad), `sin_clasificar` = hubo más y este cerebro no sabe qué son (actualizalo). Una máquina REVOCADA conserva su cronología: la revocación es el kill-switch para operar, no para auditar.",
				InputSchema: InputSchema{
					Type: "object",
					Properties: map[string]Property{
						"device":  {Type: "string", Description: "Nombre de la máquina. Obligatorio: la cronología es de UNA máquina; para la vista por plano están musubi_fleet_log y musubi_fleet_sessions"},
						"project": {Type: "string", Description: "project_id. Sólo lo respeta un principal read=all. Hace falta si el mismo nombre de máquina existe en dos proyectos que alcanzás"},
						"desde":   {Type: "string", Description: "Comienzo de la ventana, RFC3339 (ej: 2026-08-25T14:00:00Z). Con `hasta` define la ventana exacta; solo, va desde ahí hasta ahora"},
						"hasta":   {Type: "string", Description: "Fin de la ventana, RFC3339. Solo (sin `desde`), mira las 24 h anteriores a ese momento: es lo que se pide investigando hacia atrás desde el incidente"},
						"horas":   {Type: "number", Description: "Atajo para «las últimas N horas». Excluyente con `desde`/`hasta`: mandar las dos cosas es un error, no algo que se resuelva eligiendo una"},
						"limite":  {Type: "number", Description: "Cuántos hechos devolver (default 50, máximo 300). Si el tope corta algo que estaba adentro de la ventana, `truncado` viene en true"},
					},
					Required: []string{"device"},
				},
			},
			handler:  s.toolFleetCronologia,
			readOnly: true,
		},
		{
			Tool: Tool{
				Name:        "musubi_fleet_contexto",
				Description: "CRUZA lo que le pasó a una máquina con lo que el equipo SABÍA: la actividad de la ventana (comandos, pantallas, shells) junto a las notas de la memoria y los archivos de código que se tocaron en ese mismo rato. Es la pregunta que ningún panel de monitoreo puede contestar —«¿por qué esta máquina anda distinta desde el martes?»— porque ninguno tiene al lado la memoria del equipo. ES CORRELACIÓN, NO CAUSA, y la respuesta lo dice: Musubi junta los hechos y declara CÓMO enlazó cada uno; quien concluye es quien lee. Una tool que adivinara la causa mandaría a alguien a arreglar lo que no está roto. CADA HALLAZGO TRAE SU `enlace`, que es el campo que más importa: `termino` = el texto NOMBRA la máquina o uno de sus servicios (es evidencia, aunque puede ser homónimo); `ventana` = SÓLO coincide en el tiempo y en el proyecto (no es evidencia de nada por sí solo). Mezclarlos sería la mentira de esta tool. LOS TÉRMINOS SALEN DEL INVENTARIO, no del texto de los comandos: el nombre de la máquina y sus servicios, que son pocos, exactos y explicables — sacar palabras de un argv produce basura (`cmd`, `type`, `/c`) y una lista con ruido hace que se deje de mirar la herramienta. Se devuelven declarados, para que puedas juzgar si un enlace vale. LA COMPUERTA APLICA A LOS TÉRMINOS: la lista de servicios de una máquina exige `metrics`, así que sin esa capacidad los términos de servicio no se arman y la respuesta marca `servicios_ocultos: true` en vez de devolver una lista corta que se leería como «esta máquina no corre nada». La actividad se compuerta hecho por hecho, igual que musubi_fleet_cronologia. La memoria se lee en el proyecto de LA MÁQUINA, no en el alcance de quien pregunta: traer notas de otro tenant no sería una fuga pero sí una respuesta falsa. Para la línea de tiempo completa está musubi_fleet_cronologia; ésta devuelve el resumen y el cruce.",
				InputSchema: InputSchema{
					Type: "object",
					Properties: map[string]Property{
						"device":  {Type: "string", Description: "Nombre de la máquina. Obligatorio"},
						"project": {Type: "string", Description: "project_id. Sólo lo respeta un principal read=all. Hace falta si el mismo nombre existe en dos proyectos que alcanzás"},
						"desde":   {Type: "string", Description: "Comienzo de la ventana, RFC3339. Con `hasta` define la ventana exacta; solo, va desde ahí hasta ahora"},
						"hasta":   {Type: "string", Description: "Fin de la ventana, RFC3339. Solo, mira las 24 h anteriores a ese momento"},
						"horas":   {Type: "number", Description: "Atajo para «las últimas N horas». Excluyente con `desde`/`hasta`"},
					},
					Required: []string{"device"},
				},
			},
			handler:  s.toolFleetContexto,
			readOnly: true,
		},
		{
			Tool: Tool{
				Name:        "musubi_fleet_rename",
				Description: "**admin**: le cambia el NOMBRE a una máquina CONSERVANDO SU ID — y con él su bitácora entera, sus sesiones, su inventario de servicios y su token (el agente sigue latiendo sin reinstalar nada). Antes de esto, cambiar un nombre obligaba a dar de baja y volver a enrolar, lo que daba un id nuevo: la máquina aparecía vacía y todo su historial quedaba colgando de un device revocado. RENOMBRAR NO ES COSMÉTICO, ES UN CAMBIO DE AUTORIZACIÓN DISFRAZADO: tres cosas de este sistema indexan por NOMBRE y ninguna por id — las concesiones de capacidad de `principals.yaml`, la allowlist de comandos por máquina (`exec_allow`) y el alcance de las políticas. Renombrar puede SACARLE `exec` a alguien, DÁRSELO, o meter una máquina adentro del alcance de una política que la va a tocar sola, todo en silencio. POR ESO NO RENOMBRA EN EL PRIMER LLAMADO: informa qué credenciales y políticas nombran el nombre viejo (las que van a dejar de alcanzarla) Y las que ya nombran el nombre NUEVO (cuya autorización la máquina HEREDA sin que nadie se la haya dado, que es el sentido que a nadie se le ocurre mirar), dice qué editar en cada archivo, y se planta. Con `confirmar: true` renombra. NO EDITA `principals.yaml`: eso sería el cerebro cambiando la credencial de una persona, y las concesiones se escriben a mano a propósito. El rename queda en el log del cerebro con las dos puntas, porque es de las pocas operaciones que no deja rastro en ninguna tabla. ETIQUETAS: con `tags` (y sin `nuevo`) REEMPLAZA las etiquetas de la máquina en el primer llamado, sin `confirmar`, porque las etiquetas no dan permisos: ni las concesiones ni las políticas las leen. Una lista vacía las borra. Con `nuevo` y `tags` juntos, las etiquetas se aplican junto con el rename, al confirmar.",
				InputSchema: InputSchema{
					Type: "object",
					Properties: map[string]Property{
						"device":    {Type: "string", Description: "El nombre ACTUAL de la máquina"},
						"nuevo":     {Type: "string", Description: "El nombre nuevo (opcional si mandás `tags`). Único dentro del proyecto, sin caracteres de control, comas ni comillas: viaja a las etiquetas de Prometheus y a los selectores de principals.yaml"},
						"project":   {Type: "string", Description: "project_id. Sólo lo respeta un principal read=all"},
						"confirmar": {Type: "boolean", Description: "Sin esto NO renombra: devuelve el informe de impacto y se planta. El default de «no lo pensé» es que no pase nada"},
						"tags":      {Type: "array", Description: "Etiquetas que REEMPLAZAN a las actuales (p. ej. clase:trabajo). Sin `nuevo` se aplican ya; lista vacía = borrarlas. Sin comas ni caracteres de control", Items: &Property{Type: "string"}},
					},
					Required: []string{"device"},
				},
			},
			handler: s.toolFleetRename,
		},
		{
			Tool: Tool{
				Name:        "musubi_fleet_probe",
				Description: "Sale a MEDIR los dispositivos que NO corren un agente: Tier B por SSH (routers, NAS, servers sin agente), Tier B por EXPOSICIÓN (bases gestionadas y appliances que no dan shell y sí publican un endpoint de métricas: se declaran en `.musubi/flota-exposicion.yaml` y eso ES lo que elige el transporte) y Tier C por ADB (Android, que es Linux y tiene el mismo /proc). Guarda lo que trae y estampa la señal de vida SÓLO si llegó. Los Tier A se saltean: reportan solos con `musubi agent`. Requiere la capacidad `metrics` sobre cada máquina. Es «ir a buscar»; para LEER lo último traído está musubi_fleet_metrics — separarlas evita que una lectura barata se vuelva impredecible. `cpu_pct` es null en el PRIMER sondeo de cada dispositivo: el porcentaje es una derivada — y sigue en null si dos sondeos caen dentro del CACHÉ de un endpoint de exposición (medido: ~62 s en una base gestionada), porque ahí tampoco hubo dos lecturas distintas. Un iPhone no se puede sondear: iOS no expone /proc ni permite ejecutar nada sin un MDM, y eso está declarado, no disimulado.",
				InputSchema: InputSchema{
					Type: "object",
					Properties: map[string]Property{
						"project": {Type: "string", Description: "project_id. Sólo lo respeta un principal read=all"},
						"device":  {Type: "string", Description: "Sondear una sola máquina"},
					},
				},
			},
			handler: s.toolFleetProbe,
			// LA RED VA AFUERA DEL CANDADO DEL DESPACHO, Y ACÁ NO ES UN VIAJE: SON HASTA VEINTE.
			//
			// Esta tool sale a medir máquina por máquina —SSH, ADB o un endpoint de exposición— con
			// `sondaTimeoutPorDispositivo` de 15 s cada una y un tope de 20 por llamada. Sin declarar
			// nada tomaba el candado EXCLUSIVO (no declara `readOnly`) sobre el bucle entero: en el
			// peor caso, cinco minutos de servidor sin atender a nadie.
			//
			// EL CORTE NO ES EL DE LAS CUATRO ANTERIORES, y por eso no se copió. Aquéllas hacían UN
			// viaje y bastaba acotar un tramo. Acá cada vuelta es red y después una escritura, así que
			// el candado se toma y se suelta POR MÁQUINA: `withReadLock` para listar los dispositivos,
			// nada durante el sondeo, y `withWriteLock` sólo alrededor del UPDATE del latido. Entre una
			// máquina y la siguiente el servidor respira.
			//
			// Partirlo es seguro y está medido: `LatirDevice` es una sentencia única sobre la fila de
			// ESE dispositivo, no un read-modify-write, y dos máquinas distintas tocan filas distintas.
			// El estado compartido entre sondeos —el contador de CPU— ya tiene su propio mutex y nunca
			// dependió de este candado. Lo mide TestSondearLaFlotaNoCongelaElServidor.
			lock: lockSelf,
		},
		{
			Tool: Tool{
				Name:        "musubi_fleet_services",
				Description: "Qué CORRE ADENTRO de cada máquina de la flota: units de systemd, servicios de Windows, contenedores. Requiere la capacidad `metrics` SOBRE CADA MÁQUINA (sección `fleet:` de principals.yaml): qué corre en un host es telemetría del host, del mismo peso que su uso de CPU — accionar sobre un servicio sigue siendo `exec`, con su allowlist por comando. `estado` es corriendo | detenido | fallado | desconocido | ocioso. `ocioso` es un servicio apagado PORQUE NADIE LO PIDIÓ (un automático de Windows que arranca a demanda, con código de salida 0): no es una falla ni una duda. Y `desconocido` NO ES `detenido`: una máquina que no pudo enumerar sus servicios no está diciendo que el postgres esté caído. Un servicio DECLARADO Y TODAVÍA SIN MEDIR es un estado legítimo y distinto de «caído»: viaja con `ultimo_reporte` en null. `fresco` dice si el último reporte entra en el umbral de esa máquina — un servicio con noticias de hace dos días no está corriendo, está sin noticias. Guarda el PRESENTE, no la historia: no hay serie temporal (ésa la guarda Prometheus). Devuelve además cuántos servicios quedaron fuera por permiso, sin nombrarlos.",
				InputSchema: InputSchema{
					Type: "object",
					Properties: map[string]Property{
						"project":           {Type: "string", Description: "project_id a consultar. Sólo lo respeta un principal read=all"},
						"device":            {Type: "string", Description: "Nombre de una máquina concreta. Vacío = todas las que puedas ver"},
						"incluir_revocados": {Type: "boolean", Description: "Incluir los servicios dados de baja Y los de máquinas revocadas (default false). Son dos bajas distintas: `revocado` es del SERVICIO (se dejó de usar en una máquina que sigue viva) y `device_revocado` es de la MÁQUINA (salió de la flota con todo adentro; sólo aparece cuando es true). Leer el historial de una máquina revocada exige la MISMA concesión `metrics` que hacía falta cuando estaba viva: la revocación levanta el kill-switch para operar, no para auditar."},
					},
				},
			},
			handler:  s.toolFleetServices,
			readOnly: true,
		},
		{
			Tool: Tool{
				Name:        "musubi_fleet_service_declare",
				Description: "ADMIN. Declara A MANO un servicio que corre en una máquina de la flota: un Tier B que no enumera solo, un bot, un puente. El servicio hereda el proyecto DE SU MÁQUINA, nunca del pedido. Nace en estado `desconocido` y con `ultimo_reporte` en null — «declarado y todavía sin medir» es un estado legítimo, no una falla — y pasa a tener estado cuando la máquina lo reporte. El nombre es único DENTRO de su máquina: dos hosts pueden correr cada uno su `postgres`. Lo declarado a mano NO lo poda el latido de la máquina —sale del inventario cuando lo saca una persona—, y volver a declarar uno que se dio de baja lo reactiva. Requiere principal admin.",
				InputSchema: InputSchema{
					Type: "object",
					Properties: map[string]Property{
						"device":  {Type: "string", Description: "Nombre de la máquina en la que corre"},
						"nombre":  {Type: "string", Description: "La unit, el servicio o el contenedor. Por ejemplo \"postgresql.service\""},
						"clase":   {Type: "string", Description: "Quién lo supervisa: systemd | windows | docker. Vacío = no declarada"},
						"project": {Type: "string", Description: "project_id de la máquina. Sólo lo respeta un principal write=any"},
					},
					Required: []string{"device", "nombre"},
				},
			},
			handler: s.toolFleetServiceDeclare,
		},
		{
			Tool: Tool{
				Name:        "musubi_fleet_rotate",
				Description: "ADMIN. Rota el token de una máquina SIN tocarla y sin re-enrolarla. Hasta ahora rotar era revocar + enrolar + ir a la máquina a pegar el token nuevo; con cuarenta máquinas eso no se hace, y una auditoría pide rotación demostrable. Los DOS tokens valen hasta que el agente late con el nuevo (ahí el viejo deja de valer) o hasta que vence la ventana (24 h por default; ahí la rotación se ABANDONA y el viejo sigue). El solapamiento no es descuido: el agente recibe el token nuevo en la RESPUESTA de un latido, o sea después de haber usado el viejo, así que sin ventana quedaría afuera entre que lo recibe y lo guarda. EL TOKEN NUEVO VIVE EN MEMORIA DEL CEREBRO, no en la base: en reposo hay hashes y no credenciales, y un volcado de la base no puede ser un llavero. El costo está declarado: si el cerebro se reinicia, la rotación se pierde y hay que volver a pedirla — el token viejo sigue valiendo, así que la máquina nunca queda afuera. NO ES LA HERRAMIENTA DE LA EMERGENCIA: si el token se FILTRÓ, lo que corta en el acto es musubi_fleet_revoke, que no depende de que el agente coopere. Rotar es higiene, y por eso puede esperar a que el agente conteste.",
				InputSchema: InputSchema{
					Type: "object",
					Properties: map[string]Property{
						"device":  {Type: "string", Description: "Nombre de la máquina"},
						"horas":   {Type: "integer", Description: "Cuánto se le ofrece el token nuevo al agente. Default 24"},
						"project": {Type: "string", Description: "project_id de la máquina. Sólo lo respeta un principal read=all"},
					},
					Required: []string{"device"},
				},
			},
			handler: s.toolFleetRotate,
		},
		{
			Tool: Tool{
				Name:        "musubi_fleet_maintenance",
				Description: "Declara una VENTANA DE MANTENIMIENTO sobre una máquina: «de acá a tantos minutos, ésta va a estar rara a propósito». Mientras la ventana esté activa pasan DOS cosas, y la segunda es la que un `silence` de Alertmanager no puede: las reglas que miran `musubi_fleet_device_maintenance` no alertan, Y las políticas de auto-heal NO ACTÚAN sobre esa máquina. Sin esto, un reinicio planificado dispara `servicio_caido`, la política levanta el servicio en mitad del mantenimiento, y el silence sólo garantiza que nadie se entere. Compuerta: `metrics` sobre ESA máquina — quien puede mirar su telemetría puede decir que va a estar rara; no hace falta ser admin ni tener `exec`, porque declarar una ventana no ejecuta nada. TECHO DURO DE 24 HORAS por ventana, y no es burocracia: una ventana silencia y frena el auto-heal, así que una olvidada es una máquina ciega con el panel en verde. Si el mantenimiento sigue, se declara otra. `MantenimientoEterno` avisa a las 25 h. Para retirarla antes de tiempo, pasá `cancelar` con el id que devolvió el alta: la fila NO se borra, se marca —la cronología se construye sólo sobre tablas que no se editan, y «lo cancelaron a los diez minutos» explica el comportamiento de esa máquina mejor que la ausencia de toda fila.",
				InputSchema: InputSchema{
					Type: "object",
					Properties: map[string]Property{
						"device":   {Type: "string", Description: "Nombre de la máquina"},
						"minutos":  {Type: "integer", Description: "Cuánto dura la ventana, desde ahora. Máximo 1440 (24 h)"},
						"motivo":   {Type: "string", Description: "Para qué. Queda en la cronología de la máquina (máx. 200 caracteres)"},
						"cancelar": {Type: "string", Description: "id de una ventana activa, para retirarla antes de tiempo. Excluyente con `minutos`"},
						"project":  {Type: "string", Description: "project_id de la máquina. Sólo lo respeta un principal read=all"},
					},
					Required: []string{"device"},
				},
			},
			handler: s.toolFleetMaintenance,
		},
		{
			Tool: Tool{
				Name:        "musubi_fleet_consent",
				Description: "ADMIN. Fija QUÉ SE LE DEBE a la persona que está usando una máquina cuando alguien pide entrar. Es un EJE SEPARADO de las capacidades: `screen` decide quién PUEDE entrar; esto decide qué pasa con quien está adentro, y lo responde el dueño de la máquina, no quien administra la flota. Cuatro grados ORDENADOS: `libre` (ni se entera), `avisa` (se le notifica, no puede negarse), `pide` (tiene que aceptar) y `prohibido` (no se abre NUNCA, aunque la capacidad esté perfectamente concedida). Cuando dos fuentes discrepan gana LA MÁS RESTRICTIVA: una máquina puede endurecer lo que el proyecto dijo, jamás aflojarlo. Sin declarar rige `avisa` — no `libre`, porque la ausencia de configuración no puede ser la opción menos segura. OJO con `pide` sobre una máquina que no puede preguntarle a nadie (un servidor sin escritorio): se endurece a `prohibido` y NO se afloja a `libre`, porque quien escribió `pide` pidió que nadie entre sin permiso, y si el permiso no se puede pedir, no se entra. GOBIERNA LOS TRES CAMINOS desde 2026-09-03 (A75), y cada uno como corresponde a su forma: `musubi_fleet_screen` y `musubi_fleet_shell` aplican la tabla entera —son SESIONES, así que el aviso es por sesión y no por tecla—; `musubi_fleet_exec` aplica el techo (`prohibido` rechaza), **trata `pide` como `prohibido`** y avisa UNA VEZ POR VENTANA de una hora por máquina, no una vez por comando: un exec es de una sola vez, y veinte ventanitas seguidas es exactamente cómo se le enseña a alguien a poner `libre` en todas sus máquinas. LO DE `pide` EN EXEC ES LA ASIMETRÍA A TENER PRESENTE (A86, decidido por gio el 2026-09-05): una shell es una SESIÓN y tiene dónde esperar el sí, así que pregunta de verdad; un exec es una orden suelta y no lo tiene, así que en vez de prometer un permiso que no puede pedir NO EJECUTA. Consecuencia práctica: una máquina en `pide` NO recibe auto-heal — ni pedido a mano ni disparado por una política (A91: el barrido pasa por este mismo eje, y un temporizador no tiene dónde esperar un sí) — si la querés automatizada, bajala a `avisa`, que es una decisión tuya y queda registrada. Donde el agente no sabe notificar, el comando corre igual y la constancia va al log: `avisa` no bloquea, y prometer una notificación que no se puede entregar es lo que este eje viene a evitar.",
				InputSchema: InputSchema{
					Type: "object",
					Properties: map[string]Property{
						"device":  {Type: "string", Description: "Nombre de la máquina"},
						"grado":   {Type: "string", Description: "libre | avisa | pide | prohibido"},
						"project": {Type: "string", Description: "project_id. Sólo lo respeta un principal read=all"},
					},
					Required: []string{"device", "grado"},
				},
			},
			handler: s.toolFleetConsent,
		},
		{
			Tool: Tool{
				Name:        "musubi_fleet_require_approval",
				Description: "ADMIN. Decide si una máquina exige CUATRO OJOS: que un segundo principal apruebe cada sesión de `shell` o `screen` sobre ella. Es un TERCER EJE, distinto de los otros dos: las capacidades deciden QUIÉN puede entrar, el consentimiento decide QUÉ SE LE DEBE a quien está usando la máquina, y esto decide CUÁNTAS PERSONAS hacen falta. Ninguno de los otros dos puede expresarlo — y en un servidor de producción, donde no hay nadie sentado enfrente, el consentimiento no protege a nadie mientras una sola persona con `shell` puede hacer cualquier cosa y la bitácora lo cuenta DESPUÉS. Quien aprueba necesita LA MISMA capacidad sobre ESA máquina (no `admin`): la barra es «podría haberlo hecho por su cuenta», así que aprobar no le concede nada nuevo; lo único que se agrega es que sean dos. Y NADIE puede aprobar su propia solicitud. Viene APAGADO y se enciende máquina por máquina, que es como se sabe cuáles importan: encenderlo en toda la flota deja a cada una esperando un par de ojos que nadie sabe que tiene que dar, y la salida que la gente encuentra es apagar el control entero. ⚠ Si en la práctica hay UNA sola persona con esa capacidad, encender esto deja la máquina sin acceso interactivo: cuatro ojos con un solo par no es un control lento, es un candado. ⚠⚠ CUATRO OJOS NO CUBRE `musubi_fleet_exec`, y eso importa más de lo que parece: si ese principal no tiene una sección `exec_allow` en principals.yaml, `exec` acepta CUALQUIER argv sobre esa máquina — o sea `bash -c '...'`, que es una shell con otro nombre y sin segunda persona. Marcar una máquina sin acotarle `exec` a una allowlist deja el control puesto en la puerta de adelante y la de atrás abierta. `metrics` tampoco se toca, pero ése sólo lee.",
				InputSchema: InputSchema{
					Type: "object",
					Properties: map[string]Property{
						"device":   {Type: "string", Description: "Nombre de la máquina"},
						"requerir": {Type: "boolean", Description: "true enciende los cuatro ojos, false los apaga. SIN DEFAULT: omitirlo es un error, porque un campo olvidado que significara false apagaría el control por distracción"},
						"project":  {Type: "string", Description: "project_id. Sólo lo respeta un principal read=all"},
					},
					Required: []string{"device", "requerir"},
				},
			},
			handler: s.toolFleetRequireApproval,
		},
		{
			Tool: Tool{
				Name:        "musubi_fleet_approve",
				Description: "Sos la SEGUNDA PERSONA: aprobás o negás la solicitud de otro para abrir una sesión en una máquina marcada con musubi_fleet_require_approval. Exige LA MISMA capacidad que la sesión pedida sobre ESA máquina —no `admin`—: la barra es «podrías haberlo hecho vos», así que aprobar no te concede nada que no tuvieras. NO PODÉS APROBAR TU PROPIA SOLICITUD: eso son dos ojos, no cuatro. La aprobación es de UN SOLO USO y vence con la solicitud (30 min): habilita esa sesión y ninguna más. Un «no» VALE HASTA QUE VENZA la solicitud y no se puede volver a pedir en el acto — si volver a pedirlo funcionara, el control se degradaría a «pedir hasta que alguien diga que sí», que es como el cansancio vence a los cuatro ojos en cualquier organización. A quien pidió la sesión NO se le avisa: la va a encontrar cuando vuelva a pedirla.",
				InputSchema: InputSchema{
					Type: "object",
					Properties: map[string]Property{
						"solicitud": {Type: "string", Description: "El id que devolvió el intento de abrir la sesión"},
						"aprobar":   {Type: "boolean", Description: "true concede, false niega. SIN DEFAULT: omitirlo es un error, porque negar por distracción le gasta la ventana a otro"},
						"nota":      {Type: "string", Description: "Por qué. Un «no» sin motivo manda a la otra persona a preguntar por otro lado"},
					},
					Required: []string{"solicitud", "aprobar"},
				},
			},
			handler: s.toolFleetApprove,
		},
		{
			Tool: Tool{
				Name:        "musubi_fleet_approvals",
				Description: "Qué solicitudes de CUATRO OJOS están esperando una segunda persona. Existe porque la aprobación NO VIAJA: no hay notificación a quien puede aprobar —mandarla exigiría saber a quién, y eso es una consulta sobre principals.yaml que este track no invierte—, así que sin esta lista una solicitud que nadie mira vence sola y el control se vuelve una negación con demora. SÓLO muestra las que VOS podrías resolver (tenés esa capacidad sobre esa máquina); las demás se cuentan en `fuera_de_tu_alcance` en vez de desaparecer, porque una lista vacía significa «ninguna que yo pueda aprobar», no «no hay nadie esperando». Cada fila dice `podes_aprobarla`: la tuya propia figura en false, porque nadie aprueba su propia solicitud.",
				InputSchema: InputSchema{
					Type: "object",
					Properties: map[string]Property{
						"project": {Type: "string", Description: "project_id. Sólo lo respeta un principal read=all"},
					},
				},
			},
			handler: s.toolFleetApprovals,
		},
		{
			Tool: Tool{
				Name:        "musubi_fleet_revoke",
				Description: "ADMIN. KILL-SWITCH de una máquina: su token deja de autenticar en el acto y su fila QUEDA para la auditoría (no se borra: perder a quién pertenecía la telemetría es justo lo que no querés después de un incidente). Requiere principal admin.",
				InputSchema: InputSchema{
					Type: "object",
					Properties: map[string]Property{
						"name":    {Type: "string", Description: "Nombre del dispositivo a dar de baja"},
						"project": {Type: "string", Description: "project_id del dispositivo. Sólo lo respeta un principal write=any"},
					},
					Required: []string{"name"},
				},
			},
			handler: s.toolFleetRevoke,
		},
		{
			Tool: Tool{
				Name:        "musubi_token_revoke",
				Description: "ADMIN. Da de baja un miembro por nombre: su token deja de autenticar. Requiere principal admin. No permite revocarte a vos mismo (evita el lockout del único admin). Surte efecto en ≤10s (recarga en caliente).",
				InputSchema: InputSchema{
					Type: "object",
					Properties: map[string]Property{
						"name": {Type: "string", Description: "Nombre del miembro a revocar"},
					},
					Required: []string{"name"},
				},
			},
			handler: s.toolTokenRevoke,
		},
	}
	// musubi_ingest_url va SIEMPRE (daemon local y cerebro central). En infra compartida el handler
	// activa la guarda SSRF (rechaza URLs que resuelven a destinos internos), así la exposición del
	// fetcher del lado del server es segura incluso con varios principales. Ver methods_ingest.go.
	entries = append(entries, s.ingestToolEntry())
	// musubi_design: el motor de diseño como capacidad del cerebro (lee el acervo `musubi-design`
	// compartido y arma un brief para que el caller componga). readOnly ⇒ llamable desde cualquier
	// proyecto o sin proyecto. Ver methods_design.go.
	entries = append(entries, s.designToolEntry())
	// musubi_distill: el destilador del acervo (pilar 'Musubi Renaissance'). Pase OFFLINE admin+opt-in
	// que convierte los blobs `ingested/*` en tarjetas `design-corpus/*`; lockSelf porque hace I/O
	// externa (motor + embedder) por blob. Ver methods_distill.go.
	entries = append(entries, s.distillToolEntry())
	// musubi_sharpen: el afilador del acervo (pilar 'Musubi Renaissance'), gemelo del destilador. Pase
	// OFFLINE admin+opt-in que junta las tarjetas `design-corpus/*` gemelas por COSENO (un juez LLM decide
	// MERGE/KEEP); lockSelf porque hace I/O externa (juez) por par. Ver methods_dedup.go.
	entries = append(entries, s.sharpenToolEntry())
	// musubi_spec_* (spec-graph): las 9 tools del grafo de specs tipadas en SPEC.md,
	// navegable como grafo. grep/get/graph/validate/coverage son readOnly (su efecto sobre
	// el repo es nulo); recall es readOnly pero toma lockSelf (el embed de red corre fuera
	// del candado); create/update/delete son write (candado exclusivo). Las 9 actúan
	// sólo sobre archivos locales ⇒ actuaAfuera=false. Ver methods_spec.go.
	entries = append(entries, s.specToolEntries()...)
	return entries
}
