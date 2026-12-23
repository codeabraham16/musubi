package fleet

// archivos.go es el DOMINIO de pasar archivos entre el cerebro y una máquina (panel de la flota,
// etapa 4c, C1). Las decisiones son del dueño, 2026-12-23, y cada una tiene su porqué:
//
//   - 4c-1 CARPETA FIJA. El agente corre como root/SYSTEM: si se pudiera bajar de cualquier
//     ruta, `files:get` equivaldría a leer toda la máquina (claves, credenciales, datos de
//     clientes). Lo que se manda cae en la carpeta de entrega y sólo se baja lo que está ahí.
//     El nombre es un NOMBRE, nunca una ruta (ValidarNombreArchivo).
//   - 4c-2 TOPE DE 100 MB por archivo (ArchivoMaxBytes). El cerebro lo guarda mientras viaja.
//   - 4c-3 DOS CAPACIDADES, files:put y files:get (device.go).
//   - 4c-4 LA MISMA REGLA DE CONSENTIMIENTO QUE LA CONSOLA: prohibido veta, avisa avisa, pide
//     pregunta y espera el sí.
//   - 4c-5 DOS CANDADOS: la máquina y la credencial (PuedeSobreDevice).
//
// EL CANAL: el cerebro encola `musubi:archivo:poner <id>` o `musubi:archivo:traer <id>` por la
// cola de comandos de siempre; el agente baja o sube el contenido por HTTP con su token de
// máquina (/fleet/files/agent/*), y lo verifica con el sha256 antes de dar el archivo por bueno.

import (
	"errors"
	"fmt"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
)

const (
	// ArchivoMaxBytes es el tope por archivo (decisión 4c-2).
	ArchivoMaxBytes = 100 << 20
	// ArchivoNombreMax es el largo máximo del nombre, en bytes: entra en cualquier sistema de
	// archivos sin tocar el límite de 255.
	ArchivoNombreMax = 200
	// ArchivoVidaMax es cuánto puede esperar una transferencia sin terminar antes de darse por
	// vencida. Cubre el pedido de permiso (AvisoTimeout) y una subida lenta desde la casa.
	ArchivoVidaMax = 2 * time.Hour
	// ArchivoRetencion es cuánto guarda el cerebro el contenido de una transferencia TERMINADA
	// (lo que se bajó, para que alguien lo descargue). Después se borra del disco y la fila queda
	// como constancia.
	ArchivoRetencion = 24 * time.Hour
	// CapverArchivos es el contrato mínimo del agente que sabe atender archivos (C2). A una
	// máquina con un agente anterior no se le encola nada: lo tomaría como un comando del host.
	CapverArchivos = 5
)

// Las rutas del AGENTE. Viven en el dominio porque las usan los dos extremos —el cerebro las
// sirve (internal/mcp/archivos.go) y el agente las pide (internal/fleet/entrega)— y una ruta
// escrita dos veces es un 404 esperando a pasar.
const (
	RutaArchivoAgenteInfo      = "/fleet/files/agent/info"
	RutaArchivoAgenteContenido = "/fleet/files/agent/content"
	RutaArchivoAgenteSubir     = "/fleet/files/agent/upload"
	RutaArchivoAgenteTerminar  = "/fleet/files/agent/done"
	// CabeceraHuella es la huella sha256 (hex) que acompaña al contenido en los dos sentidos.
	CabeceraHuella = "X-Musubi-SHA256"
)

// Las operaciones internas del canal. Viven en cronologia.go con las demás (OpArchivoPoner y
// OpArchivoTraer) porque la clasificación de la cronología las necesita.

// SentidoArchivo dice hacia dónde va el archivo.
type SentidoArchivo string

const (
	ArchivoPoner SentidoArchivo = "poner" // del cerebro a la máquina (files:put)
	ArchivoTraer SentidoArchivo = "traer" // de la máquina al cerebro (files:get)
)

// CapDeSentido es la capacidad que hace falta para cada sentido. Total: un sentido desconocido no
// pide ninguna, y el llamador lo rechaza.
func CapDeSentido(s SentidoArchivo) (Cap, bool) {
	switch s {
	case ArchivoPoner:
		return CapFilesPut, true
	case ArchivoTraer:
		return CapFilesGet, true
	}
	return "", false
}

// EstadoArchivo es dónde está una transferencia.
type EstadoArchivo string

const (
	ArchivoEsperandoPermiso EstadoArchivo = "esperando_permiso" // la máquina está en `pide`
	ArchivoPendiente        EstadoArchivo = "pendiente"         // encolado, el agente no lo tomó
	ArchivoTerminado        EstadoArchivo = "terminado"         // llegó y el sha256 coincide
	ArchivoFallido          EstadoArchivo = "fallido"           // el agente o el canal fallaron
	ArchivoSinPermiso       EstadoArchivo = "sin_permiso"       // dijeron que no, o nadie contestó
	ArchivoVencido          EstadoArchivo = "vencido"           // pasó ArchivoVidaMax sin terminar
)

// Terminal dice si la transferencia ya no cambia.
func (e EstadoArchivo) Terminal() bool {
	switch e {
	case ArchivoTerminado, ArchivoFallido, ArchivoSinPermiso, ArchivoVencido:
		return true
	}
	return false
}

// Transferencia es UN archivo que va o viene. La fila es también la bitácora: quién, qué máquina,
// qué archivo, cuánto pesa y su huella.
type Transferencia struct {
	ID        string
	DeviceID  string
	ProjectID string
	Principal string
	Sentido   SentidoArchivo
	Nombre    string
	Tamano    int64  // bytes; 0 en un `traer` hasta que el agente lo sube
	SHA256    string // hex; vacío en un `traer` hasta que el agente lo sube
	Estado    EstadoArchivo
	// Consentimiento es lo que contestó la persona de la máquina, si se le preguntó.
	Consentimiento RespuestaAviso
	Creada         time.Time
	Vence          time.Time
	Terminada      time.Time
	Error          string
	// Borrado dice si el contenido ya no está en el disco del cerebro (se entregó, venció o pasó
	// la retención). La fila queda.
	Borrado bool
}

// Vencida dice si una transferencia que no terminó ya pasó su techo.
func (t Transferencia) Vencida(ahora time.Time) bool {
	return !t.Estado.Terminal() && !t.Vence.IsZero() && ahora.After(t.Vence)
}

// EstadoActual es el estado a MOSTRAR: el vencimiento se deriva al leer, igual que en los comandos.
func (t Transferencia) EstadoActual(ahora time.Time) EstadoArchivo {
	if t.Vencida(ahora) {
		return ArchivoVencido
	}
	return t.Estado
}

var (
	ErrNombreArchivo  = errors.New("nombre de archivo inválido")
	ErrArchivoGrande  = fmt.Errorf("el archivo pasa el tope de %d MB", ArchivoMaxBytes>>20)
	ErrArchivoVacio   = errors.New("el archivo está vacío")
	ErrSHA256Invalido = errors.New("sha256 inválido: tienen que ser 64 caracteres hex")
)

// nombresReservadosWindows son los que Windows trata como dispositivos con cualquier extensión.
var nombresReservadosWindows = map[string]bool{
	"con": true, "prn": true, "aux": true, "nul": true,
	"com1": true, "com2": true, "com3": true, "com4": true, "com5": true, "com6": true, "com7": true, "com8": true, "com9": true,
	"lpt1": true, "lpt2": true, "lpt3": true, "lpt4": true, "lpt5": true, "lpt6": true, "lpt7": true, "lpt8": true, "lpt9": true,
}

// ValidarNombreArchivo devuelve el nombre si es un NOMBRE de archivo que no puede salir de la
// carpeta de entrega en ningún sistema. Es la valla de la decisión 4c-1, y por eso es estricta y
// rechaza en vez de «limpiar»: un nombre retocado en silencio es un archivo que aparece con otro
// nombre del que pidió quien lo mandó.
//
// Rechaza: vacío; más de ArchivoNombreMax bytes; UTF-8 inválido; `/`, `\`, `:` (unidad y flujos
// alternos de Windows); controles; `.` y `..`; empezar con `-` (se leería como opción); terminar
// en punto o espacio (Windows los recorta y el nombre cambia); los reservados de Windows.
func ValidarNombreArchivo(nombre string) (string, error) {
	if nombre == "" {
		return "", fmt.Errorf("%w: vacío", ErrNombreArchivo)
	}
	if len(nombre) > ArchivoNombreMax {
		return "", fmt.Errorf("%w: %d bytes (máximo %d)", ErrNombreArchivo, len(nombre), ArchivoNombreMax)
	}
	if !utf8.ValidString(nombre) {
		return "", fmt.Errorf("%w: no es UTF-8 válido", ErrNombreArchivo)
	}
	if nombre == "." || nombre == ".." {
		return "", fmt.Errorf("%w: %q", ErrNombreArchivo, nombre)
	}
	if strings.HasPrefix(nombre, "-") {
		return "", fmt.Errorf("%w: no puede empezar con «-»", ErrNombreArchivo)
	}
	if strings.HasSuffix(nombre, ".") || strings.HasSuffix(nombre, " ") {
		return "", fmt.Errorf("%w: no puede terminar en punto ni en espacio", ErrNombreArchivo)
	}
	for _, r := range nombre {
		if r == '/' || r == '\\' || r == ':' || r == '*' || r == '?' || r == '"' || r == '<' || r == '>' || r == '|' || unicode.IsControl(r) {
			return "", fmt.Errorf("%w: el carácter %q no va en un nombre (es un NOMBRE, no una ruta)", ErrNombreArchivo, r)
		}
		// LOS INVISIBLES DE FORMATO (Cf): el que invierte la dirección del texto y los de ancho
		// cero. Con ellos «factura<U+202E>fdp.exe» se DIBUJA «factura exe.pdf» en el diálogo de
		// permiso y en la bitácora: la persona de la máquina aprobaría un .exe creyendo que es un PDF.
		if unicode.Is(unicode.Cf, r) {
			return "", fmt.Errorf("%w: lleva un carácter invisible (%U) que cambia cómo se ve el nombre", ErrNombreArchivo, r)
		}
	}
	base := strings.ToLower(nombre)
	if i := strings.IndexByte(base, '.'); i >= 0 {
		base = base[:i]
	}
	if nombresReservadosWindows[base] {
		return "", fmt.Errorf("%w: %q es un nombre reservado en Windows", ErrNombreArchivo, nombre)
	}
	return nombre, nil
}

// ValidarSHA256 normaliza una huella hex.
func ValidarSHA256(h string) (string, error) {
	h = strings.ToLower(strings.TrimSpace(h))
	if len(h) != 64 {
		return "", ErrSHA256Invalido
	}
	for _, c := range h {
		if (c < '0' || c > '9') && (c < 'a' || c > 'f') {
			return "", ErrSHA256Invalido
		}
	}
	return h, nil
}

// CarpetaEntrega es la carpeta fija de cada sistema (decisión 4c-1). Es de sistema y no de un
// usuario: el agente corre como servicio y una carpeta personal depende de quién esté logueado.
func CarpetaEntrega(os string) string {
	if strings.EqualFold(strings.TrimSpace(os), "windows") {
		return `C:\ProgramData\Musubi\entrega`
	}
	return "/var/lib/musubi/entrega"
}
