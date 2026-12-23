package fleet

// cronologia.go es la LÍNEA DE TIEMPO de UNA máquina: qué le hizo Musubi, cuándo, por qué plano y
// con la autoridad de quién. Es la fundación de la fase 5 (lo cognitivo), y no se puede saltear:
// correlacionar «desde el martes anda lenta» con algo exige, primero, poder listar qué pasó el
// martes — y hasta hoy eso vive partido en tres bitácoras que nadie cruza.
//
// ────────────────────────────────────────────────────────────────────────────────────────────
// SÓLO SE CONSTRUYE SOBRE TABLAS APPEND-ONLY, Y ESA ES LA DECISIÓN QUE MÁS DUELE
//
// La tentación es armar la cronología con todo lo que tenga fecha: `devices.last_seen`,
// `services.last_report`, `fleet_policy_state.last_fired`. No se hace, y el motivo es que esas
// columnas guardan el ÚLTIMO valor, no la historia. Una política que disparó cuarenta veces el
// martes aparecería como UNA línea, y la línea diría la hora de la última — o sea que la
// cronología mostraría, con toda confianza, un martes tranquilo.
//
// Un renglón que resume cuarenta es peor que un renglón ausente: el ausente se nota.
//
// Así que las fuentes son las tres tablas que sí registran cada ocurrencia: `device_commands`,
// `screen_sessions` y `shell_sessions`. Lo que queda afuera se DECLARA en la respuesta (ver
// HuecosDeLaCronologia) en vez de disimularse — una línea de tiempo que no dice qué no vio es
// exactamente cómo se llega a concluir «no pasó nada» cuando lo que pasó no estaba en la fuente.
//
// LAS POLÍTICAS SÍ ESTÁN, y no por excepción: su acción se encola con EncolarComando igual que la
// de una persona (I16), así que cada disparo real es una fila de `device_commands`. Lo que NO se
// ve es el disparo que no llegó a encolar nada; ése vive sólo en `last_fired`.
//
// ────────────────────────────────────────────────────────────────────────────────────────────
// LA COMPUERTA VIAJA CON EL HECHO, NO CON LA CONSULTA
//
// Las tres bitácoras de origen tienen tres compuertas distintas: `exec` para los comandos,
// `screen:view` para las pantallas, `shell` para las shells. Una tool que las une y compuerta con
// UNA capacidad —la que sea— filtra mal en una de las dos direcciones: con la más laxa le muestra
// a alguien con `exec` quién tuvo un prompt; con la más estricta le esconde sus propios comandos
// a quien puede correrlos.
//
// Por eso CapDeHecho es una función TOTAL sobre el tipo de hecho, y su default es no mostrar. El
// tipo de hecho se decide por lo que el hecho REVELA, no por la tabla de la que salió: una fila
// de `device_commands` cuyo argv es `musubi:pantalla` revela que alguien miró una pantalla, así
// que pide `screen:view` aunque viva en la tabla de comandos.

import (
	"fmt"
	"sort"
	"strings"
	"time"
)

// ── Las operaciones internas del canal ──────────────────────────────────────────────────────
//
// El canal de comandos lo comparten el exec, la pantalla y la shell; el agente distingue por el
// primer argumento. Estos nombres son PROTOCOLO —los escribe el cerebro y los lee el agente—, y
// viven acá porque la clasificación de la cronología los necesita y porque tenerlos repartidos en
// literales por tres paquetes es cómo uno se queda viejo sin que nadie se entere.
const (
	// PrefijoOperacionInterna marca lo que NO es un comando del host. `musubi_fleet_exec` lo
	// rechaza a propósito: sin esa guarda, alguien con `exec` encolaría a mano una operación de
	// pantalla y se saltearía la compuerta de `screen`.
	PrefijoOperacionInterna = "musubi:"

	// Pasar archivos (archivos.go). El argv es `[op, <id de la transferencia>]` y nada más: el
	// nombre, el tamaño y la huella los pide el agente al cerebro por HTTP, con su token.
	OpArchivoPoner = "musubi:archivo:poner" // bajar del cerebro y dejarlo en la carpeta de entrega
	OpArchivoTraer = "musubi:archivo:traer" // leer de la carpeta de entrega y subirlo al cerebro

	OpPantalla  = "musubi:pantalla"  // aplicar la contraseña de una sesión de pantalla
	OpAvisar    = "musubi:avisar"    // avisarle al usuario de la máquina (eje `avisa`)
	OpPreguntar = "musubi:preguntar" // pedirle permiso al usuario de la máquina (eje `pide`)
	OpShell     = "musubi:shell"     // abrir una shell interactiva en Tier A
)

// ejecutableDe es argv[0] TAL COMO EL CANAL LO GUARDA Y EL AGENTE LO DESPACHA: el de LimpiarArgv,
// o vacío si no queda ninguno.
//
// TODA DECISIÓN SOBRE argv[0] DE ESTE ARCHIVO PASA POR ACÁ, y no por el argv crudo: las de
// EsOperacionInterna, TipoDeArgv y ArgvDeBitacora. El cerebro decide sobre lo que recibe, pero
// guarda y ejecuta lo que LimpiarArgv deja; si las dos formas difieren, la decisión se toma sobre
// un argv que nunca va a correr. La auditoría A131 (tema T7) lo midió en un servidor de prueba:
// con una credencial de SÓLO `exec`, musubi_fleet_exec aceptó `["", "musubi:pantalla", <sesión>,
// <contraseña>, <ttl>]`. La guarda miraba argv[0] crudo —vacío, o sea «no es interna»—, el cerebro
// guardaba `musubi:pantalla` limpio y el agente lo despachaba como sesión de pantalla: la puerta
// lateral que S6 cerró para exec, abierta otra vez con una parte vacía adelante.
//
// La frase de arriba fue falsa una ronda: ArgvDeBitacora decidía sobre `LimpiarArgv(argv)[0]` por
// su cuenta. Era la misma forma, pero una segunda copia de la pregunta es una segunda respuesta
// posible, que es justo lo que esta función existe para impedir. Lo señaló la revisión de T7.
func ejecutableDe(argv []string) string {
	limpio := LimpiarArgv(argv)
	if len(limpio) == 0 {
		return ""
	}
	return limpio[0]
}

// EsOperacionInterna dice si este argv es un mensaje del canal y no un comando del host.
//
// Es LA comprobación del prefijo: la usan la guarda de musubi_fleet_exec, la validación de las
// políticas y el despacho del agente. Hasta A131 cada uno la tenía copiada con su propio literal
// `"musubi:"`, y la del exec y la de las políticas miraban el argv crudo (ver ejecutableDe).
func EsOperacionInterna(argv []string) bool {
	return strings.HasPrefix(ejecutableDe(argv), PrefijoOperacionInterna)
}

// ArgvDeBitacora devuelve el argv SIN secreto, listo para mostrarse en cualquier superficie.
//
// ES OBLIGATORIO EN TODA SUPERFICIE QUE MUESTRE UN ARGV, y por eso vive en el dominio y no en la
// tool: la contraseña de una sesión de pantalla viaja en el argv —tiene que llegar a la máquina
// de alguna forma— y `device_commands` guarda el argv tal cual. Cada superficie nueva que se
// olvide de llamar a esto entrega contraseñas de sesión a quien pueda leer la bitácora, y la
// garantía G1 («Musubi nunca guarda la contraseña») se cae por la puerta de al lado: no la
// guardaría, la mostraría.
//
// Se escribió DOS VECES en este repo antes de vivir acá —una en la bitácora de exec, otra al
// armar la cronología— y ésa es exactamente la duplicación que envejece mal: la copia que se
// queda vieja es siempre la del camino que se usa menos.
//
// TAPA TODO ARGV QUE EL AGENTE DESPACHARÍA COMO PANTALLA, con la forma que venga: decide con
// ejecutableDe, la cabeza que el despacho mira. Comparar el argv[0] crudo dejaba pasar la
// contraseña con una parte vacía adelante (`["", "musubi:pantalla", <sesión>, <contraseña>]`), que
// el agente sí ejecuta como pantalla. Por el mismo motivo el id sale del argv limpio: del crudo,
// en esa forma, saldría el nombre de la operación.
func ArgvDeBitacora(argv []string) []string {
	if ejecutableDe(argv) != OpPantalla {
		return argv
	}
	// Se conserva el id de sesión (sirve para cruzar con la bitácora de pantalla) y se tapa el
	// resto. El largo del resultado no depende del secreto.
	//
	// El marcador va SIN ángulos: `encoding/json` escapa `<` y `>` por default, así que un
	// `<oculto>` sale como `\u003coculto\u003e` y una bitácora leída en crudo se vuelve ilegible
	// justo en la línea que más se mira.
	id := ""
	if limpio := LimpiarArgv(argv); len(limpio) > 1 {
		id = limpio[1]
	}
	return []string{OpPantalla, id, "[oculto]"}
}

// ── La ventana ──────────────────────────────────────────────────────────────────────────────

// Ventana es el intervalo que se mira. Es OBLIGATORIA y no tiene un modo «todo»: una cronología
// sin ventana es una bitácora más, y el tope la cortaría por lo más reciente sin decirlo — que es
// justo la forma en que una lista corta se lee como «no pasó nada».
type Ventana struct {
	Desde time.Time
	Hasta time.Time
}

const (
	// VentanaDefault es lo que se mira si nadie declara nada: un día. Alcanza para «¿qué pasó
	// anoche?», que es la pregunta que se hace apurado.
	VentanaDefault = 24 * time.Hour
	// VentanaMax acota el barrido. No es una regla de negocio: es que más allá de esto la
	// consulta deja de ser barata y la respuesta deja de ser legible.
	VentanaMax = 30 * 24 * time.Hour
)

// VentanaHasta arma la ventana que termina en `hasta` y dura `d`. Centraliza los dos defaults
// para que ninguna superficie invente los suyos.
func VentanaHasta(hasta time.Time, d time.Duration) Ventana {
	if d <= 0 {
		d = VentanaDefault
	}
	if d > VentanaMax {
		d = VentanaMax
	}
	return Ventana{Desde: hasta.Add(-d), Hasta: hasta}
}

// Valida rechaza lo que no se puede consultar. Fail-closed: una ventana mal armada NO se
// convierte en «traeme todo».
func (v Ventana) Valida() error {
	if v.Desde.IsZero() || v.Hasta.IsZero() {
		return fmt.Errorf("la ventana necesita las dos puntas: `desde` y `hasta`")
	}
	if !v.Desde.Before(v.Hasta) {
		return fmt.Errorf("la ventana va al revés: `desde` (%s) no es anterior a `hasta` (%s)",
			v.Desde.UTC().Format(time.RFC3339), v.Hasta.UTC().Format(time.RFC3339))
	}
	if v.Duracion() > VentanaMax {
		return fmt.Errorf("la ventana pedida es de %s y el máximo es %s", v.Duracion(), VentanaMax)
	}
	return nil
}

func (v Ventana) Duracion() time.Duration { return v.Hasta.Sub(v.Desde) }

// Normalizada lleva las dos puntas a la granularidad que el ALMACENAMIENTO tiene: el segundo.
//
// ────────────────────────────────────────────────────────────────────────────────────────────
// SIN ESTO, «LAS ÚLTIMAS 24 HORAS» NO INCLUYE LO QUE PASÓ RECIÉN — Y ÉSE ES EL PEOR CASO
//
// Las fechas se guardan en RFC3339 SIN fracción de segundo, así que un comando encolado a las
// 22:29:58.7 queda escrito como `22:29:58`. Una ventana que termina «ahora» termina en
// 22:29:58.7, que al formatearse para la consulta se convierte en `22:29:58` — y con el borde
// superior ABIERTO, ese comando queda afuera.
//
// El síntoma es el que más engaña de todos: alguien reinicia un servicio, entra a mirar la
// cronología y la ve vacía. Lo encontró el barrido de aislamiento, que exige que el admin
// federado SÍ vea el dato — el control positivo, no la aserción de fuga.
//
// LA PUNTA DE ARRIBA SE REDONDEA HACIA ARRIBA y la de abajo hacia abajo: las dos hacia AFUERA. En
// una ventana con bordes sub-segundo eso la agranda hasta un segundo por punta, que es el error
// mínimo posible cuando el dato guardado no tiene más resolución. Redondear hacia adentro sería
// perder hechos, y perderlos justo en el borde que alguien eligió mirar.
//
// UNA PUNTA SIN FRACCIÓN NO SE MUEVE, y eso conserva el mosaico: dos ventanas consecutivas
// declaradas en segundos enteros —«00 a 12» y «12 a 24»— siguen sin solaparse ni contar dos veces
// el hecho de las 12. A resolución sub-segundo el mosaico ya no es posible, y disimularlo sería
// prometer una precisión que la tabla no tiene.
//
// ────────────────────────────────────────────────────────────────────────────────────────────
// Y UNA VENTANA VÁLIDA SIGUE SIENDO VÁLIDA DESPUÉS DE NORMALIZARSE, aunque eso cueste la regla de
// arriba en UNA punta y en UN caso
//
// Redondear hacia afuera agranda hasta un segundo por punta, y eso empujaba por encima de
// VentanaMax a la ventana que está justo en el tope — que es exactamente la que VentanaHasta
// devuelve cuando alguien pide de más. Las dos tools lo hacen en este orden (normalizar y después
// consultar, y la consulta valida), así que `horas: 720` y `horas: 1000` contestaban -32603 «la
// ventana pedida es de 720h0m1s y el máximo es 720h0m0s» en `musubi_fleet_cronologia` y en
// `musubi_fleet_contexto`: pedir TODO lo que se puede era un error. Lo midió la auditoría A131 en
// el árbol sano; no se sabe si alguno de los 4 errores de producción de la cronología fue éste,
// porque la bitácora de tools no guarda argumentos.
//
// En ese caso —y SÓLO en ése— la punta que se mueve hacia ADENTRO es la de abajo: el segundo que se
// pierde está treinta días atrás, en el borde que nadie eligió mirar, y la de arriba sigue
// incluyendo lo que acaba de pasar. Una ventana que YA venía de más no se toca: acá no se
// convierte un pedido inválido en uno válido, eso lo decide Valida.
func (v Ventana) Normalizada() Ventana {
	desde := v.Desde.Truncate(time.Second)
	hasta := v.Hasta.Truncate(time.Second)
	if hasta.Before(v.Hasta) {
		hasta = hasta.Add(time.Second)
	}
	if hasta.Sub(desde) > VentanaMax && v.Duracion() <= VentanaMax {
		desde = hasta.Add(-VentanaMax)
	}
	return Ventana{Desde: desde, Hasta: hasta}
}

// Contiene es SEMIABIERTA [Desde, Hasta). Con las dos puntas cerradas, dos ventanas consecutivas
// —«las 00 a las 12» y «las 12 a las 24»— contarían dos veces el hecho de las 12 en punto, y
// sumar los dos tramos daría un total que no existe.
func (v Ventana) Contiene(t time.Time) bool {
	return !t.Before(v.Desde) && t.Before(v.Hasta)
}

// ── Los hechos ──────────────────────────────────────────────────────────────────────────────

// PlanoDeFlota es a QUÉ plano de capacidad pertenece un hecho. Se muestra porque cambia cómo se
// lee todo lo demás: que alguien haya ENTRADO a una máquina y que algo se haya EJECUTADO en ella
// son dos riesgos distintos y dos conversaciones distintas.
type PlanoDeFlota string

const (
	PlanoActuar PlanoDeFlota = "actuar" // se ejecutó algo en la máquina
	PlanoEntrar PlanoDeFlota = "entrar" // alguien estuvo adentro (pantalla o shell)
)

// TipoDeHecho es QUÉ pasó. Es un enum cerrado a propósito: cada tipo tiene una capacidad asociada
// y agregar uno sin asociarle ninguna lo deja invisible, no público.
type TipoDeHecho string

const (
	HechoComando  TipoDeHecho = "comando" // un exec: de una persona o de una política
	HechoPantalla TipoDeHecho = "sesion_pantalla"
	HechoShell    TipoDeHecho = "sesion_shell"
	// HechoCanalPantalla y HechoCanalShell son las filas de `device_commands` que en realidad son
	// plomería del plano de entrar. Se muestran como lo que revelan —que hubo una sesión— y no
	// como «alguien corrió un comando», que es lo que dice la tabla de la que salen.
	HechoCanalPantalla TipoDeHecho = "canal_pantalla"
	HechoCanalShell    TipoDeHecho = "canal_shell"
	// HechoCanalExec es la plomería del plano de ACTUAR: el aviso que se le da al usuario de la
	// máquina cuando alguien va a ejecutar ahí. Existe porque `musubi:avisar` lo encolan los tres
	// caminos con el mismo argv, y sin un valor propio el del exec se leía como pantalla.
	HechoCanalExec TipoDeHecho = "canal_exec"
	// Los mensajes del canal que mueven un archivo. Uno por sentido, porque cada uno lo ve quien
	// tiene la capacidad de ESE sentido (files:put o files:get).
	HechoCanalArchivoPoner TipoDeHecho = "canal_archivo_poner"
	HechoCanalArchivoTraer TipoDeHecho = "canal_archivo_traer"
	// HechoSinClasificar es una operación interna que esta versión no conoce. NO SE MUESTRA A
	// NADIE, y se cuenta aparte: es el default fail-closed de CapDeHecho hecho visible.
	HechoSinClasificar TipoDeHecho = "sin_clasificar"
)

// TiposDeHecho es el enum entero. Existe para que una prueba pueda recorrerlo y exigir que cada
// tipo tenga capacidad y plano — sin eso, un tipo nuevo se agrega y nadie se entera de que quedó
// sin compuerta hasta que alguien lo ve en una respuesta.
// Faltaba HechoCanalExec, y la ausencia es EXACTAMENTE lo que esta lista existe para impedir: el
// enum declara siete tipos y acá había seis, así que la prueba de conformidad —la que exige que
// cada tipo tenga capacidad y plano— recorría 6 de 7 y no podía ver el séptimo. No hubo daño
// visible porque CapDeHecho(HechoCanalExec) devuelve CapExec, la misma que HechoComando, que sí
// estaba; o sea que la compuerta de algunPlanoVisible daba el mismo resultado por accidente. Un
// tipo nuevo con capacidad propia no habría tenido esa suerte.
var TiposDeHecho = []TipoDeHecho{
	HechoComando, HechoPantalla, HechoShell,
	HechoCanalArchivoPoner, HechoCanalArchivoTraer,
	HechoCanalPantalla, HechoCanalShell, HechoCanalExec, HechoSinClasificar,
}

// CapDeHecho dice QUÉ CAPACIDAD hace falta para ver este hecho. El segundo valor en false
// significa «no se muestra», y es el default de todo lo que no está en la lista.
//
// EL DEFAULT ES NO MOSTRAR, y no es prudencia decorativa: el día que se agregue una operación
// interna nueva —un `musubi:algo` que todavía no existe—, la cronología la va a ocultar en vez de
// clasificarla como comando común. Si el default fuera `exec`, esa operación nueva se le
// mostraría a todo el que pueda ejecutar, revelando el plano al que pertenece antes de que nadie
// haya decidido quién puede verla.
func CapDeHecho(t TipoDeHecho) (Cap, bool) {
	switch t {
	case HechoComando:
		return CapExec, true
	case HechoPantalla, HechoCanalPantalla:
		// Alcanza con poder MIRAR: quien tiene `screen:view` ya puede ver esa pantalla, así que
		// negarle saber quién más la vio no protege nada. Mismo criterio que musubi_fleet_sessions.
		return CapScreenView, true
	case HechoShell, HechoCanalShell:
		return CapShell, true
	case HechoCanalArchivoPoner:
		return CapFilesPut, true
	case HechoCanalArchivoTraer:
		return CapFilesGet, true
	case HechoCanalExec:
		return CapExec, true
	}
	return "", false
}

// PlanoDeHecho es la otra mitad de la clasificación. Se separa de CapDeHecho porque son dos
// preguntas distintas —quién puede verlo, y cómo se lee— y colapsarlas obligaría a que cada plano
// tuviera exactamente una capacidad, que hoy no es cierto.
func PlanoDeHecho(t TipoDeHecho) (PlanoDeFlota, bool) {
	switch t {
	case HechoComando, HechoCanalExec, HechoCanalArchivoPoner, HechoCanalArchivoTraer:
		return PlanoActuar, true
	case HechoPantalla, HechoShell, HechoCanalPantalla, HechoCanalShell:
		return PlanoEntrar, true
	}
	return "", false
}

// OpsClasificadasPorFila son las operaciones internas cuyo plano NO se puede deducir del argv.
//
// ════════════════════════════════════════════════════════════════════════════════════════════
// EL MISMO ARGV LO ENCOLAN TRES PLANOS DISTINTOS
//
// `musubi:avisar` y `musubi:preguntar` los emiten los TRES caminos —pantalla, shell y exec— con
// exactamente el mismo argv: `["musubi:avisar", texto]`. Desde A75/A83 eso es a propósito: hay un
// solo encolador para que sumar un camino no sea acordarse de copiar un bloque.
//
// La consecuencia no era a propósito. `TipoDeArgv` mandaba los tres a `HechoCanalPantalla`, así
// que un principal con SÓLO `screen:view` leía en la cronología «Musubi: fulano está ejecutando
// comandos en esta máquina» y «...está abriendo una terminal...». El texto lo dice todo: quién,
// cuándo, y en qué plano — dos planos que esa credencial no puede ver. Es la fuga que el eje de
// capacidades existe para impedir, entrando por la puerta de atrás de una fila de plomería.
//
// Un argv no puede resolverlo porque los tres son idénticos, y el TEXTO no se puede parsear: es
// una cadena de presentación, se reescribe y se traduce. Así que el plano lo DECLARA quien encola
// y viaja en la fila (columna `plano`, migración 46). `EncolarComando` rechaza estas operaciones
// sin clasificación: es la única puerta de escritura, y una etiqueta que se puede olvidar es la
// que se olvida.
var OpsClasificadasPorFila = map[string]bool{OpAvisar: true, OpPreguntar: true}

// hechoDeOpDeArchivo clasifica las dos operaciones de archivo (archivos.go): cada sentido lo ve
// quien tiene la capacidad de ESE sentido.
var hechoDeOpDeArchivo = map[string]TipoDeHecho{
	OpArchivoPoner: HechoCanalArchivoPoner,
	OpArchivoTraer: HechoCanalArchivoTraer,
}

// TipoDeArgv clasifica una fila de `device_commands` por lo que REVELA, mirando SÓLO el argv.
//
// Para las operaciones de OpsClasificadasPorFila devuelve HechoSinClasificar, y eso NO es un
// olvido: es lo correcto para una fila sin etiqueta —las anteriores a la migración 46—, donde el
// plano genuinamente no se sabe. No hay valor seguro que no sea esconder: mostrarla como pantalla
// filtra el exec y la shell, y mostrarla como exec filtra la pantalla. Ver TipoDeComando, que es
// la puerta que usa la cronología.
//
// La operación se compara ENTERA contra el nombre, sobre el argv limpio (ejecutableDe): lo que el
// agente despacha es la igualdad exacta, así que un `musubi:pantalla-algo` que nadie clasificó es
// desconocido acá también, y se esconde.
func TipoDeArgv(argv []string) TipoDeHecho {
	if !EsOperacionInterna(argv) {
		return HechoComando
	}
	// Las de archivo se buscan por el nombre ENTERO, igual que las de abajo, en su propia tabla.
	if t, ok := hechoDeOpDeArchivo[ejecutableDe(argv)]; ok {
		return t
	}
	switch ejecutableDe(argv) {
	case OpPantalla:
		return HechoCanalPantalla
	case OpShell:
		return HechoCanalShell
	}
	return HechoSinClasificar
}

// TipoDeComando es la clasificación de una fila ENTERA, y es la que vale: prefiere lo que declaró
// quien encoló y cae al argv sólo si la fila no lo trae.
//
// El orden importa y es fail-closed en los dos sentidos. Una etiqueta que esta versión no conoce
// —una fila escrita por una versión futura— no se usa a ciegas: se cae al argv, que para estas
// operaciones esconde. Y una fila vieja sin etiqueta tampoco se adivina.
func TipoDeComando(c Comando) TipoDeHecho {
	switch c.Clasificacion {
	case HechoComando, HechoCanalPantalla, HechoCanalShell, HechoCanalExec, HechoCanalArchivoPoner, HechoCanalArchivoTraer:
		return c.Clasificacion
	}
	return TipoDeArgv(c.Argv)
}

// Hecho es una línea de la cronología. Es una VISTA, igual que SesionViva: no hay tabla de
// hechos, y no la va a haber mientras las fuentes sigan siendo append-only por su cuenta.
//
// NO TIENE LOS CAMPOS PROPIOS DE CADA FUENTE —ni exit_code, ni stdout, ni último tráfico—, y eso
// es deliberado: la mitad de las filas los tendría en cero y ese cero se leería como un dato. Lo
// que hay acá es lo que las tres fuentes comparten de verdad: cuándo, qué, quién, cómo terminó.
// Para el detalle está la bitácora del plano, y `Referencia` es con qué buscarlo ahí.
type Hecho struct {
	// Cuando es el COMIENZO del hecho, siempre: cuándo se encoló el comando, cuándo se abrió la
	// sesión. La ventana filtra por esto y no por el final — un comando que arrancó adentro de la
	// ventana pertenece a esa ventana aunque termine después, que es como se lee una línea de
	// tiempo.
	Cuando time.Time
	// Tipo decide TODO lo demás de la clasificación: la capacidad (CapDeHecho) y el plano
	// (Hecho.Plano, que se deriva de acá y por eso no es un campo).
	Tipo TipoDeHecho

	DeviceID string
	Device   string

	// Principal es CON LA AUTORIDAD DE QUIÉN. En un comando disparado por una política es el
	// principal de la política, en la misma columna y con el mismo peso que una persona (I16).
	// No hay columna que diga «esto fue automático»: la distinción se lee del nombre, por
	// convención, y eso está registrado como A59.
	Principal string

	// Referencia es el id en la bitácora de su plano. Es lo que permite pasar de la cronología al
	// detalle sin adivinar.
	Referencia string

	// Estado viaja como texto porque cada fuente tiene su propio enum y no son el mismo conjunto.
	// Traducirlos a uno común inventaría estados que ninguna de las tres tiene.
	Estado string

	// Argv sólo lo llevan los hechos que salen de `device_commands`, YA PASADO por
	// ArgvDeBitacora. Nil en los demás: una sesión no tiene argv, y un slice vacío se leería como
	// «corrió algo sin argumentos».
	Argv []string

	// Origen es QUIÉN lo originó: una persona o una regla (A59). Sólo lo llevan los hechos que
	// salen de `device_commands`, que es donde vive esa columna.
	//
	// EN UN HECHO DE device_commands, VACÍO = NO SE SABE, y eso NO es «persona»: las filas
	// anteriores a la migración 41 no lo dicen, y rellenarlas con «persona» le atribuiría a alguien
	// lo que disparó una regla.
	//
	// EN UNA SESIÓN, VACÍO = NO APLICA, y no «no se sabe»: la sesión no es una fila de esa tabla, y
	// el `tipo` del hecho es lo que dice que es una sesión. Este comentario decía, al lado del «no se
	// sabe», que «una sesión la abre siempre alguien», que es medio argumento para llenarlo: la
	// auditoría A131 lo llenó sólo en la puerta de pantalla (C4-m2) y todo quedó verde, con dos
	// sesiones contando historias distintas. La regla por puerta la recorre
	// TestElOrigenDelHechoLoDecideSuPuerta.
	Origen OrigenComando

	// Termino es cuándo dejó de estar en curso. Cero = no terminó, o no se sabe. No se rellena
	// con `Cuando` para que no parezca instantáneo lo que duró dos horas.
	Termino time.Time
}

// Duracion devuelve cuánto duró, y si eso se sabe. El booleano es el punto: un `0` devuelto a
// secas se dibuja como «duró nada» y lo que pasa es que todavía está corriendo.
//
// SE SABE SÓLO CON LAS DOS PUNTAS Y EN ORDEN. Un cero en cualquiera de las dos es «no se sabe»: en
// `termino` es lo que no terminó; en `cuando`, una fila cuyo comienzo no se pudo leer
// (escanearComando deja el cero si `creado` es ilegible). La regla del `cuando` faltó hasta A131
// (tema T9): el fin menos el cero de Go daba la duración saturada —unos 292 años— con `hay=true`.
// Un fin ANTERIOR al comienzo es dato corrupto, no una duración negativa; uno IGUAL sí se sabe, y
// es cero: la tabla guarda segundos enteros, así que es lo que deja lo que terminó en el mismo
// segundo en que empezó.
//
// La regla del `termino` en cero va escrita aunque el `Before` parezca cubrirla: con un `cuando`
// anterior al año 1 el cero de Go queda DESPUÉS del comienzo, y ahí es ella la que decide.
func (h Hecho) Duracion() (time.Duration, bool) {
	if h.Cuando.IsZero() {
		return 0, false
	}
	if h.Termino.IsZero() || h.Termino.Before(h.Cuando) {
		return 0, false
	}
	return h.Termino.Sub(h.Cuando), true
}

// Plano es a qué plano de capacidad pertenece el hecho, y SE DERIVA DE SU TIPO: por eso es un
// método y no un campo.
//
// FUE UN CAMPO HASTA A131, que cada una de las tres puertas llenaba por su cuenta, y un campo que
// se llena aparte del tipo puede contradecirlo. La auditoría (tema T7) lo midió: con el plano de
// HechoDeComando calculado desde el argv —la puerta vieja, la que no distingue quién encoló un
// aviso—, los 22 `musubi:avisar` de producción, todos del exec, habrían llegado a la cronología
// con `plano: ""` en vez de `actuar`, con el tipo y la capacidad bien. Ninguna prueba miraba el
// plano de un aviso. Derivado del tipo, el desacuerdo no se puede escribir: lo que decide quién
// lo ve (CapDeHecho) y lo que dice cómo se lee salen de la misma clasificación.
func (h Hecho) Plano() PlanoDeFlota {
	plano, _ := PlanoDeHecho(h.Tipo)
	return plano
}

// ── Las puertas desde cada fuente ────────────────────────────────────────────────────────────
//
// Son las ÚNICAS tres formas de fabricar un Hecho, por el mismo motivo que DesdeSesionPantalla y
// DesdeSesionShell son las únicas puertas a SesionViva: dos consumidores que traducen por su
// cuenta terminan discrepando en qué es «cuándo» — y acá eso movería hechos de ventana.

func HechoDeComando(c Comando, device string) Hecho {
	tipo := TipoDeComando(c)
	return Hecho{
		Cuando:     c.Creado,
		Tipo:       tipo,
		DeviceID:   c.DeviceID,
		Device:     device,
		Principal:  c.Principal,
		Referencia: c.ID,
		Estado:     string(c.Estado),
		Origen:     c.Origen,
		Argv:       ArgvDeBitacora(c.Argv),
		Termino:    c.Terminado,
	}
}

func HechoDeSesionPantalla(s SesionPantalla, device string) Hecho {
	return Hecho{
		Cuando:     s.Creada,
		Tipo:       HechoPantalla,
		DeviceID:   s.DeviceID,
		Device:     device,
		Principal:  s.Principal,
		Referencia: s.ID,
		Estado:     string(s.Estado),
		Termino:    s.Cerrada,
	}
}

func HechoDeSesionShell(s SesionShell, device string) Hecho {
	return Hecho{
		Cuando:     s.Creada,
		Tipo:       HechoShell,
		DeviceID:   s.DeviceID,
		Device:     device,
		Principal:  s.Principal,
		Referencia: s.ID,
		Estado:     string(s.Estado),
		Termino:    s.Cerrada,
	}
}

// OrdenarHechos deja la cronología del más nuevo al más viejo, con desempate estable.
//
// EL DESEMPATE NO ES ADORNO: dos hechos del mismo instante —pasa cuando se abre una sesión de
// pantalla, porque la sesión y su comando de canal se escriben juntos— saldrían en orden distinto
// en cada llamada, y una lista que se reordena sola mientras se mira es una lista en la que nadie
// confía. La referencia desempata porque es lo único único que hay.
func OrdenarHechos(hs []Hecho) {
	sort.SliceStable(hs, func(i, j int) bool {
		if !hs[i].Cuando.Equal(hs[j].Cuando) {
			return hs[i].Cuando.After(hs[j].Cuando)
		}
		return hs[i].Referencia < hs[j].Referencia
	})
}

// ── Lo que la cronología NO vio ─────────────────────────────────────────────────────────────

// HuecosDeLaCronologia enumera qué NO contiene esta línea de tiempo, y viaja EN LA RESPUESTA.
//
// Es el mismo criterio que el respaldo del relay: un registro que no aclara contra qué NO protege
// es peor que ninguno, porque alguien deja de buscar el de verdad. Acá el riesgo es exacto — una
// cronología vacía se lee como «no pasó nada en esa máquina», cuando lo que quiere decir es «no
// pasó nada DE LO QUE YO MIRO».
//
// Es una lista fija y no un cálculo: son límites de diseño, no del dato. Cambian cuando cambia el
// diseño, y entonces se edita acá — en un solo lugar, que es lo que evita que una superficie diga
// una cosa y otra diga otra.
func HuecosDeLaCronologia() []string {
	return []string{
		"No hay serie temporal: Musubi guarda el PRESENTE de cada máquina y la historia la guarda Prometheus (B5). Esta cronología dice qué se HIZO, no cómo estuvo.",
		"No hay logs del host: nada de journalctl ni del visor de eventos. Lo que se ve es lo que pasó por Musubi.",
		"No hay historial de salud de servicios: `services` guarda el último reporte, no sus transiciones. Un servicio que se cayó y volvió tres veces no deja tres marcas.",
		"No hay historial de disparos de política: `fleet_policy_state` guarda el ÚLTIMO. Los disparos SÍ aparecen —cada uno encola un comando (I16)—, pero un disparo que no llegó a encolar nada no deja rastro acá.",
		"No hay contenido: ni lo tecleado en una shell, ni lo visto en una pantalla, ni la salida de un comando. Eso es grabación, y es una decisión que nadie tomó (A14, B10).",
	}
}
