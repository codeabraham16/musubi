package mcp

// Transporte HTTP del servidor MCP (Track 4): expone el mismo dispatch que el stdio
// sobre un endpoint HTTP, para usar Musubi como servicio. Es OPT-IN
// (config.Service.Enabled). Seguridad por capas:
//   - Sin credencial (confianza local): las puertas de PERSONA exigen Host loopback +
//     Origin local — la defensa anti DNS-rebinding. Cuelga de que NO haya credencial, no
//     del bind: ver `confianzaLocal` y `puertaDePersona`.
//   - Con bearer o registro de principals: el token es el gate, y la defensa de Host no
//     corre — el navegador de la víctima no puede fabricar un bearer, y así un proxy TLS
//     propio (que preserva el Host del tailnet) puede pasar.
//   - Bind no-loopback (remoto): EXIGE un bearer token (service.auth_token_env); sin él
//     `serve` se niega a arrancar, así que «sin credencial» implica bind loopback.
//   - TLS opcional (service.tls_cert_file + tls_key_file).
//
// Modelo de concurrencia: las peticiones se SERIALIZAN sobre un mutex (línea base
// segura, sin riesgo de read-modify-write en el motor). La concurrencia real es un
// slice posterior, tras la auditoría RMW. El seam Dispatch (puro, sin estado mutable
// compartido) ya deja ese cambio listo.

import (
	"compress/gzip"
	"context"
	"crypto/subtle"
	"crypto/tls"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"musubi/internal/config"
	"musubi/internal/logx"
)

const (
	mcpHTTPPath    = "/mcp"
	maxRequestBody = 4 << 20 // 4 MiB: techo del body JSON-RPC entrante (EN EL CABLE).

	// maxDecodedBody es el techo del body YA DESCOMPRIMIDO cuando llega con Content-Encoding:
	// gzip. Existe porque descomprimir sin tope es una bomba: 4 MiB de gzip pueden expandirse a
	// gigabytes y voltear el central always-on. El de arriba sigue rigiendo en el cable, así que
	// aceptar gzip NO afloja el control anti-DoS de la red — sólo agrega un segundo tope, aguas
	// abajo, para el trabajo de descompresión.
	//
	// Que sea seguro subirlo tanto depende de un detalle del handler que conviene no romper: la
	// AUTENTICACIÓN corre ANTES de leer el body. Un cuerpo comprimido sólo lo manda un principal
	// que ya presentó un token válido, el mismo al que la tenencia ya le confía escrituras. Si
	// alguna vez se mueve el chequeo de auth después de la lectura, este número hay que revisarlo.
	maxDecodedBody = 64 << 20 // 64 MiB
)

// readRequestBody lee el cuerpo de un POST a /mcp respetando los dos topes, y acepta
// Content-Encoding: gzip.
//
// El gzip existe por una razón concreta y medida: la federación del grafo de código
// (musubi_codegraph_push) manda el grafo ENTERO en un solo POST, y a partir de cierto tamaño de
// proyecto ese cuerpo pasa los 4 MiB y el central lo rechaza. El síntoma era pésimo: el push es
// best-effort, así que el index local quedaba bien y devolvía `federated:false` sin más, mientras el
// central se quedaba congelado con un grafo viejo. Nadie se enteraba.
//
// Los errores se devuelven DISTINGUIDOS a propósito. Antes los tres casos —pasarse de tamaño, gzip
// corrupto, y una lectura cortada— colapsaban en un mismo "error leyendo el body", y desde el lado
// del cliente eso es indistinguible de un bug de serialización. Un error que dice cuál de los tres
// fue, y contra qué tope, es la diferencia entre leerlo y tener que reproducirlo.
func readRequestBody(w http.ResponseWriter, r *http.Request) ([]byte, error) {
	// El tope del CABLE se aplica siempre y primero, comprimido o no.
	limitado := http.MaxBytesReader(w, r.Body, maxRequestBody)

	if !strings.EqualFold(strings.TrimSpace(r.Header.Get("Content-Encoding")), "gzip") {
		body, err := io.ReadAll(limitado)
		if err != nil {
			var tope *http.MaxBytesError
			if errors.As(err, &tope) {
				return nil, fmt.Errorf("el body supera el tope de %d MiB; si es un push del grafo, mandalo con Content-Encoding: gzip", maxRequestBody>>20)
			}
			return nil, fmt.Errorf("error leyendo el body: %v", err)
		}
		return body, nil
	}

	zr, err := gzip.NewReader(limitado)
	if err != nil {
		return nil, fmt.Errorf("Content-Encoding: gzip pero el body no es gzip válido: %v", err)
	}
	defer zr.Close()

	// +1 byte para poder DISTINGUIR "entró justo" de "se truncó en el tope". io.LimitReader corta
	// sin error, así que sin este byte de más un cuerpo gigante llegaría como JSON cortado y el
	// error saldría por el Unmarshal de más abajo, diciendo cualquier otra cosa.
	body, err := io.ReadAll(io.LimitReader(zr, maxDecodedBody+1))
	if err != nil {
		var tope *http.MaxBytesError
		if errors.As(err, &tope) {
			return nil, fmt.Errorf("el body comprimido supera el tope de %d MiB en el cable", maxRequestBody>>20)
		}
		return nil, fmt.Errorf("error descomprimiendo el body: %v", err)
	}
	if len(body) > maxDecodedBody {
		return nil, fmt.Errorf("el body descomprimido supera el tope de %d MiB", maxDecodedBody>>20)
	}
	return body, nil
}

// httpOptions configura el handler HTTP.
type httpOptions struct {
	reqTimeout time.Duration
	// token, si no es vacío, exige Authorization: Bearer <token> en cada request.
	token string
	// registry, si no es nil, activa la IDENTIDAD por-principal (16.1c): cada request se
	// autentica contra el snapshot VIGENTE del registro (o el token legacy) y el principal
	// resuelto viaja en el ctx para la autorización por rol. Nil ⇒ modo legacy (el único
	// `token` de arriba). Es un principalResolver: recargable en caliente (Track 18) cuando
	// hay archivo, o el registro estático en modo legacy.
	registry principalResolver
	// bodyDir, si no es vacío, habilita GET /body/<archivo>: sirve el manifiesto + binarios
	// del auto-update del cuerpo (musubi-body) desde ese directorio. SIN auth (como /readyz):
	// la frontera es el tailnet. Es la contraparte de `musubi fetch` (canal de update por la
	// malla). Vacío ⇒ la ruta no se registra.
	bodyDir string
	// candado es el limitador anti fuerza-bruta COMPARTIDO por todas las puertas.
	//
	// COMPARTIDO A PROPÓSITO: limitadores separados dejarían que alguien gaste su cuota en una
	// puerta y siga entero en la otra. Lo pone `HTTPHandler`; nil significa SIN LÍMITE, que es el
	// comportamiento que tenían siete puertas hasta hoy —`/metrics`, `/api/actores`, `/api/flota`,
	// `/api/stream` y las tres del relay de shell— y que sólo es aceptable en una prueba que arme
	// el handler a mano.
	candado *authLimiter
	// metricas y auditoria son los contadores y la bitácora de autenticación. Los tenía SÓLO
	// `/mcp`: las otras siete puertas rechazaban credenciales sin dejar rastro en ningún lado.
	metricas  *serverMetrics
	auditoria *registroDeAuth
}

// confianzaLocal dice si esta configuración sirve las puertas de PERSONA SIN pedir credencial.
//
// ANTES ESTO SE DEDUCÍA DEL BIND (`loopbackOnly`, que salía de `isLoopbackHost(cfg.Addr)`), y esa
// era la pregunta equivocada. Medido el 2026-09-20 en producción: atar el cerebro a `127.0.0.1`
// para cerrar el puerto en claro ENCENDÍA la defensa, y el proxy TLS propio —que preserva el
// `Host` del tailnet— empezó a cobrar 403 en `/mcp`. La misma decisión que cierra una puerta
// prendía una guarda que deja afuera al único camino que queda.
//
// LA PREGUNTA QUE SÍ DECIDE ES SI HAY CREDENCIAL. El DNS-rebinding explota AUTORIDAD AMBIENTE: el
// navegador de la víctima no puede mentir el `Host`, pero tampoco puede fabricar un bearer, y acá
// la credencial no viaja sola (no hay cookie, ni sesión, ni identidad por IP). Donde hay registro
// o token, la página rebindeada cobra 401 y no lee una sola respuesta. Donde NO lo hay, la
// compuerta corre igual que siempre — y `resolveServiceAuth` es fail-closed, así que un bind que
// sale de la máquina SIN token se niega a arrancar: "sin credencial" implica bind loopback, que es
// exactamente el escenario que la guía de MCP cubre con Host + Origin.
//
// SI ALGÚN DÍA UNA PUERTA DE PERSONA ACEPTA UNA CREDENCIAL AMBIENTE —una cookie, una identidad
// derivada de `X-Forwarded-For`, mTLS por IP— este razonamiento se cae y hay que volver a mirarlo.
func (o httpOptions) confianzaLocal() bool { return o.registry == nil && o.token == "" }

// puertaDePersona envuelve una puerta que autentica a una PERSONA con la defensa anti
// DNS-rebinding (Host loopback + Origin local) cuando la configuración es de confianza local.
//
// POR QUÉ UN ENVOLTORIO Y NO UN `if` ADENTRO DE CADA HANDLER. El 2026-09-20 se midió que la
// compuerta vivía en UNA de seis puertas de persona: con `Host: evil.example.com` y sin
// credencial, `/mcp` daba 403 pero `/metrics`, `/api/actores` y `/api/stream` contestaban 200 —el
// último con el feed EN VIVO— y `/api/flota` aceptaba una escritura con 202. Es el defecto
// dominante de este repo: la guarda en N−1 de N caminos. Con el envoltorio, una puerta nueva NACE
// con la compuerta puesta; el camino malo deja de ser algo que alguien tiene que acordarse de
// escribir.
//
// LAS PUERTAS DE DISPOSITIVO NO PASAN POR ACÁ, y no es un olvido: `/fleet/*` y `/body/` las usan
// los agentes, que llegan por el proxy con el `Host` del tailnet y autentican con su propio token
// de dispositivo. Gatearlas dejaría a la flota incomunicada. Cada una lo declara al lado con el
// comentario que exige `TestNingunaPuertaNaceSinDecirDeQuienEs`.
func puertaDePersona(opt httpOptions, h http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if opt.confianzaLocal() {
			if !isLoopbackHost(r.Host) {
				http.Error(w, "forbidden: non-loopback host", http.StatusForbidden)
				return
			}
			if o := r.Header.Get("Origin"); o != "" && !isLocalOrigin(o) {
				http.Error(w, "forbidden: cross-origin", http.StatusForbidden)
				return
			}
		}
		h.ServeHTTP(w, r)
	})
}

// autenticarPersona resuelve el principal del request y aplica el candado EN EL ORDEN CORRECTO.
//
// ────────────────────────────────────────────────────────────────────────────────────────────
// LA CREDENCIAL PRIMERO, LA IP DESPUÉS. Al revés, el candado se convierte en una negación de
// servicio: un cliente roto que comparte IP con una persona le agota los intentos y la deja
// afuera con su credencial válida en la mano. Pasó de verdad (A88) y costó horas de diagnóstico.
//
// Mirar el token primero no le regala nada a quien prueba: `resolve()` es un hash y una
// comparación en tiempo constante, sin I/O ni escrituras, y una credencial que ACIERTA no es un
// ataque por definición.
//
// EXISTE PARA QUE LAS SIETE PUERTAS QUE NO TENÍAN CANDADO LO TENGAN SIN COPIAR LA REGLA. Escribir
// el orden ocho veces es escribirlo mal una vez: es exactamente cómo las tres puertas de flota se
// quedaron con el orden viejo cuando `/mcp` se arregló.
// ────────────────────────────────────────────────────────────────────────────────────────────
func autenticarPersona(opt httpOptions, w http.ResponseWriter, r *http.Request) (*Principal, bool) {
	bearer := bearerToken(r.Header.Get("Authorization"))
	var p *Principal
	ok := false
	switch {
	case opt.registry != nil:
		p, ok = opt.registry.resolve(bearer)
	case opt.token != "":
		// Modo legacy: un único bearer, sin identidad por principal.
		ok = validBearer(r.Header.Get("Authorization"), opt.token)
	default:
		return nil, true // ni registro ni token: confianza local, igual que el resto
	}
	ip := clientIP(r)
	if ok {
		if opt.candado != nil {
			opt.candado.reset(ip)
		}
		return p, true
	}

	// LA ATRIBUCIÓN VA AL LOG Y NO A UNA ETIQUETA DE LA MÉTRICA: una serie por IP es cardinalidad
	// sin techo, y encima la escribiría el atacante.
	//
	// Y ESTO LO TENÍA SÓLO `/mcp`. Las otras siete puertas rechazaban credenciales sin dejar
	// rastro: un barrido contra `/metrics` o contra el relay de shell no aparecía en ninguna
	// auditoría ni movía ningún contador. Unificarlas acá no fue sólo ponerles el candado — les
	// dio la bitácora que `/mcp` tenía hace meses.
	ahora := time.Now()
	motivo := motivoCredencialDesconocida
	if bearer == "" {
		motivo = motivoSinCredencial
	}
	if opt.metricas != nil {
		if bearer == "" {
			opt.metricas.authSinCredencial.Add(1)
		} else {
			opt.metricas.authDesconocida.Add(1)
		}
	}
	if opt.auditoria != nil {
		opt.auditoria.fallo(ahora, ip, motivo, r.URL.Path, r.Header.Get("User-Agent"))
	}
	if opt.candado != nil {
		opt.candado.fail(ip, ahora)
		if opt.candado.locked(ip, ahora) {
			if opt.metricas != nil {
				opt.metricas.authBloqueado.Add(1)
			}
			http.Error(w, "too many failed auth attempts", http.StatusTooManyRequests)
			return nil, false
		}
	}
	w.Header().Set("WWW-Authenticate", "Bearer")
	http.Error(w, "unauthorized", http.StatusUnauthorized)
	return nil, false
}

// HTTPHandler devuelve el http.Handler que sirve MCP sobre HTTP. POST /mcp recibe un
// request JSON-RPC y responde el resultado; GET /mcp (upgrade SSE) queda reservado
// (405) porque Musubi no emite mensajes server-initiated todavía.
func (s *McpServer) HTTPHandler(opt httpOptions) http.Handler {
	// Métricas compartidas del server (Track 16 F3.1). Fallback defensivo si se construyó el
	// McpServer sin NewMcpServer (p.ej. un literal en un test viejo).
	if s.metrics == nil {
		s.metrics = &serverMetrics{}
	}
	metrics := s.metrics
	// Lockout contra fuerza bruta del bearer (16.1e): 5 fallos por IP ⇒ 60s de bloqueo.
	limiter := newAuthLimiter(5, time.Minute)
	// Quién está fallando (A88): una línea por IP por minuto, con el conteo de las calladas.
	auditoriaAuth := nuevoRegistroDeAuth(time.Minute, 1024)
	// LAS TRES PIEZAS VIAJAN EN `opt` para que TODAS las puertas usen las mismas. Antes vivían
	// capturadas en la clausura de `/mcp`, así que sólo esa puerta contaba, auditaba y limitaba.
	opt.candado = limiter
	opt.metricas = metrics
	opt.auditoria = auditoriaAuth
	mux := http.NewServeMux()

	// Endpoint MCP, envuelto en observabilidad (correlation ID + métricas por resultado).
	mux.Handle(mcpHTTPPath, puertaDePersona(opt, withObservability(metrics, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Autenticación. Con registro de principals (16.1c): el bearer debe resolver a un
		// principal (o al token legacy) — si no, 401. Sin registro (modo legacy): un único
		// token, comparado en tiempo constante. El principal resuelto viaja en el ctx.
		//
		// EL CANDADO SE MIRA DESPUÉS DEL TOKEN, NO ANTES (A88, 2026-09-05). La primera versión
		// rechazaba con 429 sin mirar la credencial, y eso convertía la defensa en un arma contra
		// el vecino: el candado es POR IP, así que un cliente roto —un daemon local al que le
		// sacaron la variable de entorno— disparando ~2 fallos por minuto dejó horas afuera a la
		// persona que compartía esa máquina, con un token perfectamente válido en la mano.
		//
		// Mirar el token primero no le regala nada a quien prueba: resolve() es un hash y una
		// comparación en tiempo constante, sin I/O ni escrituras, y una credencial que ACIERTA no
		// es un ataque por definición. El que falla sigue viendo 429 cuando agota sus intentos, y
		// un 429 no distingue «token equivocado» de «IP castigada», así que tampoco aprende nada.
		// LA MISMA PUERTA QUE LAS OTRAS SIETE. Este bloque era el ÚNICO que hacía las cuatro cosas
		// bien —resolver primero, castigar después, contar y auditar— y estaba escrito acá adentro,
		// así que las demás puertas no tenían nada de eso. Mudarlo a `autenticarPersona` es lo que
		// hace imposible que la próxima puerta nazca sin ellas.
		principal, ok := autenticarPersona(opt, w, r)
		if !ok {
			return
		}
		if r.Method == http.MethodGet {
			// SSE reservado: no hay tráfico server-initiated en esta versión.
			http.Error(w, "SSE stream not supported", http.StatusMethodNotAllowed)
			return
		}
		if r.Method != http.MethodPost {
			w.Header().Set("Allow", "POST")
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}

		body, err := readRequestBody(w, r)
		if err != nil {
			writeHTTPJSON(w, r, errResponse(nil, rpcErrorf(codeParseError, "%v", err)))
			return
		}
		var req JsonRpcRequest
		if jerr := json.Unmarshal(body, &req); jerr != nil {
			writeHTTPJSON(w, r, errResponse(nil, rpcErrorf(codeParseError, "Parse error")))
			return
		}

		ctx, cancel := context.WithTimeout(r.Context(), opt.reqTimeout)
		defer cancel()
		ctx = withPrincipal(ctx, principal) // nil en modo legacy ⇒ acceso pleno

		// Dispatch es seguro para llamarse concurrentemente: serializa internamente las
		// tools que mutan (Lock) y deja correr en paralelo las de solo-lectura (RLock).
		resp, ok := s.Dispatch(ctx, req)

		if !ok {
			// Notificación (sin id): por JSON-RPC no hay respuesta. 202 sin cuerpo.
			w.WriteHeader(http.StatusAccepted)
			return
		}
		writeHTTPJSON(w, r, resp)
	}))))

	// Liveness y readiness: sin auth (los sondea un orquestador/proxy; no exponen secretos).
	// no es de persona: liveness sin auth ni estado, no dice nada de nadie.
	mux.HandleFunc("/healthz", healthzHandler)
	// no es de persona: readiness sin auth, la frontera es el tailnet.
	mux.HandleFunc("/readyz", s.readyzHandler)

	// LA PUERTA DEL DISPOSITIVO (track «Control de flota»). Autentica contra la tabla `devices`,
	// NO contra el registro de principals: una credencial de máquina no abre /mcp y una de
	// persona no abre esto. La separación y su porqué están en fleet_http.go — en dos líneas:
	// un agente corre en la superficie más expuesta de la flota, y su credencial no puede ser
	// la llave de la memoria de la empresa. Comparte el `limiter` con /mcp a propósito.
	// no es de persona: la usan los AGENTES con su token de dispositivo, y llegan por el proxy con el Host del tailnet.
	mux.HandleFunc(fleetHeartbeatPath, s.handlerLatido(limiter))
	// Y la contraparte: por acá el agente reporta cómo salió un comando (S5). Mismo almacén de
	// credenciales, mismo limiter.
	// no es de persona: el agente ENTREGA el resultado de un comando, con su token de dispositivo.
	mux.HandleFunc(fleetResultPath, s.handlerResultado(limiter))
	// La puerta del RENDIMIENTO (fase 4): salud para servicios DECLARADOS que ninguna máquina
	// enumera —un bot, un puente—. Mismo token que el latido; ni poda ni estampa señal de vida.
	// no es de persona: el agente reporta la salud de sus servicios, con su token de dispositivo.
	mux.HandleFunc(fleetSaludPath, s.handlerSaludDeServicios(limiter))

	// EL RELAY DE SHELL INTERACTIVA (S5b). OJO: estas tres rutas autentican PERSONAS (registro de
	// principals), al revés que las dos de arriba, que autentican DISPOSITIVOS (tabla `devices`).
	// Están pegadas en el mux y son puertas distintas; el detalle, en shell_relay.go.
	mux.Handle(shellOutPath, puertaDePersona(opt, s.handlerShellOut(opt)))
	mux.Handle(shellInPath, puertaDePersona(opt, s.handlerShellIn(opt)))
	mux.Handle(shellClosePath, puertaDePersona(opt, s.handlerShellClose(opt)))
	// Y las dos del AGENTE (S5c), que vuelven a autenticar DISPOSITIVOS. Por ellas viaja todo lo
	// que la persona teclea, así que su guarda central no es «¿el token vale?» sino «¿esta sesión
	// es de ESTA máquina?». Ver shell_agente_http.go.
	// no es de persona: el AGENTE recoge lo que se tecleo, con su token de dispositivo.
	mux.HandleFunc(shellAgenteEntradaPath, s.handlerShellAgenteEntrada(limiter, auditoriaAuth))
	// no es de persona: el AGENTE entrega lo que imprimio el pty, con su token de dispositivo.
	mux.HandleFunc(shellAgenteSalidaPath, s.handlerShellAgenteSalida(limiter, auditoriaAuth))

	// PASAR ARCHIVOS (panel de la flota 4c, archivos.go). Las dos primeras son de PERSONA y exigen
	// una credencial con nombre; las cuatro del agente vuelven a autenticar DISPOSITIVOS y sólo
	// tocan transferencias de ESA máquina.
	mux.Handle(archivoMandarPath, puertaDePersona(opt, s.handlerArchivoMandar(opt)))
	mux.Handle(archivoBajarPath, puertaDePersona(opt, s.handlerArchivoBajar(opt)))
	// no es de persona: el AGENTE pregunta qué archivo mover, con su token de dispositivo.
	mux.HandleFunc(archivoAgenteInfo, s.handlerArchivoAgenteInfo(limiter, auditoriaAuth))
	// no es de persona: el AGENTE baja lo que se le mandó, con su token de dispositivo.
	mux.HandleFunc(archivoAgenteBajar, s.handlerArchivoAgenteBajar(limiter, auditoriaAuth))
	// no es de persona: el AGENTE sube lo que se le pidió, con su token de dispositivo.
	mux.HandleFunc(archivoAgenteSubir, s.handlerArchivoAgenteSubir(limiter, auditoriaAuth))
	// no es de persona: el AGENTE dice cómo terminó, con su token de dispositivo.
	mux.HandleFunc(archivoAgenteTermin, s.handlerArchivoAgenteTerminar(limiter, auditoriaAuth))

	// Auto-update del cuerpo por la malla: sirve manifest + binarios desde bodyDir, sin
	// auth (la frontera es el tailnet, como /readyz). Solo si está configurado.
	if opt.bodyDir != "" {
		// no es de persona: canal de auto-update del cuerpo, lo consume musubi fetch desde la malla.
		mux.HandleFunc("/body/", bodyUpdateHandler(opt.bodyDir))
	}

	// Métricas: datos operativos (uso por tool, profundidad del outbox, gauges de la DB). Detrás de
	// auth SIEMPRE que la auth esté activa. SEGURIDAD (auditoría 2026-07-26 #9): antes gateaba sólo por
	// opt.token, así que en el setup multi-tenant recomendado (principals.yaml, sin token legacy) el
	// token quedaba "" y /metrics caía ABIERTO en el bind del tailnet. Ahora usa la MISMA regla que /mcp:
	// con registry, exige un principal válido; con token legacy, exige el bearer.
	mux.Handle("/metrics", puertaDePersona(opt, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		deny := func() {
			w.Header().Set("WWW-Authenticate", "Bearer")
			http.Error(w, "unauthorized", http.StatusUnauthorized)
		}
		// El principal se CAPTURA, no se descarta. Antes alcanzaba con «¿es válido?» porque
		// todo lo que se exportaba era del propio servidor; desde el track de flota la salida
		// incluye telemetría POR MÁQUINA, y qué máquinas se ven depende de quién scrapea.
		var quien *Principal
		if opt.registry != nil {
			// EL CANDADO VA ACÁ TAMBIÉN. `/metrics` autentica con el mismo registro que `/mcp` y
			// no tenía ningún límite: era una superficie para probar credenciales sin castigo.
			p, ok := autenticarPersona(opt, w, r)
			if !ok {
				return
			}
			quien = p
		} else if opt.token != "" {
			if !validBearer(r.Header.Get("Authorization"), opt.token) {
				deny()
				return
			}
			// Token legacy: admin federado SIN capacidades de flota (C1). No ve ninguna máquina,
			// y el render lo dice en un comentario en vez de quedarse mudo.
			read, write := capsFromRole(RoleAdmin)
			quien = &Principal{Name: "legacy", Role: RoleAdmin, Read: read, Write: write}
		}
		// quien == nil sólo en loopback sin auth: confianza local, ve todo. Misma regla que el
		// resto del código (canCall, isAdmin, PuedeSobreDevice).

		w.Header().Set("Content-Type", "text/plain; version=0.0.4")
		salida := metrics.render(s.engine)
		var b strings.Builder
		b.WriteString(salida)
		ahora := time.Now()
		renderFlota(&b, s.engine, quien, ahora, s.sondaIntervalo, s.version, s.vidaDeRedDe, s.relojDe, s.techoServiciosPorProyecto, s.techoAprobacionesPorProyecto)
		// La AUTO-VIGILANCIA del empuje sale por el tirón, no por el empuje: un mecanismo de
		// monitoreo cuya única forma de avisar de su propia muerte es él mismo no avisa nunca.
		s.renderEmpuje(&b, ahora)
		// EL CERTIFICADO QUE SE ESTÁ SIRVIENDO. Sale por acá y no lo mide nadie desde afuera: el
		// proceso es el único que sabe qué par está presentando de verdad. No emite nada si el
		// cerebro no sirve TLS.
		s.renderCertificadoTLS(&b, ahora)
		// Y EL VENCIMIENTO DE LAS CREDENCIALES, por lo mismo: sólo el proceso sabe qué registro
		// cargó de verdad. Sin nombres, y sólo para quien ve todo (principals_metricas.go).
		s.renderVencimientoDeCredenciales(&b, opt.registry, quien)
		_, _ = w.Write([]byte(b.String()))
	})))

	// /api/actores — el CENSO: quién llama al cerebro, del ledger histórico. Es la contraparte
	// de /api/stream: el riel es el PRESENTE (quién está llamando ahora) y esto es la HISTORIA
	// (cuánto llamó cada uno). El panel necesita las dos: sin la historia, un actor que trabajó
	// todo el día y se calló hace un minuto no existe. Ver actores.go.
	mux.Handle("/api/actores", puertaDePersona(opt, s.handlerActores(opt)))

	// /api/flota — la telemetría de las máquinas de la flota (flota.go): cada daemon local con
	// sync empuja acá su trabajo (nunca su sondeo, nunca contenido) y el central lo publica en su
	// propio feed con origen "flota". Así el panel del central muestra a las terminales
	// trabajando EN VIVO, no sólo lo que le llega por sync.
	mux.Handle("/api/flota", puertaDePersona(opt, s.handlerFlota(opt)))

	// /api/stream — el FEED EN VIVO por SSE (livefeed.go). Cada invocación de tool sale acá en el
	// instante en que termina: qué tool, cómo salió, cuánto tardó y de quién fue.
	//
	// AUTH IGUAL QUE /metrics, y TENANCY ADEMÁS. El gate de /metrics sólo pregunta "¿es un
	// principal válido?"; acá no alcanza: el feed lleva `principal` y `project` en cada evento, así
	// que un miembro acotado a lo suyo (read=own) vería en tiempo real qué está haciendo OTRO
	// equipo — cuándo trabajan, con qué herramientas y a qué ritmo. El filtro se aplica adentro del
	// feed (subscribe), no acá, para que no dependa de que cada endpoint futuro se acuerde.
	//
	// POR QUÉ SSE Y NO WEBSOCKET: el tráfico es de una sola dirección y SSE reconecta solo. Y por
	// qué el cliente lo consume con fetch() y no con EventSource: EventSource NO puede mandar el
	// header Authorization, y la alternativa —el token en la query string— lo deja escrito en los
	// logs de acceso y en el historial del navegador. Con fetch + ReadableStream el bearer viaja
	// donde tiene que viajar.
	// Y DESDE EL TRACK «MOTOR», LA MISMA RUTA SIRVE DOS COSAS SEGÚN EL MÉTODO: GET es este feed
	// y POST es un TURNO de modelo (turno.go). No se eligió compartirla: el cliente del motor
	// —el `streamProxy` de pi-agent-core— tiene `/api/stream` HARDCODEADO (proxy.ts:147) y sólo
	// deja configurar el host, así que no había otra ruta posible. Son dos operaciones
	// distintas sobre el mismo recurso: leer el flujo de lo que pasa, o pedir que pase algo.
	mux.Handle("/api/stream", puertaDePersona(opt, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPost {
			s.servirTurno(opt, w, r)
			return
		}
		if r.Method != http.MethodGet {
			// El `Allow` dice la VERDAD de este servidor, no la del endpoint en abstracto:
			// sin motor configurado, POST no está disponible y anunciarlo mandaría al cliente
			// a un 405 por otra puerta.
			permitidos := "GET"
			if s.motor != nil {
				permitidos = "GET, POST"
			}
			w.Header().Set("Allow", permitidos)
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		var principal *Principal
		if opt.registry != nil {
			// EL CANDADO, por `autenticarPersona`: esta puerta autenticaba con el mismo registro
			// que `/mcp` y no tenía ningún límite de intentos.
			p, ok := autenticarPersona(opt, w, r)
			if !ok {
				return
			}
			principal = p
		} else if opt.token != "" && !validBearer(r.Header.Get("Authorization"), opt.token) {
			w.Header().Set("WWW-Authenticate", "Bearer")
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}
		if s.live == nil {
			http.Error(w, "live feed unavailable", http.StatusServiceUnavailable)
			return
		}
		soloTrabajo := r.URL.Query().Get("kind") == KindTrabajo

		rc := http.NewResponseController(w)
		// SIN ESTO EL STREAM MUERE A LOS 90 s. El WriteTimeout del server está calibrado para las
		// respuestas cortas de /mcp (timeout + 30 s); una conexión que por diseño no termina nunca
		// lo viola siempre. Misma maniobra que la descarga del cuerpo, por el mismo motivo.
		_ = rc.SetWriteDeadline(time.Time{})

		w.Header().Set("Content-Type", "text/event-stream")
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("Connection", "keep-alive")
		w.Header().Set("X-Accel-Buffering", "no") // que ningún proxy intermedio lo bufferee
		w.WriteHeader(http.StatusOK)

		ps, fed := recallScopeFor(principal)
		// filtrar sólo si el principal está ACOTADO y tiene a qué acotarse. El registro ya
		// garantiza que read=own implica project_id no vacío (fail-closed en loadPrincipals), así
		// que un ps vacío acá significa federado o stdio local, no un agujero.
		id, ch, backlog := s.live.subscribe(ps, !fed && ps != "")
		defer s.live.unsubscribe(id)

		emitir := func(evento string, v any) bool {
			b, err := json.Marshal(v)
			if err != nil {
				return true // un evento que no serializa no puede cortar el stream
			}
			if _, err := fmt.Fprintf(w, "event: %s\ndata: %s\n\n", evento, b); err != nil {
				return false
			}
			return rc.Flush() == nil
		}

		// El backlog va PRIMERO y como un solo frame: un panel que abre tiene que ver el minuto
		// anterior en vez de una pantalla en blanco esperando a que alguien haga algo. En un
		// sistema donde el trabajo real son ~23 eventos por hora, esa espera puede ser larga.
		if soloTrabajo {
			filtrado := backlog[:0]
			for _, ev := range backlog {
				if ev.Kind == KindTrabajo {
					filtrado = append(filtrado, ev)
				}
			}
			backlog = filtrado
		}
		if backlog == nil {
			backlog = []LiveEvent{}
		}
		if !emitir("backlog", backlog) {
			return
		}

		// Latido cada 20 s. No es decorativo: sin tráfico, ni el cliente ni los intermedios
		// distinguen "conexión viva y silenciosa" de "conexión muerta", y un feed que se cayó
		// pero se ve igual que uno tranquilo es peor que no tener feed.
		hb := time.NewTicker(20 * time.Second)
		defer hb.Stop()
		for {
			select {
			case <-r.Context().Done():
				return
			case ev, ok := <-ch:
				if !ok {
					return
				}
				if soloTrabajo && ev.Kind != KindTrabajo {
					continue
				}
				if !emitir("uso", ev) {
					return
				}
			case <-hb.C:
				if _, err := fmt.Fprint(w, ": latido\n\n"); err != nil {
					return
				}
				if rc.Flush() != nil {
					return
				}
			}
		}
	})))

	return mux
}

// bodyUpdateHandler sirve archivos de dir bajo GET /body/<archivo> (manifest + binarios
// del auto-update del cuerpo). ANTI-TRAVERSAL: la ruta se limpia contra la raíz y se
// verifica con filepath.Rel que el destino quede DENTRO de dir; cualquier `..` o escape
// da 404. Solo GET/HEAD; no lista directorios. Sin auth (frontera = tailnet).
func bodyUpdateHandler(dir string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			w.Header().Set("Allow", "GET")
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		name := strings.TrimPrefix(r.URL.Path, "/body/")
		if name == "" {
			http.Error(w, "not found", http.StatusNotFound)
			return
		}
		// Clean("/"+name) neutraliza los `..` (no puede subir por encima de la raíz);
		// el chequeo con Rel es la garantía extra de que no se escapa de dir.
		full := filepath.Join(dir, filepath.Clean("/"+name))
		if rel, err := filepath.Rel(dir, full); err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
			http.Error(w, "not found", http.StatusNotFound)
			return
		}
		f, err := os.Open(full)
		if err != nil {
			http.Error(w, "not found", http.StatusNotFound)
			return
		}
		defer f.Close()
		fi, err := f.Stat()
		if err != nil || fi.IsDir() {
			http.Error(w, "not found", http.StatusNotFound)
			return
		}
		// El binario del cuerpo son decenas de MB; el WriteTimeout global del server (pensado
		// para respuestas chicas de /mcp) podría cortar una descarga legítima por un enlace
		// lento del tailnet. Estos son archivos estáticos de confianza: limpiamos el deadline
		// de escritura para no truncarlos. Best-effort (si el server no lo soporta, sigue igual).
		if rc := http.NewResponseController(w); rc != nil {
			_ = rc.SetWriteDeadline(time.Time{})
		}
		http.ServeContent(w, r, fi.Name(), fi.ModTime(), f)
	}
}

// umbralCompresionRespuesta es a partir de cuántos bytes una respuesta de /mcp viaja comprimida, si
// el cliente la pidió así. Por debajo gzip no ahorra nada que valga el trabajo: sus ~20 B de
// cabecera y cola se comen lo que gana en un cuerpo chico. Y deja intacto el régimen normal de la
// bajada, la página vacía de un tick sin novedades (~140 B, miles por día y por base).
const umbralCompresionRespuesta = 1 << 10 // 1 KiB

// writeHTTPJSON serializa una respuesta JSON-RPC al ResponseWriter. Reporta fallos de
// marshal a stderr (nunca corrompe el cuerpo).
//
// COMPRIME SÓLO SI EL PEDIDO LO PIDE, y el pedido es de cada cliente: el /mcp del central lo usan
// el sync de las máquinas, el canal `musubi cerebro` de las sesiones y clientes que no son Go (el
// adjudicador B1 es Claude Code; `musubi-tool.sh`, curl). Uno que no manda `Accept-Encoding: gzip`
// recibe el mismo cuerpo de siempre, así que ninguno que hoy funciona puede romperse por esto. El
// que lo manda y no sabe leerlo sí se rompería, y por eso la condición es que NOMBRE gzip
// (aceptaGzip), no que el header exista.
//
// La medida es la bajada del sync. Con las páginas reales de una copia de la base de davantis-1
// (2.989 notas en 60 páginas de 50, ~150 KB cada una) viajaron 3.586.916 B en vez de 9.215.027: el
// 38,9 %, y ninguna página pasó del 45 %. Comprimir una página cuesta menos de 1 ms. Los clientes Go
// ya piden gzip solos —el transporte agrega el header y descomprime sin avisar—, así que desde este
// cambio también les llegan comprimidas las respuestas grandes, como el tools/list y los recall.
//
// NO ES UN MIDDLEWARE, A PROPÓSITO. Envolver el mux entero comprimiría también el stream del panel
// (/api/stream), y un stream comprimido no llega hasta que el compresor suelta un bloque: el feed
// «en vivo» quedaría mudo minutos. Por acá pasan sólo las respuestas enteras de /mcp.
func writeHTTPJSON(w http.ResponseWriter, r *http.Request, resp JsonRpcResponse) {
	w.Header().Set("Content-Type", "application/json")
	data, err := json.Marshal(resp)
	if err != nil {
		logx.Error("error serializando respuesta HTTP JSON-RPC", "error", err)
		w.WriteHeader(http.StatusInternalServerError)
		return
	}
	// Se declara aunque esta vez no se comprima: la forma de la respuesta DEPENDE de ese header, y
	// eso es lo que Vary le dice a cualquier intermediario que guarde respuestas.
	w.Header().Add("Vary", "Accept-Encoding")
	grande := len(data) > umbralCompresionRespuesta
	if grande && aceptaGzip(r.Header.Get("Accept-Encoding")) {
		if comprimido, err := comprimirGzip(data); err == nil {
			w.Header().Set("Content-Encoding", "gzip")
			data = comprimido
		}
	}
	_, _ = w.Write(data)
}

// aceptaGzip dice si un Accept-Encoding NOMBRA gzip sin rechazarlo (q=0).
//
// Es más estrecha que el estándar, y a propósito: un «*» también admitiría gzip y acá no alcanza.
// Comprimirle a quien no lo nombró es la única forma en que este cambio podría romper a un cliente;
// no comprimir no rompe a nadie. Ante la duda —un q que no es un qvalue, por ejemplo—, en claro.
func aceptaGzip(h string) bool {
	for _, parte := range strings.Split(h, ",") {
		nombre, params, _ := strings.Cut(parte, ";")
		if !strings.EqualFold(strings.TrimSpace(nombre), "gzip") {
			continue
		}
		for _, p := range strings.Split(params, ";") {
			k, v, ok := strings.Cut(p, "=")
			if !ok || !strings.EqualFold(strings.TrimSpace(k), "q") {
				continue
			}
			// El peso se lee con la gramática del RFC y no con strconv.ParseFloat, que acepta «NaN»,
			// «+Inf» y floats hexadecimales: como `NaN <= 0` da false, «gzip;q=NaN» se leía como un sí.
			v = strings.TrimSpace(v)
			if !qvalue.MatchString(v) {
				return false
			}
			if strings.Trim(v, "0.") == "" {
				return false // «0», «0.» o «0.000»: un no explícito
			}
		}
		return true
	}
	return false
}

// qvalue es la gramática del peso de un Accept-Encoding (RFC 9110 §12.4.2): «0» o «1», con hasta
// tres decimales, y el «1» sólo con ceros.
var qvalue = regexp.MustCompile(`^(?:0(?:\.[0-9]{0,3})?|1(?:\.0{0,3})?)$`)

// resolveServiceAuth resuelve el token (desde la env var nombrada) y si el bind es
// loopback, aplicando el gating de seguridad: un bind NO-loopback exige token. Devuelve
// error si la combinación es insegura. Es la lógica crítica de seguridad, aislada para
// poder testearla sin abrir un socket.
func resolveServiceAuth(cfg config.ServiceConfig) (token string, loopback bool, err error) {
	loopback = isLoopbackHost(cfg.Addr)
	if cfg.AuthTokenEnv != "" {
		// Acepta la variable O el archivo `<VAR>_FILE`, igual que el resto (cabo A89/A101).
		token, err = config.SecretoDeEnv(cfg.AuthTokenEnv)
		if err != nil {
			return "", loopback, err
		}
		// Nombrar la env var señala intención de exigir auth. Si está vacía/ausente,
		// fail-closed: arrancar sin auth violaría esa intención en silencio.
		if token == "" {
			return "", loopback, fmt.Errorf("service.auth_token_env apunta a %q pero esa variable de entorno está vacía o no existe: exportala con el bearer token, o quitá auth_token_env para correr sin auth (solo válido en loopback)", cfg.AuthTokenEnv)
		}
	}
	if !loopback && token == "" {
		return "", loopback, fmt.Errorf("service.addr %q es no-loopback pero no hay token: seteá service.auth_token_env apuntando a una variable de entorno con el bearer token, o usá una dirección loopback (127.0.0.1)", cfg.Addr)
	}
	return token, loopback, nil
}

// principalsPath resuelve la ruta del registro de principals: cfg.PrincipalsFile si está
// seteada, si no el default .musubi/principals.yaml bajo la raíz del proyecto (MUSUBI_HOME).
//
// ────────────────────────────────────────────────────────────────────────────────────────────
// UNA RUTA RELATIVA SE RESUELVE CONTRA EL WORKSPACE, NUNCA CONTRA EL CWD DEL PROCESO.
//
// Antes se devolvía cfg.PrincipalsFile tal cual, y eso abría un hueco silencioso y feo. El
// `principals_file: ".musubi/principals.yaml"` que cualquiera escribe a mano se resolvía contra
// el directorio de trabajo del proceso — que en un servicio de systemd es `/`, porque el unit de
// deploy/install-musubi-brain.sh no fija WorkingDirectory.
//
// Y el fallo NO es ruidoso: loadPrincipals con un archivo inexistente NO falla, devuelve el
// registro LEGACY. O sea que el cerebro arranca perfecto, sirve perfecto, y toda la identidad
// por-miembro se degrada en silencio a UN SOLO bearer admin-federado que ve todos los proyectos.
// Hay un WARNING para binds no-loopback (isRemoteLegacyTenancy) y strict_tenancy lo rechaza, pero
// depender de que alguien lea un warning de arranque para no perder el aislamiento entre tenants
// es apoyar una garantía de seguridad sobre la atención de una persona.
//
// Lo encontró un e2e de S9b: el mismo binario, la misma config y otro directorio de trabajo se
// negó a arrancar porque leyó OTRO registro. Se negó porque había una política que validar; sin
// políticas habría arrancado, y nadie se habría enterado.
// ────────────────────────────────────────────────────────────────────────────────────────────
func (s *McpServer) principalsPath(cfg config.ServiceConfig) string {
	p := strings.TrimSpace(cfg.PrincipalsFile)
	if p == "" {
		return filepath.Join(s.projectPath, ".musubi", "principals.yaml")
	}
	if filepath.IsAbs(p) {
		return p
	}
	return filepath.Join(s.projectPath, p)
}

// validBearer compara en tiempo constante el header Authorization contra el token
// esperado (formato "Bearer <token>").
func validBearer(authHeader, want string) bool {
	const prefix = "Bearer "
	if !strings.HasPrefix(authHeader, prefix) {
		return false
	}
	got := strings.TrimSpace(authHeader[len(prefix):])
	return subtle.ConstantTimeCompare([]byte(got), []byte(want)) == 1
}

// proxiesConfiables son los CIDR desde los que se acepta `X-Forwarded-For`. Vacío ⇒ no se lee el
// header nunca, que es el default y el único comportamiento seguro sin configurar.
//
// Es una variable de paquete y no un campo del servidor porque `clientIP` la consultan cuatro
// puertas distintas (el MCP, el latido, el resultado y la shell del agente) y pasarla por cada
// firma haría que la próxima puerta se olvide. Se fija UNA vez al arrancar.
var proxiesConfiables []*net.IPNet

// clientIP devuelve la IP del cliente (sin el puerto) para el lockout anti fuerza-bruta.
//
// ────────────────────────────────────────────────────────────────────────────────────────────
// POR QUÉ EL HEADER SE LEE SÓLO DESDE UN ORIGEN DECLARADO
//
// `X-Forwarded-For` lo escribe QUIEN LLAMA. Leerlo sin acotar el origen convierte el lockout en
// decorativo: quien está probando tokens manda una IP inventada distinta en cada intento y no se
// bloquea nunca. Por eso el default es no mirarlo, y encenderlo exige nombrar los CIDR.
//
// Y se recorre DE DERECHA A IZQUIERDA saltando proxies confiables. La cadena es
// `cliente, proxy1, proxy2`: el primero por la izquierda lo puso el cliente y puede ser mentira
// entera; el primero por la DERECHA que no sea un proxy confiable es el último salto que un
// proxy nuestro vio de verdad, y es lo más cerca del cliente real que se puede afirmar.
func clientIP(r *http.Request) string {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		host = r.RemoteAddr
	}
	if len(proxiesConfiables) == 0 || !ipConfiable(host) {
		return host
	}
	partes := strings.Split(r.Header.Get("X-Forwarded-For"), ",")
	for i := len(partes) - 1; i >= 0; i-- {
		cand := strings.TrimSpace(partes[i])
		if cand == "" || net.ParseIP(cand) == nil {
			continue // basura en el header: se ignora, no se confía
		}
		if !ipConfiable(cand) {
			return cand
		}
	}
	// Todos los saltos son proxies nuestros (o el header vino vacío): la IP directa es lo mejor
	// que hay, y es la de un proxy — que es la verdad, aunque no sirva para distinguir clientes.
	return host
}

// ipConfiable dice si una IP está en alguno de los CIDR declarados.
func ipConfiable(ip string) bool {
	dir := net.ParseIP(ip)
	if dir == nil {
		return false
	}
	for _, red := range proxiesConfiables {
		if red.Contains(dir) {
			return true
		}
	}
	return false
}

// fijarProxiesConfiables parsea los CIDR de la config. Fail-closed: un CIDR ilegible es error de
// arranque y no una lista a medias, por la misma razón que el resto del arranque — una lista a
// medias deja el lockout mirando la IP equivocada sin que nadie se entere.
func fijarProxiesConfiables(cidrs []string) error {
	redes := make([]*net.IPNet, 0, len(cidrs))
	for _, c := range cidrs {
		c = strings.TrimSpace(c)
		if c == "" {
			continue
		}
		_, red, err := net.ParseCIDR(c)
		if err != nil {
			return fmt.Errorf("service.trusted_proxies: %q no es un CIDR válido (ej: 10.0.0.0/8): %w", c, err)
		}
		redes = append(redes, red)
	}
	proxiesConfiables = redes
	return nil
}

// bearerToken extrae el token de un header "Authorization: Bearer <token>" ("" si no
// tiene el formato). Lo usa la resolución por-principal del registro (16.1c).
func bearerToken(authHeader string) string {
	const prefix = "Bearer "
	if !strings.HasPrefix(authHeader, prefix) {
		return ""
	}
	return strings.TrimSpace(authHeader[len(prefix):])
}

// ListenAndServeHTTP arranca el servidor HTTP en cfg.Addr y BLOQUEA hasta que ctx se
// cancela (shutdown graceful). Aplica el gating de auth (un bind no-loopback exige
// token) y TLS si está configurado.
func (s *McpServer) ListenAndServeHTTP(ctx context.Context, cfg config.ServiceConfig) error {
	token, loopback, err := resolveServiceAuth(cfg)
	if err != nil {
		return err
	}
	// Identidad por-principal (16.1c): cargar el registro de tokens. Ruta explícita
	// (cfg.PrincipalsFile) o el default .musubi/principals.yaml del workspace. Si no existe,
	// loadPrincipals devuelve nil ⇒ modo legacy (un único bearer). Un archivo malformado
	// es error de arranque (fail-closed). El token legacy queda admitido como admin.
	principalsFile := s.principalsPath(cfg)
	s.principalsFile = principalsFile // las tools admin (musubi_token_*) mutan este mismo registro
	registry, err := loadPrincipals(principalsFile, token)
	if err != nil {
		return err
	}
	// Recarga en caliente (Track 18): si hay ARCHIVO de registro, vigilar su mtime para que altas
	// y revocaciones surtan efecto sin reiniciar el daemon (una revocación diferida es un agujero).
	// Sin archivo (legacy-only) no hay qué vigilar: se usa el registro estático tal cual.
	var resolver principalResolver
	var reload *reloadableRegistry
	if registry != nil {
		if fi, statErr := os.Stat(principalsFile); statErr == nil {
			reload = newReloadableRegistry(principalsFile, token, registry, fi.ModTime())
			resolver = reload
		} else {
			resolver = registry
		}
	}
	// Las POLÍTICAS DE FLOTA (S10) se atan al registro recién acá, que es cuando existe, y su
	// validación restante es de ARRANQUE: una política que nombra a un principal inexistente, o a
	// uno sin ninguna concesión `exec`, impide servir. Está garantizadamente muerta, y una alarma
	// muerta que nadie sabe que está muerta es peor que no tener alarma.
	if err := s.vincularRegistroDeFlota(resolver); err != nil {
		return err
	}
	// Tenancy en bind remoto (Track 18): "legacy admin-federado" = sin registro de principals (o
	// solo el bearer legacy) ⇒ un token con acceso TOTAL a todos los proyectos. En un bind
	// no-loopback eso es infra compartida SIN aislamiento por miembro. StrictTenancy lo rechaza al
	// arranque (fail-closed opt-in); apagado, un WARNING siempre lo hace visible.
	// Los proxies confiables se fijan ANTES de servir: el lockout los consulta desde la primera
	// request, y un CIDR ilegible tiene que impedir arrancar, no descubrirse con la primera IP
	// mal atribuida.
	if err := fijarProxiesConfiables(cfg.TrustedProxies); err != nil {
		return err
	}
	if isRemoteLegacyTenancy(loopback, registry) {
		if cfg.StrictTenancy {
			return fmt.Errorf("strict_tenancy: un bind no-loopback (%q) exige un registro de principals con al menos un miembro; configurá principals.yaml (musubi token new) o desactivá service.strict_tenancy a conciencia", cfg.Addr)
		}
		logx.Warn("musubi: sirviendo en bind remoto en modo legacy admin-federado (un único bearer con acceso total a todos los proyectos); configurá principals.yaml (musubi token new) para aislamiento por miembro, o service.strict_tenancy: true para exigirlo", "addr", cfg.Addr)
	}
	// Redacción forzada server-side (16.1d): un bind no-loopback es infra compartida ⇒
	// redactar SIEMPRE (fail-closed, no se puede desactivar); un loopback puede optar por
	// config. Cierra el hueco de un cliente que manda scope=local con un secreto crudo. La
	// expresión es IDÉNTICA a la que tenía `forceRedact`: separar las preguntas no afloja nada.
	s.pozoCompartido = !loopback || cfg.ForceRedact
	// Y acá va la pregunta que ANTES compartía ese booleano y no debía: si el grafo de este
	// cerebro describe código que no está en este disco. Es un hecho, así que se mide.
	//
	// ACÁ SE MIDE LA PRIMERA VEZ, NO LA ÚNICA. `cgStale` se llama POR NODO, así que el camino
	// caliente no puede recorrer el árbol y tiene que leer un campo; pero congelar el valor en el
	// arranque dejaba un hueco medido —el árbol que llega DESPUÉS, por un `git clone` o por el
	// primer archivo de un proyecto nuevo, no se veía nunca—. Lo cierra `remedirArbol`, que
	// re-fija el hecho con lo que el índice ya vio en disco; el por qué de ese momento y no de un
	// reloj está en su comentario.
	s.arbolAusente.Store(arbolAusenteEn(s.projectPath))
	timeout := time.Duration(cfg.RequestTimeoutSeconds * float64(time.Second))
	if timeout <= 0 {
		timeout = 60 * time.Second
	}
	// TLS medio-seteado (solo cert o solo key) es error, no un downgrade silencioso.
	if (cfg.TLSCertFile == "") != (cfg.TLSKeyFile == "") {
		return fmt.Errorf("config TLS incompleta: seteá AMBOS service.tls_cert_file y service.tls_key_file (o ninguno)")
	}
	useTLS := cfg.TLSCertFile != "" && cfg.TLSKeyFile != ""
	if !loopback && !useTLS && !cfg.AllowInsecureToken {
		// Bind remoto con token pero sin TLS: el token viajaría en texto plano.
		// Fail-closed: hay que optar explícitamente (típico tras un proxy que termina TLS).
		return fmt.Errorf("bind no-loopback %q sin TLS: el bearer token viajaría en texto plano. Configurá service.tls_cert_file/tls_key_file, o seteá service.allow_insecure_token: true si un proxy termina TLS por delante", cfg.Addr)
	}
	// Auto-update del cuerpo: validar la raíz ANTES de servir. Sin esto, un valor mal puesto
	// (dir inexistente, o peor, un archivo/dir sensible) quedaría expuesto en el tailnet sin
	// auth o daría 404 mudos. Si es inválido, se deshabilita /body/ y se avisa; si es válido,
	// se loguea la raíz efectiva para que el operador vea qué se está exponiendo.
	bodyDir := strings.TrimSpace(os.Getenv("MUSUBI_BODY_UPDATE_DIR"))
	if bodyDir != "" {
		if fi, err := os.Stat(bodyDir); err != nil || !fi.IsDir() {
			logx.Warn("musubi: MUSUBI_BODY_UPDATE_DIR no es un directorio válido; /body/ deshabilitado", "dir", bodyDir)
			bodyDir = ""
		} else {
			logx.Info("musubi: auto-update del cuerpo habilitado (GET /body/)", "dir", bodyDir)
		}
	}
	srv := &http.Server{
		Addr:    cfg.Addr,
		Handler: s.HTTPHandler(httpOptions{reqTimeout: timeout, token: token, registry: resolver, bodyDir: bodyDir}),
		// Timeouts contra slow-loris y conexiones colgadas. WriteTimeout deja margen
		// sobre el budget por request para no cortar una respuesta legítima a mitad.
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       30 * time.Second,
		WriteTimeout:      timeout + 30*time.Second,
		IdleTimeout:       120 * time.Second,
	}
	if useTLS {
		// EL CERTIFICADO SE ENTREGA POR `GetCertificate` Y NO POR LAS RUTAS DE
		// `ListenAndServeTLS`, y no es estilo: esas rutas se leen UNA SOLA VEZ al arrancar, así
		// que renovar el par en disco no cambiaría nada hasta el próximo reinicio. Con un
		// certificado de 90 días y un timer semanal de renovación, eso convertiría la renovación
		// en teatro — y en la forma más cara del teatro, porque un `openssl x509` sobre el ARCHIVO
		// contestaría «faltan 89 días» mientras los clientes reciben uno vencido. Ver tls_recarga.go.
		cert, err := nuevoCertificadoQueSeRelee(cfg.TLSCertFile, cfg.TLSKeyFile)
		if err != nil {
			return err
		}
		s.certTLS = cert
		// Pinear el piso de TLS explícitamente en vez de heredar el default del stdlib.
		srv.TLSConfig = &tls.Config{MinVersion: tls.VersionTLS12, GetCertificate: cert.GetCertificate}
	}

	logx.Info("musubi: servidor HTTP escuchando", "addr", cfg.Addr, "path", mcpHTTPPath, "tls", useTLS, "auth", token != "")
	// Vigilar el registro para recarga en caliente; el goroutine muere con ctx (mismo shutdown).
	if reload != nil {
		go reload.watch(ctx)
	}
	// El LATIDO PROPIO DE LA FLOTA (S10): sondea a los que no tienen agente, poda las salidas
	// viejas y aplica las políticas. Arranca acá y no en el entrypoint por la misma razón que el
	// watch del registro: recién acá el registro existe, y una política sin registro no tiene a
	// quién nombrar. No-op si el intervalo está en 0 (sondeo desactivado a mano).
	go s.RunFlotaScheduler(ctx)
	// Y EL EMPUJE OTLP (S11), acá y por lo mismo: recién en este punto el registro existe, y un
	// empujador sin registro no tiene a quién nombrar — y un empujador sin principal exportaría la
	// telemetría de todos los tenants. En su PROPIO ticker: la cadencia del export es la del scrape
	// (30 s) y la del sondeo es la del gasto de SSH (5 min). No-op si el empuje está apagado, que
	// es el default.
	go s.RunEmpujeOTLP(ctx)
	// LOS TECHOS DE LAS SHELLS, EN SU PROPIO RELOJ (A136): cierran las sesiones vencidas aunque el
	// barrido de flota esté apagado, que antes las dejaba abiertas para siempre. Es el ÚNICO de
	// estos que el servidor ESPERA al volver, y su pasada es corta: escribe en la base, así que
	// cuando esto vuelve no puede quedar nada suyo escribiendo. Quien llama puede cerrarla enseguida:
	// las pruebas lo hacen siempre, y `musubi serve` al apagarse (si esto vuelve con error sale con
	// os.Exit, sin cerrar nada). El barrido no se espera: uno en vuelo tarda lo que tarden sus
	// sondas SSH. Corre con un contexto propio para poder pararlo también cuando el servidor se cae
	// solo, sin que nadie haya cancelado `ctx`. TestElServidorEsperaAlVigiaDeShellsAlApagarse mide las
	// dos salidas, con la pasada al arrancar frenada, y la pasada de un tick cuando lo apagan.
	ctxTechos, cancelarTechos := context.WithCancel(ctx)
	techosListos := make(chan struct{})
	go func() {
		defer close(techosListos)
		s.RunTechosDeShell(ctxTechos)
	}()
	esperarTechos := func() {
		cancelarTechos()
		<-techosListos
	}
	serveErr := make(chan error, 1)
	go func() {
		if useTLS {
			// LAS RUTAS VAN VACÍAS A PROPÓSITO: con `GetCertificate` puesto, pasarlas haría que
			// el stdlib cargue el par por su cuenta y lo use, dejando el gancho de recarga sin
			// efecto. Vacías, el único camino al certificado es el que se relee.
			serveErr <- srv.ListenAndServeTLS("", "")
		} else {
			serveErr <- srv.ListenAndServe()
		}
	}()

	select {
	case <-ctx.Done():
		// Señal (SIGINT/SIGTERM en el caller): shutdown graceful, drena lo en curso.
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		err := srv.Shutdown(shutdownCtx)
		esperarTechos()
		return err
	case err := <-serveErr:
		// ListenAndServe(TLS) retornó por sí solo (típicamente un fallo de bind). El
		// goroutine no queda colgado: ya envió a serveErr (buffer 1) y termina.
		esperarTechos()
		if errors.Is(err, http.ErrServerClosed) {
			return nil
		}
		return err
	}
}

// isRemoteLegacyTenancy reporta si el server escucharía en un bind NO-loopback en modo "legacy
// admin-federado": sin registro de principals real (registry nil, o solo el bearer legacy sin
// miembros). Es la condición que StrictTenancy rechaza y que el WARNING de arranque hace visible.
func isRemoteLegacyTenancy(loopback bool, registry *PrincipalRegistry) bool {
	return !loopback && (registry == nil || len(registry.principals) == 0)
}

// isLoopbackHost indica si host (con o sin puerto) resuelve a loopback o "localhost".
// Un host vacío (p.ej. ":7717", que escucha en todas las interfaces) NO es loopback.
func isLoopbackHost(host string) bool {
	h := host
	if hostPart, _, err := net.SplitHostPort(host); err == nil {
		h = hostPart
	}
	if h == "" {
		return false
	}
	if h == "localhost" {
		return true
	}
	ip := net.ParseIP(h)
	return ip != nil && ip.IsLoopback()
}

// isLocalOrigin acepta solo Origins loopback (http(s)://127.0.0.1[:port] | localhost).
func isLocalOrigin(origin string) bool {
	u := origin
	if i := strings.Index(u, "://"); i >= 0 {
		u = u[i+3:]
	}
	if i := strings.IndexByte(u, '/'); i >= 0 {
		u = u[:i]
	}
	return isLoopbackHost(u)
}
