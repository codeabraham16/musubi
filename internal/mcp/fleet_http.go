package mcp

// fleet_http.go es LA PUERTA DEL DISPOSITIVO: el endpoint por el que una máquina de la flota dice
// «sigo viva». Track «Control de flota», slice S2.
//
// ────────────────────────────────────────────────────────────────────────────────────────────
// POR QUÉ ES UNA PUERTA APARTE Y NO UN PRINCIPAL MÁS
//
// La vía cómoda sería darle a cada máquina una línea en principals.yaml y que late por /mcp como
// todo el mundo: cero código nuevo. Sería el error del track.
//
// Un agente corre en CADA máquina de la flota — la de un cliente, un portátil que viaja, un
// Windows con antivirus ajeno. Es la superficie más expuesta del sistema, y la que más
// probablemente se comprometa. Si su credencial abriera /mcp, entonces robar UNA máquina
// cualquiera entregaría musubi_recall sobre la memoria de toda la empresa: el plano de monitoreo
// se convertiría en el plano de exfiltración.
//
// Por eso las credenciales viven en DOS ALMACENES DISTINTOS:
//
//	personas      -> principals.yaml  -> autentican en /mcp
//	dispositivos  -> tabla `devices`  -> autentican acá, y sólo acá
//
// La separación es ESTRUCTURAL, no una promesa: el handler de /mcp resuelve contra
// PrincipalRegistry y no tiene forma de llegar a la tabla `devices`; este handler resuelve contra
// la tabla y no mira el registro. Ninguno de los dos puede autenticar la credencial del otro
// aunque quisiera.
//
// Las pruebas B1 y B2 existen igual, y no son ceremonia: «estructural hoy» y «estructural dentro
// de un año» son cosas distintas. Unificar los dos lookups «para simplificar» es exactamente el
// refactor que alguien va a proponer, y esas dos pruebas son las que lo van a frenar.
// ────────────────────────────────────────────────────────────────────────────────────────────

import (
	jsonpkg "encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"musubi/internal/buildid"
	"musubi/internal/fleet"
	"musubi/internal/logx"
	"musubi/internal/memory"
)

// fleetHeartbeatPath es la ruta del latido. Bajo /fleet/ para que la separación se vea en el
// mapa de rutas y no sólo en este comentario.
const fleetHeartbeatPath = "/fleet/heartbeat"

// El CONTRATO del latido —qué contesta el cerebro y qué lee el agente— vive en
// internal/fleet/protocolo.go, en UN solo tipo que usan los dos lados. Estaba duplicado acá y en
// cmd/musubi, y esa duplicación es lo que dejó `token_nuevo` y `servicios` sin receptor: encoding/
// json descarta los campos que el otro lado no declara, sin error y sin log. El porqué largo está
// allá.

// maxComandosPorLatido acota cuántos se entregan de una. Diez alcanzan para cualquier ráfaga
// real y evitan que una cola acumulada por una máquina que estuvo caída le caiga encima toda
// junta al volver.
// EL NÚMERO VIVE EN EL DOMINIO (`fleet.ComandosPorEntregaMax`) y acá sólo se usa: la derivación
// de `perdido` depende de él, así que dos definiciones se desincronizarían y volverían la cota
// incorrecta EN SILENCIO — subir el tope acá sin tocar la otra haría que un comando vivo se
// dibuje muerto. Hasta A131 (tema T10) ninguna prueba contaba lo que un latido entrega, y este
// número al doble pasaba en verde (C4-m8); lo cuenta TestUnLatidoEntregaLaTandaEnteraYNiUnComandoMas.
const maxComandosPorLatido = fleet.ComandosPorEntregaMax

// motivoRechazo es el ÚNICO texto de rechazo, y es el mismo para un token desconocido, uno
// revocado y uno con formato raro.
//
// No es pereza: distinguir «no existe» de «revocado» convierte el endpoint en un ORÁCULO. Quien
// prueba credenciales aprendería cuáles existieron alguna vez, que es justo lo que no se le
// quiere decir. El agente legítimo no necesita el detalle — para él las tres respuestas
// significan lo mismo: «dejá de latir y avisá».
const motivoRechazo = "credencial de dispositivo inválida o revocada: dejá de latir y pedí un alta nueva"

// handlerLatido devuelve el handler de POST /fleet/heartbeat.
//
// El `limiter` es el MISMO que protege /mcp, compartido a propósito: una puerta nueva sin lockout
// es un oráculo de fuerza bruta con la tabla de dispositivos entera detrás, y dos limitadores
// separados dejarían que un atacante gaste su cuota en una puerta y siga entero en la otra.
func (s *McpServer) handlerLatido(limiter *authLimiter) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			w.Header().Set("Allow", "POST")
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		// LA HORA DE LLEGADA SE TOMA ACÁ, antes de resolver el token, leer el cuerpo o escribir la
		// base (A133). El desfase del reloj de la máquina es su hora de envío menos ésta, así que
		// cualquier espera de este lado —una base ocupada, un cuerpo que tarda— se leería como un
		// reloj atrasado.
		llegada := time.Now()

		// LA CREDENCIAL SE MIRA ANTES QUE LA IP, y el orden es TODO el asunto.
		//
		// Acá había un `limiter.locked(ip)` ANTES de resolver el token, y eso convierte al
		// candado anti fuerza-bruta en una negación de servicio contra la flota legítima: basta
		// UN proceso mal configurado detrás de la misma IP —un agente con el token viejo, un
		// script olvidado— para que todas las máquinas que salen por ahí dejen de poder latir.
		// Y una máquina que no late se ve exactamente igual que una máquina caída: el cerebro
		// dispara `MaquinaCaida` sobre equipos encendidos y sanos.
		//
		// Ya pasó, con personas: dos procesos con la credencial revocada dejaron horas afuera a
		// quien tenía el token bueno en la mano desde la misma máquina. `/mcp` se arregló
		// entonces; estas tres puertas —latido, resultado y salud— se quedaron con el orden
		// viejo. La lección aprendida de un lado y no del hermano, otra vez.
		//
		// MIRAR EL TOKEN PRIMERO NO LE REGALA NADA A QUIEN PRUEBA: resolverlo es un hash y una
		// comparación, sin I/O que un atacante pueda amplificar, y una credencial que ACIERTA no
		// es un ataque por definición. El que falla sigue viendo 429 al agotar sus intentos.
		ip := clientIP(r)

		// La identidad sale del TOKEN y de ningún otro lado (invariante A1 de S1). No se lee el
		// cuerpo del request: no hay ningún campo que el dispositivo pueda mandar para decir
		// quién es. Esa ausencia es el invariante B4 — un cuerpo con `device_id` no tendría dónde
		// aterrizar aunque lo mandaran.
		token := bearerToken(r.Header.Get("Authorization"))
		// RESUELVE POR CUALQUIERA DE LOS DOS TOKENS mientras hay una rotación abierta (Ola 2).
		// El agente se entera del nuevo en la RESPUESTA de un latido, o sea después de haber
		// usado el viejo: sin solapamiento quedaría afuera entre que lo recibe y lo guarda.
		d, conElNuevo, ok, err := s.engine.DevicePorTokenConRotacion(token, time.Now())
		if err != nil {
			// Un fallo de la base NO es un rechazo de credencial: no gasta la cuota del limiter
			// (si no, una base caída bloquearía por IP a toda la flota legítima) y se responde
			// 503, que es lo que el agente debe reintentar.
			http.Error(w, "device registry unavailable", http.StatusServiceUnavailable)
			return
		}
		if !ok {
			ahora := time.Now()
			limiter.fail(ip, ahora)
			if limiter.locked(ip, ahora) {
				http.Error(w, "too many failed auth attempts", http.StatusTooManyRequests)
				return
			}
			w.Header().Set("WWW-Authenticate", "Bearer")
			escribirLatido(w, http.StatusUnauthorized, fleet.RespuestaLatido{OK: false, Motivo: motivoRechazo})
			return
		}
		limiter.reset(ip)

		// La telemetría (S4). Se lee DESPUÉS de autenticar, nunca antes: leer el cuerpo de un
		// desconocido es trabajo gratis para quien lo mande.
		// LA ROTACIÓN SE COMPLETA ACÁ, y no al emitir el token: llegar con el nuevo es la ÚNICA
		// prueba de que el agente lo guardó y lo puede usar. Emitirlo y darlo por cerrado sería
		// creerle al remitente en vez de al receptor — el mismo error que cerró A78.
		//
		// Best-effort: si falla, el viejo sigue valiendo y el próximo latido reintenta. Lo que NO
		// puede pasar es que el latido se rechace por esto.
		if conElNuevo {
			if err := s.engine.CompletarRotacion(d.ID); err != nil {
				logx.Warn("flota: no se pudo completar la rotación del token; el viejo sigue valiendo y se reintenta en el próximo latido",
					"device", d.Name, "error", err)
			} else {
				// Y el secreto se olvida: completada la rotación no tiene ninguna razón para
				// seguir existiendo en memoria.
				s.olvidarRotacion(d.ID)
				logx.Info("flota: rotación de token completada; el token anterior dejó de valer", "device", d.Name)
			}
		}
		muestraJSON, notaMuestra, notaServicios, notaProtocolo, enviadoMs := s.leerCuerpoDelLatido(r, d)

		// UNA SOLA TRANSACCIÓN PARA LAS DOS ESCRITURAS QUE SIEMPRE OCURREN: la señal de vida y
		// el paso por la cola (que vence lo viejo y marca entregado lo que se lleva). Eran dos
		// —`LatirDevice` y `TomarComandos`— y a 2000 máquinas cada 30 s eso es un fsync de más
		// 67 veces por segundo, todos los segundos. El por qué completo está en
		// internal/memory/latido.go; lo que importa acá es que el TOPE de escrituras por latido
		// es una propiedad de ESTA función, y lo fija una prueba (latido_una_tx_test.go).
		//
		// `actualizado == false` significa que la fila ya no está activa. Es una carrera real y
		// benigna: entre el DevicePorToken de arriba y este UPDATE, un admin pudo revocar. Se
		// trata igual que un token inválido —el agente tiene que dejar de latir— y NO como un
		// error del servidor. En ese caso tampoco se entrega nada de la cola, que es lo que uno
		// espera de una máquina que acaba de ser dada de baja.
		//
		// La cola es la de ESTA máquina: `d` salió de resolver el token, así que un agente no
		// puede pedir la de otro (F5). Un fallo de la cola sigue sin tumbar el latido — eso lo
		// garantiza el motor, no este handler.
		actualizado, pendientes, err := s.engine.LatirYTomarComandos(
			d.ID, time.Now(), muestraJSON, maxComandosPorLatido)
		if err != nil {
			http.Error(w, "device registry unavailable", http.StatusServiceUnavailable)
			return
		}
		if !actualizado {
			w.Header().Set("WWW-Authenticate", "Bearer")
			escribirLatido(w, http.StatusUnauthorized, fleet.RespuestaLatido{OK: false, Motivo: motivoRechazo})
			return
		}
		// EL RELOJ SE ANOTA RECIÉN ACÁ, con el latido ya aceptado (A133): una máquina que un admin
		// revocó entre la resolución del token y la transacción no puede quedar publicando su
		// desfase. Un latido sin hora BORRA la medición anterior (ver reloj.go).
		s.registrarReloj(d.ID, enviadoMs, llegada)

		resp := fleet.RespuestaLatido{OK: true, Device: d.Name, Project: d.ProjectID,
			Muestra: notaMuestra, Servicios: notaServicios, Protocolo: notaProtocolo}
		// EL TOKEN NUEVO VIAJA MIENTRAS EL AGENTE SIGA LATIENDO CON EL VIEJO, y deja de viajar en
		// cuanto late con el nuevo (ahí la rotación ya se completó unas líneas más arriba).
		//
		// Repetirlo en cada latido no es un descuido: el agente puede fallar al guardarlo —disco
		// lleno, permisos— y un token que se manda una sola vez convierte ese fallo en una
		// rotación que nadie puede completar y nadie sabe por qué. Repetido, el próximo latido lo
		// vuelve a traer; y como el viejo sigue valiendo, la máquina nunca queda afuera.
		if !conElNuevo {
			if tok, hay := s.tokenDeRotacionPendiente(d.ID); hay {
				resp.TokenNuevo = tok
			}
		}
		for _, c := range pendientes {
			resp.Comandos = append(resp.Comandos, fleet.ComandoParaElAgente{
				ID: c.ID, Argv: c.Argv, TimeoutSeg: int(c.Timeout.Seconds()),
			})
		}
		escribirLatido(w, http.StatusOK, resp)
	}
}

// leerCuerpoDelLatido extrae del cuerpo lo que la máquina reporta de SÍ MISMA: el autorreporte,
// el inventario de servicios y la telemetría. Devuelve el JSON de la muestra a guardar (vacío = no
// tocar la columna), una nota legible para el agente por cada uno de los dos bloques y la hora de
// envío que dijo el agente (0 si no la dijo o si el cuerpo no se pudo leer).
//
// NUNCA DEVUELVE ERROR, y es el invariante D7: un cuerpo roto, una muestra absurda o una
// capacidad que falta descartan la MEDICIÓN, no el LATIDO. Estar viva y saber medirse son cosas
// distintas, y un agente con el colector roto no debe desaparecer del inventario — es
// precisamente cuando más querés verlo.
func (s *McpServer) leerCuerpoDelLatido(r *http.Request, d fleet.Device) (json, notaMuestra, notaServicios, notaProtocolo string, enviadoMs int64) {
	if r.Body == nil || r.ContentLength == 0 {
		return "", "", "", notaProtocolo, 0
	}
	// D6 — el cuerpo está ACOTADO. Un agente corre en la superficie más expuesta de la flota;
	// un cuerpo sin tope es un DoS con forma de telemetría. El techo general del transporte
	// (4 MiB) es absurdamente alto para esta puerta: una muestra son ~300 bytes.
	//
	// El techo lo fija latidoMaxBytes y no MuestraMaxBytes desde que el cuerpo también lleva el
	// inventario de servicios: dejarlo en el de la muestra habría hecho que una máquina con 40
	// units mande un cuerpo sobrado y pierda TAMBIÉN su telemetría, que es la parte que sí
	// entraba. Los dos techos siguen existiendo por separado y cada uno acota lo suyo.
	crudo, err := io.ReadAll(io.LimitReader(r.Body, latidoMaxBytes+1))
	if err != nil {
		return "", "descartada: no se pudo leer el cuerpo", "", notaProtocolo, 0
	}
	if len(crudo) > latidoMaxBytes {
		return "", "descartada: cuerpo demasiado grande", "", notaProtocolo, 0
	}

	var cuerpo fleet.CuerpoLatido
	if err := jsonpkg.Unmarshal(crudo, &cuerpo); err != nil {
		return "", "descartada: JSON inválido", "", notaProtocolo, 0
	}
	// LA HORA DE ENVÍO SALE CON EL CUERPO LEÍDO, pase lo que pase después con la muestra (A133).
	// Por eso lo que sigue vive en otra función: sus salidas tempranas —sin muestra, sin la
	// capacidad `metrics`, una muestra inválida— descartan la MEDICIÓN de la máquina, no la del
	// reloj. Con la hora devuelta en cada una de ellas, olvidarla en una sola borraría el desfase
	// de esa máquina en cada latido, sin error y sin aviso.
	json, notaMuestra, notaServicios, notaProtocolo = s.aplicarCuerpoDelLatido(d, cuerpo)
	return json, notaMuestra, notaServicios, notaProtocolo, cuerpo.EnviadoMs
}

// aplicarCuerpoDelLatido guarda lo que el cuerpo ya leído trae: el autorreporte, el contrato, el
// inventario de servicios y la telemetría. Devuelve lo mismo que leerCuerpoDelLatido salvo la
// hora de envío, y rige el mismo invariante D7: nada de acá tira el latido.
func (s *McpServer) aplicarCuerpoDelLatido(d fleet.Device, cuerpo fleet.CuerpoLatido) (json, notaMuestra, notaServicios, notaProtocolo string) {
	// EL AUTORREPORTE VA ANTES DEL CORTE POR «no vino muestra», y el orden es el invariante.
	//
	// Se escribió al revés la primera vez y las pruebas lo agarraron: un agente en un OS sin
	// colector manda `{"version":"..."}` SIN muestra, salía por el return de abajo y nunca se
	// identificaba. Justo la máquina de la que menos se sabe era la que se quedaba anónima.
	//
	// Tampoco depende de `metrics`: qué build corre una máquina y por dónde se la alcanza es
	// INVENTARIO, no telemetría. Best-effort — si falla, el latido sigue valiendo.
	//
	// Y NO SE REESCRIBE SI DICE LO MISMO QUE YA ESTÁ GUARDADO. El agente manda su versión en
	// TODOS los latidos, así que este UPDATE ocurría 67 veces por segundo en una flota de 2000
	// máquinas para no cambiar NADA: la versión de un agente cambia cuando alguien lo actualiza,
	// o sea nunca, y la dirección cuando se muda de red. Un UPDATE que reasigna una fila a sí
	// misma cuesta exactamente lo mismo que uno que la cambia —página sucia, frame de WAL y
	// fsync— y no hay nada del otro lado que lo compense.
	//
	// LA COMPARACIÓN ES CONTRA `d`, que es la fila que se leyó al resolver el token unas líneas
	// más arriba: no cuesta ni una lectura de más. Se compara YA RECORTADO Y SIN ESPACIOS, que es
	// la forma exacta en la que ActualizarAutoreporte lo iba a guardar; comparar el crudo haría
	// que un agente que manda su versión con un espacio al final reescriba en cada latido.
	//
	// El sesgo del error es el seguro: si la comparación se equivoca, escribe de más (una
	// escritura idéntica, inofensiva), nunca de menos.
	//
	// LA VERSIÓN SE RECORTA EN EL DOMINIO, Y CON MARCA. Un recorte mudo le sacaba el `-sucio` a un
	// build sucio largo y lo dejaba guardado como uno limpio, que la serie del build igualaba con
	// el cerebro (A138). El porqué completo está en `fleet.VersionReportada`.
	version := fleet.VersionReportada(cuerpo.Version)
	direccion := strings.TrimSpace(recortar(cuerpo.Direccion, 128))
	if (version != "" && version != d.AgentVer) || (direccion != "" && direccion != d.Address) {
		_ = s.engine.ActualizarAutoreporte(d.ID, version, direccion)
	}
	// EL CONTRATO, QUE NO ES LA VERSIÓN. Dos builds distintos pueden hablar el mismo capver —ése
	// es el punto de tener una banda— así que se compara aparte y se guarda aparte.
	//
	// Mismo criterio de escritura que el autorreporte: sólo si cambió. El capver de una máquina
	// cambia cuando alguien la actualiza a un build con otro contrato, o sea casi nunca, y un
	// UPDATE por latido en una flota de 2000 máquinas es el fsync que la Ola 0 sacó del camino
	// caliente.
	if cuerpo.Capver != d.Capver {
		_ = s.engine.ActualizarCapver(d.ID, cuerpo.Capver)
	}
	// QUIÉN ESTÁ LATIENDO. El UPDATE se saltea solo cuando el emisor no cambió (lo hace el `WHERE`
	// de `ActualizarEmisor`), así que en el camino caliente esto es una comparación de strings y
	// nada más — la escritura pasa una vez por arranque de agente.
	//
	// Se compara acá ADEMÁS del `WHERE` por el mismo criterio que el autorreporte y el capver: la
	// enorme mayoría de los latidos no cambian nada, y un Exec por latido en una flota de 2000
	// máquinas es el fsync que la Ola 0 sacó del camino caliente.
	if emisor := strings.TrimSpace(recortar(cuerpo.Emisor, 64)); emisor != "" && emisor != d.Emisor {
		_ = s.engine.ActualizarEmisor(d.ID, emisor, time.Now())
	}
	// Y SE LE CONTESTA, aunque el latido se acepte igual. Rechazarlo haría desaparecer a la
	// máquina de la flota, y desaparecer se lee igual que «apagada»: el problema quedaría
	// invisible justo para quien puede arreglarlo. Queda viva y con su problema escrito, que es
	// la misma regla que ya gobierna las notas de `muestra` y `servicios`.
	if !buildid.EnLaBanda(cuerpo.Capver) {
		if cuerpo.Capver == 0 {
			notaProtocolo = fmt.Sprintf("este agente no declara capver; el cerebro habla %d..%d — actualizá musubi en esta máquina",
				buildid.CapverMin, buildid.Capver)
		} else {
			notaProtocolo = fmt.Sprintf("capver %d fuera de la banda del cerebro (%d..%d)",
				cuerpo.Capver, buildid.CapverMin, buildid.Capver)
		}
	}
	// Mismo criterio para el id de RustDesk, que también viene en cada latido de una máquina con
	// escritorio remoto. Saltearlo cuando no cambió no pierde nada: el UPDATE de
	// GuardarRustdeskID anota el «previo» sólo cuando el valor es DISTINTO, así que un reporte
	// idéntico ya no cambiaba ninguna de las tres columnas.
	//
	// El 32 es el mismo recorte que aplica el motor. Si divergiera, el peor caso es volver a
	// escribir un valor que ya estaba — nunca saltear un cambio real.
	if rid := strings.TrimSpace(recortar(cuerpo.RustdeskID, 32)); rid != "" && rid != d.RustdeskID {
		_ = s.engine.GuardarRustdeskID(d.ID, cuerpo.RustdeskID)
	}
	// LA CAPACIDAD DE PREGUNTAR (A57), y el nil se saltea a propósito.
	//
	// Un agente VIEJO no manda el campo. Escribir `false` en ese caso sería afirmar «esta máquina
	// midió y no puede» cuando la verdad es «esta máquina no opinó» — y como `puede_preguntar`
	// endurece un `pide` a `prohibido`, esa afirmación cerraría el acceso por pantalla a una
	// máquina que quizás sí puede, sin que nada lo dijera. El puntero es lo que hace posible la
	// distinción; sin él, una flota con agentes mezclados se rompe callada.
	//
	// El `false` explícito SÍ se escribe: una máquina que perdió su escritorio tiene que dejar de
	// declarar que puede.
	if cuerpo.PuedePreguntar != nil {
		// TAMPOCO SE REESCRIBE SI NO CAMBIÓ, por lo mismo que el autorreporte: el campo viene en
		// todos los latidos y su valor se mueve cuando alguien instala o saca un escritorio, o
		// sea casi nunca. La distinción que importa —«no opinó» contra «opinó que no»— la sigue
		// haciendo el `nil` de arriba, que es la guarda de A57 y no se toca: acá adentro ya hay
		// una opinión, y lo único que se decide es si hace falta guardarla.
		//
		// El aviso queda AFUERA de esta guarda a propósito. No es una escritura de la base, es
		// una decisión sobre qué se le dice a quien mira los logs, y ya tiene su propio
		// «una vez por máquina» (avisarUnaVez). Meterlo adentro haría que el aviso dependa de si
		// la columna ya estaba en ese valor, que es una relación que nadie querría explicar.
		if *cuerpo.PuedePreguntar != d.PuedePreguntar {
			_ = s.engine.FijarCapacidadDePreguntar(d.ID, *cuerpo.PuedePreguntar)
		}
		// EL MOTIVO SE GUARDA (A99), y antes sólo se logueaba. Se escribe cuando VIENE, y no se
		// borra cuando no viene: un agente que dejó de mandarlo —o uno viejo— no es evidencia de
		// que el motivo desapareció. Lo que lo invalida es que la máquina pase a poder preguntar,
		// y eso se maneja abajo.
		if cuerpo.MotivoNoPreguntar != "" && cuerpo.MotivoNoPreguntar != d.MotivoNoPreguntar {
			_ = s.engine.FijarMotivoNoPreguntar(d.ID, recortar(cuerpo.MotivoNoPreguntar, fleet.AvisoTextoMax))
		}
		if *cuerpo.PuedePreguntar && d.MotivoNoPreguntar != "" {
			// Ya puede: el motivo viejo pasó a ser falso y dejarlo puesto sería peor que no
			// tenerlo — alguien leería «corre como servicio» sobre una máquina que ya no.
			_ = s.engine.FijarMotivoNoPreguntar(d.ID, "")
		}
		if !*cuerpo.PuedePreguntar && cuerpo.MotivoNoPreguntar != "" {
			// UNA VEZ POR MÁQUINA Y NO POR LATIDO. Es un ESTADO —el agente corre como servicio,
			// falta zenity— que dura hasta que alguien cambie algo, y un aviso cada 30 s deja de
			// leerse, que es lo mismo que no avisar.
			s.avisarUnaVez("no_puede_preguntar\x00"+d.ID, func() {
				logx.Info("flota: esta máquina no puede pedirle permiso a nadie; un `pide` se le "+
					"endurece a `prohibido`",
					"device", d.Name, "motivo", recortar(cuerpo.MotivoNoPreguntar, fleet.AvisoTextoMax))
			})
		} else if *cuerpo.PuedePreguntar {
			s.avisosDados.Delete("no_puede_preguntar\x00" + d.ID)
		}
	}
	// DE DÓNDE SALIÓ LA CREDENCIAL (A102). Fuera del `if` de `puede_preguntar` porque son hechos
	// independientes: un agente puede reportar uno y no el otro, y anidarlos haría que perder uno
	// pierda el otro.
	//
	// SÓLO SE ESCRIBE SI CAMBIÓ, igual que el resto del latido: son 30 s por máquina y esto cambia
	// cuando alguien reinstala, o sea casi nunca. Y un valor DESCONOCIDO no se guarda: el setter lo
	// rechaza, y acá se avisa una vez para que un agente que manda basura no pase inadvertido.
	// EL FALLO DEL ENUMERADOR SE GUARDA SIEMPRE, INCLUIDO EL VACÍO.
	//
	// Un `if != ""` acá dejaría el motivo viejo puesto cuando una máquina SE ARREGLA, y su alerta
	// no se apagaría nunca — que es la misma trampa que documenta `FijarServiciosOmitidos`: un
	// valor que sólo se escribe cuando hay problema no puede decir que el problema se fue.
	//
	// Se escribe sólo cuando CAMBIA para no pegarle a la fila en cada latido: son 2.880 UPDATE por
	// día por máquina, y el valor cambia una vez por semana en el peor caso.
	//
	// NO devuelve error hacia arriba: vale el mismo invariante D7 que el resto del latido. Que no
	// se pueda anotar por qué una máquina no enumera no puede tirar el latido de una máquina viva.
	if cuerpo.ServiciosError != d.ServiciosError {
		if err := s.engine.FijarServiciosError(d.ID, cuerpo.ServiciosError); err != nil {
			logx.Warn("flota: no se pudo anotar por qué esta máquina no enumera sus servicios",
				"device", d.Name, "error", err)
		} else if cuerpo.ServiciosError != "" {
			// UNA VEZ POR MÁQUINA Y POR MOTIVO: es un ESTADO que dura hasta que alguien entre a
			// arreglarlo, y un aviso por latido son 2.880 líneas por día — así se entierra la que
			// importa. La clave lleva el motivo para que un fallo DISTINTO sí vuelva a avisar.
			s.avisarUnaVez("servicios_error\x00"+d.ID+"\x00"+cuerpo.ServiciosError, func() {
				logx.Warn("flota: esta máquina NO PUEDE ENUMERAR sus servicios, así que su inventario dejó de viajar",
					"device", d.Name, "motivo", recortar(cuerpo.ServiciosError, 200),
					"nota", "el inventario se manda COMPLETO o no se manda, así que el cerebro no poda —lo que "+
						"tiene guardado no se pierde—, pero envejece: a los 30 min salta `ServicioSinNoticias` "+
						"por CADA servicio conocido. La que nombra la causa es `MaquinaNoPuedeEnumerar`")
			})
		}
	}
	if cuerpo.TokenFuente != "" && cuerpo.TokenFuente != d.TokenFuente {
		if err := s.engine.FijarFuenteDeCredencial(d.ID, cuerpo.TokenFuente); err != nil {
			s.avisarUnaVez("token_fuente_rara\x00"+d.ID, func() {
				logx.Warn("flota: el agente reportó una fuente de credencial que no se entiende; no se guarda",
					"device", d.Name, "recibido", recortar(cuerpo.TokenFuente, 40), "error", err)
			})
		} else if cuerpo.TokenFuente == fleet.CredencialDeVariable {
			// UNA VEZ POR MÁQUINA. Es un ESTADO —dura hasta que alguien cambie el lanzador— y un
			// aviso por latido son 2.880 líneas por día, que es cómo se entierra la que importa.
			s.avisarUnaVez("token_no_rotable\x00"+d.ID, func() {
				logx.Warn("flota: esta máquina recibió su token por VARIABLE, así que una rotación no se puede completar",
					"device", d.Name,
					"nota", "un proceso no puede reescribir su propio entorno; el lanzador tiene que pasar "+
						"MUSUBI_DEVICE_TOKEN_FILE con la RUTA del archivo. Ver A102")
			})
		}
	}
	// EL INVENTARIO DE SERVICIOS VA ANTES DEL CORTE POR «no vino muestra», por el mismo motivo
	// que el autorreporte: una máquina en un OS sin colector puede saber perfectamente qué corre
	// adentro suyo, y salir por el `return` de abajo la dejaría sin inventario para siempre.
	notaServicios = s.guardarServiciosDelLatido(d, cuerpo.Servicios, cuerpo.ServiciosOmitidos)

	if len(cuerpo.Muestra) == 0 || string(cuerpo.Muestra) == "null" {
		return "", "", notaServicios, notaProtocolo
	}
	// EL TECHO DE LA MUESTRA ES SUYO Y SE MIDE SOBRE EL JSON CRUDO. Medirlo después de
	// deserializar no serviría de nada: los campos que la struct no conoce se pierden en el
	// camino, así que un cuerpo con 4 MiB de basura adentro de `muestra` volvería a pesar 300
	// bytes justo antes de que alguien lo mire.
	if len(cuerpo.Muestra) > fleet.MuestraMaxBytes {
		return "", "descartada: cuerpo demasiado grande", notaServicios, notaProtocolo
	}

	// D8 — LA CAPACIDAD NO ES DECORATIVA. Una máquina a la que no se le concedió `metrics`
	// late (sigue viva) pero su medición se descarta. Sin esto, conceder capacidades sería un
	// gesto sin efecto y el inventario diría una cosa mientras la base guarda otra.
	if !d.Permite(fleet.CapMetrics) {
		return "", "descartada: esta máquina no tiene concedida la capacidad `metrics`", notaServicios, notaProtocolo
	}

	var m fleet.Muestra
	if err := jsonpkg.Unmarshal(cuerpo.Muestra, &m); err != nil {
		return "", "descartada: JSON inválido", notaServicios, notaProtocolo
	}
	// El agente es un cliente y su muestra es entrada NO CONFIABLE, aunque su credencial sea
	// válida: una máquina comprometida puede reportar 900 % de CPU para ensuciar un panel o
	// disparar alertas. No se corrige el valor —eso escondería el problema—, se rechaza entera.
	if err := m.Valida(); err != nil {
		return "", "descartada: " + err.Error(), notaServicios, notaProtocolo
	}
	texto, err := m.Serializar()
	if err != nil {
		return "", "descartada: no se pudo serializar", notaServicios, notaProtocolo
	}
	return texto, "guardada", notaServicios, notaProtocolo
}

// latidoMaxBytes es el techo del CUERPO ENTERO del latido.
//
// Es la muestra (~300 B) más el inventario: fleet.ServiciosPorLatido entradas de a lo sumo
// fleet.SaludMaxBytes cada una, más el sobre. Sigue siendo ridículamente chico comparado con el
// techo general del transporte (4 MiB), que es justamente el punto: esta puerta la abre la
// superficie más expuesta de la flota. Con 96 servicios por latido son 208.896 B (~204 KiB).
const latidoMaxBytes = fleet.MuestraMaxBytes + fleet.ServiciosPorLatido*fleet.SaludMaxBytes + (8 << 10)

// guardarServiciosDelLatido registra QUÉ CORRE adentro de la máquina (S12). Devuelve la NOTA que
// va de vuelta al agente.
//
// NUNCA DEVUELVE ERROR, y es el mismo invariante D7 que gobierna la muestra: un bloque de
// servicios roto, demasiado largo o sin la capacidad concedida descarta EL INVENTARIO, no el
// LATIDO. Estar viva y saber enumerarse son cosas distintas — y una máquina que no puede
// enumerar sus units es precisamente cuando más querés verla en la lista.
//
// PERO NO SE DESCARTA EN SILENCIO, y por eso hay nota. Un bloque que desaparece sin decir nada se
// ve, DESDE LA MÁQUINA, idéntico a uno que nunca se mandó; y quien puede arreglarlo —el que
// administra ESA máquina— es justamente el que no lee los logs del cerebro. Es la misma decisión
// que ya toma la nota de la muestra, por el mismo motivo.
//
// La asimetría con la muestra: si el bloque se pasa del techo se descarta ENTERO en vez de
// truncarse. Un inventario a medias haría que la poda por ausencia diera de baja los servicios
// que quedaron afuera del corte, que es peor que no actualizar nada.
func (s *McpServer) guardarServiciosDelLatido(d fleet.Device, reportes []fleet.ReporteServicio, omitidos int) string {
	// AUSENTE Y VACÍO NO SON LO MISMO, y toda A78 vive en esa distinción.
	//
	// `nil` es «el bloque no vino»: el latido de siempre, sin novedad de inventario. No hay nada
	// que hacer y no hay nada que decir.
	//
	// Una lista NO nil y de largo cero es lo contrario de un silencio: la máquina mandó el bloque
	// para decir que no corre nada. El agente manda el inventario COMPLETO o no lo manda —si una
	// fuente falla, aborta el lote a propósito y no manda el campo—, así que un `[]` que llega
	// acá enumeró bien y no encontró nada. Es un hecho, y se guarda como tal.
	//
	// En la práctica «cero servicios» en una máquina real no existe: ni systemd ni el SCM tienen
	// cero. Así que esto casi siempre significa que el enumerador se rompió sin dar error — y por
	// eso mismo tiene que PODAR: el inventario viejo queda revocado, la máquina cae en
	// `MaquinaSinInventario` a los 15 minutos, y alguien mira. La alternativa era la de antes:
	// un panel con servicios fantasma que nadie desmiente nunca.
	if reportes == nil {
		return ""
	}
	if len(reportes) > fleet.ServiciosPorLatido {
		return fmt.Sprintf("descartados: %d servicios superan el techo de %d por latido. Reportá menos servicios por vez.",
			len(reportes), fleet.ServiciosPorLatido)
	}
	// D8 — la capacidad no es decorativa, y se reusa `metrics` a propósito: qué corre en una
	// máquina es telemetría del host, del mismo peso que su uso de CPU. Inventar una Cap nueva
	// obligaría a tocar la matriz por tier, la lista de capsQuePuede —cuyo orden dibuja la
	// columna «admite / puedo» del panel— y seis bucles exhaustivos en tres paquetes.
	if !d.Permite(fleet.CapMetrics) {
		return "descartados: esta máquina no tiene concedida la capacidad `metrics`"
	}

	// SE REGISTRA EL RECORTE ANTES QUE NADA, y con el 0 incluido. Es lo que permite preguntarle a
	// la flota entera «¿quién tiene el inventario incompleto?» en vez de descubrirlo contando en
	// una máquina, de casualidad, que es como se encontró (A116). Si falla, se sigue: perder el
	// inventario porque no se pudo anotar su metadato sería cambiar un dato incompleto por ninguno.
	if err := s.engine.FijarServiciosOmitidos(d.ID, omitidos); err != nil {
		logx.Warn("no se pudo registrar el recorte del inventario", "device", d.ID, "err", err)
	}

	ahora := time.Now()
	nuevos, actualizados := 0, 0
	if len(reportes) > 0 {
		var err error
		nuevos, actualizados, err = s.engine.ReportarServicios(d.ID, ahora, reportes)
		if err != nil {
			return "descartados: el registro no pudo guardarlos"
		}
	}
	// La poda por AUSENCIA: lo que la máquina dejó de reportar se da de baja. `vivos` sale de lo
	// que vino en ESTE latido, ya recortado igual que al guardarlo, para que los nombres coincidan
	// con las filas que se acaban de escribir. Una lista vacía no poda nada (lo garantiza el
	// almacén), así que un bloque entero de reportes inválidos no vacía el inventario.
	//
	// Y LO QUE SE DECLARÓ A MANO NO SE PODA, lo garantiza también el almacén (`declared = 0` en el
	// UPDATE). Es la guarda sin la cual esta línea era una mina con temporizador: la tool de
	// declarar existe para lo que NINGÚN enumerador ve —un Tier B que no enumera, un bot, un
	// puente—, así que el día que el agente aprenda a enumerar sus units, este latido habría
	// borrado de un saque todo lo declarado en toda la flota, y sin vuelta atrás visible.
	vivos := make([]string, 0, len(reportes))
	for _, r := range reportes {
		if r = fleet.RecortarReporte(r); fleet.NombreDeServicioValido(r.Nombre) {
			vivos = append(vivos, r.Nombre)
		}
	}
	// LA AUTORIZACIÓN PARA VACIAR SE GANA ACÁ Y EN NINGÚN OTRO LADO: sólo cuando la lista llegó
	// vacía DE ORIGEN. Un lote que traía reportes y se quedó sin ninguno válido al filtrarlo no
	// es una máquina diciendo «no corre nada»: es un lote roto, y ésos no podan —que es la guarda
	// que existía desde antes y sigue entera.
	vacioAfirma := len(reportes) == 0

	// UNA LISTA RECORTADA NO AUTORIZA A PODAR, Y ES LA MITAD QUE IMPORTA DE A116.
	//
	// La poda se apoya en una afirmación: «lo que no vino, ya no corre». Con un techo de por
	// medio esa afirmación es FALSA — lo que no vino puede ser simplemente lo que no entró—, y el
	// resultado no es una ceguera sino un registro equivocado: el cerebro anota `revoked = 1`
	// sobre servicios que están corriendo. Medido en `davantis-1`, que reporta exactamente 64:
	// 26 de clase `docker` y 87 de Windows dados de baja por la rotación del recorte, entre ellos
	// los 11 contenedores de `altura-erp`.
	//
	// No se puede podar «sólo los que sí vinieron»: el cerebro no sabe CUÁLES son los omitidos,
	// sólo cuántos. Así que la única respuesta correcta es no podar. Lo que llegó SÍ se guarda
	// —esa parte es verdad y sirve—; lo que se suspende es la única operación que afirma algo
	// sobre lo que NO llegó.
	//
	// Es la misma regla que ya está escrita en `cmd/musubi/servicios.go` para una fuente rota
	// («el inventario se manda COMPLETO o NO SE MANDA»), aplicada al hermano que se había
	// quedado afuera. Acá no se puede no mandar —el techo es permanente y esa máquina no
	// reportaría nunca—, así que la lista viaja anotada y lo que se apaga es la poda.
	if omitidos > 0 {
		return fmt.Sprintf("guardados: %d nuevo(s), %d actualizado(s). PODA SUSPENDIDA: la máquina reportó %d servicio(s) y omitió %d por el techo del latido, así que «lo que no vino» no significa «ya no corre». Subí el techo o filtrá lo que no vale enumerar; mientras tanto el inventario de esta máquina está INCOMPLETO y lo dice `musubi_fleet_device_services_omitted`.",
			nuevos, actualizados, len(reportes), omitidos)
	}

	podados, _ := s.engine.PodarServiciosAusentes(d.ID, vivos, vacioAfirma)
	if vacioAfirma {
		return fmt.Sprintf("inventario VACÍO reportado: %d servicio(s) dado(s) de baja. La máquina dice que no corre nada; en un sistema real eso casi siempre es un enumerador roto.", podados)
	}
	return fmt.Sprintf("guardados: %d nuevo(s), %d actualizado(s), %d dado(s) de baja por ausencia",
		nuevos, actualizados, podados)
}

func escribirLatido(w http.ResponseWriter, code int, resp fleet.RespuestaLatido) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	_ = jsonpkg.NewEncoder(w).Encode(resp)
}

// recortar acota un texto que viene del device. El cuerpo ya está acotado en bytes, pero una
// `direccion` de 4 KiB seguiría ensuciando el inventario y los registros: un campo que se muestra
// en una tabla tiene que tener un tamaño de tabla.
//
// EL RECORTE ES MUDO, así que sirve sólo para un campo cuyo final no decide nada. La versión del
// agente no pasa por acá: lleva `-sucio` al final, y cortarlo callado dejaba un build sucio guardado
// como uno limpio (A138). Va por `fleet.VersionReportada`, que marca el recorte.
func recortar(s string, max int) string {
	if len(s) <= max {
		return s
	}
	return s[:max]
}

// fleetResultPath es la ruta por la que el agente reporta cómo salió un comando.
const fleetResultPath = "/fleet/result"

// cuerpoResultado es lo que manda el agente al terminar. NO trae identidad, igual que el latido:
// el `command_id` se verifica CONTRA la máquina del token, así que nombrar un comando ajeno no
// alcanza para escribirlo (F3).
// Es un ALIAS del tipo del contrato (internal/fleet/protocolo.go) y no una copia: era idéntico
// byte a byte al del agente, y el porqué de que eso sea peligroso está allá.
type cuerpoResultado = fleet.ResultadoDeComando

// resultadoMaxBytes acota el cuerpo del reporte: dos salidas de 64 KiB más el sobre.
const resultadoMaxBytes = 2*fleet.SalidaMaxBytes + (8 << 10)

// handlerResultado recibe el resultado de un comando.
//
// Misma puerta y mismo almacén de credenciales que el latido: es el agente el que reporta, y su
// token no abre /mcp. La guarda que importa está una capa abajo, en GuardarResultado: el comando
// tiene que ser de ESTA máquina.
func (s *McpServer) handlerResultado(limiter *authLimiter) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			w.Header().Set("Allow", "POST")
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		// LA CREDENCIAL SE MIRA ANTES QUE LA IP, y el orden es TODO el asunto.
		//
		// Acá había un `limiter.locked(ip)` ANTES de resolver el token, y eso convierte al
		// candado anti fuerza-bruta en una negación de servicio contra la flota legítima: basta
		// UN proceso mal configurado detrás de la misma IP —un agente con el token viejo, un
		// script olvidado— para que todas las máquinas que salen por ahí dejen de poder latir.
		// Y una máquina que no late se ve exactamente igual que una máquina caída: el cerebro
		// dispara `MaquinaCaida` sobre equipos encendidos y sanos.
		//
		// Ya pasó, con personas: dos procesos con la credencial revocada dejaron horas afuera a
		// quien tenía el token bueno en la mano desde la misma máquina. `/mcp` se arregló
		// entonces; estas tres puertas —latido, resultado y salud— se quedaron con el orden
		// viejo. La lección aprendida de un lado y no del hermano, otra vez.
		//
		// MIRAR EL TOKEN PRIMERO NO LE REGALA NADA A QUIEN PRUEBA: resolverlo es un hash y una
		// comparación, sin I/O que un atacante pueda amplificar, y una credencial que ACIERTA no
		// es un ataque por definición. El que falla sigue viendo 429 al agotar sus intentos.
		ip := clientIP(r)
		d, ok, err := s.engine.DevicePorToken(bearerToken(r.Header.Get("Authorization")))
		if err != nil {
			http.Error(w, "device registry unavailable", http.StatusServiceUnavailable)
			return
		}
		if !ok {
			ahora := time.Now()
			limiter.fail(ip, ahora)
			if limiter.locked(ip, ahora) {
				http.Error(w, "too many failed auth attempts", http.StatusTooManyRequests)
				return
			}
			w.Header().Set("WWW-Authenticate", "Bearer")
			escribirLatido(w, http.StatusUnauthorized, fleet.RespuestaLatido{OK: false, Motivo: motivoRechazo})
			return
		}
		limiter.reset(ip)

		crudo, err := io.ReadAll(io.LimitReader(r.Body, resultadoMaxBytes+1))
		if err != nil || len(crudo) > resultadoMaxBytes {
			http.Error(w, "cuerpo demasiado grande", http.StatusRequestEntityTooLarge)
			return
		}
		var cuerpo cuerpoResultado
		if err := jsonpkg.Unmarshal(crudo, &cuerpo); err != nil {
			http.Error(w, "cuerpo inválido", http.StatusBadRequest)
			return
		}

		// Si el comando era una operación de PANTALLA, su resultado también cierra el estado de
		// la sesión. Sin esto la sesión queda en `solicitada` para siempre y la bitácora no
		// distingue «se aplicó» de «la máquina no pudo» — que es justo lo que se va a mirar
		// cuando alguien diga «no me deja entrar».
		s.marcarSesionSiEsDePantalla(d.ID, cuerpo)
		// Y si era un PEDIDO DE PERMISO, su respuesta saca la sesión de `esperando_permiso`.
		s.registrarRespuestaDePermiso(d.ID, cuerpo)

		// F3 — la guarda: el comando tiene que pertenecer a la máquina del TOKEN. Un rechazo acá
		// es un intento de escribir en la bitácora de otro, así que gasta cuota del limiter.
		if err := s.engine.GuardarResultado(d.ID, cuerpo.ComandoID, cuerpo.ExitCode,
			cuerpo.Stdout, cuerpo.Stderr, cuerpo.Error, time.Now()); err != nil {
			limiter.fail(ip, time.Now())
			escribirLatido(w, http.StatusForbidden, fleet.RespuestaLatido{OK: false, Motivo: "ese comando no es de esta máquina"})
			return
		}
		escribirLatido(w, http.StatusOK, fleet.RespuestaLatido{OK: true, Device: d.Name})
	}
}

// marcarSesionSiEsDePantalla cierra el estado de una sesión cuando el resultado que llega
// corresponde a una operación `musubi:pantalla`.
//
// El id de la sesión sale del ARGV DEL COMANDO GUARDADO, no del cuerpo que mandó el agente: si
// saliera del cuerpo, una máquina podría marcar como activa la sesión de otra. Es la misma
// disciplina que el resto del track — el dato de autoridad se lee de donde ya está verificado.
//
// Best-effort y silenciosa: el resultado del comando se guarda igual aunque esto falle. La
// bitácora de comandos es la fuente; ésta es la vista cómoda.
func (s *McpServer) marcarSesionSiEsDePantalla(deviceID string, cuerpo cuerpoResultado) {
	cmd, existe, err := s.engine.ComandoPorID(cuerpo.ComandoID)
	if err != nil || !existe || cmd.DeviceID != deviceID || !EsComandoDePantalla(cmd.Argv) || len(cmd.Argv) < 2 {
		return
	}
	estado, motivo := fleet.SesionActiva, ""
	if cuerpo.Error != "" || (cuerpo.ExitCode != nil && *cuerpo.ExitCode != 0) {
		estado, motivo = fleet.SesionFallida, cuerpo.Error
	}
	_ = s.engine.MarcarSesion(deviceID, cmd.Argv[1], estado, motivo, time.Now())
}

// registrarRespuestaDePermiso recoge lo que contestó el usuario de la máquina (A57).
//
// ════════════════════════════════════════════════════════════════════════════════════════════
// LA SESIÓN SALE DEL COMANDO, NO DEL CUERPO
//
// El agente contesta con el `command_id`, y de ahí se saca la sesión. Es la misma garantía que
// usa el resultado de pantalla: sin ella, un agente podría nombrar la sesión de OTRA máquina y
// contestarle «concedida» a una pregunta que se le hizo a otra persona. La comprobación final
// —que la sesión sea de este device— vive una capa más abajo, en ResponderConsentimiento.
//
// UNA RESPUESTA QUE NO SE ENTIENDE NO SE DEGRADA A «NEGADA» EN SILENCIO. Parece seguro y esconde
// que hay un agente hablando un protocolo que este cerebro no conoce; se registra `no_se_pudo`,
// que es la categoría honesta —la máquina no pudo darnos una respuesta— y deja rastro.
func (s *McpServer) registrarRespuestaDePermiso(deviceID string, cuerpo cuerpoResultado) {
	cmd, existe, err := s.engine.ComandoPorID(cuerpo.ComandoID)
	if err != nil || !existe || cmd.DeviceID != deviceID || len(cmd.Argv) < 2 ||
		cmd.Argv[0] != comandoPreguntar {
		return
	}
	r := fleet.RespuestaNoSePudo
	if cuerpo.Error == "" {
		if v, ok := strings.CutPrefix(strings.TrimSpace(cuerpo.Stdout), prefijoRespuestaPermiso); ok {
			if cand := fleet.RespuestaAviso(strings.TrimSpace(v)); cand.Valida() {
				r = cand
			}
		}
	}
	// LA MISMA PREGUNTA SIRVE A LOS DOS CAMINOS, y por eso se prueban los dos con el mismo id.
	//
	// El agente no sabe —ni tiene por qué— si la sesión que se le nombró es de pantalla o de
	// shell: recibe `musubi:preguntar <id> <texto>` y contesta. Acá se busca en las dos tablas.
	// Un segundo comando `musubi:preguntar-shell` habría sido un contrato nuevo en el cable, y
	// los contratos escritos dos veces son justo lo que este track viene arreglando todo el día.
	//
	// EL ORDEN NO IMPORTA para la corrección: los ids son UUID y una sesión existe en una sola
	// tabla. Si la primera dice «ajena», puede ser que sea de la otra, así que se sigue.
	err = s.engine.ResponderConsentimiento(deviceID, cmd.Argv[1], r, time.Now())
	if err != nil {
		if e2 := s.engine.ResponderConsentimientoDeShell(deviceID, cmd.Argv[1], r, time.Now()); e2 == nil {
			return
		}
	}
	if err != nil {
		// Y la tercera tabla: un archivo que espera permiso (archivos.go). Con el sí, encola.
		if e3 := s.responderConsentimientoDeArchivo(deviceID, cmd.Argv[1], r, time.Now()); e3 == nil {
			return
		} else if !errors.Is(e3, memory.ErrArchivoAjeno) {
			logx.Warn("flota: el permiso de un archivo se registró pero no se pudo seguir", "device_id", deviceID, "error", e3)
			return
		}
	}
	if err != nil {
		// Incluye la sesión ajena, la inexistente y la YA CONTESTADA: las tres dan el mismo error
		// una capa más abajo, a propósito. Acá se logea porque un agente que insiste en contestar
		// sesiones que no son suyas es una señal, no un detalle.
		logx.Warn("flota: se descartó una respuesta de permiso", "device_id", deviceID,
			"comando", cuerpo.ComandoID, "error", err)
	}
}

// prefijoRespuestaPermiso sale del CONTRATO, no de un literal repetido acá: el agente y el cerebro
// tenían el mismo valor declarado dos veces, y el porqué de por qué eso era grave —y asimétrico—
// está en internal/fleet/protocolo.go.
const prefijoRespuestaPermiso = fleet.PrefijoRespuestaPermiso

// ── La puerta del RENDIMIENTO: salud para lo que ninguna máquina enumera (fase 4) ────────────

// fleetSaludPath es la ruta por la que un colector le pone salud a un servicio DECLARADO.
const fleetSaludPath = "/fleet/service-health"

// cuerpoSalud es lo que manda un colector. NO trae identidad, igual que el latido y el resultado:
// la máquina sale del TOKEN. Que no tenga POR DÓNDE pasarla es la garantía, no la disciplina.
type cuerpoSalud struct {
	Servicios []fleet.ReporteServicio `json:"servicios"`
}

// saludMaxBytes acota el cuerpo. Es chico a propósito: por acá entra un puñado de servicios
// DECLARADOS, no un inventario de 54 units como el del latido.
const saludMaxBytes = 64 << 10

// respuestaSalud es lo que contesta la puerta. Los `desconocidos` viajan porque el error más
// probable de este camino es apuntar a un nombre que nadie declaró —un typo, un servicio que se
// dio de baja— y su síntoma, sin esto, sería un panel que nunca cambia y un colector convencido
// de que está reportando.
type respuestaSalud struct {
	OK           bool     `json:"ok"`
	Device       string   `json:"device,omitempty"`
	Actualizados int      `json:"actualizados"`
	Desconocidos []string `json:"desconocidos,omitempty"`
	Motivo       string   `json:"motivo,omitempty"`
}

// handlerSaludDeServicios recibe salud (y rendimiento) para servicios de ESTA máquina.
//
// ════════════════════════════════════════════════════════════════════════════════════════════
// POR QUÉ ES UNA PUERTA APARTE Y NO UN CAMPO MÁS DEL LATIDO
//
// El latido hace DOS cosas que acá serían un bug:
//
//  1. PODA POR AUSENCIA. Un colector que manda un solo servicio por el camino del latido borraría
//     los otros 53 de esa máquina. La poda es correcta para un inventario —«esto es TODO lo que
//     corre acá»— y es una afirmación que un colector de un bot no está en condiciones de hacer.
//  2. ESTAMPA SEÑAL DE VIDA. Si este reporte marcara viva a la máquina, un host cuyo AGENTE murió
//     pero cuyo colector sigue corriendo figuraría sano — y el colector es justamente lo que menos
//     se cae, porque es un cron de un minuto.
//
// Misma puerta y mismo almacén de credenciales que el latido: el token del dispositivo, que no
// abre /mcp. No amplía lo que ese token puede hacer: por el latido ya podía escribir la salud de
// los servicios de su propia máquina. Lo que hace es dejarlo escribir SIN afirmar las otras dos
// cosas.
func (s *McpServer) handlerSaludDeServicios(limiter *authLimiter) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			w.Header().Set("Allow", "POST")
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		// LA CREDENCIAL SE MIRA ANTES QUE LA IP, y el orden es TODO el asunto.
		//
		// Acá había un `limiter.locked(ip)` ANTES de resolver el token, y eso convierte al
		// candado anti fuerza-bruta en una negación de servicio contra la flota legítima: basta
		// UN proceso mal configurado detrás de la misma IP —un agente con el token viejo, un
		// script olvidado— para que todas las máquinas que salen por ahí dejen de poder latir.
		// Y una máquina que no late se ve exactamente igual que una máquina caída: el cerebro
		// dispara `MaquinaCaida` sobre equipos encendidos y sanos.
		//
		// Ya pasó, con personas: dos procesos con la credencial revocada dejaron horas afuera a
		// quien tenía el token bueno en la mano desde la misma máquina. `/mcp` se arregló
		// entonces; estas tres puertas —latido, resultado y salud— se quedaron con el orden
		// viejo. La lección aprendida de un lado y no del hermano, otra vez.
		//
		// MIRAR EL TOKEN PRIMERO NO LE REGALA NADA A QUIEN PRUEBA: resolverlo es un hash y una
		// comparación, sin I/O que un atacante pueda amplificar, y una credencial que ACIERTA no
		// es un ataque por definición. El que falla sigue viendo 429 al agotar sus intentos.
		ip := clientIP(r)
		d, ok, err := s.engine.DevicePorToken(bearerToken(r.Header.Get("Authorization")))
		if err != nil {
			http.Error(w, "device registry unavailable", http.StatusServiceUnavailable)
			return
		}
		if !ok {
			ahora := time.Now()
			limiter.fail(ip, ahora)
			if limiter.locked(ip, ahora) {
				http.Error(w, "too many failed auth attempts", http.StatusTooManyRequests)
				return
			}
			w.Header().Set("WWW-Authenticate", "Bearer")
			escribirSalud(w, http.StatusUnauthorized, respuestaSalud{OK: false, Motivo: motivoRechazo})
			return
		}
		limiter.reset(ip)

		crudo, err := io.ReadAll(io.LimitReader(r.Body, saludMaxBytes+1))
		if err != nil || len(crudo) > saludMaxBytes {
			http.Error(w, "cuerpo demasiado grande", http.StatusRequestEntityTooLarge)
			return
		}
		var cuerpo cuerpoSalud
		if err := jsonpkg.Unmarshal(crudo, &cuerpo); err != nil {
			escribirSalud(w, http.StatusBadRequest, respuestaSalud{OK: false, Motivo: "cuerpo inválido"})
			return
		}
		if len(cuerpo.Servicios) > fleet.ServiciosPorLatido {
			escribirSalud(w, http.StatusRequestEntityTooLarge, respuestaSalud{OK: false,
				Motivo: "demasiados servicios en un reporte"})
			return
		}

		actualizados, desconocidos, err := s.engine.ReportarSaludDeServicios(d.ID, time.Now(), cuerpo.Servicios)
		if err != nil {
			escribirSalud(w, http.StatusServiceUnavailable, respuestaSalud{OK: false, Motivo: "no se pudo guardar"})
			return
		}
		// UN NOMBRE DESCONOCIDO NO ES UN ERROR HTTP. El reporte llegó y se aplicó lo que se pudo;
		// devolver 4xx haría que un colector con un typo en UN servicio deje de reportar los otros
		// —o peor, que su cron loguee un error rojo cada minuto y alguien lo silencie—. Se contesta
		// 200 con la lista, que es la información que hace falta para arreglarlo.
		escribirSalud(w, http.StatusOK, respuestaSalud{
			OK: true, Device: d.Name, Actualizados: actualizados, Desconocidos: desconocidos})
	}
}

func escribirSalud(w http.ResponseWriter, code int, r respuestaSalud) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	_ = jsonpkg.NewEncoder(w).Encode(r)
}
