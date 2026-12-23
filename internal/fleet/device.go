// Package fleet es el DOMINIO del track «Control de flota»: las máquinas administradas, lo que se
// mide de ellas y lo que se les permite hacer.
//
// Vive separado de internal/mcp a propósito. Acá no hay HTTP, ni SQL, ni tools: sólo tipos y
// reglas que se pueden probar sin levantar nada. Los dos invariantes que gobiernan el paquete
// entero son de este nivel y no del transporte: UN DATO QUE NO SE PUDO MEDIR VIAJA COMO NULL Y
// NUNCA COMO CERO —por eso media Muestra son punteros—, y TODA COMPUERTA FALLA CERRADA: un Device
// cero, el que sale de un scan fallido o de un JSON incompleto, no permite nada.
//
// La aritmética difícil (la derivada de CPU, el parseo de /proc, el punto fijo de sysctl) se saca
// deliberadamente de los build tags para poder probarla desde cualquier máquina; lo que queda
// detrás de un tag es sólo «leer bytes del sistema operativo».
package fleet

// fleet es el DOMINIO de la flota: qué es un dispositivo controlado, de qué tier es, qué se le
// puede pedir y cuándo se lo considera en línea. Es dominio PURO —sin base, sin red, sin OS—,
// igual que internal/skills: la persistencia vive en internal/memory y el transporte en
// internal/mcp. La dirección de dependencias es memory → fleet, nunca al revés.
//
// POR QUÉ UN PAQUETE NUEVO Y NO UNA ETIQUETA SOBRE LO QUE YA HAY. Musubi ya sabe de PROYECTOS y
// de PRINCIPALS (personas con token). Una máquina no es ninguna de las dos: sobrevive a la sesión,
// no tiene rol de memoria, y lo que se le puede pedir depende de su hardware, no de su permiso.
// Meterla como un principal más haría que administrar la memoria del equipo otorgue, de rebote,
// control sobre las máquinas — el puente de privilegio que este track evita a propósito (ver A5).

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"sort"
	"strings"
	"time"
	"unicode"
)

// Tier es cuánto se puede hacer sobre un dispositivo, y lo decide CÓMO se llega a él, no una
// preferencia. Está en el modelo porque "controlar todo dispositivo" no es homogéneo: prometer lo
// mismo para un portátil con agente y para un router por SNMP es prometer lo que no se puede dar.
type Tier string

const (
	// TierAgente: corre el binario `musubi agent` en el host (Linux, Windows, macOS).
	// Control máximo: telemetría, ejecución y pantalla.
	TierAgente Tier = "A"
	// TierProtocolo: sin binario en el device. Se lo maneja por su protocolo nativo
	// (SSH, SNMP, MQTT, Redfish/IPMI): routers, NAS, IoT, servers ajenos.
	TierProtocolo Tier = "B"
	// TierMovil: Android/iOS. Techo real y declarado — un móvil no entrega una shell
	// como un servidor, y iOS apenas deja mirar.
	TierMovil Tier = "C"
)

// Cap es una capacidad concedida sobre un dispositivo. Son los tres planos del track, y se
// conceden POR SEPARADO: mirar las métricas de una máquina y poder ejecutar en ella son permisos
// de peso muy distinto, y colapsarlos en uno solo es cómo un panel de monitoreo se convierte sin
// querer en una consola remota.
type Cap string

const (
	CapMetrics Cap = "metrics" // leer telemetría del host
	CapExec    Cap = "exec"    // ejecutar comandos / abrir terminal
	CapScreen  Cap = "screen"  // sesión de pantalla CON control
	// CapScreenView es MIRAR la pantalla sin poder tocarla, y es una capacidad aparte porque
	// mirar y controlar son actos distintos con consecuencias distintas.
	//
	// Hasta acá `screen` era un solo bit, así que dárselo a alguien para que DIAGNOSTICARA —ver
	// qué pasa en la pantalla de una máquina— le daba también el teclado y el mouse. La
	// alternativa era no dárselo, y entonces no podía ayudar. MeshCentral separa exactamente esto
	// (`MESHRIGHT_REMOTECONTROL` contra `MESHRIGHT_REMOTEVIEWONLY`) y tiene además un tercer
	// grado (`DESKLIMITEDINPUT`) que acá no hace falta todavía.
	//
	// COMPATIBILIDAD HACIA ATRÁS, que no es un detalle: `screen` sigue significando EXACTAMENTE
	// lo que significaba —control—, así que ninguna concesión existente cambia de sentido al
	// desplegar esto. Lo nuevo es una capacidad MÁS ACOTADA, no una redefinición de la vieja.
	// Redefinir `screen` como «sólo mirar» habría sacado silenciosamente el control a todos los
	// que hoy lo tienen, y nadie se habría enterado hasta necesitarlo.
	CapScreenView Cap = "screen:view" // sesión de pantalla, SÓLO mirar
	// CapShell es la SHELL INTERACTIVA, y es una capacidad aparte de CapExec a propósito (S5b · T1).
	//
	// S10 partió `exec` en dos permisos: poder ejecutar (la concesión) y poder ejecutar CUALQUIER
	// COSA (la allowlist por comando). Una shell interactiva es el tercero, y es el que se lleva
	// puestos a los otros dos: quien obtiene un prompt corre lo que quiera, las veces que quiera,
	// sin que nadie vuelva a mirar un argv.
	//
	// Gatearla con `exec` habría convertido la allowlist en decoración — y peor, en decoración en
	// la que alguien confía: un principal acotado a `journalctl` obtendría, tecleando otra cosa,
	// exactamente lo que la allowlist le negaba.
	CapShell Cap = "shell" // shell interactiva (pty)
	// CapAudit es AUDITAR: leer lo que quedó REGISTRADO de una máquina —la bitácora de comandos,
	// la de consolas, la de pantallas, la cronología— y qué puede hacer cada credencial sobre
	// ella, SIN poder ejecutar nada (decisión del dueño, 2026-12-22, panel de la flota etapa 2).
	//
	// Hasta acá leer la bitácora de comandos pedía `exec`: para MIRAR lo que se corrió había que
	// poder CORRER. Un panel que sólo muestra quedaba con dos salidas malas —no ver nada, o tener
	// la consola remota en la mano—, que es el mismo dilema que partió `screen` en dos.
	//
	// ES UNA CAPACIDAD DE LA CREDENCIAL, NO DEL APARATO. No está en capsPorTier ni en
	// NormalizarCaps: la máquina no hace nada para honrarla —lo que se lee vive en el cerebro—,
	// así que no se concede al dar de alta ni la máquina la puede rechazar. Se declara sólo en
	// la sección `fleet:` de principals.yaml (CapDeConcesion) y la evalúa PuedeAuditarDevice.
	//
	// NO IMPLICA NI ES IMPLICADA: `exec` no da `audit` (quien opera ya ve la bitácora de SU
	// plano por la regla de siempre) y `audit` no da nada que toque la máquina.
	CapAudit Cap = "audit" // leer bitácoras y concesiones, sin ejecutar nada
	// CapFilesPut y CapFilesGet son MANDAR un archivo a la carpeta de entrega de una máquina y
	// BAJAR uno de ella (decisiones del dueño, 2026-12-23, panel de la flota 4c). Son DOS a
	// propósito: mandar arriesga dejar algo dañino y bajar arriesga sacar algo que no debía salir,
	// así que se conceden por separado. Ninguna implica exec: un archivo que llega no se ejecuta.
	//
	// Son capacidades DEL APARATO y de la credencial —los dos candados, decisión 4c-5—: la
	// máquina las tiene que tener en Caps (se le agregan a mano, dentro del server, con
	// `musubi fleet caps`) y la credencial en su sección `fleet:`. Ver archivos.go.
	CapFilesPut Cap = "files:put" // mandar un archivo a la carpeta de entrega
	CapFilesGet Cap = "files:get" // bajar un archivo de la carpeta de entrega
)

// capsPorTier es la MATRIZ del invariante A4: qué sabe honrar cada tier.
//
// Las ausencias son las que importan y ninguna es arbitraria:
//   - B no tiene `screen`: un switch administrado por SNMP no tiene framebuffer que capturar.
//     No es una restricción de política, es que no existe la cosa.
//   - C no tiene `exec`: iOS no da shell, y en Android depende de que ADB esté habilitado —
//     o sea que no se puede prometer al dar de alta. Cuando S8 modele el companion de Android,
//     será una capacidad declarada aparte, con su propia prueba.
//   - C tampoco tiene `shell` (S5b), por exactamente el mismo motivo que no tiene `exec`: si no
//     se puede prometer ejecutar un comando, menos se puede prometer un prompt.
//
// Conceder una capacidad fuera de esta matriz FALLA EN EL ALTA. La alternativa —aceptarla y
// fallar recién cuando alguien la use— cambia un error de configuración visible por un bug
// intermitente en producción.
var capsPorTier = map[Tier][]Cap{
	// files:* sólo en A: el agente es el que escribe y lee la carpeta. B (ssh) podría hacerlo con
	// scp más adelante; hoy no se promete.
	TierAgente:    {CapMetrics, CapExec, CapScreen, CapScreenView, CapShell, CapFilesPut, CapFilesGet},
	TierProtocolo: {CapMetrics, CapExec, CapShell},
	TierMovil:     {CapMetrics, CapScreen, CapScreenView},
}

// Errores del dominio. Se exportan para que la capa de transporte los traduzca a códigos JSON-RPC
// sin comparar cadenas.
var (
	ErrTierDesconocido = errors.New("tier desconocido")
	ErrCapDesconocida  = errors.New("capacidad desconocida")
	ErrCapFueraDeTier  = errors.New("el tier no sabe honrar esa capacidad")
	ErrSinProyecto     = errors.New("un dispositivo sin project_id sería visible desde todos los proyectos")
	ErrSinNombre       = errors.New("el dispositivo necesita un nombre")
)

// Device es un dispositivo controlado, tal como lo conoce el registro.
//
// Lo que NO tiene, y es deliberado:
//   - NO tiene campo `online`. Se DERIVA de LastSeen (ver EnLinea y el invariante A8): un
//     booleano guardado se queda en `true` para siempre cuando la máquina muere de golpe, que
//     es precisamente cuando querés saber que se cayó.
//   - NO tiene el token. El registro guarda su SHA-256 y nada más (A2).
type Device struct {
	ID        string // lo asigna el CEREBRO al dar de alta; el cliente nunca lo elige (A1)
	Name      string // legible, único dentro del proyecto
	ProjectID string // tenancy: el mismo eje que aísla la memoria (A6)
	Tier      Tier
	Caps      []Cap  // capacidades CONCEDIDAS; el cero no permite nada (A5)
	OS        string // linux | windows | darwin | android | ios | otro
	Arch      string // amd64 | arm64 | ...
	Address   string // dirección por la que se lo alcanza (normalmente el tailnet)
	AgentVer  string // versión del agente, vacío en Tier B
	// Capver es el CONTRATO que declara el agente, no su versión de producto: dos builds
	// distintos pueden hablar el mismo capver. 0 = no lo declara (agente anterior a la banda).
	Capver int
	Tags   []string // etiquetas libres para agrupar (sala, cliente, criticidad)

	// Consentimiento es la POLÍTICA: qué se le debe a quien está usando esta máquina cuando
	// alguien pide entrar. Vacío = no declarado, y lo resuelve el default del dominio — no se
	// guarda un grado concreto para que cambiar el default no deje las filas viejas atrás.
	Consentimiento Consentimiento
	// RequiereAprobacion es CUÁNTAS PERSONAS hacen falta para abrir una sesión acá: si está en
	// true, `shell` y `screen` exigen que un segundo principal —con la misma capacidad sobre esta
	// máquina y distinto del que pide— apruebe antes. Ver internal/fleet/aprobacion.go para por
	// qué es un eje aparte de las capacidades y del consentimiento, y por qué no es una etiqueta.
	//
	// LO ESCRIBE UN ADMINISTRADOR, NUNCA EL LATIDO. Si la máquina pudiera reportarlo, una máquina
	// comprometida se desmarcaría sola y el control se apagaría justo cuando empieza a hacer
	// falta. Es la misma regla que sostiene `caps` y `tier`.
	RequiereAprobacion bool

	// PuedePreguntar es la CAPACIDAD MEDIDA: si en esta máquina hay dónde dibujar un diálogo y
	// quién lo conteste. La reporta el agente. Falso mientras nadie la haya medido, que es lo
	// honesto: afirmar que se puede preguntar sin haberlo comprobado haría que `pide` se comporte
	// como si hubiera alguien del otro lado.
	PuedePreguntar bool

	// MotivoNoPreguntar dice POR QUÉ no puede, cuando no puede (A99). Lo reporta el agente en el
	// latido y ANTES SE TIRABA: se usaba para una línea de log «una vez por máquina» y no se
	// guardaba, así que a la pregunta «¿por qué esta máquina no puede preguntar?» el sistema no
	// sabía responder — para averiguarlo en `gio` hubo que leer `avisador_windows.go` y deducirlo.
	// Las tres causas se arreglan distinto: no hay escritorio (nada que hacer), falta la
	// herramienta de diálogo (instalar un paquete), o el agente corre como servicio (cambiar el
	// lanzador). Vacío = no lo dijo, que NO es lo mismo que «no hay motivo».
	MotivoNoPreguntar string

	// TokenFuente dice de dónde salió la credencial de esta máquina (A102): `archivo` o `variable`,
	// vacío si el agente no lo dijo. Lo reporta el agente porque el cerebro no lo puede averiguar
	// de ninguna otra forma, y decide algo que importa: con `variable` una rotación NO se puede
	// completar —un proceso no reescribe su propio entorno— y el token queda visible en el entorno
	// del proceso. Ver fleet.CredencialRotable.
	TokenFuente string
	// ServiciosOmitidos es CUÁNTOS servicios NO entraron en el último inventario que mandó esta
	// máquina (A116). El latido lleva un techo y el agente ordena por prioridad antes de cortar.
	//
	// 0 significa «no recortó»: el inventario está completo. Cualquier valor mayor significa que
	// el inventario que el cerebro tiene de esta máquina es PARCIAL — y por eso la poda por
	// ausencia queda suspendida mientras dure: «lo que no vino» deja de significar «ya no corre».
	ServiciosOmitidos int
	// ServiciosError es POR QUÉ esta máquina no pudo enumerar sus servicios, cuando no pudo.
	//
	// NO ES LO MISMO QUE `ServiciosOmitidos`, ES SU OPUESTO: aquél es «enumeré bien y no entró
	// todo» y éste es «no pude enumerar», o sea que NO VIAJÓ NADA. El agente aborta el lote cuando
	// una fuente falla —el inventario se manda completo o no se manda— y el cerebro no poda ante un
	// inventario ausente. Eso ya estaba bien; lo que faltaba era poder DECIR por qué esa máquina
	// está callada.
	//
	// Vacío significa «no hay falla que reportar». Medido en `davantis-1` el 2026-09-09: 61 horas
	// sin reportar servicios con el agente vivo, y 64 alertas `ServicioSinNoticias` —una por
	// servicio— sin que ninguna nombrara la causa.
	ServiciosError string

	// Emisor identifica al PROCESO que está latiendo sobre esta fila, y EmisorDesde desde cuándo.
	//
	// ────────────────────────────────────────────────────────────────────────────────────────
	// DOS AGENTES LATIENDO SOBRE UNA FILA SON INDISTINGUIBLES DE UNO. La credencial del latido es
	// de la MÁQUINA, no del proceso, así que dos agentes corriendo a la vez —un servicio más una
	// corrida a mano, una instalación duplicada, un zombi del binario renombrado— escriben los dos
	// sobre la misma fila y el cerebro ve un único agente sano latiendo el doble de seguido.
	//
	// Es lo que hizo que A92 se cerrara con el problema todavía puesto: el diagnóstico se hizo
	// midiendo la CADENCIA —un diente de sierra de 37,8 s contra 25,8 s del vecino—, que es una
	// inferencia sobre un efecto de segundo orden y sólo se puede hacer mirando a mano, sabiendo
	// de antemano que hay que mirar.
	//
	// ES OPACO Y NO ES EL PID: un PID se repite entre reinicios y entre máquinas, y la pregunta no
	// es «qué número de proceso» sino «¿el que late ahora es el mismo de recién?».
	//
	// VACÍO significa «este agente no lo declara» (un binario anterior a la pieza), NO «cambió
	// recién»: la serie se omite en ese caso.
	// ────────────────────────────────────────────────────────────────────────────────────────
	Emisor      string
	EmisorDesde time.Time

	EnrolledAt time.Time
	LastSeen   time.Time // cero = nunca latió
	Revoked    bool
	// RevokedAt es CUÁNDO se dio de baja. Cero = no está revocada, o se revocó antes de que esto
	// se guardara.
	//
	// EXISTE PARA PODER AVISAR QUE LA MÁQUINA SE FUE. Revocar la saca del export, sus series se
	// vuelven obsoletas, y TODAS sus alertas se resuelven solas: del otro lado del canal «se
	// arregló» y «la sacamos del inventario» llegan como el mismo `[RESOLVED]`, sin una palabra
	// que los distinga. Quien lo lee concluye que el problema se atendió.
	RevokedAt time.Time

	// RustdeskID es el identificador PÚBLICO del cliente RustDesk de esta máquina (S6). Lo
	// reporta el agente. No es un secreto: sin la contraseña de sesión no sirve para entrar.
	RustdeskID string
	// RustdeskIDPrevio y RustdeskIDCambiado guardan que ese id SE MOVIÓ (S6b · A13). Lo reporta
	// la propia máquina, así que es entrada no confiable: un id que cambia solo tiene dos
	// explicaciones —se reinstaló, o alguien miente— y las dos ameritan quedar escritas.
	RustdeskIDPrevio   string
	RustdeskIDCambiado time.Time

	// UltimaMuestra es la telemetría más reciente que reportó la máquina (S4), o nil si nunca
	// reportó. Es el PRESENTE, no una serie: la historia, si hace falta, la guarda Prometheus.
	UltimaMuestra *Muestra
}

// NormalizarTier acepta la letra o el nombre largo, en cualquier caja. Es tolerante en la ENTRADA
// (un humano escribe "agente" o "a") y estricto en el MODELO: hacia adentro sólo circulan A, B, C.
func NormalizarTier(s string) (Tier, error) {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "a", "agente", "agent", "nativo":
		return TierAgente, nil
	case "b", "protocolo", "protocol", "sin-agente", "agentless":
		return TierProtocolo, nil
	case "c", "movil", "móvil", "mobile":
		return TierMovil, nil
	default:
		return "", fmt.Errorf("%w: %q (esperaba A=agente nativo, B=por protocolo, C=móvil)", ErrTierDesconocido, s)
	}
}

// NormalizarCaps valida y deduplica una lista de capacidades, devolviéndola en orden estable.
// El orden estable importa para que la fila guardada no cambie según cómo la escribió el cliente.
func NormalizarCaps(in []string) ([]Cap, error) {
	vistas := make(map[Cap]bool, len(in))
	for _, s := range in {
		c := Cap(strings.ToLower(strings.TrimSpace(s)))
		if c == "" {
			continue
		}
		switch c {
		case CapMetrics, CapExec, CapScreen, CapScreenView, CapShell, CapFilesPut, CapFilesGet:
			vistas[c] = true
		default:
			return nil, fmt.Errorf("%w: %q (esperaba metrics, exec, screen, screen:view, shell, files:put o files:get)", ErrCapDesconocida, s)
		}
	}
	return ordenar(vistas), nil
}

// CapDeConcesion valida UNA clave de la sección `fleet:` de una credencial. Acepta las
// capacidades del aparato (NormalizarCaps) y además `audit`, que es sólo de la credencial.
func CapDeConcesion(s string) (Cap, error) {
	if c := Cap(strings.ToLower(strings.TrimSpace(s))); c == CapAudit {
		return c, nil
	}
	caps, err := NormalizarCaps([]string{s})
	if err != nil {
		return "", err
	}
	if len(caps) != 1 {
		return "", fmt.Errorf("%w: %q", ErrCapDesconocida, s)
	}
	return caps[0], nil
}

// ordenar devuelve las capacidades en el orden canónico (el de la matriz), no alfabético:
// metrics < exec < screen es también el orden de poder, y así se lee la fila.
func ordenar(set map[Cap]bool) []Cap {
	orden := map[Cap]int{CapMetrics: 0, CapExec: 1, CapScreenView: 2, CapScreen: 3, CapShell: 4, CapFilesGet: 5, CapFilesPut: 6}
	out := make([]Cap, 0, len(set))
	for c := range set {
		out = append(out, c)
	}
	sort.Slice(out, func(i, j int) bool { return orden[out[i]] < orden[out[j]] })
	return out
}

// CapsDelTier devuelve las capacidades que ese tier sabe honrar. Devuelve una copia: el llamador
// no puede mutar la matriz.
func CapsDelTier(t Tier) []Cap {
	src := capsPorTier[t]
	out := make([]Cap, len(src))
	copy(out, src)
	return out
}

// TierAdmite dice si el tier puede honrar la capacidad.
func TierAdmite(t Tier, c Cap) bool {
	for _, ok := range capsPorTier[t] {
		if ok == c {
			return true
		}
	}
	return false
}

// ConsentimientoEfectivo cruza la POLÍTICA de esta máquina con lo que la máquina PUEDE hacer.
//
// Es el único lugar donde se juntan las dos, y por eso está acá y no en el llamador: si cada
// camino que abre una sesión resolviera por su cuenta, el de pantalla y el de shell terminarían
// discrepando el día que uno de los dos se toque. Las `extra` son las otras fuentes —el proyecto,
// un grupo— y se acumulan con la regla de siempre: gana la más restrictiva.
func (d Device) ConsentimientoEfectivo(extra ...Consentimiento) Consentimiento {
	fuentes := append([]Consentimiento{d.Consentimiento}, extra...)
	return ResolverConsentimiento(fuentes...).AplicarACapacidadDePreguntar(d.PuedePreguntar)
}

// Implica dice si tener `otorgada` alcanza para lo que pide `pedida`.
//
// HAY UNA SOLA IMPLICACIÓN Y NO ES SIMÉTRICA: `screen` (controlar) alcanza para `screen:view`
// (mirar), porque quien mueve el mouse ya está viendo la pantalla — negarle mirar sería un
// absurdo. Al revés NO, y ésa es toda la razón de haber partido la capacidad: si `screen:view`
// alcanzara para controlar, la capacidad nueva no acotaría nada y sería decoración.
//
// Se escribe como una función y no como un mapa de «caps equivalentes» a propósito. Un mapa
// invita a agregar pares simétricos sin pensar, y la asimetría es justamente el punto.
func Implica(otorgada, pedida Cap) bool {
	if otorgada == pedida {
		return true
	}
	return otorgada == CapScreen && pedida == CapScreenView
}

// Permite es la pregunta que hace el camino caliente: ¿este dispositivo tiene concedida esta
// capacidad, ahora mismo?
//
// Fail-closed por construcción (A5): un Device cero —el que sale de un scan fallido, de un test
// mal armado o de un JSON incompleto— no permite NADA. Y un dispositivo revocado tampoco, aunque
// la fila conserve sus capacidades: revocar tiene que cortar sin depender de que alguien además
// vacíe la lista.
func (d Device) Permite(c Cap) bool {
	if d.Revoked {
		return false
	}
	for _, tiene := range d.Caps {
		// LA IMPLICACIÓN VALE TAMBIÉN ACÁ, y olvidarlo fue un bug real que cazó una prueba
		// existente al partir `screen`: una máquina enrolada con `caps: ["screen"]` no tiene
		// `screen:view` en su lista, así que una comparación por igualdad la daba por incapaz de
		// algo que obviamente puede — mirar la pantalla que ya deja controlar.
		//
		// La consecuencia era silenciosa y fea: la bitácora de sesiones dejaba de mostrar las
		// pantallas de TODAS las máquinas existentes, porque ninguna declara la capacidad nueva.
		// Partir una capacidad sin propagar la implicación a la matriz del aparato le saca, sin
		// avisar, algo que la máquina siempre pudo.
		if Implica(tiene, c) {
			// Cinturón y tirantes: aunque la fila diga `screen`, un Tier B no la puede honrar.
			// Sin esto, una fila escrita por una versión anterior (o a mano) elude A4.
			return TierAdmite(d.Tier, c)
		}
	}
	return false
}

// EnLinea deriva el estado de conexión de la última señal de vida. NO hay campo guardado, y esa
// ausencia es el invariante A8.
//
// El umbral lo elige QUIEN PREGUNTA, y por eso no hay un default acá: un panel que refresca cada
// 5 s y una alerta que despierta a alguien de madrugada no pueden compartir la definición de
// "caído".
//
// SOBRE LA GUARDA `LastSeen.IsZero()`, porque es fácil malinterpretar para qué está. NO es la que
// hace que un dispositivo recién dado de alta figure caído: `time.Duration` satura en ~292 años
// (max int64 de nanosegundos), así que `ahora.Sub(cero)` da 2562047h y supera CUALQUIER umbral
// realista. Ese caso ya sale fail-closed solo, por aritmética.
//
// La guarda existe para el otro caso, que sí es alcanzable: un llamador que pasa un `ahora` CERO
// —un reloj inyectado sin inicializar en un test, una estructura de config a medio llenar—. Ahí
// `cero.Sub(cero)` es 0, entra dentro de cualquier umbral, y sin la guarda un dispositivo que
// NUNCA latió se reportaría EN LÍNEA. Está fijada por TestEnLineaConRelojCeroNoInventaVida.
func (d Device) EnLinea(ahora time.Time, umbral time.Duration) bool {
	if d.Revoked || d.LastSeen.IsZero() || umbral <= 0 {
		return false
	}
	return ahora.Sub(d.LastSeen) <= umbral
}

// NombreDeviceMax acota el nombre de una máquina. Se cuenta en RUNAS y no en bytes, igual que el
// de un servicio: `münchen-01` son diez caracteres y once bytes, y cortar por bytes parte el
// carácter al medio.
const NombreDeviceMax = 64

// NombreDeDeviceValido acota lo que puede llamarse una máquina (A64).
//
// EL NOMBRE VIAJA A LUGARES QUE NO PERDONAN: es una ETIQUETA de Prometheus, es el selector de las
// concesiones de `principals.yaml`, es la clave de la allowlist por comando, y sale en cada línea
// de log del cerebro. Un carácter de control ahí parte un log en dos; una coma se confunde con el
// separador de las columnas CSV que viven al lado (`caps`, `tags`); y una comilla rompe la
// etiqueta de Prometheus.
//
// NO SE APLICA EN EL ALTA TODAVÍA, y hay que decirlo: `ValidarAlta` sólo exige que el nombre no
// esté vacío, así que una flota vieja puede tener nombres que esta función rechazaría. Apretarlo
// también ahí es un cambio aparte —hay que mirar qué hay enrolado antes de empezar a rechazar— y
// no se hace de rebote en el slice de renombrar.
func NombreDeDeviceValido(n string) bool {
	n = strings.TrimSpace(n)
	if n == "" {
		return false
	}
	runas := 0
	for _, r := range n {
		if unicode.IsControl(r) || r == ',' || r == '"' {
			return false
		}
		runas++
	}
	return runas <= NombreDeviceMax
}

// ValidarAlta chequea lo que tiene que ser cierto ANTES de que el dispositivo exista en el
// registro. Todo lo que valida es fail-closed: ante la duda, no se da de alta.
func ValidarAlta(d Device) error {
	if strings.TrimSpace(d.Name) == "" {
		return ErrSinNombre
	}
	// A6 — sin proyecto, la fila se ve desde todos los tenants. Ya pasó con las observaciones
	// (2 filas de test contaminando 3 proyectos, medido en el cerebro real); no se repite.
	if strings.TrimSpace(d.ProjectID) == "" {
		return fmt.Errorf("%w (dispositivo %q)", ErrSinProyecto, d.Name)
	}
	if _, ok := capsPorTier[d.Tier]; !ok {
		return fmt.Errorf("%w: %q", ErrTierDesconocido, d.Tier)
	}
	// A4 — no se conceden promesas que el tier no puede cumplir.
	for _, c := range d.Caps {
		if !TierAdmite(d.Tier, c) {
			return fmt.Errorf("%w: tier %s no admite %q (admite: %s)", ErrCapFueraDeTier, d.Tier, c, capsComoTexto(CapsDelTier(d.Tier)))
		}
	}
	return nil
}

// capsComoTexto serializa capacidades a CSV canónico. Lo usan los mensajes de error y la capa de
// persistencia — una sola forma de escribirlas, para que la fila y el error digan lo mismo.
func capsComoTexto(cs []Cap) string {
	if len(cs) == 0 {
		return ""
	}
	partes := make([]string, len(cs))
	for i, c := range cs {
		partes[i] = string(c)
	}
	return strings.Join(partes, ",")
}

// CapsComoTexto es capsComoTexto para los otros paquetes (persistencia y transporte).
func CapsComoTexto(cs []Cap) string { return capsComoTexto(cs) }

// CapsDesdeTexto revierte CapsComoTexto. Tolera basura histórica en la columna DESCARTÁNDOLA en
// vez de fallar: una capacidad que este binario no conoce no se puede honrar, así que tratarla
// como ausente es la lectura fail-closed. Que una fila ilegible impidiera LISTAR la flota sería
// peor que ignorar un campo.
func CapsDesdeTexto(s string) []Cap {
	set := make(map[Cap]bool)
	for _, p := range strings.Split(s, ",") {
		switch c := Cap(strings.ToLower(strings.TrimSpace(p))); c {
		case CapMetrics, CapExec, CapScreen, CapScreenView, CapShell, CapFilesPut, CapFilesGet:
			set[c] = true
		}
	}
	return ordenar(set)
}

// ── Credencial del dispositivo ──────────────────────────────────────────────────────────────

// tokenPrefijo marca una credencial de dispositivo a simple vista, igual que `msb_` marca la de una
// persona. Sirve para leer un log y saber QUÉ se filtró; lo que impide que se filtre es el alfabeto
// del cuerpo, no esto.
const tokenPrefijo = "msbd_"

// NuevoToken genera la credencial de un dispositivo: 32 bytes de crypto/rand, con prefijo y en
// base64url.
//
// Vive en el DOMINIO y no en la capa de persistencia a propósito: así el único lugar del código
// que puede fabricar una credencial es también el único que define cómo se guarda (HashToken), y
// no hay forma de que un camino nuevo invente su propio esquema más débil.
//
// POR QUÉ NO ES HEX, Y NO ES UNA PREFERENCIA DE ESTILO. Hasta el 2026-09-13 esto devolvía
// `hex.EncodeToString(b)`: 64 caracteres hex. El redactor de salidas (internal/redact) TIENE que
// dejar pasar el hex de 40 y 64 caracteres —son los SHA-1 y SHA-256 de git, y taparlos vuelve
// ilegible cualquier salida que hable de commits—, así que la credencial era indistinguible de un
// digest PARA EL REDACTOR y salía en claro. No es hipotético: se midieron CUATRO tokens de
// dispositivo en claro en un transcripto de sesión, dos de máquinas con `exec` y `shell`.
//
// El arreglo no es enseñarle al redactor a adivinar por largo —eso es perseguir la forma N+1—: es
// que la credencial no comparta alfabeto con un digest. base64url tiene entropía ~5,4 y cae sola en
// el catch-all de entropía que ya existía. ES LA FORMA QUE EL TOKEN DE PERSONA YA TENÍA
// (`GenerateToken`, internal/mcp/principals_admin.go): la lección estaba aprendida de un lado y no
// del hermano.
//
// El prefijo NO es lo que lo protege —un cuerpo hex con prefijo sigue fugando— y hay un subtest que
// lo fija, para que nadie «simplifique» esto a pegarle `msbd_` al hex de antes.
//
// LAS CREDENCIALES YA EMITIDAS SIGUEN SIENDO HEX DE 64 y siguen siendo indistinguibles de un
// digest: el registro guarda hashes, así que cambiar el formato no las invalida ni las arregla. La
// única salida para ésas es rotarlas, y al rotarlas nacen con esta forma.
func NuevoToken() (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", fmt.Errorf("no se pudo generar la credencial del dispositivo: %w", err)
	}
	return tokenPrefijo + base64.RawURLEncoding.EncodeToString(b), nil
}

// HashToken devuelve el SHA-256 hex de una credencial. El registro guarda ESTO, nunca el token
// crudo (invariante A2), igual que principals.yaml hace con las personas.
func HashToken(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}

// MotorDePantalla dice QUÉ motor sirve la pantalla de un tier, y si Musubi tiene alguno.
//
// ────────────────────────────────────────────────────────────────────────────────────────────
// SON DOS PREGUNTAS DISTINTAS Y CONFUNDIRLAS DEJABA ABIERTA UNA MENTIRA
//
// capsPorTier responde «¿este tier SABE honrar `screen`?». Para un Android la respuesta es sí:
// tiene framebuffer, y por eso la matriz se lo concede. Esta función responde la otra mitad, que
// hasta hoy no preguntaba nadie: «¿y Musubi tiene con qué abrirla?».
//
// Mientras nadie preguntara la segunda, `musubi_fleet_screen` sobre un Tier C pasaba la
// autorización, pasaba «en línea» (la sonda le escribe last_seen), ACUÑABA la contraseña, la
// mostraba una única vez, y encolaba `musubi:pantalla` en una cola que en Tier C NO DRENA NADIE
// —el agente es de Tier A—. El comando vencía a los 15 minutos y la bitácora quedaba diciendo
// que se abrió una sesión de pantalla. Una promesa que el código hacía y no cumplía.
//
// El motor de Android es scrcpy sobre ADB, que es OTRO distinto del de RustDesk (A18 → S8b).
// Hasta que exista, la respuesta honesta es negarse.
func MotorDePantalla(t Tier) (string, bool) {
	switch t {
	case TierAgente:
		return "rustdesk", true
	case TierMovil:
		// scrcpy sobre ADB — todavía no está. Ver specs/control-de-flota/ABIERTO.md (A18).
		return "", false
	default:
		// Tier B ni siquiera llega acá: no tiene `screen` en la matriz, porque no tiene
		// framebuffer. Si aparece un tier nuevo, cae acá y se niega hasta que alguien decida.
		return "", false
	}
}
