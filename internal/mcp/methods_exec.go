package mcp

// methods_exec.go es el PLANO DE TERMINAL visto desde las personas: pedir que una máquina corra
// algo, y leer la bitácora de lo que se corrió. Track «Control de flota», S5.
//
// Es la primera cosa del track que CAMBIA EL ESTADO de una máquina ajena, así que las guardas no
// son ceremonia: la compuerta de S3 (tenencia ∧ concesión ∧ aparato) decide, y todo queda escrito
// antes de que nada se ejecute.

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"time"

	"musubi/internal/fleet"
)

// esperaPasoExec es cada cuánto se relee el comando mientras se espera su resultado.
//
// 250 ms es un compromiso medido contra lo que hay del otro lado: el agente entrega el resultado
// en cuanto termina, así que la latencia real la domina el comando, no este sondeo. Bajarlo a 50
// ms multiplicaría por cinco las consultas para ganar milisegundos que nadie percibe.
const esperaPasoExec = 250 * time.Millisecond

// esperaMaxExec es lo MÁS que musubi_fleet_exec bloquea antes de devolver «todavía sin
// resultado».
//
// 45 s está atado al deadline del transporte, que es de 60 s por request (config
// service.request_timeout_seconds). Si la espera lo superara, el caller no recibiría la nota
// honesta «sigue corriendo, buscalo en la bitácora»: recibiría un timeout de HTTP, que se lee
// como «el cerebro no anda» cuando en realidad todo funciona.
//
// Lo destapó un sabotaje: sin la compuerta, un exec sobre una máquina inexistente esperaba 90 s
// —timeout del comando (30) más dos márgenes (60)— o sea 30 s MÁS de lo que el transporte
// aguanta. Un comando con timeout largo sale por el camino de `no_wait` y se consulta después.
const esperaMaxExec = 45 * time.Second

// bitacoraTopeDefault y bitacoraTopeMax acotan cuánto devuelve la bitácora.
const (
	bitacoraTopeDefault = 20
	bitacoraTopeMax     = 200
)

// ventanaDeAvisoDeExec es el silencio que cierra una TANDA de trabajo sobre una máquina.
//
// El aviso responde «¿alguien está trabajando en mi máquina?», y esa pregunta se contesta una vez
// por tanda, no una vez por comando. No es un techo de seguridad: el eje que protege es
// `prohibido`, que no se estrangula. Es la frecuencia con la que una notificación sigue
// significando algo para quien la recibe.
//
// ES UNA VENTANA DESLIZANTE desde el 2026-12-07, a pedido del dueño («una por tanda»). Antes era
// una hora fija contada desde el aviso. Eso tenía dos fallas: una tanda de dos horas avisaba dos
// veces, y una tanda nueva que arrancaba a los 50 minutos de terminar la anterior no avisaba. Ahora
// cada exec corre la marca, y sólo un silencio de esta longitud abre una tanda nueva. El número es
// el del dominio, el mismo con el que se cierra la banda en la pantalla de la máquina.
const ventanaDeAvisoDeExec = fleet.SilencioQueCierraLaTanda

// aplicarConsentimientoDeExec aplica el eje de consentimiento al camino del exec.
//
// `prohibido` (incluido un `pide` que se endureció por no haber a quién preguntarle) rechaza.
// `avisa` encola un aviso al usuario de la máquina, estrangulado por ventana. `libre` no hace nada.
func (s *McpServer) aplicarConsentimientoDeExec(d fleet.Device, p *Principal, nombre string) *RpcError {
	consent := d.ConsentimientoEfectivo()
	switch {
	case consent.Bloquea():
		return rpcErrorf(codeUnauthorized,
			"no se ejecuta en %q: %v. El grado configurado en esta máquina es %q; si además figura como que no puede preguntar, un `pide` se endurece a prohibido a propósito — quien escribió `pide` pidió que nadie entre sin permiso, y si el permiso no se puede pedir, no se entra.",
			nombre, fleet.ErrConsentimientoProhibido, d.Consentimiento)
	case consent.PideAprobacion():
		// A86 · `pide` SOBRE UN EXEC NO EJECUTA. Decisión de gio, 2026-09-05.
		//
		// Hasta acá esta rama no existía y `pide` caía en las de `avisa` —`AvisaAlUsuario()` es
		// true para `pide`, porque preguntar es avisar y algo más—, así que el cerebro encolaba
		// una notificación y ejecutaba en el acto. La persona sentada enfrente recibía un aviso
		// QUE NO PODÍA CONTESTAR mientras el comando ya había corrido, y el grado promete lo
		// contrario con todas las letras: «tiene que aceptar. Sin respuesta, no hay sesión».
		//
		// SE ENDURECE A PROHIBIDO EN VEZ DE PREGUNTAR POR COMANDO, y las dos salidas eran reales:
		//
		//	preguntar por comando  cumple el grado al pie de la letra, y mete un diálogo de hasta
		//	                       minuto y medio en el camino de UNA orden. Un exec viene en
		//	                       ráfagas —es la misma razón por la que A75 le puso estrangulador
		//	                       al aviso—, así que con auto-heal alguien recibe decenas de
		//	                       prompts y aprende a apretar «permitir» sin leer.
		//	endurecer              no ejecuta. Rompe el auto-heal en una máquina en `pide`.
		//
		// Se eligió endurecer porque NO INVENTA COMPORTAMIENTO: es exactamente la regla que el
		// dominio ya aplica cuando no hay a quién preguntarle (`AplicarACapacidadDePreguntar`
		// convierte `pide` en `prohibido` si la máquina no sabe notificar). Acá la máquina SÍ sabe
		// preguntar, pero el camino de exec no tiene dónde esperar la respuesta; el efecto sobre
		// quien pidió `pide` es el mismo, y su intención —que nadie entre sin permiso— se cumple.
		//
		// Y porque los dos errores no cuestan igual: bloquear de más SE NOTA —el auto-heal deja de
		// actuar y alguien lo ve—, mientras que ejecutar sin preguntar no se nota nunca. Un grado
		// que promete permiso y no lo pide es la forma de falla que este eje entero viene a cerrar.
		//
		// LA SALIDA ESTÁ EN LA MÁQUINA, NO ACÁ: quien quiera auto-heal sobre ella baja su grado a
		// `avisa`, que es una decisión explícita de su dueño y queda registrada. Shell sí pregunta
		// (A85) porque abre una sesión, que tiene dónde esperar; exec no.
		return rpcErrorf(codeUnauthorized,
			"no se ejecuta en %q: el grado de consentimiento de esta máquina es %q, que exige que "+
				"su usuario ACEPTE antes de que alguien entre — y `exec` no tiene dónde esperar esa "+
				"respuesta: es una orden suelta, no una sesión. Se trata como `prohibido`, que es lo "+
				"mismo que el dominio hace cuando no hay a quién preguntarle. Salidas: abrí una shell "+
				"(`musubi_fleet_shell`), que SÍ pregunta y espera; o bajá el grado de la máquina a "+
				"`avisa` si querés que se ejecute avisando.",
			nombre, d.Consentimiento)
	case consent.AvisaAlUsuario():
		s.encolarAvisoDeExecConVentana(d, p)
	}
	return nil
}

// encolarAvisoDeExecConVentana encola el aviso al usuario de la máquina, como mucho uno por
// `ventanaDeAvisoDeExec`.
//
// La ventana vive EN MEMORIA del cerebro y no en la base, y es la decisión de esta función: si el
// cerebro se reinicia, el próximo exec vuelve a avisar. El sesgo del error es el correcto —avisar
// de más, nunca de menos— y la alternativa (una columna más, escrita en cada exec) le agrega una
// escritura por comando al camino que la Ola 0 acaba de bajar a una por latido.
func (s *McpServer) encolarAvisoDeExecConVentana(d fleet.Device, p *Principal) {
	clave := "aviso_exec\x00" + d.ID
	ahora := time.Now()
	if previo, hay := s.avisosDados.Load(clave); hay {
		if t, ok := previo.(time.Time); ok && ahora.Sub(t) < ventanaDeAvisoDeExec {
			// LA TANDA SIGUE, y este exec la estira. Sin esta línea la ventana sería fija desde el
			// aviso, y una tanda más larga que ella avisaría otra vez en medio del trabajo.
			s.avisosDados.Store(clave, ahora)
			return
		}
	}
	// EL ESTRANGULADOR ES LO ÚNICO PROPIO DE EXEC, y por eso es lo único que queda acá: el
	// encolado es el mismo de los tres caminos y vive en encolarAvisoDeAcceso. Tener dos copias
	// de ese bloque es lo que produjo A83 — la shell fue el camino que nadie se acordó de copiar.
	//
	// LA VENTANA SE MARCA SÓLO SI SALIÓ UN AVISO. A una máquina que no sabe mostrarlo el embudo no
	// le encola nada (y lo deja en el log); marcarla igual haría que el primer exec después de que
	// su agente aprenda a avisar cayera en una ventana que nunca avisó. Lo mismo si la cola falló:
	// se reintenta en el próximo exec, que es avisar de más y no de menos.
	if s.encolarAvisoDeAcceso(d, p, avisoExec) {
		s.avisosDados.Store(clave, ahora)
	}
}

// toolFleetExec encola un comando y espera su resultado hasta el timeout.
func (s *McpServer) toolFleetExec(ctx context.Context, raw json.RawMessage) (interface{}, *RpcError) {
	p := principalFrom(ctx)
	var args struct {
		Device  string   `json:"device"`
		Argv    []string `json:"argv"`
		Timeout int      `json:"timeout_seg"`
		Project string   `json:"project"`
		NoWait  bool     `json:"no_wait"`
	}
	if len(raw) > 0 {
		if err := json.Unmarshal(raw, &args); err != nil {
			return nil, rpcErrorf(codeInvalidParams, "argumentos inválidos: %v", err)
		}
	}
	nombre := strings.TrimSpace(args.Device)
	if nombre == "" {
		return nil, rpcErrorf(codeInvalidParams, "falta `device`: en qué máquina ejecutar")
	}
	proyecto := fleetReadScopeFor(p, args.Project)
	if proyecto == "" {
		return nil, rpcErrorf(codeInvalidParams, "no se pudo determinar el proyecto: declaralo en `project`")
	}

	// ── ESTA TOOL DECLARA `lockSelf`: EL CANDADO LO TOMA ELLA, TRAMO POR TRAMO ───────────────
	//
	// El despachador NO le toma nada (ver su entrada en el registro). Cada acceso a la base se
	// envuelve acá, y las dos ESPERAS —el SSH de hasta 10 min y el bucle de hasta 45 s— quedan
	// afuera, que es el punto entero.
	var d fleet.Device
	var existe bool
	var err error
	s.withReadLock(func() { d, existe, err = s.engine.DevicePorNombre(proyecto, nombre) })
	if err != nil {
		return nil, rpcErrorf(codeInternalError, "%v", err)
	}
	// Un device inexistente y uno que no podés tocar dan LA MISMA respuesta. Distinguirlos
	// convertiría la tool en un oráculo de qué máquinas existen en un proyecto que no ves.
	if !existe || !PuedeSobreDevice(p, d, fleet.CapExec) {
		return nil, rpcErrorf(codeUnauthorized,
			"no podés ejecutar en %q: o no existe en el proyecto %q, o tu credencial no tiene la capacidad `exec` sobre esa máquina (ver la sección `fleet:` de principals.yaml)", nombre, proyecto)
	}

	// EL TECHO DEL DUEÑO DE LA MÁQUINA TAMBIÉN VALE ACÁ (A75, primera mitad).
	//
	// `prohibido` quiere decir «en esta máquina no entra nadie de forma interactiva», y hasta hoy
	// lo miraba UN SOLO camino: el de pantalla. O sea que en una máquina marcada `prohibido`,
	// mirar la pantalla se rechazaba y EJECUTAR UN COMANDO no — siendo que un exec puede más que
	// una pantalla. La asimetría no estaba escrita en ningún lado y no fue deliberada: el propio
	// comentario de `ConsentimientoEfectivo` justifica vivir en el dominio para que «el de
	// pantalla y el de shell» no discrepen, como si los dos lo usaran.
	//
	// Se mira DESPUÉS de la capacidad, igual que en pantalla: quien no tiene `exec` no puede
	// enterarse de la política de una máquina que no debería saber que existe.
	//
	// Y `avisa` AVISA, PERO UNA VEZ POR VENTANA Y NO UNA POR COMANDO (A75, cerrado por gio el
	// 2026-09-03).
	//
	// Ésta era la pregunta que quedaba abierta, y las tres opciones estaban escritas: no avisar
	// nunca, avisar siempre, o avisar con estrangulador. Se eligió el estrangulador y el motivo
	// es el modo de falla de las otras dos.
	//
	// «Avisar siempre» convierte el aviso en ruido: quien trabaja en una máquina encadena diez o
	// veinte exec, y veinte ventanitas seguidas es exactamente cómo se le enseña a alguien a
	// poner `libre` en todas sus máquinas para dejar de verlas. El eje entero se apaga solo, y
	// nadie escribe que lo apagó.
	//
	// «No avisar nunca» deja al eje diciendo una mentira más chica pero peor: la máquina está
	// marcada `avisa` y quien está sentado adelante no se entera de que le ejecutaron algo. Y el
	// exec puede MÁS que la pantalla, así que sería justo al revés de lo que hay que proteger.
	//
	// Con la ventana, el primer comando de una tanda avisa —«alguien está trabajando en tu
	// máquina»— y los siguientes no repiten. La unidad honesta de este aviso no es el comando: es
	// la SESIÓN DE TRABAJO, y la ventana es lo más cerca que se puede estar de eso sin inventar
	// un concepto de sesión que el exec no tiene.
	//
	// VA BAJO EL EXCLUSIVO PORQUE PUEDE ESCRIBIR: la rama `avisa` encola un aviso al usuario de la
	// máquina (encolarAvisoDeExecConVentana → encolarAvisoDeAcceso → EncolarComando). Las otras dos
	// ramas no tocan la base, pero el candado se toma igual: distinguirlas acá obligaría a este
	// llamador a saber por dentro cuál rama va a correr, que es justo lo que la función encapsula.
	var eConsent *RpcError
	s.withWriteLock(func() { eConsent = s.aplicarConsentimientoDeExec(d, p, nombre) })
	if eConsent != nil {
		return nil, eConsent
	}

	timeout := fleet.ComandoTimeoutDefault
	if args.Timeout > 0 {
		timeout = time.Duration(args.Timeout) * time.Second
	}
	if err := fleet.ValidarComando(args.Argv, timeout); err != nil {
		return nil, rpcErrorf(codeInvalidParams, "%v", err)
	}
	// ESCALAMIENTO CERRADO: las operaciones INTERNAS (`musubi:*`) no se pueden encolar por acá.
	//
	// El canal de comandos lo comparten el exec y la pantalla, y el agente distingue por el
	// primer argumento. Sin esta guarda, alguien con `exec` podría encolar a mano un
	// `musubi:pantalla` y acuñarse una sesión de pantalla SIN tener `screen` — o sea, saltarse la
	// compuerta usando la otra mitad de ella. Que `exec` y `screen` sean permisos distintos deja
	// de ser cierto si uno puede fabricar los mensajes del otro.
	//
	// LA PREGUNTA SE HACE SOBRE EL ARGV QUE SE VA A GUARDAR, no sobre el que llegó, y por eso es
	// fleet.EsOperacionInterna y no una comparación acá. Mirando `args.Argv[0]` crudo, una parte
	// vacía adelante —`["", "musubi:pantalla", <sesión>, <contraseña>, <ttl>]`— pasaba: EncolarComando
	// la limpiaba a un `musubi:pantalla` perfecto y el agente la despachaba como sesión de pantalla.
	// Lo midió A131 (T7) en un servidor de prueba, con una credencial de sólo `exec`.
	if fleet.EsOperacionInterna(args.Argv) {
		return nil, rpcErrorf(codeUnauthorized,
			"`musubi:*` son operaciones internas del canal, no comandos del host: no se pueden encolar con exec. Para una sesión de pantalla usá musubi_fleet_screen, que exige la capacidad `screen`.")
	}
	// EL CUARTO LADO (S10): poder ejecutar y poder ejecutar CUALQUIER COSA son dos permisos.
	//
	// Se aplica acá —después de la compuerta, antes de encolar— y vale para los DOS transportes:
	// la cola del agente (Tier A) y el SSH del cerebro (Tier B) salen los dos de esta función, así
	// que la allowlist no tiene una puerta de atrás por el lado del protocolo.
	//
	// El rechazo se CUENTA, y con razón propia: un token bien configurado que choca contra su
	// propia allowlist no es lo mismo que un intento de tocar una máquina ajena.
	if !argvPermitido(p, d, args.Argv) {
		s.metrics.execAllowDenied.Add(1)
		permitidos, _ := comandosPermitidos(p, d)
		return nil, rpcErrorf(codeUnauthorized,
			"tu credencial puede ejecutar en %q, pero no ese comando: la allowlist (`fleet_exec_allow` en principals.yaml) permite %v sobre esa máquina", d.Name, permitidos)
	}

	// F1 — LA BITÁCORA SE ESCRIBE ANTES DE EJECUTAR. Desde acá, el pedido está registrado pase
	// lo que pase: se caiga el cerebro, muera el agente, se apague la máquina.
	var cmd fleet.Comando
	s.withWriteLock(func() {
		cmd, err = s.engine.EncolarComando(fleet.Comando{
			DeviceID: d.ID, ProjectID: proyecto, Principal: nombrePrincipal(p),
			Origen: fleet.OrigenPersona,
			Argv:   args.Argv, Timeout: timeout,
		})
	})
	if err != nil {
		// LA COLA LLENA NO ES UN ARGUMENTO INVÁLIDO, y confundirlos manda a la persona a
		// corregir su comando cuando el problema es la MÁQUINA. El mismo argv sobre otro host
		// entra sin chistar; lo que hay que mirar es por qué ese agente no levanta su cola.
		if errors.Is(err, fleet.ErrColaLlena) {
			return nil, rpcErrorf(codeUnauthorized,
				"%v. Mirá `musubi_fleet_list` para ver desde cuándo no late, y `musubi_fleet_cronologia` para ver qué se le acumuló", err)
		}
		return nil, rpcErrorf(codeInvalidParams, "%v", err)
	}

	base := map[string]interface{}{
		"command_id": cmd.ID,
		"device":     d.Name,
		"project_id": proyecto,
		"argv":       cmd.Argv,
	}
	encolarYVolver := func(nota string) (interface{}, *RpcError) {
		base["estado"] = string(fleet.EstadoPendiente)
		base["nota"] = nota
		return jsonResult(base)
	}

	// TIER B: no hay agente que levante la cola, así que el CEREBRO sale a buscar la máquina
	// (S7). El comando ya quedó auditado arriba —F1 vale igual— y acá se ejecuta de una.
	//
	// No se chequea `EnLinea`: un Tier B no late, así que «en línea» sólo puede significar «la
	// última vez que pudimos llegar». El INTENTO es la prueba de vida.
	if d.Tier == fleet.TierProtocolo {
		return s.ejecutarEnTierB(d, cmd, timeout, base)
	}

	if args.NoWait {
		return encolarYVolver("encolado; consultá el resultado con musubi_fleet_log")
	}
	// LA MÁQUINA ESTÁ CAÍDA: no tiene sentido bloquear al llamador hasta el tope esperando a
	// alguien que no está latiendo. Se dice, y el comando queda encolado —vence a los 15 min si
	// nadie lo levanta (F10)—. Es información útil, no un fallo.
	if !d.EnLinea(time.Now(), s.umbralEnLinea(d)) {
		return encolarYVolver("la máquina no está latiendo, así que nadie va a levantar el comando ahora mismo. Queda encolado y vence en 15 min si el agente no vuelve.")
	}
	// Un comando cuyo timeout no entra en lo que el transporte aguanta se encola y se consulta
	// después: esperarlo daría un timeout de HTTP, que se lee como «el cerebro no anda».
	if timeout >= esperaMaxExec {
		return encolarYVolver("el timeout del comando supera lo que el transporte aguanta esperando; quedó encolado y corriendo. Buscá el resultado con musubi_fleet_log.")
	}

	// La espera es ACOTADA, y el techo lo pone el transporte (ver esperaMaxExec). Si vence, el
	// comando NO se cancela —puede estar corriendo— y se dice explícitamente dónde buscar el
	// resultado: dejar creer que no se ejecutó sería peor que esperar.
	paciencia := timeout + fleet.ComandoTimeoutDefault
	if paciencia > esperaMaxExec {
		paciencia = esperaMaxExec
	}
	final, err := s.esperarComando(ctx, cmd.ID, paciencia)
	if err != nil {
		return nil, rpcErrorf(codeInternalError, "%v", err)
	}
	if final.Estado != fleet.EstadoTerminado {
		base["estado"] = string(final.Estado)
		base["nota"] = "todavía sin resultado: la máquina puede estar caída, o el comando sigue corriendo. NO se canceló; buscá el resultado con musubi_fleet_log."
		return jsonResult(base)
	}
	return jsonResult(conResultado(base, final, time.Now()))
}

// esperarComando relee el comando hasta que termine o se agote la paciencia.
//
// Respeta el ctx del request: si el cliente se va, se deja de consultar. Sin eso, un cliente que
// corta la conexión dejaría al servidor sondeando la base durante minutos por nadie.
func (s *McpServer) esperarComando(ctx context.Context, id string, paciencia time.Duration) (fleet.Comando, error) {
	limite := time.Now().Add(paciencia)
	for {
		// ── EL CANDADO SE TOMA Y SE SUELTA POR VUELTA, Y LA ESPERA QUEDA AFUERA ──────────────
		//
		// Éste es el SEGUNDO cuelgue de esta tool, y el que ninguna guarda estructural podía ver:
		// no es una llamada de red, es un bucle contra la propia base que puede durar hasta
		// `esperaMaxExec` (45 s). Antes corría entero con el candado EXCLUSIVO del despacho.
		//
		// Envolver el bucle COMPLETO sería volver al defecto con otra cara. Lo que se acota es cada
		// relectura; el `time.After` de abajo —que es donde se pasa el 99,9 % del tiempo— queda
		// afuera, y entre vuelta y vuelta el servidor respira.
		var c fleet.Comando
		var existe bool
		var err error
		s.withReadLock(func() { c, existe, err = s.engine.ComandoPorID(id) })
		if err != nil {
			return fleet.Comando{}, err
		}
		if !existe {
			return fleet.Comando{}, nil
		}
		if c.Estado == fleet.EstadoTerminado || c.Estado == fleet.EstadoExpirado || time.Now().After(limite) {
			return c, nil
		}
		select {
		case <-ctx.Done():
			return c, nil
		case <-time.After(esperaPasoExec):
		}
	}
}

// toolFleetLog devuelve la bitácora: quién ejecutó qué, dónde y cómo salió.
//
// Es readOnly y por-proyecto, pero NO muestra los comandos de máquinas sobre las que no tenés
// `exec`: saber qué se corrió en un servidor es casi tan revelador como poder correrlo.
func (s *McpServer) toolFleetLog(ctx context.Context, raw json.RawMessage) (interface{}, *RpcError) {
	p := principalFrom(ctx)
	var args struct {
		Project string `json:"project"`
		Device  string `json:"device"`
		Limite  int    `json:"limite"`
	}
	if len(raw) > 0 {
		if err := json.Unmarshal(raw, &args); err != nil {
			return nil, rpcErrorf(codeInvalidParams, "argumentos inválidos: %v", err)
		}
	}
	proyecto := fleetReadScopeFor(p, args.Project)
	if proyecto == "" {
		return nil, rpcErrorf(codeInvalidParams, "no se pudo determinar el proyecto: declaralo en `project`")
	}
	tope := bitacoraTopeDefault
	if args.Limite > 0 {
		tope = args.Limite
	}
	if tope > bitacoraTopeMax {
		tope = bitacoraTopeMax
	}

	// Qué máquinas puede ver: se resuelve UNA vez y se usa para filtrar, en vez de consultar la
	// compuerta por cada fila de la bitácora.
	devices, err := s.engine.ListarDevices(proyecto, true)
	if err != nil {
		return nil, rpcErrorf(codeInternalError, "%v", err)
	}
	nombrePorID := make(map[string]string, len(devices))
	for _, d := range devices {
		if PuedeSobreDevice(p, d, fleet.CapExec) {
			nombrePorID[d.ID] = d.Name
		}
		// `audit` (fleet.CapAudit) también la ve: leer lo que se corrió sin poder correr nada.
		if PuedeAuditarDevice(p, d) {
			nombrePorID[d.ID] = d.Name
		}
	}

	// Se piden más filas de las que se devuelven porque el filtro por permiso corta después: sin
	// el margen, una bitácora dominada por una máquina que no ves devolvería una lista vacía y
	// parecería que no pasó nada.
	// EL FILTRO `device` RECIBE UN NOMBRE Y LA BASE COMPARA CONTRA UN UUID.
	//
	// Se pasaba `args.Device` —lo que tipeó la persona, «gio»— a un parámetro llamado `deviceID`
	// que termina en `AND device_id = ?`. Nunca matchea, así que la bitácora contestaba `total: 0`
	// sobre una máquina que SÍ tiene historia. Es el peor modo de falla que puede tener una
	// bitácora: no falla, MIENTE en el sentido tranquilizador — «acá no pasó nada».
	//
	// Los dos parámetros son `string`, así que cruzarlos no da error de compilación. Es el mismo
	// defecto que A78 («el inventario vacío»): una capa dice NOMBRE, la de abajo dice ID, y nadie
	// las ata.
	//
	// SE RESUELVE CONTRA EL MAPA QUE YA SE CALCULÓ, y no con otra consulta: ese mapa tiene
	// adentro las dos preguntas que hay que hacer —existe en el proyecto Y esta credencial puede
	// verla— así que un nombre que no está ahí es indistinguible entre «no existe» y «no podés»,
	// que es exactamente el oráculo que este track evita en todas las demás tools.
	filtroID := ""
	if nombre := strings.TrimSpace(args.Device); nombre != "" {
		for id, n := range nombrePorID {
			if n == nombre {
				filtroID = id
				break
			}
		}
		if filtroID == "" {
			return nil, rpcErrorf(codeUnauthorized,
				"no hay bitácora de %q: o no existe en el proyecto %q, o tu credencial no tiene la capacidad `exec` sobre esa máquina", nombre, proyecto)
		}
	}

	crudos, err := s.engine.BitacoraDeComandos(proyecto, filtroID, tope*4)
	if err != nil {
		return nil, rpcErrorf(codeInternalError, "%v", err)
	}
	filas := make([]map[string]interface{}, 0, tope)
	ocultos := 0
	// UNA sola lectura del reloj para toda la bitácora: con `time.Now()` por fila, dos comandos
	// del mismo instante podrían caer a distinto lado del vencimiento dentro de la MISMA
	// respuesta, y una lista que se contradice a sí misma no la explica nadie.
	ahora := time.Now()
	for _, c := range crudos {
		nombre, puede := nombrePorID[c.DeviceID]
		if !puede {
			ocultos++
			continue
		}
		if len(filas) >= tope {
			continue
		}
		fila := map[string]interface{}{
			"command_id": c.ID,
			"device":     nombre,
			"principal":  c.Principal,
			// LA CONTRASEÑA DE PANTALLA VIAJA EN EL ARGV —tiene que llegar a la máquina de
			// alguna forma—, y MIENTRAS EL COMANDO ESPERA SER ENTREGADO la tabla la tiene en
			// claro. Al entregarlo, `taparArgvConSecreto` (internal/memory/comandos.go) reescribe
			// el argv guardado a `["musubi:pantalla", <sesión>, "[oculto]"]`, y
			// `taparPantallasPendientesVencidas` hace lo mismo con las que vencen sin entregarse.
			// Este ocultamiento cubre la ventana de antes: sin él, la bitácora mostraría la
			// contraseña de una sesión todavía pendiente, y la garantía G1 («Musubi nunca guarda
			// la contraseña») se caería por la puerta de al lado.
			//
			// (Hasta el 2026-09-13 este comentario decía que la tabla «guarda el argv tal cual», a
			// secas. Leído así, llevó a reportar como hallazgo una contraseña guardada en claro
			// para siempre, que el código ya tapaba al entregar.)
			"argv":   ocultarArgvDePantalla(c.Argv),
			"creado": c.Creado.UTC().Format(time.RFC3339),
		}
		filas = append(filas, conResultado(fila, c, ahora))
	}
	res := map[string]interface{}{"project_id": proyecto, "total": len(filas), "comandos": filas}
	if ocultos > 0 {
		res["sin_permiso"] = ocultos
	}
	return jsonResult(res)
}

// conResultado agrega los campos del resultado a una fila. Vive acá porque exec y log tienen que
// mostrar EXACTAMENTE lo mismo: dos formateos distintos del mismo dato es cómo un panel y una
// consola terminan discrepando sobre si un comando salió bien.
func conResultado(fila map[string]interface{}, c fleet.Comando, ahora time.Time) map[string]interface{} {
	// DERIVADO, no el estado guardado — y va acá porque ÉSTE es el único lugar que escribe la
	// clave: la fila de la bitácora ya lo derivaba un poco más arriba y esta línea lo pisaba con
	// el crudo, así que el arreglo era código muerto. Lo cazó la prueba que compara las dos
	// superficies, no la lectura del diff.
	//
	// `expirado` sólo se ESTAMPA cuando el agente viene a pedir su cola. Una máquina cuyo agente
	// no vuelve deja sus comandos en `pendiente` para siempre — medido en producción: cincuenta
	// comandos de diez horas con una vida máxima de quince minutos, dibujados como pendientes.
	fila["estado"] = string(c.EstadoActual(ahora))
	// El ORIGEN, con la misma regla que la cronología: null cuando no se sabe, jamás "persona".
	// Las dos superficies leen la misma tabla y no pueden contar dos historias — la lección de
	// A39, otra vez.
	if c.Origen == fleet.OrigenDesconocido {
		fila["origen"] = nil
		fila["automatico"] = nil
	} else {
		fila["origen"] = string(c.Origen)
		fila["automatico"] = c.Origen.EsAutomatico()
	}
	// exit_code viaja como null mientras no haya terminado: «todavía no» y «terminó con 0» son
	// cosas distintas, y un 0 por default las confundiría.
	fila["exit_code"] = c.ExitCode
	if c.Stdout != "" {
		fila["stdout"] = c.Stdout
	}
	if c.Stderr != "" {
		fila["stderr"] = c.Stderr
	}
	if c.Error != "" {
		fila["error"] = c.Error
	}
	if !c.Terminado.IsZero() {
		fila["terminado"] = c.Terminado.UTC().Format(time.RFC3339)
		// Cuánto corrió, con la regla de la cronología (fleet.Comando.DuracionDeEjecucion): sin
		// entrega, o con el resultado antes de la entrega, no hay duración. Acá se restaba a mano y
		// el segundo caso salía negativo.
		if dur, hay := c.DuracionDeEjecucion(); hay {
			fila["duracion_ms"] = dur.Milliseconds()
		}
	}
	return fila
}

// nombrePrincipal es QUIÉN queda en la bitácora. Sale de la credencial, nunca del cliente: es la
// columna de la que depende toda la auditoría. Sin principal (stdio local) se dice así, en vez de
// dejarla vacía y que parezca un dato perdido.
func nombrePrincipal(p *Principal) string {
	if p == nil {
		return "local"
	}
	if n := strings.TrimSpace(p.Name); n != "" {
		return n
	}
	return "desconocido"
}

// ejecutarEnTierB corre el comando por SSH y guarda el resultado en la MISMA bitácora.
//
// Que el transporte sea SSH en vez de la cola es un detalle del transporte: la tool, la
// compuerta y la bitácora son las mismas, y quien opera no debería tener que saber por dónde
// viajó el comando.
func (s *McpServer) ejecutarEnTierB(d fleet.Device, cmd fleet.Comando, timeout time.Duration, base map[string]interface{}) (interface{}, *RpcError) {
	if err := s.correrPorSSH(d, cmd, timeout, time.Now()); err != nil {
		return nil, rpcErrorf(codeInternalError, "%v", err)
	}
	// La relectura del resultado va bajo el compartido: `correrPorSSH` ya soltó el suyo, así que acá
	// no hay nada tomado y pedirlo es seguro.
	var final fleet.Comando
	var err error
	s.withReadLock(func() { final, _, err = s.engine.ComandoPorID(cmd.ID) })
	if err != nil {
		return nil, rpcErrorf(codeInternalError, "%v", err)
	}
	base["transporte"] = "ssh"
	return jsonResult(conResultado(base, final, time.Now()))
}

// correrPorSSH ejecuta un comando ya encolado en un Tier B y guarda su resultado.
//
// Vive aparte de ejecutarEnTierB porque tiene DOS llamadores: la tool (una persona pidiéndolo) y
// las políticas de S10 (un temporizador). Que compartan esta función no es ahorro de líneas: es
// la garantía de que lo automático y lo manual dejan EXACTAMENTE el mismo rastro. Dos copias de
// esto se habrían separado a la primera corrección, y la que se quedaría vieja sería la que nadie
// mira ejecutarse.
func (s *McpServer) correrPorSSH(d fleet.Device, cmd fleet.Comando, timeout time.Duration, ahora time.Time) error {
	// ── LA ESPERA VA AFUERA DEL CANDADO, Y ES LA MÁS LARGA DE TODO EL DAEMON ─────────────────
	//
	// `EjecutarPorSSH` hace `cmd.Run()`: espera de verdad, hasta ComandoTimeoutMax (10 min). Antes
	// esto corría con el candado EXCLUSIVO del despacho tomado, así que un solo `exec` sobre un
	// Tier B lento dejaba al servidor entero sin atender a nadie durante ese rato.
	res := fleet.EjecutarPorSSH(d.Address, cmd.Argv, timeout)

	// ── Y EL CANDADO SE TOMA ACÁ, EN ESTA FUNCIÓN Y NO EN EL HANDLER ─────────────────────────
	//
	// Porque tiene DOS llamadores: `ejecutarEnTierB` (la tool) y `correrAccionDePolitica`
	// (politicas.go, el auto-heal por temporizador). Puesto en el handler, el camino automático
	// escribiría estas dos filas sin candado y nadie lo notaría — es exactamente el agujero que
	// `sondearUno` tenía con su segundo llamador.
	//
	// Es seguro porque NINGUNO de los dos llega con dispatchMu tomado: la tool declara `lockSelf`
	// (ver el registro) y el barrido lo dice por escrito en scheduler_flota.go:273.
	//
	// Las dos escrituras van en UN solo tramo: son el resultado y su señal de vida sobre la misma
	// ejecución, y partirlas dejaría una ventana donde el comando figura terminado y la máquina
	// todavía muerta.
	var errGuardar error
	s.withWriteLock(func() {
		// Se guarda con el DeviceID como dueño, igual que si lo hubiera reportado un agente: la
		// bitácora no distingue el transporte, y no debería.
		if errGuardar = s.engine.GuardarResultado(d.ID, cmd.ID, res.ExitCode, res.Stdout, res.Stderr, res.Error, ahora); errGuardar != nil {
			return
		}
		// H3a — «en línea» de un Tier B es «la última vez que pudimos llegar». Se estampa sólo si
		// SE LLEGÓ: un fallo de canal (host caído, credencial rechazada) no es una prueba de vida, y
		// estamparlo igual haría que una máquina inalcanzable figure viva para siempre.
		if res.Error == "" {
			if _, err := s.engine.LatirDevice(d.ID, ahora, ""); err != nil {
				// No es fatal: el comando corrió y su resultado ya está guardado.
				_ = err
			}
		}
	})
	return errGuardar
}
