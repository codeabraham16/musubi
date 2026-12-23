package memory

// StorageBackend es el contrato COMPLETO que un backend de memoria de Musubi debe
// cumplir para servir a la aplicación (el servidor MCP y la CLI). Es el seam de
// extensibilidad de Track 3: hoy *DbEngine (SQLite local-first, puro Go, model-free)
// es la implementación de referencia; un backend alternativo —por ejemplo el modo
// servicio de Track 4— implementa esta misma interfaz sin que los consumidores cambien.
//
// La interfaz se compone de interfaces de rol chicas (idioma Go: "interfaces chicas,
// compuestas"), de modo que un consumidor pueda depender solo del subconjunto que usa
// y los tests puedan falsear un único rol. El conjunto de métodos refleja exactamente
// lo que internal/mcp y cmd/musubi consumen — ni más (sin ceremonia) ni menos.
//
// Las firmas reflejan las de *DbEngine tal cual (incluido qué métodos toman context):
// esto es un seam, no una reescritura — no cambia ningún comportamiento.

import (
	"context"
	"time"

	"musubi/internal/fleet"
)

// ObservationStore — persistencia y búsqueda de observaciones (prosa + embeddings).
type ObservationStore interface {
	SaveObservation(id, topicKey, content string, embedding []float32) error
	SaveObservationWithImportance(id, topicKey, content string, importance float64, embedding []float32) error
	SaveObservationTyped(id, topicKey, content string, importance float64, memType, scope string, embedding []float32) error
	SaveObservationDeduped(topicKey, content string, importance float64, embedding []float32) (string, bool, error)
	SaveObservationDedupedTyped(topicKey, content string, importance float64, memType, scope string, embedding []float32) (string, bool, error)
	// Variantes *From: guardan con el project_id de ORIGEN explícito (atribución
	// multi-tenant, Track 16 F1). origin == "" ⇒ project_id del engine.
	SaveObservationTypedFrom(originProjectID, author, id, topicKey, content string, importance float64, memType, scope string, embedding []float32) error
	SaveObservationDedupedTypedFrom(originProjectID, author, topicKey, content string, importance float64, memType, scope string, embedding []float32) (string, bool, error)
	// Variantes *WithOrigins: además ATAN la observación a archivos del proyecto (ruta +
	// fingerprint al guardar). El recall re-deriva del disco y MARCA la observación si el
	// estado cambió — así una nota con una línea vencida deja de servirse como verdad
	// vigente sin que ningún agente tenga que notarlo. originPaths vacío ⇒ idéntico a las
	// variantes de arriba.
	SaveObservationTypedWithOrigins(originProjectID, author, id, topicKey, content string, importance float64, memType, scope string, originPaths []string, embedding []float32) error
	SaveObservationDedupedTypedFromWithOrigins(originProjectID, author, topicKey, content string, importance float64, memType, scope string, originPaths []string, embedding []float32) (string, bool, error)
	// SaveObservationSyncStamped es la variante SELLADA del save: guarda con el SELLO de
	// procedencia (provenance+confidence) que viajó en el payload, en vez de los defaults
	// human/1.0. La invoca el camino con-id de save_observation cuando el payload trae un sello
	// HONRABLE (HonrarSello: válido y != human); el caso típico es un push del outbox, pero NO está
	// restringida a un principal de sync: cualquier caller write que cuele un 'llm:*' válido entra
	// por acá. Es seguro porque el sello sólo baja o mantiene la autoridad (D2).
	SaveObservationSyncStamped(originProjectID, author, id, topicKey, content string, importance float64, memType, scope string, originPaths []string, embedding []float32, provenance string, confidence float64) error
	SearchObservations(ctx context.Context, queryEmbedding []float32, limit int) ([]SearchResult, error)
	SearchObservationsFTS(ctx context.Context, queryText string, limit int) ([]Observation, error)
	// LatestObservationByTopicInProject devuelve el contenido de la obs visible más reciente con ese
	// topic_key atribuida EXACTAMENTE a projectID (scope estricto, sin filas sin atribuir). La usa la
	// resolución de marca-por-proyecto de musubi_design (Musubi Renaissance · CAPA 3).
	LatestObservationByTopicInProject(topicKey, projectID string) (content string, found bool, err error)
	// ObservationsByTopicPrefixInProject alimenta el MÉTODO VIVO del motor de diseño (Musubi Renaissance ·
	// CAPA 2): las tarjetas `design-method/*` del acervo, ordenadas por importancia, que reemplazan a los
	// principios hardcodeados para poder arbitrarlos. Scope estricto por project_id. Ver memory/topics.go.
	ObservationsByTopicPrefixInProject(projectID, topicPrefix string, limit int) ([]ObsLite, error)
	// ObservationsMissingRelation / CountObservationsMissingRelation alimentan el DESTILADOR del acervo
	// (Musubi Renaissance): los blobs `ingested/*` de un tenant que todavía no son destino de una arista
	// `derived_from` (o sea, que aún no produjeron tarjetas). FIFO, model-free. Ver memory/distill.go.
	ObservationsMissingRelation(projectID, topicPrefix, relation string, limit int) ([]ObsLite, error)
	CountObservationsMissingRelation(projectID, topicPrefix, relation string) (int, error)
	// LinajeCtx es la VUELTA de esas mismas aristas: de una ficha a los blobs de los que salió y de
	// un blob a las fichas que salieron de él, con cada punta resuelta a su versión viva y acotada
	// al ProjectScope del ctx. Sólo ids y topics. Ver memory/linaje.go.
	LinajeCtx(ctx context.Context, ids []string) (map[string]Linaje, error)
	// SemanticDuplicateCandidates / NearestVisibleByVector / ArchiveAsDuplicate alimentan el AFILADOR del
	// acervo (Musubi Renaissance): hallar tarjetas gemelas por COSENO (no por trigramas), evitar escribir
	// una gemela nueva en la destilación, y archivar la más débil cuando un juez confirma la redundancia.
	// La capa halla y archiva; el JUICIO lo hace el caller (LLM offline). Ver memory/semdedup.go.
	SemanticDuplicateCandidates(projectID, topicPrefix string, floor float64, maxPairs int) ([]SemDupCandidate, error)
	NearestVisibleByVector(projectID, topicPrefix string, vec []float32, excludeID string) (id, topic string, cosine float64, err error)
	ArchiveAsDuplicate(projectID, loserID, canonicalID string) (archived bool, err error)
	// RestoreDuplicate deshace una fusión de ArchiveAsDuplicate y marca el par `not_duplicate`.
	RestoreDuplicate(projectID, loserID, resolvedBy string) (restored bool, canonicalID string, err error)
	GetObservationsBudget(ids []string, budget int) ([]Observation, int, error)
	// GetObservationsBudgetCtx hidrata por id respetando el ctx (deadline + ProjectScope de
	// aislamiento multi-tenant, Track 17). El MCP la usa para acotar la expansión a la credencial.
	GetObservationsBudgetCtx(ctx context.Context, ids []string, budget int) ([]Observation, int, error)
	// HydrateForGroundingCtx es GetObservationsBudgetCtx SIN contabilizar el acceso. La usa el
	// grounding de musubi_ask, donde Recall ya bumpeó esos mismos ids: fundamentar una pregunta es
	// UN uso, y contarlo dos veces realimentaría el ranker con su propia salida (invariante N4).
	HydrateForGroundingCtx(ctx context.Context, ids []string, budget int) ([]Observation, int, error)
	// PromoteObservation marca una observación como 'shared' (memoria híbrida local+central).
	PromoteObservation(id string) error
	// PromoteObservationCtx es PromoteObservation acotada al proyecto de la credencial (aislamiento #11).
	PromoteObservationCtx(ctx context.Context, id string) error
	// ContentHashDe devuelve el content_hash ALMACENADO de una observación por id (lectura pura
	// por PK) y si la fila existe. Lo usa el recibo del push de observaciones para confirmar la
	// persistencia CONTRA la base —no contra el valor de retorno del save— y para distinguir un
	// guardado real de un drop silencioso.
	ContentHashDe(id string) (hash string, found bool, err error)

	// --- Cuarentena de escritura y procedencia (Murallas 2+3 · F4) ---

	// ProposeObservation escribe una observación EN CUARENTENA con procedencia de modelo. NO
	// recibe procedencia ni bandera de cuarentena a propósito: las escribe ella, así el sello
	// es POR DÓNDE ENTRÓ y no lo que el caller haya dicho ser.
	ProposeObservation(originProjectID, author, topicKey, content, model string, confidence float64, memType string, embedding []float32) (string, error)
	// CorroborateObservationCtx saca una observación de cuarentena, acotada al proyecto de la
	// credencial. Es la ÚNICA salida, y CONSERVA el sello de procedencia.
	CorroborateObservationCtx(ctx context.Context, id string) error
	// DescartarPropuestaCtx archiva una propuesta en cuarentena que no merece salir (la reemplaza
	// otra más nueva, o ya hay una nota visible que dice lo mismo), acotada al proyecto.
	DescartarPropuestaCtx(ctx context.Context, id, reemplazadaPor string) error
	// IsQuarantined indica si una observación está en cuarentena.
	IsQuarantined(id string) (bool, error)
	// ObservationStamp devuelve el sello de una observación: procedencia, confianza y cuarentena.
	ObservationStamp(id string) (provenance string, confidence float64, quarantined bool, err error)
}

// RecallEngine — recall por presupuesto de tokens (model-free, híbrido FTS + ranking).
type RecallEngine interface {
	Recall(ctx context.Context, query string, opts RecallOptions) (RecallResult, error)
}

// GraphStore — grafo de conocimiento: hechos (tripletas) y contexto de entidad.
type GraphStore interface {
	SaveFact(subject, predicate, object, validFrom string, singleValued []string) (SaveFactResult, error)
	// SaveFactFrom atribuye el hecho a originProjectID y acota la invalidación por cardinalidad
	// a ese proyecto (multi-tenant, Track 17); UNIQUE por (from_id, predicate, to_id, project_id).
	SaveFactFrom(originProjectID, subject, predicate, object, validFrom string, singleValued []string) (SaveFactResult, error)
	// SaveFactFromSourced sella además la PROCEDENCIA (source) de la arista para poder auditar
	// y excluir hechos derivados por un LLM (pilar Cognición, F0). source vacío → "agent".
	SaveFactFromSourced(originProjectID, subject, predicate, object, validFrom, source string, singleValued []string) (SaveFactResult, error)
	// ResolveEntityName canonicaliza un nombre a una entidad existente suficientemente similar
	// (Jaccard de trigramas >= threshold), para que las propuestas LLM no fragmenten el grafo
	// (pilar Cognición, F4). threshold<=0 ⇒ no-op. Devuelve (canonical, matched).
	ResolveEntityName(name string, threshold float64) (string, bool, error)
	RecallFacts(entity string, maxHops, maxFacts int, asOf, rank string) (GraphResult, error)
	// RecallFactsCtx acota el traversal a las aristas visibles al proyecto del contexto (Track 17).
	RecallFactsCtx(ctx context.Context, entity string, maxHops, maxFacts int, asOf, rank string) (GraphResult, error)
	FactPath(from, to string, maxHops int, asOf string) (GraphResult, error)
	// FactPathCtx acota el camino a las aristas visibles al proyecto del contexto (Track 17).
	FactPathCtx(ctx context.Context, from, to string, maxHops int, asOf string) (GraphResult, error)
	EntityContext(entity string, maxHops, maxFacts, maxObs int) (EntityContextResult, error)
	// EntityContextCtx acota hechos y observaciones al proyecto del contexto (Track 17).
	EntityContextCtx(ctx context.Context, entity string, maxHops, maxFacts, maxObs int) (EntityContextResult, error)
}

// RelationStore — relaciones semánticas entre observaciones (resolución de conflictos).
type RelationStore interface {
	UpsertObsRelation(r ObsRelation) (string, error)
	PendingObsRelations() ([]ObsRelation, error)
	// PendingObsRelationsCtx acota al proyecto de la credencial (ctx, Track 17 — aislamiento).
	PendingObsRelationsCtx(ctx context.Context) ([]ObsRelation, error)
	// PendingObsRelationsQueryCtx es la misma lectura con filtros, orden y tope: existe porque la
	// cola llegó a las centenas y traerla entera para leer un contador cuesta 77 KB por consulta.
	PendingObsRelationsQueryCtx(ctx context.Context, q PendingQuery) (PendingPage, error)
	ResolveObsRelation(id, relation, resolvedBy, reason string) error
	// ResolveObsRelationCtx acota el veredicto al proyecto de la credencial (aislamiento #11).
	ResolveObsRelationCtx(ctx context.Context, id, relation, resolvedBy, reason string) error
}

// ConflictDetector — deducción model-free de relaciones al guardar una observación.
type ConflictDetector interface {
	DetectRelations(obsID string, opts ConflictOptions) ([]ObsRelation, error)
	// BandNeighbors — SOLO LECTURA: las memorias de la banda ciega [BandFloor, CosineFloor), donde
	// viven las CONTRADICCIONES. Se le MUESTRAN al agente; NO se encolan ni se persisten (band.go).
	BandNeighbors(obsID string, opts ConflictOptions) ([]BandNeighbor, int, error)
	// SaveShadowVerdict registra las DOS lecturas de un par (la model-free y la del motor) en el
	// libro de evidencia. La del motor se descarta: nada del camino de decisión lee esa tabla.
	SaveShadowVerdict(v ShadowVerdict) error
	// ShadowPairTexts trae los contenidos de las dos puntas SIN exigir visibilidad (el target de
	// un supersedes está supersedido por construcción). Lo usa el worker del modo sombra.
	ShadowPairTexts(srcID, tgtID string) (string, string, error)
	// ShadowAgreementByRelation resume el acuerdo entre el detector y el motor, por tipo.
	ShadowAgreementByRelation() ([]ShadowAgreement, error)
	// ShadowCoverage dice sobre QUÉ PARTE DEL CORPUS puede hablar ese resumen: cuántos pares son
	// medibles y cuántos se recortan, con el motivo. Está en la interfaz y no sólo en el comando
	// porque una tasa sin su denominador no se puede interpretar, y el denominador no vivía en
	// ningún lugar durable: los contadores del worker mueren con el proceso.
	ShadowCoverage() (ShadowCoverageReport, error)
}

// CodeMemoryStore — memoria de código (gist + símbolos por archivo, para no re-leer).
type CodeMemoryStore interface {
	SaveCodeMemory(cm CodeMemory) error
	// SaveCodeMemoryFrom atribuye al project_id de origen (multi-tenant, Track 17); UPSERT por (path, project_id).
	SaveCodeMemoryFrom(originProjectID string, cm CodeMemory) error
	GetCodeMemory(path string) (CodeMemory, bool, error)
	// GetCodeMemoryCtx acota al proyecto de la credencial (ctx, Track 17 — aislamiento).
	GetCodeMemoryCtx(ctx context.Context, path string) (CodeMemory, bool, error)
	// AllCodeMemoryCtx / ReplaceProjectCodeMemoryFrom son las dos mitades de la federación de
	// gists: la primera los vuelca para empujarlos con el grafo, la segunda los recibe en el
	// central. Espejan a AllGraphNodesCtx / ReplaceProjectGraphFrom del CodeGraphStore, que ya
	// existían — los gists eran la mitad que faltaba, y por eso el central tenía miles de nodos
	// y cero titulares.
	AllCodeMemoryCtx(ctx context.Context) ([]CodeMemory, error)
	ReplaceProjectCodeMemoryFrom(originProjectID string, gists []CodeMemory) error
	// GuardarGistsAutomaticosFrom es el escritor del índice del grafo: resúmenes sacados del
	// comentario de cabecera, que nunca pisan un gist de agente. Ver PrefijoGistAutomatico.
	GuardarGistsAutomaticosFrom(originProjectID string, gists []CodeMemory, retirar []string) (int, error)
}

// CodeGraphStore — grafo de código derivado del AST (Track 20 · F1): nodos + aristas tipadas,
// scopeados por project_id, con invalidación por src_fingerprint. Distinto de GraphStore (que
// es el grafo de HECHOS/memoria). Las tools de consulta y el hook que responde son F2.
type CodeGraphStore interface {
	// UpsertPackageGraphFrom persiste el grafo de un paquete atribuido al project_id de origen,
	// borrando por src_path (delete-by-source) y reinsertando con el fingerprint del snapshot.
	UpsertPackageGraphFrom(originProjectID string, files []string, nodes []GraphNode, edges []GraphEdge) error
	// GetGraphNodeCtx lee un nodo acotado al proyecto de la credencial (prefiere el propio sobre '').
	GetGraphNodeCtx(ctx context.Context, nodeKey string) (GraphNode, bool, error)
	// GraphOutEdgesCtx devuelve las aristas salientes de un nodo, scopeadas al proyecto.
	GraphOutEdgesCtx(ctx context.Context, fromKey string) ([]GraphEdge, error)
	// GraphInEdgesCtx devuelve las aristas entrantes a un nodo (sus callers), scopeadas (F2).
	GraphInEdgesCtx(ctx context.Context, toKey string) ([]GraphEdge, error)
	// GraphImpactCtx devuelve el cierre transitivo de callers (BFS acotado), scopeado (F2).
	GraphImpactCtx(ctx context.Context, key string, maxDepth, maxNodes int) ([]string, error)
	// GraphStatsCtx devuelve conteo de nodos y aristas por kind, scopeado (F2).
	GraphStatsCtx(ctx context.Context) (int, map[string]int, error)
	// GraphTopByDegreeCtx devuelve los N nodos con mayor grado CALLS (god-nodes), scopeado (F2).
	GraphTopByDegreeCtx(ctx context.Context, n int) ([]GraphDegree, error)
	// GraphEntryPointsCtx devuelve funcs/métodos sin callers internos (entry points), scopeado (F2).
	GraphEntryPointsCtx(ctx context.Context, limit int) ([]string, int, error)
	// ListGraphNodesForFileCtx devuelve los símbolos de un archivo, scopeado (F2).
	ListGraphNodesForFileCtx(ctx context.Context, path string) ([]GraphNode, error)
	// ListGraphFuncsInDirsCtx devuelve las funcs top-level de un conjunto de directorios (no
	// recursivo). Es lo que permite resolver una llamada cross-paquete en el refresco incremental:
	// de un import path se conoce el DIRECTORIO, nunca el archivo donde vive el símbolo (F8-A).
	ListGraphFuncsInDirsCtx(ctx context.Context, dirs []string) ([]GraphNode, error)
	// GraphFileFingerprintsCtx devuelve path → src_fingerprint de los archivos del grafo, scopeado
	// (base de la reconciliación incremental y de la frescura, F5).
	GraphFileFingerprintsCtx(ctx context.Context) (map[string]string, error)
	// PruneGraphFilesFrom borra nodos/aristas de los archivos dados (fantasmas), scopeado por
	// project_id de origen (F5).
	PruneGraphFilesFrom(originProjectID string, paths []string) (int, error)
	// ReplaceProjectGraphFrom reemplaza el grafo COMPLETO de un proyecto (recepción de la
	// federación push-on-index, F6): borra todo lo del origin_project_id y reinserta el set empujado.
	ReplaceProjectGraphFrom(originProjectID string, nodes []GraphNode, edges []GraphEdge) error
	// ReplaceProjectGraphPublicado es el reemplazo del receptor con la guarda de antigüedad: no
	// deja que un grafo de un árbol más viejo pise el publicado (error que envuelve ErrGrafoMasViejo).
	ReplaceProjectGraphPublicado(originProjectID string, pub PublicacionDelGrafo, nodes []GraphNode, edges []GraphEdge) error
	// PublicacionDelGrafoDe dice de qué commit es el grafo publicado de un proyecto (vacía si nada).
	PublicacionDelGrafoDe(projectID string) (PublicacionDelGrafo, error)
	// ConteoDelGrafoDe cuenta lo GUARDADO de un proyecto (nodos, aristas y gists): el recibo que el
	// central contesta a un push, en vez del largo de lo que recibió.
	ConteoDelGrafoDe(projectID string) (ConteoDelGrafo, error)
	// AllGraphNodesCtx / AllGraphEdgesCtx vuelcan el grafo completo del proyecto (scopeado por la
	// credencial) para serializarlo en el push-on-index de la federación (F6).
	AllGraphNodesCtx(ctx context.Context) ([]GraphNode, error)
	AllGraphEdgesCtx(ctx context.Context) ([]GraphEdge, error)
	// FotoDelGrafoCtx lee nodos, aristas y gists en UNA transacción de lectura: la foto que viaja
	// en el push de reemplazo tiene que ser de un solo instante (ver codegraph_foto.go).
	FotoDelGrafoCtx(ctx context.Context) (FotoDelGrafo, error)
	// EstadoDelPushDelGrafo / MarcarGrafoEmpujado son la cuenta DURABLE de qué generación del grafo
	// tiene el central, compartida por todos los procesos sobre la base (ver codegraph_generacion.go).
	EstadoDelPushDelGrafo() (PushDelGrafo, error)
	MarcarGrafoEmpujado(generacion int64, en time.Time) error
}

// MetaStore — almacén clave/valor + gates de throttling por intervalo.
type MetaStore interface {
	GetMeta(key string) (string, bool, error)
	SetMeta(key, value string) error
	MetaDue(key string, intervalHours float64) (bool, error)
	MarkMetaNow(key string) error
	MaintenanceDue(intervalHours float64) (bool, error)
	MarkMaintenanceNow() error
	// MetaEnTransaccion corre un leer-modificar-escribir de la meta en UNA transacción (meta_tx.go).
	MetaEnTransaccion(fn func(MetaTx) error) error
}

// TelemetryStore — logs de errores de compilación/test para el bucle de telemetría.
type TelemetryStore interface {
	SaveTelemetryLog(filePath, errorMessage, suggestedPatch string) error
	// SaveTelemetryLogFrom atribuye el log al project_id de origen (multi-tenant, Track 18).
	SaveTelemetryLogFrom(originProjectID, filePath, errorMessage, suggestedPatch string) error
	GetUnresolvedTelemetryLogs() ([]TelemetryLog, error)
	GetUnresolvedTelemetryLogsForFiles(files []string) ([]TelemetryLog, error)
	// Variantes ctx-aware acotadas al proyecto de la credencial (Track 19): resolve_skills exponía
	// telemetría cross-tenant por colisión de basename.
	GetUnresolvedTelemetryLogsForFilesCtx(ctx context.Context, files []string) ([]TelemetryLog, error)
	ResolveTelemetryLog(id int) error
	// ResolveTelemetryLogAndGet resuelve el log y devuelve su contenido (para capturar el par
	// error→fix como memoria, C4). found=false si el id no existe.
	ResolveTelemetryLogAndGet(id int) (TelemetryLog, bool, error)
	// ResolveTelemetryLogAndGetCtx acota la resolución/lectura al proyecto de la credencial
	// (ctx, Track 18): un tenant no resuelve ni lee el log crudo de otro. found=false si no visible.
	ResolveTelemetryLogAndGetCtx(ctx context.Context, id int) (TelemetryLog, bool, error)
}

// SkillDecisionStore — log persistente de decisiones de skills (aceptada/rechazada).
type SkillDecisionStore interface {
	SaveSkillDecision(skillID, name, decision, reason string) error
	// SaveSkillDecisionFrom atribuye la decisión al project_id de origen (multi-tenant, Track 18).
	SaveSkillDecisionFrom(originProjectID, skillID, name, decision, reason string) error
	GetSkillDecisions() ([]SkillDecision, error)
	// GetSkillDecisionsCtx acota al proyecto de la credencial (ctx, Track 18 — aislamiento).
	GetSkillDecisionsCtx(ctx context.Context) ([]SkillDecision, error)
}

// WorkStore — pizarra compartida de unidades de trabajo (orquestación multi-agente).
type WorkStore interface {
	CreateWorkBatch(batchID string, specs []WorkUnitSpec) (WorkBatch, error)
	ClaimWorkUnit(batchID, agent string, ttlSeconds, maxAttempts int) (WorkUnit, bool, error)
	HeartbeatWorkUnit(id, owner string, fencingToken int64, ttlSeconds int) (bool, error)
	CompleteWorkUnit(id, result, status, agent string, fencingToken int64) error
	// CompleteWorkUnitConEfecto cierra declarando qué hizo el agente (report|apply); el efecto
	// se contrasta con la autonomía declarada de la unidad (L1/L2/L3).
	CompleteWorkUnitConEfecto(id, result, status, agent string, fencingToken int64, effect string) error
	// ApproveWorkUnit firma el intento en curso de una unidad L2 (maker/checker).
	ApproveWorkUnit(id, reviewer string) error
	WorkBatchStatus(batchID string) (WorkBatch, error)
	ActiveBatch() (WorkBatch, bool, error)
	ClearWorkBatch(batchID string) error
	// ReopenWorkUnit devuelve una unidad FALLIDA a `open` (reintento manual desde la cabina).
	ReopenWorkUnit(id string) error
	BidWorkUnit(unitID, agent string, bid float64, note string) error
	AwardWorkUnit(unitID string, ttlSeconds int) (WorkUnit, WorkBid, bool, error)
	WorkUnitBids(unitID string) ([]WorkBid, error)
}

// DebateStore — subsistema de debate multi-agente (Society of Minds) model-free: rondas de
// posturas atribuidas + tally determinista por mayoría/quórum.
type DebateStore interface {
	// gatedChoice: el choice que no puede ganar sin al menos un voto con evidencia
	// deterministica. Vacio = sin compuerta = el comportamiento de siempre.
	OpenDebate(topic string, rounds, quorum int, gatedChoice string) (Debate, error)
	PostPosture(debateID, agent, stance, model, evidence string) error
	AdvanceDebate(debateID string) (int, []DebatePosture, error)
	CastVote(debateID, agent, choice, model, evidence string) error
	TallyDebate(debateID string) (TallyResult, Debate, error)
	DebateStatus(debateID string) (Debate, []DebatePosture, []DebateVote, error)
}

// WorkflowStore — motor de orquestación DAG persistente (resumible entre sesiones).
type WorkflowStore interface {
	StartWorkflowRun(runID string, def WorkflowDef) (WorkflowRun, error)
	WorkflowRunStatus(runID string) (WorkflowRun, bool, error)
	WorkflowReady(runID string) ([]string, error)
	CompleteWorkflowStep(runID, stepID, result, stepStatus, idempotencyKey string) (WorkflowRun, error)
	WorkflowJournal(runID string) ([]RunEvent, error)
	WorkflowTraceOTLP(runID string) (string, error)
	WorkflowRollback(runID string) ([]CompensationStep, WorkflowRun, error)
	AbortWorkflowRun(runID, reason string) (WorkflowRun, error)
	CompleteCompensation(runID, stepID string) ([]CompensationStep, WorkflowRun, error)
	ProvideWorkflowInput(runID, stepID, input, status string) (WorkflowRun, error)
	WorkflowAwaiting(runID string) ([]AwaitingStep, error)
	VerifyWorkflowStep(runID, stepID string, pass bool, reflection, targetDigest string) (WorkflowRun, []string, error)
	WorkflowListRuns() ([]WorkflowRunSummary, error)
}

// LedgerStore — ledger de tokens de la sesión (gasto por superficie).
type LedgerStore interface {
	LedgerStatus() (TokenLedger, error)
	LedgerAdd(sessionID, surface string, tokens int) (TokenLedger, error)
	LedgerStatusDe(sessionID string) (TokenLedger, error)
	// LedgerReset pone en cero UNA sesión: la indicada, o la última que escribió si sessionID es vacío.
	LedgerReset(sessionID string) error
	// LedgerSesiones lista todas las sesiones con su total: musubi_tokens corre por MCP, no sabe cuál
	// es la suya, y sin la lista mostraba el número de otra terminal sin decir de quién era.
	LedgerSesiones() ([]SesionLedger, error)
}

// PhaseStore — pipeline por fases del loop dirigido (explore→plan→code→verify).
type PhaseStore interface {
	PhaseStatus() (PhaseState, bool, error)
	StartPhase(task string, phases []string) (PhaseState, error)
	AdvancePhase(phases []string) (PhaseState, bool, error)
	SetPhase(phase string, phases []string) (PhaseState, error)
	ClearPhase() error
}

// Maintainer — ciclo de mantenimiento (consolidar → olvidar → purgar → compactar).
type Maintainer interface {
	Maintain(opts MaintenanceOptions) (MaintenanceReport, error)
}

// Doctor — diagnóstico y reparación de la base de memoria.
type Doctor interface {
	Diagnose() (DiagnoseReport, error)
	DiagnoseQuick() (DiagnoseReport, error)
	RunCheck(code string) (CheckResult, error)
	Repair(code, mode string) (RepairResult, error)
	AutoHeal() (DiagnoseReport, error)
}

// Calibrator — calibración (opt-in) del estimador de tokens.
type Calibrator interface {
	SampleContents(limit int) ([]string, error)
	SaveDivisors(prose, code, jsn float64) error
	RecomputeTokens() error
}

// Insighter — resumen agregado de observabilidad activa (estado de la memoria).
type Insighter interface {
	Insights() (InsightsReport, error)
	// InsightsCtx acota los counts de observations al proyecto del contexto (Track 17, parcial).
	InsightsCtx(ctx context.Context) (InsightsReport, error)
}

// OutboxStore — outbox durable del sync SALIENTE del cerebro híbrido (F2): encolado
// transaccional de las observaciones 'shared' + claim/lease/backoff/dead-letter del drain
// offline-first. enqueueOutboxTx es interno (corre dentro de la tx del save/promote), así que
// no forma parte del contrato público; acá van los métodos que consume el drain (internal/mcp).
type OutboxStore interface {
	BackfillOutbox() (int, error)
	ClaimOutboxBatch(limit, leaseSeconds int) ([]OutboxItem, error)
	// Las marcas llevan el hash de lo que se empujó (OutboxItem.Hash): una edición local que llegó
	// mientras viajaba no queda enviada, reprogramada ni muerta por el resultado de la versión vieja.
	MarkOutboxSent(obsID, hash string) error
	MarkOutboxRetry(obsID, hash string, backoffSeconds int, errMsg string) error
	MarkOutboxDead(obsID, hash, errMsg string) error
	// ReclamoVigente es lo que el drain pregunta antes de cada push: si la fila sigue reclamada por el
	// claim que trajo el ítem y con el mismo contenido. HayOutboxPorSubir es el sondeo entre ticks. Las
	// dos son lecturas: ninguna toma el candado de escritura (ver outbox.go).
	ReclamoVigente(obsID, hash, reclamo string) (bool, error)
	HayOutboxPorSubir() (bool, error)
	// SoltarReclamo devuelve a la cola la fila que la pregunta de antes del push rechazó, si sigue
	// siendo de ESE claim (CAS sobre el reclamo): la que se editó mientras esperaba su turno, que
	// sin esto esperaba el lease entero. Ésta sí escribe.
	SoltarReclamo(obsID, reclamo string) error
	OutboxStats() (pending, sent, dead int, err error)
	// ReclamarBajada y AvanzarCursorBajada son el lease y el cursor monótono de la BAJADA: el mismo
	// resguardo que ClaimOutboxBatch le da a la subida, que la bajada no tenía (ver bajada_lease.go).
	ReclamarBajada(dueno string, leaseSeconds int) (bool, error)
	SoltarBajada(dueno string) error
	AvanzarCursorBajada(key string, v int64) error
	// ReiniciarBajadaPorAlcance es la ÚNICA excepción a esa monotonía, y existe porque el filtro de
	// proyecto del central SALTA filas en vez de ocultarlas: al ensanchar la credencial, lo saltado
	// queda debajo del cursor para siempre. Ver bajada_lease.go.
	ReiniciarBajadaPorAlcance(claveCursor, claveAlcance, alcance string) error
	// ListSharedForPull sirve el sync ENTRANTE (C5.3): lista la memoria 'shared' del proyecto del
	// ctx (aislamiento T17-19) con rowid > afterRowID, paginada. La corre el central en un pull.
	ListSharedForPull(ctx context.Context, afterRowID int64, limit int) ([]SharedObs, error)
	// IngestShared persiste una obs 'shared' bajada del central (sync ENTRANTE C5.3) SIN encolarla
	// en el outbox local (anti-loop). UPSERT idempotente por id. Devuelve si insertó una fila nueva y
	// si conservó una edición local sin salir, rebote o choque (ver Ingesta).
	IngestShared(o SharedObs) (Ingesta, error)
	OutboxHealth() (OutboxHealthReport, error)
	// OutboxHealthCtx es OutboxHealth acotado al proyecto del ctx: lo que muestra musubi_sync_status,
	// que también sirve el central a credenciales de otros proyectos (ver outbox.go).
	OutboxHealthCtx(ctx context.Context) (OutboxHealthReport, error)
	RequeueDeadOutbox() (int, error)
	// RegistrarViaje suma a sync_viajes lo que movió un tick que SALIÓ a la red, y ResumenDelSync
	// lo lee junto con las enviadas por sent_at y lo que no viaja, acotado al proyecto del ctx (ver
	// sync_viajes.go).
	RegistrarViaje(sentido string, v Viaje) error
	// RegistrarBajada es RegistrarViaje para la bajada, con la última bajada (MetaUltimaBajada) en
	// la MISMA transacción: es la edad que muestra musubi_sync_status (ver sync_viajes.go).
	RegistrarBajada(v Viaje, u UltimaBajada) error
	ResumenDelSync(ctx context.Context) (ResumenDelSync, error)
}

// DeviceStore — el REGISTRO DE LA FLOTA (track «Control de flota»): dispositivos controlados,
// su credencial y su última señal de vida. Ver internal/memory/devices.go y el dominio en
// internal/fleet.
//
// Es un rol aparte y no métodos sueltos en otra interfaz porque la flota es un eje distinto de la
// memoria: un consumidor que sólo administra máquinas (el plano de control) no tiene por qué
// depender de saber recuperar observaciones, y al revés. Es la misma disciplina de "interfaces
// chicas, compuestas" del resto de este archivo.
type DeviceStore interface {
	// AltaDevice registra un dispositivo. El id lo asigna el motor, NO el cliente; `token` es la
	// credencial cruda y sólo se guarda su SHA-256.
	AltaDevice(d fleet.Device, token string) (fleet.Device, error)
	// DevicePorToken resuelve la identidad de un dispositivo desde su credencial. Es el camino
	// que hace que un device no pueda afirmar ser otro.
	DevicePorToken(token string) (fleet.Device, bool, error)
	DevicePorNombre(projectID, name string) (fleet.Device, bool, error)
	// ListarDevices devuelve la flota de UN proyecto (aislamiento por tenant).
	ListarDevices(projectID string, incluirRevocados bool) ([]fleet.Device, error)
	// LatirDevice estampa la última señal de vida. Devuelve si actualizó; que NO actualice no es
	// un error (un agente revocado que todavía no se enteró es lo normal).
	LatirDevice(id string, ahora time.Time, muestra string) (bool, error)
	// LatirYTomarComandos es la del CAMINO CALIENTE: la señal de vida y la entrega de la cola en
	// UNA transacción. La puerta del latido usa ésta y no las dos por separado, porque a 2000
	// máquinas cada 30 s cada commit de más son ~67 fsync/s de más (ver latido.go).
	//
	// LatirDevice sigue existiendo y no es un duplicado: la sonda y el exec estampan vida SIN
	// tener nada que entregar, y hacerlas pasar por acá les cobraría una transacción de cola que
	// no necesitan.
	LatirYTomarComandos(id string, ahora time.Time, muestra string, tope int) (bool, []fleet.Comando, error)
	// ActualizarAutoreporte guarda la versión del agente y la dirección que la propia máquina
	// reporta. Es la única escritura que un device hace sobre el registro, y sólo sobre su fila.
	ActualizarAutoreporte(id, version, direccion string) error
	// ActualizarCapver guarda el CONTRATO que declara la máquina, aparte de su versión de
	// producto: dos builds distintos pueden hablar el mismo capver.
	ActualizarCapver(id string, capver int) error

	// ActualizarEmisor guarda QUÉ PROCESO late sobre esta fila y desde cuándo. Sólo mueve la
	// marca cuando el emisor CAMBIA: con un agente envejece, con dos alternándose vuelve a cero
	// en cada latido, y eso es lo que los distingue sin inferirlo de la cadencia.
	ActualizarEmisor(id, emisor string, ahora time.Time) error

	// ProyectosConBajasRecientes lista los proyectos con una revocación desde `desde`. Hace falta
	// aparte de `ProyectosConDevices` porque aquélla filtra las revocadas: un proyecto cuya última
	// máquina se dio de baja desaparece del export, y su baja es justo la que hay que anunciar.
	ProyectosConBajasRecientes(desde time.Time, tope int) ([]string, error)

	// RotacionesAbiertas lista las rotaciones de token de dispositivo en curso. El estado ya
	// estaba guardado y no lo miraba nadie: una rotación que nadie completa se ve igual que una
	// que nunca empezó.
	RotacionesAbiertas() ([]RotacionAbierta, error)
	// ProyectosConDevices lista los tenants que tienen máquinas activas (para el export federado
	// a Prometheus). `tope` acota el barrido; pedí uno de más para saber si hay más.
	ProyectosConDevices(tope int) ([]string, error)
	// SesionesVivas lista el plano de ENTRAR de un proyecto por todas las modalidades, en una
	// sola lista y con el nombre de cada máquina ya resuelto. Lee las dos tablas de sesión y NO
	// las fusiona: sus comportamientos difieren donde importa (ver internal/fleet/sesion_viva.go).
	SesionesVivas(projectID, deviceID string, tope int, ahora time.Time) ([]fleet.SesionViva, error)
	// CronologiaDeDevice cruza los TRES registros append-only (comandos, pantallas, shells) de
	// UNA máquina dentro de una ventana, del más nuevo al más viejo. La ventana va en el WHERE y
	// no se filtra después: con el filtro en Go, un tope alcanzado devolvería vacío para una
	// ventana vieja y ese vacío se lee como «no pasó nada». `truncado` dice si el tope cortó algo
	// que estaba ADENTRO de la ventana.
	CronologiaDeDevice(projectID, deviceID string, v fleet.Ventana, tope int, ahora time.Time) ([]fleet.Hecho, bool, error)
	// ObservacionesEnVentana y CodigoTocadoEnVentana son las dos lecturas que la FLOTA le hace a
	// la MEMORIA (fase 5 · S14): qué se escribió y qué código se tocó dentro de una ventana. El
	// aislamiento por proyecto sale del ctx, igual que en el resto del recall — y OJO con las
	// fechas: estas tablas guardan el formato de `CURRENT_TIMESTAMP` de SQLite, no RFC3339.
	ObservacionesEnVentana(ctx context.Context, v fleet.Ventana, tope int) ([]Observation, error)
	// ObservacionesQueNombran busca el término como FRASE, no como el OR de sus tokens: el
	// enlace `termino` afirma que el texto NOMBRA algo de esa máquina, y con OR un servicio
	// llamado `cognicion-db` quedaría enlazado a cualquier nota que diga «db».
	ObservacionesQueNombran(ctx context.Context, termino string, tope int) ([]Observation, error)
	CodigoTocadoEnVentana(ctx context.Context, v fleet.Ventana, tope int) ([]ArchivoTocado, error)
	// FijarConsentimiento escribe la POLÍTICA de consentimiento de una máquina (v38). Devuelve
	// false si no hay fila viva con ese id.
	FijarConsentimiento(deviceID string, c fleet.Consentimiento) (bool, error)

	FijarCapacidadDePreguntar(deviceID string, puede bool) error
	// Los dos hechos que el agente reporta y que antes se tiraban (A99 y A102).
	FijarMotivoNoPreguntar(deviceID, motivo string) error
	FijarFuenteDeCredencial(deviceID, fuente string) error
	// FijarServiciosOmitidos guarda cuántos servicios no entraron en el último inventario (A116).
	// Se llama SIEMPRE que llega un inventario, incluido el 0: un número que sólo se escribe
	// cuando hay recorte no puede decir que el recorte terminó.
	FijarServiciosOmitidos(deviceID string, omitidos int) error
	// FijarServiciosError guarda POR QUÉ una máquina no pudo enumerar sus servicios, o "" si pudo.
	// Es el opuesto de `FijarServiciosOmitidos`: aquél es «no entró todo», éste es «no vino nada».
	FijarServiciosError(deviceID, motivo string) error
	// FijarCapacidadDePreguntar guarda lo que el AGENTE reporta sobre si puede preguntarle a
	// alguien. Va aparte de la política porque son hechos de dueños distintos.
	// ── Ejecución remota (S5) ──
	// EncolarComando registra el pedido y lo deja pendiente. La fila se crea AL ENCOLAR: si nada
	// más sale bien, el pedido queda auditado igual.
	EncolarComando(c fleet.Comando) (fleet.Comando, error)
	// TomarComandos entrega a una máquina lo que le toca y lo marca entregado, en UNA
	// transacción (dos latidos concurrentes no pueden llevarse el mismo comando).
	TomarComandos(deviceID string, ahora time.Time, tope int) ([]fleet.Comando, error)
	// GuardarResultado registra cómo salió. `deviceID` es la GUARDA: el comando tiene que ser de
	// esa máquina, o se rechaza.
	GuardarResultado(deviceID, comandoID string, exit *int, stdout, stderr, errCanal string, ahora time.Time) error
	ComandoPorID(id string) (fleet.Comando, bool, error)
	BitacoraDeComandos(projectID, deviceID string, tope int) ([]fleet.Comando, error)
	// PodarSalidasDeComandos vacía stdout/stderr viejos SIN borrar la fila: la bitácora es
	// permanente, la salida caduca.
	PodarSalidasDeComandos(dias int, ahora time.Time) (int64, error)

	// El cooldown de las políticas de flota, que tiene que sobrevivir a un reinicio del cerebro
	// (S10b · A24): sin esto, reiniciar rearmaba todos los cooldowns, y reiniciar es lo primero
	// que alguien hace justo cuando algo va mal.
	CooldownsDePoliticas() (map[string]map[string]time.Time, error)
	MarcarDisparoDePolitica(politica, deviceID, alcance string, cuando time.Time) error
	PodarEstadoDePoliticas(vivas []string) (int64, error)

	// La BITÁCORA DE SESIONES DE SHELL INTERACTIVA (S5b). Ninguna de estas firmas tiene por dónde
	// pasar el CONTENIDO de una sesión: lo que se guarda es que hubo acceso, no qué se tecleó.
	AbrirSesionShell(s fleet.SesionShell) (fleet.SesionShell, error)
	SesionShellPorID(id string) (fleet.SesionShell, bool, error)
	TocarSesionShell(id string, ahora time.Time) error
	CerrarSesionShell(id string, estado fleet.EstadoShell, motivo string, ahora time.Time) error
	SesionShellAbiertaDe(principal, deviceID string, ahora time.Time) (fleet.SesionShell, bool, error)
	BitacoraDeShell(projectID, deviceID string, tope int) ([]fleet.SesionShell, error)
	CerrarSesionesShellVencidas(ahora time.Time) (int64, error)
	// DevicePorID lo necesita el relay: una vez abierta la sesión, lo único que se guarda de la
	// máquina es su id, y la concesión se re-evalúa contra el device en CADA request.
	DevicePorID(id string) (fleet.Device, bool, error)
	// ── Pantalla (S6) ──
	// Ninguna de estas firmas recibe ni devuelve una contraseña: la garantía G1 se sostiene por
	// construcción, no por disciplina.
	AbrirSesionPantalla(s fleet.SesionPantalla) (fleet.SesionPantalla, error)
	MarcarSesion(deviceID, sesionID string, estado fleet.EstadoSesion, errMsg string, ahora time.Time) error
	// ResponderConsentimiento registra cómo contestó el usuario de la máquina (A57). La sesión
	// tiene que ser de ESE device y estar todavía esperando: sólo se contesta una vez.
	ResponderConsentimiento(deviceID, sesionID string, r fleet.RespuestaAviso, ahora time.Time) error
	// ResponderConsentimientoDeShell es el gemelo para el camino de shell. Existe porque `pide`
	// prometía «tiene que aceptar; sin respuesta no hay sesión» y ese camino no preguntaba nada:
	// abría el prompt y mandaba un aviso que la persona no podía contestar.
	ResponderConsentimientoDeShell(deviceID, sesionID string, r fleet.RespuestaAviso, ahora time.Time) error
	// Archivos por la flota (migración 60, archivos.go). La fila es la transferencia y su bitácora.
	AltaTransferencia(t fleet.Transferencia) (fleet.Transferencia, error)
	Transferencia(id string) (fleet.Transferencia, bool, error)
	TransferenciasDe(deviceID string, limite int) ([]fleet.Transferencia, error)
	ResponderConsentimientoDeArchivo(deviceID, id string, r fleet.RespuestaAviso, ahora time.Time) error
	CompletarSubida(deviceID, id string, tamano int64, sha string) error
	TerminarTransferencia(deviceID, id string, estado fleet.EstadoArchivo, motivo string, ahora time.Time) error
	MarcarArchivoBorrado(id string) error
	ArchivosParaBorrar(ahora time.Time) ([]string, error)
	// FijarCapsDevice es el segundo candado de la 4c-5: lo llama SÓLO `musubi fleet caps`, dentro
	// del server. Ninguna tool remota.
	FijarCapsDevice(deviceID string, caps []fleet.Cap) (bool, error)
	// SesionShellEsperandoDe acota por PRINCIPAL: el permiso se le dio a quien preguntó, y la
	// pregunta que vio la persona lo nombraba.
	SesionShellEsperandoDe(deviceID, principal string, ahora time.Time) (fleet.SesionShell, bool, error)
	SesionesDePantalla(projectID, deviceID string, tope int, ahora time.Time) ([]fleet.SesionPantalla, error)
	GuardarRustdeskID(deviceID, rid string) error
	// QuienMasDiceSer deriva la COLISIÓN de rustdesk_id: qué otras máquinas reportan el mismo id.
	// Devuelve los nombres del alcance de quien pregunta y un conteo de las de afuera — alcanza
	// para decir «este id es ambiguo» sin nombrar la máquina de otro tenant.
	QuienMasDiceSer(deviceID, rid, projectID string) ([]string, int, error)
	// RevocarDevice es el kill-switch: deja de autenticar en el acto y la fila queda para la
	// auditoría. ARRASTRA los servicios de esa máquina (S12), en la misma transacción.
	RevocarDevice(projectID, name string) (bool, error)
	// RenombrarDevice cambia el nombre CONSERVANDO EL ID, y con él la bitácora, las sesiones y
	// el inventario de servicios. Dar de baja y volver a enrolar daba un id nuevo, o sea que
	// cambiar un nombre costaba el historial entero (A64).
	RenombrarDevice(projectID, viejo, nuevo string) (fleet.Device, error)
	// EtiquetarDevice REEMPLAZA las etiquetas de una máquina (F6.1 de la Sala). Las etiquetas no dan
	// permisos —ni las concesiones ni las políticas las leen—, así que cambiarlas no es un cambio de
	// autorización. Una lista vacía las borra.
	EtiquetarDevice(projectID, name string, tags []string) (fleet.Device, error)
}

// ServiceStore es el inventario de QUÉ CORRE ADENTRO de cada máquina de la flota (S12): units de
// systemd, servicios de Windows, contenedores.
//
// Es un rol APARTE de DeviceStore y no seis métodos más colgados de él, por la disciplina de
// «interfaces chicas, compuestas» que ya sigue el resto del archivo: quien sólo necesita el
// inventario de máquinas no tiene por qué depender del de servicios.
//
// Ninguna firma de acá recibe un `project_id` para ESCRIBIR: el proyecto de un servicio sale
// siempre del device (que se resuelve adentro), nunca de lo que declare el llamador. Que no haya
// por dónde pasarlo es la garantía, no la disciplina.
type ServiceStore interface {
	AltaServicio(s fleet.Servicio) (fleet.Servicio, error)
	// ReportarServicios es la escritura del AGENTE: `deviceID` viene del TOKEN y acota TODO lo
	// que se toca. Devuelve (nuevos, actualizados).
	ReportarServicios(deviceID string, ahora time.Time, reportes []fleet.ReporteServicio) (int, int, error)
	// ReportarSaludDeServicios actualiza salud SIN crear ni podar: es el camino de un colector
	// externo para un servicio DECLARADO (un bot, un puente) que ninguna máquina enumera.
	ReportarSaludDeServicios(deviceID string, ahora time.Time, reportes []fleet.ReporteServicio) (int, []string, error)
	ListarServicios(projectID, deviceID string, incluirRevocados bool) ([]fleet.Servicio, error)
	ServiciosDeDevice(deviceID string) ([]fleet.Servicio, error)
	RevocarServiciosDeDevice(deviceID string) (int64, error)
	// PodarServiciosAusentes saca lo que la máquina dejó de reportar. Una lista VACÍA no poda
	// nada: «no reportó ninguno» es también lo que se ve cuando el agente arrancó a medias.
	// `vacioAfirma` es la excepción y hay que ganársela: sólo cuando la máquina DIJO que no corre
	// nada —el bloque vino y vino vacío— la lista vacía poda el inventario entero (A78).
	PodarServiciosAusentes(deviceID string, vivos []string, vacioAfirma bool) (int64, error)

	// ── Ventanas de mantenimiento (Ola 1) ───────────────────────────────────────────────────
	// «De tal hora a tal hora esta máquina va a estar rara a propósito». Vive acá y no en un
	// silence de Alertmanager porque un silence calla el aviso y NO frena las políticas: el
	// auto-heal levantaría el servicio en mitad del mantenimiento y nadie se enteraría.
	AbrirMantenimiento(m fleet.Mantenimiento) (fleet.Mantenimiento, error)
	CancelarMantenimiento(deviceID, projectID, id string) (bool, error)
	// DevicesEnMantenimiento devuelve el CONJUNTO de máquinas en ventana ahora. Conjunto y no
	// lista de ventanas: los dos llamadores preguntan lo mismo, y dos copias de una comparación
	// de bordes se separan.
	DevicesEnMantenimiento(ahora time.Time) (map[string]bool, error)
	MantenimientosDeDevice(deviceID string, tope int) ([]fleet.Mantenimiento, error)

	// ── Rotación del token de un dispositivo (Ola 2) ────────────────────────────────────────
	// Los DOS tokens valen durante la ventana porque el agente se entera del nuevo en la
	// RESPUESTA de un latido, o sea después de haber usado el viejo: sin solapamiento quedaría
	// afuera entre que lo recibe y lo guarda.
	AbrirRotacion(deviceID string, vence time.Time) (string, error)
	CompletarRotacion(deviceID string) error
	AbandonarRotacionesVencidas(ahora time.Time) (int64, error)
	DevicePorTokenConRotacion(token string, ahora time.Time) (fleet.Device, bool, bool, error)

	// ── Aprobación de cuatro ojos (Ola 2) ───────────────────────────────────────────────────
	// CUÁNTAS PERSONAS hacen falta para abrir una sesión. Es un eje aparte de las capacidades
	// (quién puede) y del consentimiento (qué se le debe a quien está en la máquina): ninguno de
	// los dos puede expresar «hace falta una segunda persona», y en un servidor de producción
	// —donde no hay nadie sentado— el consentimiento no protege a nadie.
	FijarAprobacion(deviceID string, requiere bool) (bool, error)
	AbrirSolicitudDeAprobacion(s fleet.SolicitudDeAprobacion) (fleet.SolicitudDeAprobacion, error)
	SolicitudDeAprobacionPorID(id string) (fleet.SolicitudDeAprobacion, bool, error)
	// AprobacionVigenteDe acota por solicitante Y por capacidad: la aprobación se le dio a QUIEN
	// pidió para hacer ESO. Sin los dos filtros, el permiso más barato habilita el más caro.
	AprobacionVigenteDe(deviceID, solicitante string, cap fleet.Cap, ahora time.Time) (fleet.SolicitudDeAprobacion, bool, error)
	ResolverAprobacion(id, aprobador, nota string, concede bool, ahora time.Time) (bool, error)
	// ConsumirAprobacion gasta el permiso, y el un-solo-uso lo garantiza el WHERE del UPDATE.
	// Si devuelve false, el llamador TIENE que negarse: significa que ya se usó o venció.
	ConsumirAprobacion(id string, ahora time.Time) (bool, error)
	AprobacionesPendientes(projectID string, ahora time.Time, tope int) ([]fleet.SolicitudDeAprobacion, error)
}

// SpecProjectionStore — federación de specs (spec-graph F4). Una spec marcada `shared: true` se
// proyecta como observación DERIVADA que REUSA el carril de observaciones (outbox, dead-letter,
// backfill, redacción forzada del central): no hay un segundo mecanismo de sync para specs (R5). La
// proyección NO es fuente de verdad —lo es el SPEC.md en el FS—: es función pura del conjunto de
// specs `shared` en disco, reconciliada al abrir (R10). El `content` lo arma el caller de los campos
// parseados (D3/D6: core fiel, política de leer el FS en la capa de tools). Son métodos DEDICADOS —no
// wrappers de SaveObservation— porque una proyección saltea las guardas de observación humana (el
// sobre de procedencia, el dedup por hash): es una fila reconstruible, no texto humano (D5). Ver
// internal/memory/spec_projection.go y specs/spec-graph-f4-federacion/.
type SpecProjectionStore interface {
	ProjectSpecShared(specID, projectID, content string, emb []float32) error
	RetractSpecProjection(specID, projectID string) error
	ReconcileSpecProjections(shared []SpecProjectionInput) error
	// SpecProjectionObsID reconstruye el id determinista de la proyección (mismo criterio de
	// project_id que ProjectSpecShared) para que la capa mcp dispare la detección spec→creencias (F5)
	// sin ver `effectiveProjectID` ni el prefijo del namespace, ambos no exportados.
	SpecProjectionObsID(specID, projectID string) string
}

// StorageBackend es la unión de todos los roles: el contrato que un backend completo debe
// satisfacer. Embebe io.Closer-equivalente vía Close.
type StorageBackend interface {
	ObservationStore
	RecallEngine
	GraphStore
	RelationStore
	ConflictDetector
	CodeMemoryStore
	CodeGraphStore
	MetaStore
	TelemetryStore
	SkillDecisionStore
	WorkStore
	DebateStore
	WorkflowStore
	LedgerStore
	PhaseStore
	Maintainer
	Doctor
	Calibrator
	Insighter
	OutboxStore
	SpecProjectionStore
	DeviceStore
	ServiceStore

	// Close libera los recursos del backend (espera trabajo en background y cierra
	// la conexión subyacente).
	Close() error
}

// Aserción en tiempo de compilación: *DbEngine (el backend SQLite de referencia)
// satisface el contrato completo. Si se agrega un método al contrato que DbEngine no
// implementa —o cambia una firma— esto rompe la compilación de inmediato.
var _ StorageBackend = (*DbEngine)(nil)
