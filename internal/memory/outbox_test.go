package memory

import (
	"testing"
)

// --- Helpers ---

// countOutbox cuenta las filas de outbox para un obs_id dado.
func countOutbox(t *testing.T, e *DbEngine, obsID string) int {
	t.Helper()
	var n int
	if err := e.db.QueryRow(`SELECT COUNT(*) FROM outbox WHERE obs_id = ?`, obsID).Scan(&n); err != nil {
		t.Fatalf("countOutbox: %v", err)
	}
	return n
}

// outboxRow lee status/attempts/enqueued_hash de un obs_id.
func outboxRow(t *testing.T, e *DbEngine, obsID string) (status string, attempts int, hash string) {
	t.Helper()
	var h *string
	if err := e.db.QueryRow(`SELECT status, attempts, enqueued_hash FROM outbox WHERE obs_id = ?`, obsID).
		Scan(&status, &attempts, &h); err != nil {
		t.Fatalf("outboxRow(%s): %v", obsID, err)
	}
	if h != nil {
		hash = *h
	}
	return status, attempts, hash
}

// encolado es el hash que la fila de obsID tiene encolado ahora. Sin deriva es también el
// content_hash de la observación —contra lo que compara una marca (hashActual)— y el OutboxItem.Hash
// con que el drain la reclamó, así que sirve para nombrarle a una marca la versión que salió.
func encolado(t *testing.T, e *DbEngine, obsID string) string {
	t.Helper()
	_, _, h := outboxRow(t, e, obsID)
	return h
}

// --- T1.1: migración v11 ---

func TestMigrationV11OutboxSchema(t *testing.T) {
	e := newTestEngine(t)

	// user_version quedó en la última migración (16 en este binario: C5.1 añadió
	// observations.author sobre la v15 de Track 18, v13/v14 de Track 17, etc.).
	v, err := e.schemaVersion()
	if err != nil {
		t.Fatalf("schemaVersion: %v", err)
	}
	if v != latestSchemaVersion() {
		t.Errorf("user_version = %d, esperaba %d", v, latestSchemaVersion())
	}
	// Guarda deliberada: agregar una migración obliga a tocar este número. Que sea molesto es
	// el punto — así nadie suma una migración sin darse cuenta de que cambió el esquema.
	// v23 = ledger de uso: una fila por invocación de tool (F0 · «Potencia medida»).
	// v24 = contadores del arsenal: qué pasó con cada skill al activarse (§7 · «Forja global»).
	// v25 = historia de reclamos: quién tomó cada unidad y cuándo, para que la escalada diagnostique
	//       en vez de repetir un string fijo (F1 · doctrina de loop-engineering).
	// v26 = autonomía declarada por unidad (L1/L2/L3) + la firma del revisor atada al intento
	//       que revisó (F2 · doctrina de loop-engineering).
	// v27 = las dos señales del detector (léxico y coseno) guardadas POR SEPARADO: `confidence`
	//       significaba una cosa distinta según la fila y desde afuera no se podía notar.
	// v28 = libro de evidencia del MODO SOMBRA: las dos lecturas de un par (model-free y motor)
	//       lado a lado. La del motor se descarta; la tabla existe para poder recalibrar los
	//       umbrales con pares etiquetados, que eran 8.
	// v29 = registro de la FLOTA: el dispositivo como entidad de primera clase (track «Control de
	//       flota», S1). Sin columna `online` —se deriva de last_seen—, sin el token crudo —sólo
	//       su SHA-256— y sin borrado físico —revocar es una bandera, para que la auditoría
	//       sobreviva a la baja.
	// v30 = la ÚLTIMA muestra de cada máquina de la flota (S4). Una COLUMNA y no una tabla de
	//       series: Musubi guarda el presente de la flota; la historia, si hace falta, la guarda
	//       Prometheus. Se escribe en el mismo UPDATE que ya estampa last_seen.
	// v31 = BITÁCORA DE EJECUCIÓN REMOTA (S5). La tabla más sensible del esquema: quién pidió
	//       correr qué en qué máquina ajena. La fila se crea AL ENCOLAR, no al terminar, para que
	//       un pedido que nunca se completó quede igual registrado.
	// v32 = BITÁCORA DE SESIONES DE PANTALLA (S6) + el rustdesk_id de cada máquina. La tabla NO
	//       tiene columna para la contraseña, ni en claro ni hasheada: guardarla sería un llavero
	//       de acceso a la flota entera, y hashearla no serviría (quien verifica es RustDesk).
	// v33 = COOLDOWN PERSISTENTE DE LAS POLÍTICAS DE FLOTA (S10b). Hasta acá el cooldown vivía
	//       sólo en memoria, así que reiniciar el cerebro lo rearmaba entero — y reiniciar es lo
	//       primero que alguien hace justo cuando algo va mal, que es cuando las políticas están
	//       disparando. Clave compuesta (política, máquina): el cooldown es por par.
	// v34 = BITÁCORA DE SESIONES DE SHELL INTERACTIVA (S5b). El registro más sensible del
	//       esquema, y lo que NO tiene es su diseño: no hay columna para el contenido de la
	//       sesión. Grabar lo que alguien teclea en una terminal es una decisión legal antes que
	//       técnica. Se guarda que HUBO acceso: quién, dónde, cuándo y por cuánto.
	// v35 = PROCEDENCIA DEL rustdesk_id (S6b). Ese id lo REPORTA la máquina, así que es entrada
	//       no confiable: se guarda CUÁNDO cambió y cuál era el anterior. La colisión —dos
	//       máquinas diciendo ser la misma— NO se guarda: se deriva, como el «en línea».
	// v36 = INVENTARIO DE SERVICIOS POR MÁQUINA (S12): qué corre ADENTRO de cada máquina de la
	//       flota. Lo que NO tiene es su diseño, y son tres ausencias: ninguna columna de estado
	//       (se deriva de `last_health` y de la edad de `last_report`, igual que el «en línea»),
	//       ninguna serie temporal (B5: la historia la guarda Prometheus) y ninguna foreign key
	//       (no hay ni una en el repo; la integridad se sostiene en el alta, copiando el
	//       project_id del device). El único es (project_id, device_id, name): el nombre de un
	//       servicio sólo es único DENTRO de su máquina.
	// v37 = QUIÉN PUSO CADA SERVICIO EN EL INVENTARIO (`services.declared`), porque eso decide
	//       quién puede sacarlo. La poda por ausencia da de baja lo que la máquina dejó de
	//       reportar, y sin esta columna se llevaba puesto lo DECLARADO A MANO — que es, por
	//       definición, lo que ningún enumerador ve: un Tier B que no enumera, un bot, un puente.
	//       El backfill marca declaradas las filas con `last_report IS NULL`, que es la firma
	//       exacta del alta a mano: el agente siempre escribe la fecha del latido.
	// v38 = QUÉ SE LE DEBE A QUIEN ESTÁ EN LA MÁQUINA (`devices.consentimiento`) y SI HAY ALGUIEN
	//       A QUIEN PREGUNTARLE (`devices.puede_preguntar`). Son dos columnas y no una porque son
	//       hechos de dueños distintos: la primera es una POLÍTICA que escribe quien administra;
	//       la segunda es una CAPACIDAD MEDIDA que reporta el agente. El dominio las cruza —
	//       `pide` sobre una máquina que no puede preguntar se degrada a PROHIBIDO, no a libre—.
	//       `consentimiento` arranca VACÍO y no en un grado: el default vive en el dominio, y
	//       tenerlo también acá dejaría las filas viejas atrás el día que cambie.
	// v39 = EL ENFRIAMIENTO DE UNA POLÍTICA DEJA DE SER POR MÁQUINA (`fleet_policy_state.alcance`,
	//       y la PK pasa a ser (policy, device_id, alcance)). Era el bloqueo anotado de A44 y era
	//       real: dos políticas sobre servicios distintos de la MISMA máquina caían en la misma
	//       fila, así que reiniciar uno dejaba muda a la política del otro durante todo el
	//       cooldown — y el segundo se quedaba caído por haber actuado sobre el primero. Se
	//       RECREA la tabla porque SQLite no sabe cambiar una PRIMARY KEY; lo existente se copia
	//       con `alcance = ''`, que es lo que corresponde a los cooldowns de políticas de host.
	//       Se llama `alcance` y no `servicio` a propósito: lo que representa es QUÉ toca la
	//       política adentro de la máquina, y lo próximo que se vigile ahí (un contenedor, un
	//       montaje, una interfaz) va a querer el mismo espaciado sin migrar de nuevo.
	// v40 = CÓMO CONTESTÓ EL USUARIO cuando hubo que pedirle permiso (`screen_sessions.
	//       consentimiento`). Columna propia y no un texto adentro de `error`: «me dijeron que no»
	//       NO es un error, es el sistema funcionando, y las tres formas de no conceder —negada,
	//       sin_respuesta, no_se_pudo— se arreglan distinto. Vacía es el valor de casi todas las
	//       filas y significa «no hizo falta preguntar».
	// v41 = QUIÉN ORIGINÓ EL COMANDO (`device_commands.origen`): una persona o una regla. Se
	//       GUARDA en vez de derivarse porque es un hecho del pasado: hoy la diferencia se lee del
	//       nombre del principal, y las políticas se agregan y se sacan, así que un comando de
	//       hace tres meses se etiquetaría mal. EL DEFAULT '' SIGNIFICA «NO SE SABE» Y NO
	//       «PERSONA» — rellenar las filas viejas con `persona` le atribuiría a alguien cada
	//       disparo automático anterior a esta migración.
	// v42 = VENTANAS DE MANTENIMIENTO (`device_maintenance`). Es un hecho del DOMINIO y no un
	//       silence de Alertmanager, porque un silence calla el aviso y no frena las POLÍTICAS:
	//       un reinicio planificado dispara `servicio_caido`, el auto-heal levanta el servicio en
	//       mitad del mantenimiento, y el silence sólo garantiza que nadie se entere. Append-only
	//       como las otras dos bitácoras: cancelar una ventana es escribir otra fila.
	// v43 = ROTACIÓN DEL TOKEN DE UN DISPOSITIVO (`token_sha256_nuevo`, `rotacion_vence`). Los
	//       DOS hashes valen durante la ventana porque el agente se entera del nuevo en la
	//       RESPUESTA de un latido, o sea después de haber usado el viejo: sin solapamiento
	//       quedaría afuera entre que lo recibe y lo guarda. Vencida, la rotación se ABANDONA
	//       (sigue el viejo) en vez de completarse a la fuerza — rotar es higiene, y para la
	//       emergencia está revocar, que es instantáneo y no depende de que el agente coopere.
	// v44 = APROBACIÓN DE CUATRO OJOS (`devices.requiere_aprobacion`, `fleet_approvals`). Es un
	//       TERCER eje: las capacidades dicen quién puede, el consentimiento qué se le debe a
	//       quien está en la máquina, y esto CUÁNTAS PERSONAS hacen falta. Ninguno de los otros
	//       dos puede expresarlo, y en un servidor de producción —donde no hay nadie sentado— el
	//       consentimiento no protege a nadie mientras una sola persona con `shell` hace lo que
	//       quiera. Append-only: usar una aprobación la marca `usada`, no la borra, porque «esta
	//       sesión la aprobó fulano» es el hecho que el control existe para dejar escrito.
	// v45 = `pide` EN LA SHELL (`shell_sessions.consentimiento`). El grado promete «tiene que
	//       aceptar; sin respuesta no hay sesión» y ese camino no preguntaba nada: mandaba un
	//       aviso que el usuario no podía contestar y abría el prompt igual, porque
	//       AvisaAlUsuario() es true para `pide` también. La columna sostiene el flujo de dos
	//       llamadas que pantalla ya tenía.
	// v46 = EL PLANO DEL COMANDO (`device_commands.plano`). Los tres caminos —pantalla, shell y
	//       exec— encolan `musubi:avisar` con el MISMO argv, y la cronología clasificaba los tres
	//       como plomería de pantalla: un principal con sólo `screen:view` leía «fulano está
	//       ejecutando comandos acá» y «...abriendo una terminal...». El argv no los distingue y
	//       el texto es de presentación, así que el plano lo declara quien encola.
	// v47 = EL PANEL DEJA DE SER UN ECO (`model`/`evidence` en posturas y votos, `gated_choice`
	//       en debates). Dos jueces del mismo modelo no son dos opiniones, y el tally contaba
	//       filas: un lente que corrio los tests pesaba igual que uno que opino. Los campos
	//       pudieron nacer OBLIGATORIOS porque las tres tablas del debate estaban en cero filas.
	// v48 = EL PISO DE LECTURA, GRABADO EN LA BASE (`schema_floor`). La guarda de compatibilidad
	//       hacia adelante era un booleano —o el binario llega al esquema, o se niega—, así que
	//       trataba igual a una base que cambió de forma y a una que sólo sumó columnas, y
	//       obligaba a un cutover duro de toda la malla por cada migración. El piso lo deriva el
	//       binario que migra (la migración no-readCompatible más alta) y lo deja grabado, porque
	//       el binario viejo no puede derivarlo: no conoce las migraciones futuras. Va en una
	//       tabla y no en `PRAGMA application_id` porque el default del PRAGMA es 0 y 0 también
	//       sería un piso válido: «ausente» y «cualquiera puede leer» serían el mismo número.
	// v49 = EL CAPVER POR MÁQUINA (`devices.capver`). `agent_version` dice qué BUILD corre; esto
	//       dice qué CONTRATO habla, y no es lo mismo: dos builds distintos pueden compartir
	//       capver, que es justamente el punto de tener una banda [CapverMin, Capver]. Sin la
	//       columna, «¿qué máquinas no pueden hablar mi protocolo?» sólo se contesta esperando el
	//       próximo latido de cada una. readCompatible: ningún camino de lectura filtra por ella.
	// v50 = LO QUE EL AGENTE DIJO Y SE TIRABA (`devices.motivo_no_preguntar`, `devices.token_fuente`).
	//       Las dos venían en el latido, se usaban para UNA línea de log «una vez por máquina» y no
	//       se persistían — así que a «¿por qué esta máquina no puede preguntar?» (A99) y «¿por qué
	//       su token no puede rotar?» (A102) el sistema no sabía responder, aunque el agente se lo
	//       había dicho. El costo se pagó las dos veces leyendo código y leyendo un .cmd EN la
	//       máquina. Las dos arrancan VACÍAS y el vacío significa «no lo dijo»: leer el silencio de
	//       un agente viejo como «no puede» sería acusar a la flota de un defecto que nadie midió.
	//       readCompatible: es ADD COLUMN sobre `devices` y ninguna consulta existente filtra por
	//       ellas, así que un lector anterior devuelve las mismas filas.
	// v51 = CUÁNTOS SERVICIOS NO ENTRARON (`devices.servicios_omitidos`). El latido lleva un techo
	//       y el agente cortaba la lista escribiendo el número en su propio log, en la máquina,
	//       una vez por arranque: donde nadie mira. Del lado del cerebro, 64 truncados y 64
	//       completos eran el mismo mensaje — y como la poda da de baja lo que no vino, no era una
	//       ceguera sino una afirmación falsa: 26 servicios `docker` y 87 de Windows anotados como
	//       revocados en `davantis-1`, entre ellos 11 contenedores que estaban corriendo (A116).
	//       Arranca en 0 y el 0 significa «no recortó»: acá la ambigüedad con «no lo dijo» SÍ es
	//       aceptable —al revés que en v50— porque un agente viejo que trunca deja el 0, que es
	//       exactamente el comportamiento de hoy; no se pierde nada que ahora exista.
	//       readCompatible: mismo criterio que v50.
	//
	// v52 = REPARAR LA BIFURCACIÓN DE 47 Y 48. Renumerar las de flota arregla las bases que venían
	//       por main, y NO las que ya habían pasado por las 47/48 de flota: para ésas el aplicador
	//       saltea las de main —`if m.version <= current { continue }`— y se quedan sin
	//       `schema_floor` ni las columnas del panel, con `user_version` diciendo que todo se
	//       aplicó. Medido el 2026-09-09 sobre una copia real en esquema 48: «error al grabar el
	//       piso de lectura: no such table: schema_floor», o sea una base que el binario NO ABRE.
	//       Repite el DDL de las dos (idempotente por construcción) en vez de invocarlas: una
	//       migración que llama a otra ata dos versiones que después nadie puede mover aparte.
	//
	// LAS v50 Y v51 ERAN LA 47 Y LA 48 EN LA RAMA DE FLOTA Y SE RENUMERARON AL MERGEAR. Las dos
	// ramas estrenaron 47 y 48 en paralelo con contenido distinto, y el aplicador saltea con
	// `if m.version <= current { continue }`: dejarlas duplicadas no habría fallado, habría dejado
	// migraciones MUERTAS en silencio — en los DOS sentidos, según por qué rama hubiera venido la
	// base. La v52 es la mitad que la renumeración sola no cubre.
	// v53 = POR QUÉ ESTA MÁQUINA NO PUEDE ENUMERAR (`devices.servicios_error`). Cuando el
	//       enumerador falla, el agente NO manda el inventario —a propósito: media lista haría que
	//       el cerebro pode lo que no vino— y lo escribe en SU log, una vez por hora. Desde el
	//       cerebro ese silencio era idéntico al de un inventario que no cambió, así que una
	//       máquina rota se veía igual que una sana y estable. Medido el 2026-09-09 en
	//       `davantis-1`: 64 alertas `ServicioSinNoticias` —una por servicio conocido—, 61 horas
	//       sin reportar, con el agente vivo y mandando CPU y uptime. Sesenta y cuatro alertas para
	//       UNA causa, y ninguna la nombra. Guarda el MOTIVO y no un booleano porque las causas se
	//       arreglan distinto, y un `true` obligaría a entrar a la máquina para saber cuál es — que
	//       es el paso manual que esto elimina. readCompatible: ADD COLUMN, ninguna consulta
	//       existente cambia de resultado.
	//    54 · `quien_esta_latiendo_sobre_esta_fila` — `devices.emisor` y `devices.emisor_desde`.
	//       Dos agentes latiendo sobre una fila eran indistinguibles de uno: la credencial del
	//       latido es de la MÁQUINA y no del proceso, así que dos agentes corriendo a la vez
	//       escriben los dos sobre la misma fila y el cerebro ve un único agente sano latiendo el
	//       doble de seguido. Es lo que hizo que A92 se cerrara con el problema todavía puesto —el
	//       diagnóstico se hizo midiendo la CADENCIA, una inferencia sobre un efecto de segundo
	//       orden—. `emisor_desde` sólo se mueve cuando el emisor CAMBIA: con un agente envejece,
	//       con dos vuelve a cero en cada latido. readCompatible: dos ADD COLUMN.
	//    55 · `cuando_se_revoco_esta_maquina` — `devices.revoked_at`. Revocar una máquina resuelve
	//       TODAS sus alertas en silencio: del otro lado del canal, «se arregló» y «la sacamos del
	//       inventario» llegan como el mismo `[RESOLVED]`. Guarda el CUÁNDO y no un booleano
	//       —`revoked` ya dice que pasó— para poder emitir una serie ACOTADA EN EL TIEMPO que
	//       acompañe a las resoluciones y después desaparezca sola. readCompatible: ADD COLUMN.
	//    56 · `indices_observation_relations`. La tabla de sinapsis no tenía NI UN índice propio:
	//       los dos autoindex de SQLite (PK y UNIQUE) arrancan por source_id, así que la lectura
	//       por target_id y la de la cola de conflictos por status eran scan completo. Se agrega
	//       en la migración Y en la baseline, siguiendo la convención de la v21. Se pone ahora,
	//       con 252 filas, porque crear el índice con la tabla chica cuesta milisegundos y la cola
	//       crece ~10/día: el scan se vuelve visible recién cuando ya molesta. readCompatible: un
	//       índice cambia el PLAN, nunca el RESULTADO de una consulta.
	//    57 · `expansion_como_relevancia_elegida`. `bumpAccess` lo llamaban DOS caminos que no
	//       significan lo mismo: recall.go bumpea lo que acaba de SERVIR —el ranker escribiendo
	//       sobre su propia salida, el lazo endógeno de N4— y expand.go bumpea lo que el agente
	//       ELIGIÓ de entre lo servido, con el titular delante. Sumadas en `access_count`, la
	//       segunda era irrecuperable, y es la única etiqueta de relevancia del sistema que no
	//       deriva de la similitud —la que le falta al banco de recall para poder juzgar a MMR sin
	//       el sesgo que infla su costo. Se separan en `expand_count` / `last_expanded`. NO cambia
	//       el ranking: access_count sigue recibiendo los mismos incrementos, las columnas nuevas
	//       se suman. Arranca en cero y no se pudo rellenar (el ledger no guarda argumentos, y
	//       dentro de access_count las dos señales ya están sumadas). readCompatible: dos ADD
	//       COLUMN con default.
	//    58 · `contador_honesto_del_sync`. El sello 'espejo' del pull pisaba también las filas
	//       'sent', así que cada nota propia que rebotaba dejaba de contar como enviada: en
	//       davantis-1, 308 de 312 'sent' eran justo las que el central había retirado. Se agregan
	//       outbox.sent_at (cuándo salió de acá), outbox.sent_hash (qué contenido entregó) y la
	//       tabla sync_viajes (lo que movió cada tick, por día y sentido). Es la ÚNICA migración de
	//       la ola 2. readCompatible: tabla nueva y dos ADD COLUMN nullables.
	//    59 · `ledger_ab_del_decididor`. El decididor de skills se enciende detrás de un A/B
	//       default-off (spec skills-decididor, R10): la tabla decididor_ab guarda por
	//       (project_id, brazo) las oportunidades (denominador, central), las exigencias
	//       (telemetría) y las cargadas (numerador, local), para medir el lift antes de
	//       comprometer gasto de motor. readCompatible: tabla nueva que ningún lector viejo consulta.
	//    60 · `device_files`. Pasar archivos por la flota (panel 4c): una fila por archivo que va
	//       o viene, que es también su bitácora. readCompatible: tabla nueva.
	if latestSchemaVersion() != 60 {
		t.Errorf("latestSchemaVersion() = %d, esperaba 60", latestSchemaVersion())
	}

	// La tabla outbox existe con las columnas esperadas.
	rows, err := e.db.Query(`PRAGMA table_info(outbox)`)
	if err != nil {
		t.Fatalf("PRAGMA table_info(outbox): %v", err)
	}
	defer rows.Close()
	cols := map[string]bool{}
	for rows.Next() {
		var (
			cid         int
			name, ctype string
			notnull, pk int
			dflt        interface{}
		)
		if err := rows.Scan(&cid, &name, &ctype, &notnull, &dflt, &pk); err != nil {
			t.Fatalf("scan table_info: %v", err)
		}
		cols[name] = true
	}
	for _, want := range []string{"id", "obs_id", "status", "enqueued_hash", "attempts", "next_attempt_at", "last_error", "created_at", "updated_at", "sent_hash", "sent_at"} {
		if !cols[want] {
			t.Errorf("falta la columna outbox.%s", want)
		}
	}

	// El índice idx_outbox_claim existe.
	var idxName string
	if err := e.db.QueryRow(`SELECT name FROM sqlite_master WHERE type='index' AND name='idx_outbox_claim'`).Scan(&idxName); err != nil {
		t.Fatalf("no se encontró idx_outbox_claim: %v", err)
	}
}

// --- T9: enqueue transaccional al promover / guardar ---

func TestPromoteEnqueuesOutboxOnce(t *testing.T) {
	e := newTestEngine(t)
	if err := e.SaveObservation("o1", "t", "contenido para promover", nil); err != nil {
		t.Fatal(err)
	}
	// Un save local NO encola.
	if n := countOutbox(t, e, "o1"); n != 0 {
		t.Fatalf("save local no debía encolar, hay %d filas", n)
	}
	// Promover encola exactamente 1 fila pending.
	if err := e.PromoteObservation("o1"); err != nil {
		t.Fatalf("PromoteObservation: %v", err)
	}
	if n := countOutbox(t, e, "o1"); n != 1 {
		t.Fatalf("tras promover esperaba 1 fila de outbox, hay %d", n)
	}
	if status, attempts, _ := outboxRow(t, e, "o1"); status != outboxPending || attempts != 0 {
		t.Errorf("fila esperada pending/0, obtuve %s/%d", status, attempts)
	}
	// Re-promover (idempotente) no duplica.
	if err := e.PromoteObservation("o1"); err != nil {
		t.Fatalf("re-PromoteObservation: %v", err)
	}
	if n := countOutbox(t, e, "o1"); n != 1 {
		t.Fatalf("re-promover no debía duplicar, hay %d filas", n)
	}
}

func TestPromoteMissingObservation(t *testing.T) {
	e := newTestEngine(t)
	if err := e.PromoteObservation("nope"); err == nil {
		t.Fatal("promover un id inexistente debía fallar")
	}
}

func TestSaveSharedEnqueues(t *testing.T) {
	e := newTestEngine(t)
	// Guardar directamente como shared encola.
	if err := e.SaveObservationTyped("s1", "t", "contenido shared", 1.0, "", ScopeShared, nil); err != nil {
		t.Fatal(err)
	}
	if n := countOutbox(t, e, "s1"); n != 1 {
		t.Fatalf("save shared debía encolar 1, hay %d", n)
	}
	// Guardar como local no encola.
	if err := e.SaveObservationTyped("l1", "t", "contenido local", 1.0, "", ScopeLocal, nil); err != nil {
		t.Fatal(err)
	}
	if n := countOutbox(t, e, "l1"); n != 0 {
		t.Fatalf("save local no debía encolar, hay %d", n)
	}
}

func TestReSaveSameContentNoDuplicate(t *testing.T) {
	e := newTestEngine(t)
	if err := e.SaveObservationTyped("s1", "t", "contenido original", 1.0, "", ScopeShared, nil); err != nil {
		t.Fatal(err)
	}
	_, _, hash1 := outboxRow(t, e, "s1")
	// Marcar como sent para verificar que un re-save con MISMO contenido no la re-encola.
	if err := e.MarkOutboxSent("s1", hash1); err != nil {
		t.Fatal(err)
	}
	if err := e.SaveObservationTyped("s1", "t", "contenido original", 1.0, "", ScopeShared, nil); err != nil {
		t.Fatal(err)
	}
	if status, _, _ := outboxRow(t, e, "s1"); status != outboxSent {
		t.Errorf("re-save con mismo contenido no debía re-encolar; status=%s", status)
	}
	// Re-save con contenido CAMBIADO re-encola (vuelve a pending, hash distinto).
	if err := e.SaveObservationTyped("s1", "t", "contenido MODIFICADO distinto", 1.0, "", ScopeShared, nil); err != nil {
		t.Fatal(err)
	}
	status, attempts, hash2 := outboxRow(t, e, "s1")
	if status != outboxPending {
		t.Errorf("re-save con contenido cambiado debía volver a pending; status=%s", status)
	}
	if attempts != 0 {
		t.Errorf("re-encolado debía resetear attempts a 0, obtuve %d", attempts)
	}
	if hash1 == hash2 {
		t.Errorf("el enqueued_hash debía cambiar al cambiar el contenido (%q == %q)", hash1, hash2)
	}
	if n := countOutbox(t, e, "s1"); n != 1 {
		t.Errorf("re-sync no debía duplicar la fila, hay %d", n)
	}
}

func TestRollbackLeavesNoOutbox(t *testing.T) {
	e := newTestEngine(t)
	if err := e.SaveObservation("o1", "t", "para rollback", nil); err != nil {
		t.Fatal(err)
	}
	// Simular una promoción cuya tx hace rollback: UPDATE scope + enqueue, luego Rollback.
	tx, err := e.db.Begin()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := tx.Exec(`UPDATE observations SET scope=? WHERE id=?`, ScopeShared, "o1"); err != nil {
		t.Fatal(err)
	}
	if err := enqueueOutboxTx(tx, "o1"); err != nil {
		t.Fatal(err)
	}
	if err := tx.Rollback(); err != nil {
		t.Fatal(err)
	}
	// Ni el scope cambió ni quedó fila de outbox.
	var scope string
	if err := e.db.QueryRow(`SELECT scope FROM observations WHERE id=?`, "o1").Scan(&scope); err != nil {
		t.Fatal(err)
	}
	if scope != ScopeLocal {
		t.Errorf("el rollback no revirtió el scope, quedó %q", scope)
	}
	if n := countOutbox(t, e, "o1"); n != 0 {
		t.Errorf("el rollback dejó %d filas de outbox huérfanas", n)
	}
}

// --- T9: backfill ---

func TestBackfillOutboxIdempotent(t *testing.T) {
	e := newTestEngine(t)
	// Crear una shared SIN pasar por el enqueue: UPDATE directo (simula una shared de F1).
	if err := e.SaveObservation("f1", "t", "shared preexistente", nil); err != nil {
		t.Fatal(err)
	}
	if _, err := e.db.Exec(`UPDATE observations SET scope=? WHERE id=?`, ScopeShared, "f1"); err != nil {
		t.Fatal(err)
	}
	// De entrada no hay fila (el UPDATE directo no encoló).
	if n := countOutbox(t, e, "f1"); n != 0 {
		t.Fatalf("precondición: no debía haber fila, hay %d", n)
	}
	seeded, err := e.BackfillOutbox()
	if err != nil {
		t.Fatalf("BackfillOutbox: %v", err)
	}
	if seeded != 1 {
		t.Errorf("esperaba sembrar 1, sembró %d", seeded)
	}
	if n := countOutbox(t, e, "f1"); n != 1 {
		t.Errorf("tras backfill esperaba 1 fila, hay %d", n)
	}
	// Segundo llamado no siembra nada (idempotente).
	seeded2, err := e.BackfillOutbox()
	if err != nil {
		t.Fatal(err)
	}
	if seeded2 != 0 {
		t.Errorf("segundo backfill no debía sembrar, sembró %d", seeded2)
	}
}

// --- T9: claim atómico + lease + auto-recuperación ---

func TestClaimOutboxBatchLeaseAndRecovery(t *testing.T) {
	e := newTestEngine(t)
	if err := e.SaveObservationTyped("c1", "topic-c1", "contenido c1", 2.5, "semantic", ScopeShared, nil); err != nil {
		t.Fatal(err)
	}

	// Primer claim: reclama la fila y trae el payload.
	items, err := e.ClaimOutboxBatch(10, 60)
	if err != nil {
		t.Fatalf("ClaimOutboxBatch: %v", err)
	}
	if len(items) != 1 {
		t.Fatalf("esperaba 1 item reclamado, obtuve %d", len(items))
	}
	it := items[0]
	if it.ObsID != "c1" || it.TopicKey != "topic-c1" || it.Content != "contenido c1" || it.MemType != "semantic" {
		t.Errorf("payload mal reconstruido: %+v", it)
	}
	if it.Importance != 2.5 {
		t.Errorf("importance esperada 2.5, obtuve %v", it.Importance)
	}

	// Segundo claim inmediato (dentro del lease de 60s): NO re-reclama.
	items2, err := e.ClaimOutboxBatch(10, 60)
	if err != nil {
		t.Fatal(err)
	}
	if len(items2) != 0 {
		t.Errorf("una fila leaseada no debía re-reclamarse, obtuve %d", len(items2))
	}

	// Auto-recuperación: si el lease venció (next_attempt_at en el pasado), se re-reclama.
	if _, err := e.db.Exec(`UPDATE outbox SET next_attempt_at = datetime('now','-1 seconds') WHERE obs_id=?`, "c1"); err != nil {
		t.Fatal(err)
	}
	items3, err := e.ClaimOutboxBatch(10, 60)
	if err != nil {
		t.Fatal(err)
	}
	if len(items3) != 1 {
		t.Errorf("un claim con lease vencido debía re-reclamarse, obtuve %d", len(items3))
	}
}

func TestClaimOnlyDueRows(t *testing.T) {
	e := newTestEngine(t)
	if err := e.SaveObservationTyped("d1", "t", "vencida", 1.0, "", ScopeShared, nil); err != nil {
		t.Fatal(err)
	}
	if err := e.SaveObservationTyped("d2", "t", "futura", 1.0, "", ScopeShared, nil); err != nil {
		t.Fatal(err)
	}
	// d2 con next_attempt_at en el futuro: no debe reclamarse.
	if _, err := e.db.Exec(`UPDATE outbox SET next_attempt_at = datetime('now','+3600 seconds') WHERE obs_id=?`, "d2"); err != nil {
		t.Fatal(err)
	}
	items, err := e.ClaimOutboxBatch(10, 60)
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 1 || items[0].ObsID != "d1" {
		t.Fatalf("sólo d1 (vencida) debía reclamarse, obtuve %+v", items)
	}
}

// --- T9: marks + attempts ---

func TestMarksSentRetryDead(t *testing.T) {
	e := newTestEngine(t)
	if err := e.SaveObservationTyped("m1", "t", "para marks", 1.0, "", ScopeShared, nil); err != nil {
		t.Fatal(err)
	}

	// Retry: incrementa attempts, posterga y vuelve a pending.
	if err := e.MarkOutboxRetry("m1", encolado(t, e, "m1"), 120, "boom transitorio"); err != nil {
		t.Fatal(err)
	}
	status, attempts, _ := outboxRow(t, e, "m1")
	if status != outboxPending || attempts != 1 {
		t.Errorf("tras retry esperaba pending/1, obtuve %s/%d", status, attempts)
	}
	// next_attempt_at quedó en el futuro (no reclamable ya).
	items, err := e.ClaimOutboxBatch(10, 60)
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 0 {
		t.Errorf("una fila con backoff futuro no debía reclamarse, obtuve %d", len(items))
	}

	// Otro retry incrementa de nuevo.
	if err := e.MarkOutboxRetry("m1", encolado(t, e, "m1"), 0, "otra vez"); err != nil {
		t.Fatal(err)
	}
	if _, attempts, _ := outboxRow(t, e, "m1"); attempts != 2 {
		t.Errorf("attempts esperado 2, obtuve %d", attempts)
	}

	// Dead: pasa a dead con last_error.
	if err := e.MarkOutboxDead("m1", encolado(t, e, "m1"), "fallo permanente"); err != nil {
		t.Fatal(err)
	}
	if status, _, _ := outboxRow(t, e, "m1"); status != outboxDead {
		t.Errorf("tras dead esperaba %s, obtuve %s", outboxDead, status)
	}

	// Sent: deja sent.
	if err := e.SaveObservationTyped("m2", "t", "para sent", 1.0, "", ScopeShared, nil); err != nil {
		t.Fatal(err)
	}
	if err := e.MarkOutboxSent("m2", encolado(t, e, "m2")); err != nil {
		t.Fatal(err)
	}
	if status, _, _ := outboxRow(t, e, "m2"); status != outboxSent {
		t.Errorf("tras sent esperaba %s, obtuve %s", outboxSent, status)
	}
}

func TestOutboxStats(t *testing.T) {
	e := newTestEngine(t)
	for _, id := range []string{"a", "b", "c"} {
		if err := e.SaveObservationTyped(id, "t", "contenido "+id, 1.0, "", ScopeShared, nil); err != nil {
			t.Fatal(err)
		}
	}
	if err := e.MarkOutboxSent("a", encolado(t, e, "a")); err != nil {
		t.Fatal(err)
	}
	if err := e.MarkOutboxDead("b", encolado(t, e, "b"), "x"); err != nil {
		t.Fatal(err)
	}
	pending, sent, dead, err := e.OutboxStats()
	if err != nil {
		t.Fatal(err)
	}
	if pending != 1 || sent != 1 || dead != 1 {
		t.Errorf("stats esperadas pending=1 sent=1 dead=1, obtuve pending=%d sent=%d dead=%d", pending, sent, dead)
	}
}

// TestClaimAtomicNoDoubleDelivery valida que dos claims concurrentes no reclaman la misma
// fila (R5): el UPDATE..RETURNING atómico garantiza que cada fila se entregue a lo sumo una
// vez por ventana de lease. Con -race en CI esto ejercita la carrera real.
func TestClaimAtomicNoDoubleDelivery(t *testing.T) {
	e := newTestEngine(t)
	const n = 20
	for i := 0; i < n; i++ {
		id := string(rune('a'+i%26)) + string(rune('0'+i/26))
		if err := e.SaveObservationTyped(id, "t", "contenido "+id, 1.0, "", ScopeShared, nil); err != nil {
			t.Fatal(err)
		}
	}

	type res struct {
		items []OutboxItem
		err   error
	}
	ch := make(chan res, 2)
	for w := 0; w < 2; w++ {
		go func() {
			items, err := e.ClaimOutboxBatch(n, 60)
			ch <- res{items, err}
		}()
	}
	seen := map[string]bool{}
	total := 0
	for w := 0; w < 2; w++ {
		r := <-ch
		if r.err != nil {
			t.Fatalf("claim concurrente: %v", r.err)
		}
		for _, it := range r.items {
			if seen[it.ObsID] {
				t.Errorf("obs_id %s reclamado por dos claims (doble entrega)", it.ObsID)
			}
			seen[it.ObsID] = true
			total++
		}
	}
	if total != n {
		t.Errorf("entre ambos claims se esperaban %d filas únicas, hubo %d", n, total)
	}
}

// REGRESIÓN (auditoría 2026-07-26, #13c): con dos drainers solapados por vencimiento de lease, una
// marca rezagada de un ciclo viejo podía resucitar una fila ya resuelta (un MarkRetry tardío revivía
// un 'sent' a 'pending' = phantom pending). El fencing por estado (excluir terminales) lo corta.
func TestOutboxMarkDoesNotResurrectTerminal(t *testing.T) {
	e := newTestEngine(t)
	if err := e.SaveObservationTyped("x", "t", "contenido", 1.0, "", ScopeShared, nil); err != nil {
		t.Fatal(err)
	}
	if _, err := e.ClaimOutboxBatch(10, 60); err != nil { // pending -> claimed
		t.Fatal(err)
	}
	if err := e.MarkOutboxSent("x", encolado(t, e, "x")); err != nil { // claimed -> sent (ciclo B, entrega OK)
		t.Fatal(err)
	}
	// Ciclo A rezagado: su intento falló y llama a retry TARDE. No debe revivir el 'sent'.
	if err := e.MarkOutboxRetry("x", encolado(t, e, "x"), 30, "fallo tardío del ciclo viejo"); err != nil {
		t.Fatal(err)
	}
	if status, _, _ := outboxRow(t, e, "x"); status != outboxSent {
		t.Fatalf("un retry rezagado no debe resucitar un 'sent'; estado quedó %q (esperaba sent)", status)
	}
	// Idem para dead.
	if err := e.MarkOutboxDead("x", encolado(t, e, "x"), "tardío"); err != nil {
		t.Fatal(err)
	}
	if status, _, _ := outboxRow(t, e, "x"); status != outboxSent {
		t.Fatalf("un dead rezagado no debe pisar un 'sent'; estado quedó %q", status)
	}
}

// --- sync-hardening: requeue + health ---

func TestRequeueDeadOutbox(t *testing.T) {
	e := newTestEngine(t)
	if err := e.SaveObservationTyped("d1", "t", "para dead", 1.0, "", ScopeShared, nil); err != nil {
		t.Fatal(err)
	}
	// Simular un dead con attempts y last_error.
	if err := e.MarkOutboxRetry("d1", encolado(t, e, "d1"), 0, "boom"); err != nil {
		t.Fatal(err)
	}
	if err := e.MarkOutboxDead("d1", encolado(t, e, "d1"), "fallo permanente"); err != nil {
		t.Fatal(err)
	}

	n, err := e.RequeueDeadOutbox()
	if err != nil || n != 1 {
		t.Fatalf("RequeueDeadOutbox esperaba (1,nil), obtuve (%d,%v)", n, err)
	}
	status, attempts, _ := outboxRow(t, e, "d1")
	if status != outboxPending || attempts != 0 {
		t.Errorf("tras requeue esperaba pending/0, obtuve %s/%d", status, attempts)
	}
	// Idempotente: sin filas dead, re-encola 0 sin error.
	if n2, err := e.RequeueDeadOutbox(); err != nil || n2 != 0 {
		t.Errorf("requeue sin dead esperaba (0,nil), obtuve (%d,%v)", n2, err)
	}
}

func TestOutboxHealth(t *testing.T) {
	e := newTestEngine(t)

	// Outbox vacío ⇒ ceros sin error.
	h0, err := e.OutboxHealth()
	if err != nil {
		t.Fatal(err)
	}
	if h0.Pending != 0 || h0.Sent != 0 || h0.Dead != 0 || h0.OldestPendingAgeSec != 0 || h0.LastError != "" {
		t.Errorf("outbox vacío esperaba todo en cero, obtuve %+v", h0)
	}

	// Mezcla: 1 pending, 1 sent, 1 dead (con last_error).
	for _, id := range []string{"p", "s", "d"} {
		if err := e.SaveObservationTyped(id, "t", "contenido "+id, 1.0, "", ScopeShared, nil); err != nil {
			t.Fatal(err)
		}
	}
	if err := e.MarkOutboxSent("s", encolado(t, e, "s")); err != nil {
		t.Fatal(err)
	}
	if err := e.MarkOutboxDead("d", encolado(t, e, "d"), "el central rechazó"); err != nil {
		t.Fatal(err)
	}

	h, err := e.OutboxHealth()
	if err != nil {
		t.Fatal(err)
	}
	if h.Pending != 1 || h.Sent != 1 || h.Dead != 1 {
		t.Errorf("counts esperados 1/1/1, obtuve %d/%d/%d", h.Pending, h.Sent, h.Dead)
	}
	if h.OldestPendingAgeSec < 0 {
		t.Errorf("antigüedad de la pendiente no puede ser negativa, obtuve %d", h.OldestPendingAgeSec)
	}
	if h.LastError != "el central rechazó" {
		t.Errorf("last_error esperado 'el central rechazó', obtuve %q", h.LastError)
	}
}
