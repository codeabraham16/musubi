package mcp

import (
	"context"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"sort"
	"strings"
	"sync/atomic"
	"time"

	"musubi/internal/fleet"

	"gopkg.in/yaml.v3"
)

// principals.go implementa la IDENTIDAD por-principal del cerebro central (Track 16 F1
// 16.1c): un registro de tokens en archivo mapea cada bearer a un principal con proyecto
// y rol. Reemplaza el "un solo token para todo el equipo" por credenciales por-miembro
// revocables (borrás la línea y recargás) con autorización por rol. El archivo guarda el
// SHA-256 del token, NO el token crudo: un leak del registro no entrega credenciales
// usables. Solo aplica en modo `serve` (HTTP); el daemon stdio local no tiene principal
// (agente local confiable → acceso pleno). Sin archivo de registro, el comportamiento es
// el histórico (un único bearer legacy).

// Roles de un principal, en orden de privilegio: reader < writer < admin.
const (
	RoleReader = "reader" // solo tools de lectura
	RoleWriter = "writer" // lectura + tools que mutan
	RoleAdmin  = "admin"  // todo (reservado para operaciones destructivas/mantenimiento)
)

// ALCANCE y AUTORIDAD son EJES INDEPENDIENTES, y el `role` los tenía colapsados en un enum.
//
// El enum sabe expresar "ve lo suyo y escribe lo suyo" (writer) y "ve todo y escribe en todos"
// (admin) — pero NO sabe expresar las dos identidades que un cerebro central de verdad necesita:
//
//   - SALA DE MANDO (el repo de Musubi): VE TODO —para diagnosticar los demás proyectos— pero
//     ESCRIBE SÓLO EN LO SUYO. Con el enum había que darle `admin`, que además lo deja escribir
//     dentro de la memoria de producción de cualquier otro proyecto.
//   - CABINA (el CRM, el gateway): VE TODO y NO ESCRIBE NADA. Con el enum, `reader` no ve más que
//     su propio tenant y `admin` puede escribir en todos: no había término medio.
//
// Separarlos también cierra una fuga real: un `admin` que escribe SIN declarar project_id deja la
// fila SIN ATRIBUIR, y una fila sin atribuir es visible desde TODOS los tenants (ver el filtro de
// recall). Medido en el cerebro real: 2 filas de test contaminando los 3 proyectos.
const (
	ReadOwn = "own" // ve sólo su propio proyecto
	ReadAll = "all" // ve TODOS los proyectos (federado): diagnóstico, cabina, sala de mando

	WriteNone = "none" // no muta nada (cabina de sólo lectura)
	WriteOwn  = "own"  // muta SÓLO su proyecto: la atribución la fija la credencial, no el cliente
	WriteAny  = "any"  // muta cualquier proyecto DECLARÁNDOLO (mantenimiento/reparación)
)

// Principal es una identidad autenticada: quién es, sobre qué proyecto opera, qué VE y qué ESCRIBE.
type Principal struct {
	Name      string
	ProjectID string
	Role      string // conservado para logs y compat; el comportamiento lo deciden Read/Write
	Read      string // ReadOwn | ReadAll
	Write     string // WriteNone | WriteOwn | WriteAny
	// Fleet es el TERCER EJE (track «Control de flota», S3): qué puede pedirle esta persona a
	// qué MÁQUINAS. Read/Write hablan de la memoria y no saben decir «mira las métricas de las
	// 40, ejecuta en tres, no abre la pantalla de ninguna».
	//
	// Es un mapa capacidad -> selectores de máquina (nombres, o el comodín "*"). NIL O AUSENTE
	// SIGNIFICA NINGUNA CAPACIDAD SOBRE NINGUNA MÁQUINA — nunca "todas". Esa asimetría es
	// deliberada y es la valla del track: un admin de la memoria no se convierte, de rebote, en
	// root de la flota. Ver fleet_authz.go.
	Fleet map[fleet.Cap][]string
	// ViveEn: la máquina donde corre quien usa la credencial, tal como se declaró en
	// principals.yaml. Solo informa; no entra en ninguna decisión de autorización.
	ViveEn string
	// ExecAllow ACOTA la capacidad `exec` a una lista de comandos, por máquina (S10, I7-I10).
	// Mapa: selector de máquina (nombre exacto, o "*") -> comandos permitidos (argv[0] exacto).
	//
	// NO OTORGA NADA. Se evalúa DESPUÉS de la compuerta de tres lados, jamás en su lugar: nadie
	// gana acceso por figurar acá. Y vive en la CREDENCIAL y no en el dispositivo a propósito —
	// un techo declarado por la máquina lo declara la máquina que se supone acotada, así que una
	// máquina comprometida se auto-otorgaría todo y el control valdría cero.
	//
	// NIL ⇒ SIN RESTRICCIÓN: `exec` sigue significando exactamente lo que significaba antes de
	// que esta función existiera, así que estrenarla no le rompe la configuración a nadie. Pero
	// NO-NIL ⇒ EXHAUSTIVA: una máquina sin entrada y sin "*" de respaldo no permite nada. La
	// sección entera es el opt-in; una vez adentro, no hay huecos silenciosos.
	ExecAllow map[string][]string
	// Expires es cuándo deja de valer esta credencial. CERO ⇒ no vence.
	//
	// Un token que vale para siempre es lo que un auditor mira primero (SOC2 CC6.1, ISO A.5.17):
	// una credencial filtrada hace tres meses sigue abriendo la puerta hoy, y la única forma de
	// cerrarla es que alguien se acuerde de borrar la línea a mano.
	Expires time.Time
	hash    string // hex del SHA-256 del token (nunca el token crudo)
}

// capsFromRole traduce el rol histórico al par (alcance, autoridad). Es la tabla de
// backward-compat: todo principals.yaml existente sigue significando exactamente lo mismo.
func capsFromRole(role string) (read, write string) {
	switch role {
	case RoleReader:
		return ReadOwn, WriteNone
	case RoleAdmin:
		return ReadAll, WriteAny
	default: // RoleWriter
		return ReadOwn, WriteOwn
	}
}

// caps devuelve las capacidades EFECTIVAS del principal: las declaradas, y si no, las del rol.
//
// El fallback NO es cosmético: el cero de un string es "", así que un Principal construido a mano
// —en un test, o en cualquier código que no pase por el registro— tendría Read/Write vacíos y
// caería en un comportamiento accidental (un reader podría mutar; un admin dejaría de ser
// federado). Con el fallback, un Principal sin capacidades declaradas se comporta EXACTAMENTE como
// dice su rol. Nunca leer p.Read / p.Write directo: leerlos por acá.
func (p *Principal) caps() (read, write string) {
	r, w := capsFromRole(p.Role)
	if p.Read != "" {
		r = p.Read
	}
	if p.Write != "" {
		w = p.Write
	}
	return r, w
}

// PrincipalRegistry es el conjunto de principals cargado del archivo de registro.
type PrincipalRegistry struct {
	principals []Principal
	legacyHash string // SHA-256 del MUSUBI_TOKEN legacy (si hay); actúa como admin federado
	// legacyAciertos cuenta cuántas veces autenticó el bearer legacy desde que arrancó el proceso.
	//
	// EXISTE PARA PODER RETIRARLO. El legacy es un admin federado que no figura en `token list` y
	// no puede vencer, y el ledger de tools no sirve para saber si alguien lo usa: /metrics,
	// /api/* y /api/flota autentican sin pasar por él, así que un cero en el ledger no prueba nada
	// para esas puertas. Este contador sí las ve, porque cuenta en resolve(), que es por donde
	// pasan todas.
	//
	// Es un PUNTERO porque el registro se recarga en caliente: cada recarga arma un
	// PrincipalRegistry nuevo, y el envoltorio le pasa ESTE mismo contador (principals_reload.go).
	// Sin eso, editar principals.yaml lo pondría en cero, y un contador que vuelve a cero cada vez
	// que alguien revoca a otro no puede sostener «lleva siete días sin usarse». Nil en un registro
	// armado a mano (las pruebas): no cuenta.
	legacyAciertos *atomic.Uint64
	// usos lleva, por principal NOMBRADO, cuántas veces autenticó y cuándo fue la última vez. Es el
	// mismo instrumento que legacyAciertos —la señal de «nadie lo usa» con la que se decide retirar
	// una credencial— extendido del único bearer legacy a cada identidad del registro.
	//
	// Se arma UNA vez en loadPrincipals (una entrada por principal, llave = nombre en minúsculas) y
	// su forma NO vuelve a mutar: la recarga en caliente construye un mapa nuevo y le pasa los
	// punteros de los principals que siguen (principals_reload.go), así que resolve() sólo LEE el
	// mapa y muta valores atómicos — sin tomar ningún lock en el camino de autenticación. Nil en un
	// registro armado a mano o legacy-only (no hay principals nombrados que contar).
	usos map[string]*usoStat
}

type principalEntry struct {
	Name        string `yaml:"name"`
	TokenSHA256 string `yaml:"token_sha256"`
	ProjectID   string `yaml:"project_id"`
	Role        string `yaml:"role"`
	// read/write son OPCIONALES: ausentes ⇒ se derivan del rol (capsFromRole). Presentes,
	// MANDAN sobre el rol — es la vía para expresar las identidades que el enum no sabía decir
	// (sala de mando: read=all + write=own; cabina: read=all + write=none).
	Read  string `yaml:"read,omitempty"`
	Write string `yaml:"write,omitempty"`
	// Fleet: capacidad -> lista de máquinas. Opcional; AUSENTE = ninguna capacidad de flota.
	// Los valores son nombres de dispositivo o el comodín "*". Se escribe como lista siempre
	// (`exec: ["*"]`), no como escalar: un tipo por campo evita el YAML que a veces es string y
	// a veces lista, que es de donde salen los parseos frágiles.
	Fleet map[string][]string `yaml:"fleet,omitempty"`
	// ExecAllow acota `exec` a ciertos comandos por máquina. Opcional; AUSENTE = sin restricción
	// (ver el campo homónimo de Principal para por qué la ausencia acá SÍ significa "todo",
	// al revés que en `fleet:`). La clave es un nombre de máquina o "*"; el valor, los argv[0]
	// permitidos, exactos.
	//
	//	fleet_exec_allow:
	//	  nas-casa: ["systemctl", "journalctl"]
	//	  "*":      ["uptime", "df"]
	ExecAllow map[string][]string `yaml:"fleet_exec_allow,omitempty"`
	// Expires es la fecha de vencimiento de la credencial, en RFC3339 (`2026-12-31T23:59:59Z`).
	// Opcional; AUSENTE ⇒ no vence, que es como se comportaba todo el registro hasta hoy y por
	// eso ningún principals.yaml existente cambia de significado al estrenar esto.
	//
	// Es texto y no time.Time acá a propósito: una fecha ilegible tiene que poder DISTINGUIRSE
	// de una ausente, y `yaml` con un time.Time convierte «basura» en «cero» sin decir nada —
	// o sea, convierte un error de configuración en una credencial eterna.
	Expires string `yaml:"expires,omitempty"`
	// CreatedAt / CreatedBy / TokenPrefix son la AUDITORÍA DE ALTA de la credencial. Los tres son
	// OPCIONALES (omitempty): un principals.yaml viejo carga idéntico y sin significado nuevo, y el
	// diff de un alta nueva se limita a las líneas del principal nuevo.
	//   - CreatedAt: cuándo se dio de alta, en RFC3339.
	//   - CreatedBy: QUIÉN la creó — el nombre del principal admin que la minteó por la red, o "cli"
	//     cuando se creó por línea de comandos en el server.
	//   - TokenPrefix: los primeros chars del token crudo (`msb_` + 4). Es un IDENTIFICADOR para
	//     reconocer la credencial en `token list` sin tener el token; NUNCA la credencial —el
	//     SHA-256 sigue siendo el único secreto guardado— y nunca alcanza para autenticar.
	CreatedAt   string `yaml:"created_at,omitempty"`
	CreatedBy   string `yaml:"created_by,omitempty"`
	TokenPrefix string `yaml:"token_prefix,omitempty"`
	// ViveEn es en qué MÁQUINA de la flota corre quien usa esta credencial (p. ej. la Sala vive
	// en davantis-planta). Es DECLARADO, no medido (decisión del dueño, 2026-12-22): sirve para
	// dibujar de qué máquina salió cada orden. No da ni quita ningún permiso. Opcional.
	ViveEn string `yaml:"vive_en,omitempty"`
}

type principalsFileYAML struct {
	Principals []principalEntry `yaml:"principals"`
}

// usoStat es el instrumento de uso de UN principal: cuántas veces autenticó y el instante (unix
// segundos) del último acierto. Los dos campos son atómicos porque resolve() los toca desde
// cualquier goroutine que autentique, sin lock. La resolución de segundos alcanza para la pregunta
// que este dato contesta: «¿cuántos días lleva sin usarse?».
type usoStat struct {
	aciertos   atomic.Uint64
	ultimoUnix atomic.Int64
}

// registrar anota un acierto: suma uno y sella el instante. nil-safe a propósito, para que el hot
// path de resolve() no tenga que chequear si existe la entrada (un registro armado a mano no tiene
// mapa de usos, y leer una llave ausente de un mapa devuelve el puntero nil).
func (u *usoStat) registrar(ahora time.Time) {
	if u == nil {
		return
	}
	u.aciertos.Add(1)
	u.ultimoUnix.Store(ahora.Unix())
}

// UsoIdentidad es la foto (sólo lectura) del uso de un principal, para token_list. No lleva átomos:
// es un valor tomado en un instante, no el contador vivo. UltimoUnix 0 ⇒ nunca autenticó.
type UsoIdentidad struct {
	Aciertos   uint64
	UltimoUnix int64
}

// usoDeIdentidades saca una foto del uso de cada principal nombrado, por nombre en minúsculas.
//
// Es dato SÓLO para admin (lo consume toolTokenList): a diferencia de resumenDeVencimientos, SÍ
// lleva los nombres, y por eso NO alimenta /metrics —una etiqueta `principal=` ahí le entregaría la
// lista de identidades a cualquiera que scrapee (ver principals_metricas.go)—. Incluye a los que
// nunca autenticaron (aciertos 0, ultimo 0): ese cero es justamente la señal de retiro.
func (r *PrincipalRegistry) usoDeIdentidades() map[string]UsoIdentidad {
	if r == nil || len(r.usos) == 0 {
		return nil
	}
	out := make(map[string]UsoIdentidad, len(r.usos))
	for nombre, u := range r.usos {
		out[nombre] = UsoIdentidad{Aciertos: u.aciertos.Load(), UltimoUnix: u.ultimoUnix.Load()}
	}
	return out
}

// hashToken devuelve el SHA-256 hex de un token. Lo usan el registro y (a futuro) el CLI
// que genera credenciales, para guardar/comparar el hash en vez del token crudo.
func hashToken(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}

// loadPrincipals lee el archivo de registro. Si el archivo NO existe devuelve (nil, nil):
// modo legacy (un único bearer), sin error. Un archivo presente pero malformado SÍ es error
// (fail-closed: no arrancar con un registro roto). legacyToken, si no es vacío, se admite
// además como principal admin (backward-compat con el MUSUBI_TOKEN de una sola clave).
func loadPrincipals(path, legacyToken string) (*PrincipalRegistry, error) {
	data, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		if legacyToken == "" {
			return nil, nil
		}
		return &PrincipalRegistry{legacyHash: hashToken(legacyToken), legacyAciertos: new(atomic.Uint64)}, nil
	}
	if err != nil {
		return nil, fmt.Errorf("error al leer el registro de principals %q: %w", path, err)
	}
	var parsed principalsFileYAML
	if err := yaml.Unmarshal(data, &parsed); err != nil {
		return nil, fmt.Errorf("registro de principals %q malformado: %w", path, err)
	}
	reg := &PrincipalRegistry{}
	if legacyToken != "" {
		reg.legacyHash = hashToken(legacyToken)
		reg.legacyAciertos = new(atomic.Uint64)
	}
	seen := make(map[string]bool)
	seenNames := make(map[string]bool)
	for i, p := range parsed.Principals {
		name := strings.TrimSpace(p.Name)
		if name == "" {
			return nil, fmt.Errorf("principal #%d sin 'name' en %q", i+1, path)
		}
		// Unicidad de nombres (Track 18): el nombre es la CLAVE de la cuota por-principal y la
		// identidad en logs/atribución; dos principals homónimos compartirían bucket de cuota y
		// serían ambiguos. Case-insensitive, coherente con el rechazo de duplicados de AddPrincipal.
		lname := strings.ToLower(name)
		if seenNames[lname] {
			return nil, fmt.Errorf("principal %q: nombre duplicado en %q (los nombres deben ser únicos)", name, path)
		}
		seenNames[lname] = true
		h := strings.ToLower(strings.TrimSpace(p.TokenSHA256))
		if len(h) != 64 || !isHex(h) {
			return nil, fmt.Errorf("principal %q: token_sha256 debe ser 64 hex (el SHA-256 del token), no %q", name, p.TokenSHA256)
		}
		if seen[h] {
			return nil, fmt.Errorf("principal %q: token_sha256 duplicado", name)
		}
		seen[h] = true
		role := strings.ToLower(strings.TrimSpace(p.Role))
		switch role {
		case RoleReader, RoleWriter, RoleAdmin:
		case "":
			return nil, fmt.Errorf("principal %q sin 'role' (usá reader|writer|admin)", name)
		default:
			return nil, fmt.Errorf("principal %q: role inválido %q (usá reader|writer|admin)", name, role)
		}
		// Alcance y autoridad: por default se derivan del rol (compat total con los registros
		// existentes); si el YAML los declara, MANDAN sobre el rol.
		read, write := capsFromRole(role)
		if v := strings.ToLower(strings.TrimSpace(p.Read)); v != "" {
			switch v {
			case ReadOwn, ReadAll:
				read = v
			default:
				return nil, fmt.Errorf("principal %q: read inválido %q (usá own|all)", name, v)
			}
		}
		if v := strings.ToLower(strings.TrimSpace(p.Write)); v != "" {
			switch v {
			case WriteNone, WriteOwn, WriteAny:
				write = v
			default:
				return nil, fmt.Errorf("principal %q: write inválido %q (usá none|own|any)", name, v)
			}
		}

		// Tenancy fail-closed (Track 18, ahora expresado sobre los EJES y no sobre el rol): un
		// principal SIN project_id que escriba en "lo suyo" no tiene "lo suyo" ⇒ su escritura caería
		// SIN ATRIBUIR, y una fila sin atribuir la ven TODOS los tenants. Sólo puede no tener
		// proyecto quien no escribe (cabina) o quien declara el proyecto en cada escritura (any).
		projectID := strings.TrimSpace(p.ProjectID)
		if projectID == "" && write == WriteOwn {
			return nil, fmt.Errorf("principal %q: project_id es obligatorio cuando write=own (sin proyecto, su escritura caería sin atribuir y la verían todos los tenants)", name)
		}
		// Un principal ACOTADO a lo suyo (read=own) sin proyecto vería... todo. Fail-closed.
		if projectID == "" && read == ReadOwn {
			return nil, fmt.Errorf("principal %q: project_id es obligatorio cuando read=own (sin proyecto, el recall no tiene a qué acotarse y vería todos los proyectos)", name)
		}
		// Tercer eje (S3): capacidades de flota. Validación estricta acá, en el borde, para que
		// hacia adentro sólo circulen capacidades conocidas — un `fleet: {root: ["*"]}` mal
		// escrito tiene que ser un error de arranque, no un permiso que silenciosamente no
		// aplica (o peor, uno que alguien cree que aplica).
		grants, err := parsearFleet(name, p.Fleet)
		if err != nil {
			return nil, err
		}
		permitidos, err := parsearExecAllow(name, p.ExecAllow)
		if err != nil {
			return nil, err
		}
		// UNA FECHA ILEGIBLE ES UN ERROR DE ARRANQUE, no un principal sin vencimiento.
		//
		// Es la misma regla fail-closed que gobierna el resto de este archivo, y acá importa más
		// que en ningún otro campo: un `expires: 2026-13-45` que se ignorara en silencio
		// produciría exactamente lo contrario de lo que quiso quien lo escribió — una credencial
		// ETERNA donde alguien pidió una que venza. El modo de falla de un typo tiene que ser que
		// el cerebro no arranque, no que la puerta quede abierta para siempre.
		vence, err := parsearVencimiento(name, p.Expires)
		if err != nil {
			return nil, err
		}
		viveEn, err := parsearViveEn(name, p.ViveEn)
		if err != nil {
			return nil, err
		}
		reg.principals = append(reg.principals, Principal{
			Name:      name,
			ProjectID: projectID,
			Role:      role,
			Read:      read,
			Write:     write,
			Fleet:     grants,
			ExecAllow: permitidos,
			Expires:   vence,
			ViveEn:    viveEn,
			hash:      h,
		})
	}
	// Un instrumento de uso por principal nombrado (la misma señal que legacyAciertos, extendida a
	// cada identidad). Se arma acá una vez; la recarga en caliente le pasa los punteros de los que
	// siguen (principals_reload.go) y resolve() sólo muta sus átomos. Llave = nombre en minúsculas,
	// la MISMA con la que arriba se rechazan los duplicados, así que el carry machea sin ambigüedad.
	if len(reg.principals) > 0 {
		reg.usos = make(map[string]*usoStat, len(reg.principals))
		for i := range reg.principals {
			reg.usos[strings.ToLower(reg.principals[i].Name)] = &usoStat{}
		}
	}
	return reg, nil
}

// parsearFleet valida la sección `fleet:` de un principal y la lleva al dominio.
//
// FAIL-CLOSED EN LOS DOS SENTIDOS, y conviene ver que son distintos:
//   - Sección ausente o vacía ⇒ mapa nil ⇒ NINGUNA capacidad. La ausencia nunca significa "todas".
//   - Capacidad desconocida ⇒ ERROR DE ARRANQUE, no se ignora. Un `root: ["*"]` mal escrito que
//     se descartara en silencio deja a alguien creyendo que otorgó algo. Preferible que el
//     servidor se niegue a arrancar con un registro que no significa lo que su autor cree.
//
// Una capacidad declarada con lista VACÍA también es error: `exec: []` se lee como una intención
// a medio escribir, y adivinar cuál era no es tarea del parser.
func parsearFleet(nombrePrincipal string, raw map[string][]string) (map[fleet.Cap][]string, error) {
	if len(raw) == 0 {
		return nil, nil
	}
	out := make(map[fleet.Cap][]string, len(raw))
	for clave, maquinas := range raw {
		c, err := fleet.CapDeConcesion(clave)
		if err != nil {
			return nil, fmt.Errorf("principal %q: capacidad de flota inválida %q (usá metrics, exec, screen, screen:view, shell o audit)", nombrePrincipal, clave)
		}
		limpias := make([]string, 0, len(maquinas))
		for _, m := range maquinas {
			if m = strings.TrimSpace(m); m != "" {
				limpias = append(limpias, m)
			}
		}
		if len(limpias) == 0 {
			return nil, fmt.Errorf("principal %q: la capacidad %q no nombra ninguna máquina (usá [\"*\"] para todas, o quitá la línea para no otorgarla)", nombrePrincipal, clave)
		}
		out[c] = limpias
	}
	return out, nil
}

// parsearViveEn valida el nombre de máquina declarado en `vive_en`. Se exige la forma de un
// nombre de máquina (letras, dígitos, punto, guion y guion bajo) para que un typo con espacios o
// una lista pegada sea error de arranque y no un dato que el panel dibuja mal. NO se comprueba
// que la máquina exista: el inventario vive en la base y este archivo se carga antes.
func parsearViveEn(nombrePrincipal, raw string) (string, error) {
	v := strings.TrimSpace(raw)
	if v == "" {
		return "", nil
	}
	if len(v) > 64 {
		return "", fmt.Errorf("principal %q: vive_en demasiado largo (%d caracteres; es UN nombre de máquina)", nombrePrincipal, len(v))
	}
	for _, r := range v {
		ok := r == '-' || r == '_' || r == '.' || (r >= '0' && r <= '9') || (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z')
		if !ok {
			return "", fmt.Errorf("principal %q: vive_en %q no es un nombre de máquina (solo letras, dígitos, punto, guion y guion bajo)", nombrePrincipal, v)
		}
	}
	return v, nil
}

// parsearExecAllow valida la sección `fleet_exec_allow:` y la lleva al dominio.
//
// LA ASIMETRÍA CON parsearFleet ES DELIBERADA Y CONVIENE VERLA DE FRENTE. Allá la ausencia
// significa NINGUNA capacidad; acá significa NINGUNA restricción. No es una inconsistencia: son
// dos cosas distintas. `fleet:` OTORGA —y lo que otorga tiene que escribirse—; esto RECORTA algo
// que ya fue otorgado. Un recorte que se aplicara por default rompería, el día que se estrena, la
// configuración de todo el que ya tenía `exec` andando.
//
// Lo que sí es igual de estricto es todo lo demás, porque ahí sí se pierden cosas en silencio:
//   - Lista VACÍA (`nas: []`) ⇒ CERO COMANDOS. Nunca "todos". Es el bug clásico de las
//     allowlists, el `len == 0 ⇒ pasa todo` que parece defensivo y es exactamente lo contrario.
//   - Una vez que la sección existe, es EXHAUSTIVA: una máquina sin entrada y sin "*" no permite
//     nada (lo aplica argvPermitido, no este parser).
func parsearExecAllow(nombrePrincipal string, raw map[string][]string) (map[string][]string, error) {
	if len(raw) == 0 {
		return nil, nil // sin sección ⇒ sin restricción
	}
	out := make(map[string][]string, len(raw))
	for maquina, comandos := range raw {
		m := strings.TrimSpace(maquina)
		if m == "" {
			return nil, fmt.Errorf("principal %q: fleet_exec_allow tiene una clave vacía (usá el nombre de una máquina, o \"*\")", nombrePrincipal)
		}
		limpios := make([]string, 0, len(comandos))
		for _, c := range comandos {
			if c = strings.TrimSpace(c); c != "" {
				limpios = append(limpios, c)
			}
		}
		// Una lista vacía es LEGAL y significa cero comandos: es cómo se apaga `exec` sobre una
		// máquina puntual sin sacarla de la concesión. Se acepta y NO se descarta la clave —
		// descartarla la volvería "sin entrada", que con "*" presente significaría otra cosa.
		out[m] = limpios
	}
	return out, nil
}

// avisosDeInterpretes devuelve las líneas de advertencia para allowlists que contienen un
// intérprete. NO es un error: `bash` en una allowlist puede ser justo lo que alguien quiso. Pero
// una allowlist se escribe una vez y se lee dentro de dos años, y para entonces `["sh"]` se lee
// como una restricción cuando en realidad no restringe nada (I10b).
//
// Devuelve strings en vez de logear para que sea una función pura y se pueda probar.
func avisosDeInterpretes(p Principal) []string {
	var avisos []string
	for maquina, comandos := range p.ExecAllow {
		for _, c := range comandos {
			if fleet.EsInterprete(c) {
				avisos = append(avisos, fmt.Sprintf(
					"principal %q, máquina %q: la allowlist permite %q, que puede LANZAR cualquier otro comando — esa entrada no restringe nada",
					p.Name, maquina, c))
			}
		}
	}
	sort.Strings(avisos) // el recorrido de un mapa es aleatorio; un log que cambia de orden en cada arranque no se puede diffear
	return avisos
}

// impactoDeNombre recorre el registro buscando quién NOMBRA esta máquina (A64).
//
// NO cuenta el comodín `*`: una concesión sobre todas las máquinas sobrevive a cualquier rename y
// listarla sería ruido que tapa lo que sí importa. Lo que importa es exactamente lo que se rompe:
// las que nombran a ESTA.
//
// LAS DOS LISTAS SE LEEN CON LA MISMA GRAMÁTICA, fleet.SelectorNombra (A131·T3 y su revisión). Una
// clave de `fleet_exec_allow` es un selector de máquina igual que los de `fleet:` —un nombre exacto
// o el comodín—, y la lista de allowlists la buscaba por su cuenta, `p.ExecAllow[device]`. Para una
// máquina que se llama `*` (NombreDeDeviceValido lo deja) eso encontraba la entrada del COMODÍN y la
// listaba como «se rompe», mientras la lista de concesiones, corregida por T3, ya no listaba la
// concesión `*` de la misma persona: el mismo informe con dos criterios. Medido en la revisión con
// una sonda sobre la punta de T3: `Concesiones=[]` y `Allowlists=["op"]` para un `op` con `exec:
// ["*"]` y `fleet_exec_allow: {"*": …}`. Exposición: 0, ninguna máquina del cerebro se llama `*`
// (auditoría A131: altura-db, davantis-1, gio, musubi-server).
//
// Y LA DE ALLOWLISTS LA BUSCA fleet.EntradaDeAllowlist, LA MISMA QUE LA COMPUERTA (revisión 2). El
// recorrido con SelectorNombra que dejó la revisión leía bien la clave, pero la compuerta
// (argvPermitido) seguía buscándola por su cuenta y sin recortar: con una clave ` davantis `, este
// informe avisaba que el rename rompía una allowlist que la compuerta ni siquiera encontraba. Ahora
// «la entrada que nombra a esta máquina» es una sola respuesta para los tres que la preguntan.
func (r *PrincipalRegistry) impactoDeNombre(device string) ImpactoDeNombre {
	var imp ImpactoDeNombre
	if r == nil || strings.TrimSpace(device) == "" {
		return imp
	}
	for i := range r.principals {
		p := &r.principals[i]
		for _, selectores := range p.Fleet {
			for _, sel := range selectores {
				// La MISMA gramática que la compuerta (fleet.SelectorAlcanza, vía SelectorNombra): el
				// informe dice qué se rompe con el rename, y sólo lo sabe si lee el selector igual que
				// quien lo aplica (A131·T3).
				if fleet.SelectorNombra(sel, device) {
					imp.Concesiones = append(imp.Concesiones, p.Name)
					goto allow
				}
			}
		}
	allow:
		if _, nombrada, _ := fleet.EntradaDeAllowlist(p.ExecAllow, device); nombrada {
			imp.Allowlists = append(imp.Allowlists, p.Name)
		}
	}
	return imp
}

// AccesoDeDevice dice QUIÉN PUEDE APROBAR sobre una máquina, y existe porque encender los cuatro
// ojos sin saberlo es poner un control a ciegas.
//
// musubi_fleet_require_approval avisaba EN PROSA que «con un solo par de ojos la máquina queda
// sin acceso interactivo», y dejaba que el admin lo averiguara leyendo principals.yaml a mano.
// Medido el 2026-09-24 en el central: sobre la máquina de un tercero, las únicas dos credenciales
// con `screen` eran del dueño, y `exec` —71 de las 79 órdenes de esa semana; las otras 8 eran
// avisos— no pasa por esta puerta. Encenderla ahí deja en la bitácora un control que se ve puesto
// y no lo está.
//
// SON CREDENCIALES, NO PERSONAS. principals.yaml no tiene ningún campo que diga de quién es cada
// token, así que dos nombres acá pueden ser la misma persona con dos tokens. Por eso que no haya
// candado NO es un verde, y la tool lo dice siempre al lado de esta lista.
type AccesoDeDevice struct {
	// PorCap son, para cada capacidad que una puerta de cuatro ojos consume (capsQueSeAprueban) y
	// la máquina admite, las credenciales VIGENTES que la tienen sobre ella: las únicas que pueden
	// pedir esa sesión y las únicas que pueden aprobársela a otro. Una capacidad que la máquina no
	// admite no figura; una que admite y nadie tiene figura con la lista vacía.
	PorCap map[fleet.Cap][]string
	// Candado son las capacidades de PorCap con MENOS DE DOS credenciales: ahí la marca no vuelve
	// lento el acceso, lo cierra. Se calcula acá y no en la tool para que el umbral viva en un
	// solo lugar, al lado de la lista que cuenta.
	Candado []fleet.Cap
	// ExecSinAcotar son las credenciales con `exec` sobre esta máquina sin allowlist, o con un
	// intérprete en ella. Es la puerta de atrás: cuatro ojos no cubre `exec`, y un `powershell`
	// permitido es una shell con otro nombre y sin segunda persona.
	ExecSinAcotar []string
}

// capsQueSeAprueban son las capacidades que UNA PUERTA CONSUME DE VERDAD —las que recibe
// puertaDeCuatroOjos: `shell` en methods_shell.go y `screen` en methods_pantalla.go—, en el
// orden en que se informan, de la más cara a la más barata.
//
// `screen:view` NO VA, aunque fleet.CapAprobable la acepte. Ningún camino abre una sesión de sólo
// mirar: la tool de pantalla exige `screen` y pide la aprobación como `screen`. Listarla nombraba
// aprobadores para una puerta que no existe —una credencial con sólo `screen:view` figuraba como
// aprobadora y no puede resolver ninguna solicitud real— y, en una máquina cuya única capacidad
// interactiva es `screen:view`, tapaba `sin_camino_aprobable`: la marca se leía como un control
// puesto sin frenar nada. Si algún día hay sesión de sólo mirar con su puerta, entra acá junto
// con esa llamada.
//
// Se filtra igual con fleet.CapAprobable: si una de éstas deja de ser aprobable, sale del informe
// sola en vez de prometer un control que el código ya no aplica.
var capsQueSeAprueban = []fleet.Cap{fleet.CapShell, fleet.CapScreen}

// accesoSobre invierte principals.yaml para UNA máquina: quién tiene cada capacidad que pasa por
// cuatro ojos sobre ella y a quién le queda `exec` sin acotar. Sólo lee; no escribe ni toma candado.
//
// USA LA MISMA COMPUERTA QUE LA APROBACIÓN, PuedeSobreDevice, y no una copia de sus reglas: la
// lista tiene que ser exactamente la de quienes toolFleetApprove dejaría pasar. Una regla
// repetida acá se desincroniza el día que cambie allá, y el informe empezaría a nombrar
// aprobadores que la puerta rechaza.
//
// LAS VENCIDAS NO CUENTAN. PuedeSobreDevice no mira el vencimiento —lo mira resolve, al
// autenticar—, así que sin este filtro una credencial que ya no abre la puerta figuraría como el
// segundo par de ojos, y el candado real se leería como «dos aprobadores».
func (r *PrincipalRegistry) accesoSobre(d fleet.Device) AccesoDeDevice {
	acc := AccesoDeDevice{PorCap: map[fleet.Cap][]string{}}
	if r == nil {
		return acc
	}
	ahora := ahoraParaVencimiento()
	vigentes := make([]*Principal, 0, len(r.principals))
	for i := range r.principals {
		if p := &r.principals[i]; !p.Vencida(ahora) {
			vigentes = append(vigentes, p)
		}
	}
	for _, c := range capsQueSeAprueban {
		if !fleet.CapAprobable(c) || !d.Permite(c) {
			continue
		}
		// Vacía y no nil: en la respuesta, «nadie» tiene que leerse `[]` y no `null`.
		nombres := []string{}
		for _, p := range vigentes {
			if !PuedeSobreDevice(p, d, c) {
				continue
			}
			nombres = append(nombres, p.Name)
		}
		acc.PorCap[c] = nombres
		// Cuatro ojos pide DOS credenciales distintas: una pide y la otra aprueba. Con una sola,
		// nadie puede aprobarle a nadie; con cero, nadie puede ni pedir.
		if len(nombres) < 2 {
			acc.Candado = append(acc.Candado, c)
		}
	}
	for _, p := range vigentes {
		if !PuedeSobreDevice(p, d, fleet.CapExec) {
			continue
		}
		// comandosPermitidos da la lista EFECTIVA sobre esta máquina —la de su nombre, o la de
		// "*"—, la misma que aplica argvPermitido. Sin sección no hay techo; con un intérprete
		// adentro, el techo no acota nada.
		lista, acotada := comandosPermitidos(p, d)
		if !acotada || algunInterprete(lista) {
			acc.ExecSinAcotar = append(acc.ExecSinAcotar, p.Name)
		}
	}
	return acc
}

// algunInterprete dice si una allowlist deja lanzar cualquier cosa. Mismo criterio que
// avisosDeInterpretes: `bash` permitido no es una restricción, es la ausencia de una.
func algunInterprete(lista []string) bool {
	for _, c := range lista {
		if fleet.EsInterprete(c) {
			return true
		}
	}
	return false
}

// porNombre resuelve un principal por su nombre declarado PARA ACTUAR CON SU AUTORIDAD. Lo usan
// las POLÍTICAS de flota (S10) y el empuje OTLP, que no presentan un token: nombran a alguien de
// principals.yaml y ejecutan/exportan en su nombre.
//
// NIEGA LA CREDENCIAL VENCIDA, Y ACÁ ES DONDE VA ESA GUARDA. El vencimiento ya se miraba en
// resolve() y NO acá, y eso dejaba abierto el agujero exacto que el vencimiento existe para
// cerrar: al contratista vencido se le cerraba el bearer y las políticas le seguían corriendo
// comandos en su nombre, para siempre, sin que nadie tuviera que acordarse de nada.
//
// Va en el LOOKUP y no en cada llamador a propósito, por el mismo motivo que en resolve: acá es
// donde una credencial deja de ser una identidad. Repartida entre los llamadores, el que se
// olvide no falla — pasa. Y este bug ES ese olvido, ya cometido una vez: había cinco sitios de
// llamada y ninguno miraba el vencimiento.
//
// Quien necesite VER una credencial vencida (para listarla, o para explicar por qué algo no anda)
// tiene porNombreAunqueVencida, con ese nombre y no con éste.
//
// Devuelve una COPIA. Sin ella, quien la reciba tendría un puntero al snapshot vigente del
// registro, y el registro se recarga en caliente cada 10 s: una política podría quedarse
// evaluando contra una credencial que ya se revocó. Con copia, cada evaluación resuelve de nuevo.
func (r *PrincipalRegistry) porNombre(nombre string) (*Principal, bool) {
	p, existe := r.porNombreAunqueVencida(nombre)
	if !existe || p.Vencida(ahoraParaVencimiento()) {
		return nil, false
	}
	return p, true
}

// porNombreAunqueVencida es el mismo lookup SIN la guarda de vencimiento, y su nombre lo dice
// para que usarlo sea una decisión y no un descuido.
//
// Existe porque hay dos usos legítimos de una credencial muerta, y los dos son de DIAGNÓSTICO,
// nunca de acción:
//
//   - EXPLICAR: una política que dejó de actuar tiene que poder decir «venció el 1-6» en vez de
//     «no está en principals.yaml», que es mentira y manda a buscar donde no está el problema.
//   - VALIDAR AL ARRANCAR: que una fecha que pasó anoche impida ARRANCAR al cerebro entero
//     convertiría una degradación (una política inerte, ya avisada y contada) en una caída total.
//
// Ninguno de los dos ejecuta nada. Si estás por usar esto para decidir si algo puede actuar,
// el que querés es porNombre.
func (r *PrincipalRegistry) porNombreAunqueVencida(nombre string) (*Principal, bool) {
	for i := range r.principals {
		if r.principals[i].Name == nombre {
			cp := r.principals[i]
			return &cp, true
		}
	}
	return nil, false
}

// resolve autentica un bearer contra el registro. Devuelve el principal y true si el token
// matchea una entrada; el token legacy matchea como principal admin ("legacy"). La
// comparación es en tiempo constante (no filtra por timing qué entrada matcheó).
// parsearVencimiento lleva el `expires:` del YAML al dominio. Vacío ⇒ cero ⇒ no vence.
func parsearVencimiento(nombre, valor string) (time.Time, error) {
	valor = strings.TrimSpace(valor)
	if valor == "" {
		return time.Time{}, nil
	}
	t, err := time.Parse(time.RFC3339, valor)
	if err != nil {
		return time.Time{}, fmt.Errorf("principal %q: `expires: %s` no es una fecha RFC3339 (ej: 2026-12-31T23:59:59Z): %w", nombre, valor, err)
	}
	return t, nil
}

// ahoraParaVencimiento es el reloj del registro, como variable para que las pruebas puedan fijarlo.
// Una prueba de vencimiento contra el reloj real o duerme, o depende de fechas escritas a mano que
// caducan — y una prueba que empieza a fallar sola en 2027 se borra en vez de arreglarse.
var ahoraParaVencimiento = time.Now

// Vencida dice si la credencial ya no vale. Cero ⇒ nunca vence.
func (p Principal) Vencida(ahora time.Time) bool {
	return !p.Expires.IsZero() && !ahora.Before(p.Expires)
}

func (r *PrincipalRegistry) resolve(token string) (*Principal, bool) {
	if token == "" {
		return nil, false
	}
	h := hashToken(token)
	var match *Principal
	for i := range r.principals {
		if subtle.ConstantTimeCompare([]byte(h), []byte(r.principals[i].hash)) == 1 {
			match = &r.principals[i]
		}
	}
	if match != nil {
		// EL VENCIMIENTO SE MIRA ACÁ Y NO EN LA COMPUERTA: acá es donde una credencial deja de
		// ser una identidad. Mirarlo más arriba dejaría a cada llamador con la obligación de
		// acordarse, y el que se olvide no falla — pasa.
		//
		// Devuelve el MISMO (nil, false) que un token desconocido, a propósito: distinguir
		// «vencido» de «no existe» le diría a quien prueba tokens que ése existió alguna vez.
		if match.Vencida(ahoraParaVencimiento()) {
			return nil, false
		}
		// Acierto de un principal NOMBRADO: la misma señal que legacyAciertos lleva del bearer
		// legacy, ahora por identidad, para poder retirar un token que nadie usa. Va DESPUÉS del
		// loop de ConstantTimeCompare (no toca su tiempo constante) y sólo LEE el mapa inmutable y
		// muta átomos —registrar es nil-safe y leer una llave ausente de un mapa (o de uno nil) da
		// el puntero nil—, así que no toma ningún lock. El reloj se vuelve a leer acá a propósito:
		// así el `if match.Vencida(...)` de arriba queda idéntico a su forma histórica (hay un
		// sabotaje anclado a ese bloque), y una segunda lectura sólo cambia last_used en el borde
		// de un segundo, que ya es aproximado.
		r.usos[strings.ToLower(match.Name)].registrar(ahoraParaVencimiento())
		return match, true
	}
	if r.legacyHash != "" && subtle.ConstantTimeCompare([]byte(h), []byte(r.legacyHash)) == 1 {
		if r.legacyAciertos != nil {
			r.legacyAciertos.Add(1)
		}
		read, write := capsFromRole(RoleAdmin)
		return &Principal{Name: "legacy", Role: RoleAdmin, Read: read, Write: write}, true
	}
	return nil, false
}

// ResumenVencimientos es lo que /metrics publica del registro: CUÁNTAS y CUÁNDO, nunca QUIÉNES.
//
// Sin nombres a propósito: la lista de identidades es un dato sólo para admin (toolTokenList lo
// trata así), y una etiqueta `principal=` en /metrics se la entregaría a quien scrapee. La alerta
// dice que hay una por vencer; cuál es, lo dice `musubi token list`.
type ResumenVencimientos struct {
	// Proximo es lo que le queda a la próxima en vencer, entre las que TODAVÍA valen. Sólo tiene
	// sentido con HayProximo: sin ninguna fecha futura no hay «próxima», y un cero acá se leería
	// como «vence en este instante».
	Proximo    time.Duration
	HayProximo bool
	// Vencidas cuenta las que ya no autentican. SinVencimiento, las que no vencen nunca.
	Vencidas       int
	SinVencimiento int
	// Legacy dice si el cerebro admite el bearer legacy (MUSUBI_TOKEN): admin federado, fuera de
	// `token list` y sin vencimiento posible. LegacyAciertos, cuántas veces autenticó.
	Legacy         bool
	LegacyAciertos uint64
	// RecargaFallando y RecargasFallidas los llena sólo el envoltorio recargable: el archivo
	// cambió y la relectura se rechazó, así que el registro que autentica NO es el del disco.
	RecargaFallando  bool
	RecargasFallidas uint64
}

// resumenDeVencimientos resume el snapshot contra un reloj dado.
func (r *PrincipalRegistry) resumenDeVencimientos(ahora time.Time) ResumenVencimientos {
	var res ResumenVencimientos
	if r == nil {
		return res
	}
	for i := range r.principals {
		p := &r.principals[i]
		switch {
		case p.Expires.IsZero():
			res.SinVencimiento++
			continue
		case p.Vencida(ahora):
			// LA VENCIDA NO ENTRA AL MÍNIMO. Si entrara, la próxima en vencer sería una que ya
			// venció: el número saldría negativo y la alerta de «por vencer» quedaría sonando
			// para siempre por una fila muerta, tapando a la que de verdad se está por caer.
			res.Vencidas++
			continue
		}
		queda := p.Expires.Sub(ahora)
		if !res.HayProximo || queda < res.Proximo {
			res.Proximo, res.HayProximo = queda, true
		}
	}
	res.Legacy = r.legacyHash != ""
	if r.legacyAciertos != nil {
		res.LegacyAciertos = r.legacyAciertos.Load()
	}
	return res
}

// recallScopeFor deriva el ALCANCE del recall del principal: read=all ⇒ FEDERADO (ve todos los
// proyectos: sala de mando, cabina, diagnóstico); read=own ⇒ ACOTADO a su project_id. Sin
// principal (stdio local) ⇒ sin scope (federado, comportamiento histórico de confianza local).
// El project_id sale de la CREDENCIAL, no lo auto-declara el cliente.
func recallScopeFor(p *Principal) (projectScope string, federate bool) {
	if p == nil {
		return "", false
	}
	if read, _ := p.caps(); read == ReadAll {
		return "", true
	}
	return p.ProjectID, false
}

// canCall decide si el principal puede invocar una tool según su AUTORIDAD (no su alcance): quien
// no escribe (write=none) sólo puede tools de lectura, VEA LO QUE VEA. Eso es exactamente la
// cabina: el CRM y el gateway ven los 3 proyectos y no pueden mutar ninguno.
func (p *Principal) canCall(readOnly bool) bool {
	if p == nil {
		return true // stdio local (sin principal): confianza local, acceso pleno
	}
	if _, write := p.caps(); write == WriteNone {
		return readOnly
	}
	return true
}

// isAdmin indica si el principal puede correr operaciones DESTRUCTIVAS/GLOBALES (mantenimiento,
// reparación con apply): sólo el rol admin, que la doc reserva justo para eso. Sin principal (stdio
// local) ⇒ true (confianza local). Un write=own/any NO es admin: sin esta guarda cualquier writer
// podía disparar maintain/doctor-repair sobre TODA la base multi-tenant (auditoría 2026-07-26 #8).
func (p *Principal) isAdmin() bool {
	return p == nil || p.Role == RoleAdmin
}

// writeOriginFor decide a QUÉ PROYECTO se atribuye una escritura, dado lo que declaró el cliente.
// Es la guarda de atribución, y es fail-closed:
//
//   - write=own  ⇒ SIEMPRE su propio proyecto. Se IGNORA lo que declare el cliente: un principal
//     acotado no puede plantar memoria en el tenant de otro (ni dejarla sin atribuir).
//   - write=any  ⇒ el proyecto DECLARADO. Si no declara ninguno, cae al suyo; si tampoco tiene,
//     es un error: una escritura sin atribuir la ven TODOS los tenants, y eso ya contaminó el
//     cerebro real con 2 filas visibles desde los 3 proyectos. Antes esto pasaba en silencio.
//
// ok=false ⇒ rechazar la escritura (el caller responde -32001).
func writeOriginFor(p *Principal, declared string) (origin string, ok bool) {
	if p == nil {
		return declared, true // stdio local: confianza local, el engine estampa su project_id
	}
	if _, write := p.caps(); write != WriteAny {
		return p.ProjectID, true
	}
	if declared = strings.TrimSpace(declared); declared != "" {
		return declared, true
	}
	if p.ProjectID != "" {
		return p.ProjectID, true
	}
	return "", false
}

// isHex reporta si s es solo dígitos hexadecimales.
func isHex(s string) bool {
	for _, c := range s {
		if !((c >= '0' && c <= '9') || (c >= 'a' && c <= 'f')) {
			return false
		}
	}
	return len(s) > 0
}

// --- principal en el contexto del request ---

type principalCtxKey struct{}

// withPrincipal adjunta el principal autenticado al contexto del request (lo setea el
// transporte HTTP tras autenticar; el dispatch lo lee para autorizar).
func withPrincipal(ctx context.Context, p *Principal) context.Context {
	return context.WithValue(ctx, principalCtxKey{}, p)
}

// principalFrom devuelve el principal del contexto, o nil si no hay (p.ej. stdio local).
func principalFrom(ctx context.Context) *Principal {
	p, _ := ctx.Value(principalCtxKey{}).(*Principal)
	return p
}

// authorFrom deriva la atribución por PERSONA (C5.1) de la credencial: el nombre del principal,
// salvo nil (stdio/local sin auth) o el admin legacy (Name=="legacy", token único sin identidad de
// persona) ⇒ "". Un admin NOMBRADO conserva su nombre. Nunca se toma del cliente: es autoridad
// server-side, así que un payload entrante no puede falsificar el autor (sellado en el central).
func authorFrom(p *Principal) string {
	if p == nil || p.Name == "legacy" {
		return ""
	}
	return p.Name
}

// autorizaPorAccion dice si una llamada a una tool que NO es readOnly cuenta como lectura para
// la AUTORIZACIÓN porque su `action` es una de las que la tool declaró de sólo lectura
// (accionesDeLectura). Es lo que deja a la cabina —un reader read=all, write=none— ver el
// tablero (musubi_work status) sin poder reclamar ni completar unidades.
//
// Sólo a read=all, a propósito: la pizarra de musubi_work NO está acotada por proyecto (status
// sin batch devuelve el batch activo de cualquiera), así que abrirla a un read=own le mostraría
// lo de otros tenants. Un read=own queda exactamente como antes: rechazado.
//
// La action se lee igual que el handler: con TrimSpace. Una action vacía, desconocida o con
// argumentos ilegibles NO autoriza (fail-closed): el handler decidiría otra cosa.
func (s *McpServer) autorizaPorAccion(p *Principal, tool string, raw json.RawMessage) bool {
	acciones := s.toolAccionesLectura[tool]
	if p == nil || len(acciones) == 0 {
		return false
	}
	if read, _ := p.caps(); read != ReadAll {
		return false
	}
	var args struct {
		Action string `json:"action"`
	}
	if len(raw) == 0 || json.Unmarshal(raw, &args) != nil {
		return false
	}
	return acciones[strings.TrimSpace(args.Action)]
}
