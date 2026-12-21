package selfupdate

import (
	"os"
	"regexp"
	"sort"
	"testing"
)

// El firmador de releases (deploy/firmar-release.sh) lleva la lista blanca de qué archivo del
// directorio es un asset y cuál no. Esa lista y AssetName tienen que nombrar EXACTAMENTE lo mismo,
// y hasta el 2026-09-10 no lo hacían: el guion usaba el patrón `^musubi(-[a-z0-9]+)+(\.exe)?$`,
// sensible a mayúsculas y con un guion obligatorio, así que `Musubi.exe` y `Musubi-arm64.exe`
// quedaban afuera. El manifiesto salía sin los dos binarios de Windows y `musubi update` en
// Windows se negaba a instalar un release perfectamente firmado, porque un asset ausente del
// manifiesto es un ERROR y no un «seguí sin verificar» (ver ShaDeAsset).
//
// EL DEFECTO ES INVISIBLE DESDE CADA LADO POR SEPARADO, y por eso duró: el guion no falla —firma
// lo que casa y calla lo que no— y AssetName tampoco, porque devuelve el nombre correcto. Sólo
// aparece CRUZÁNDOLOS, que es lo único que hace este test.

var plataformasSoportadas = []struct{ goos, goarch string }{
	{"windows", "amd64"}, {"windows", "arm64"},
	{"linux", "amd64"}, {"linux", "arm64"}, {"linux", "arm"},
	{"darwin", "amd64"}, {"darwin", "arm64"},
}

func TestElFirmadorCubreLosAssetsReales(t *testing.T) {
	guion, err := os.ReadFile("../../deploy/firmar-release.sh")
	if err != nil {
		t.Fatalf("no pude leer deploy/firmar-release.sh: %v", err)
	}
	enElGuion := assetsDelGuion(t, string(guion))

	for _, p := range plataformasSoportadas {
		nombre, err := AssetName(p.goos, p.goarch)
		if err != nil {
			t.Fatalf("AssetName(%s, %s) devolvió error: %v", p.goos, p.goarch, err)
		}
		if !enElGuion[nombre] {
			t.Errorf("%s/%s descarga el asset %q y deploy/firmar-release.sh NO lo incluye en su "+
				"lista blanca: quedaría fuera del manifiesto, y `musubi update` se negaría a "+
				"instalar en esa plataforma un release que igual está bien firmado",
				p.goos, p.goarch, nombre)
		}
		delete(enElGuion, nombre)
	}

	// Y al revés, que es la otra mitad del invariante: nada de más. Un nombre en el guion que
	// ninguna plataforma pide es un archivo que firmamos y publicamos sin que nadie lo vaya a
	// descargar — o el resto de un rename que se hizo a medias.
	if len(enElGuion) > 0 {
		sobran := make([]string, 0, len(enElGuion))
		for n := range enElGuion {
			sobran = append(sobran, n)
		}
		sort.Strings(sobran)
		t.Errorf("deploy/firmar-release.sh firmaría %v, que AssetName no pide para ninguna "+
			"plataforma soportada", sobran)
	}
}

var (
	bloqueDeAssets  = regexp.MustCompile(`(?s)\nASSETS\s*=\s*\{(.*?)\}`)
	literalConComas = regexp.MustCompile(`"([^"]+)"`)
)

// assetsDelGuion saca la lista blanca del guion. Falla RUIDOSO si no la encuentra: si alguien
// renombra el bloque, lo que corresponde es arreglar este test, no que se ponga verde sobre un
// conjunto vacío y siga afirmando que vigila algo. Es la misma trampa del canario que pasó siete
// semanas en rojo sin que nadie leyera por qué.
func assetsDelGuion(t *testing.T, guion string) map[string]bool {
	t.Helper()
	m := bloqueDeAssets.FindStringSubmatch(guion)
	if m == nil {
		t.Fatal("no encontré el bloque `ASSETS = {…}` en deploy/firmar-release.sh: si se renombró " +
			"o se volvió a un patrón, este test dejó de vigilar nada y hay que arreglarlo")
	}
	out := map[string]bool{}
	for _, c := range literalConComas.FindAllStringSubmatch(m[1], -1) {
		out[c[1]] = true
	}
	if len(out) == 0 {
		t.Fatal("el bloque `ASSETS` del firmador está vacío: no hay lista blanca que verificar")
	}
	return out
}

// LA MISMA LISTA VIVE EN TRES LUGARES MÁS, y el firmador era sólo uno. El 2026-12-21, al
// sumar Linux ARM de 32 bits para la Raspberry Pi del fichaje, la plataforma había que agregarla
// a mano en la matriz de `release.yml` (que COMPILA), en `firmar-y-subir.sh` (que comprueba que
// el release está completo y baja lo que firma) y en `desplegar-release.sh` (que comprueba que
// quedó todo subido). Una plataforma que falta en la matriz no tiene binario; una que falta en
// `firmar-y-subir.sh` (su arreglo BINARIOS) no se baja, el firmador no la ve y queda fuera del manifiesto, así que
// `musubi update` se niega a instalarla. Ninguno de los dos guiones falla por eso.
var listadosDeAssets = []struct {
	ruta  string
	exige string // qué pasa si falta
}{
	{"../../deploy/firmar-y-subir.sh", "no se baja para firmar, así que queda fuera del manifiesto"},
	{"../../deploy/desplegar-release.sh", "su ausencia en el release no se detecta"},
}

func TestLosListadosDelReleaseNombranTodasLasPlataformas(t *testing.T) {
	for _, l := range listadosDeAssets {
		b, err := os.ReadFile(l.ruta)
		if err != nil {
			t.Fatalf("no pude leer %s: %v", l.ruta, err)
		}
		// Sin los comentarios: un `# … musubi-linux-arm …` no compila, no baja ni comprueba nada,
		// y dejarlo contar haría pasar el test sobre una lista que no lo nombra.
		texto := regexp.MustCompile(`(?m)^\s*#.*$`).ReplaceAllString(string(b), "")
		for _, p := range plataformasSoportadas {
			nombre, err := AssetName(p.goos, p.goarch)
			if err != nil {
				t.Fatalf("AssetName(%s, %s): %v", p.goos, p.goarch, err)
			}
			// Palabra entera: «musubi-linux-arm» no puede pasar por estar dentro de «musubi-linux-arm64».
			if !regexp.MustCompile(`(^|[^A-Za-z0-9.-])` + regexp.QuoteMeta(nombre) + `($|[^A-Za-z0-9-])`).MatchString(texto) {
				t.Errorf("%s no nombra el asset %q de %s/%s: %s", l.ruta, nombre, p.goos, p.goarch, l.exige)
			}
		}
	}
}

// La matriz de `release.yml` se mira por sus entradas `asset:`, no por el texto entero: el archivo
// nombra plataformas en sus comentarios, y un comentario no compila nada. Va en las dos
// direcciones. Una plataforma sin entrada no tiene binario. Un asset que ninguna plataforma pide
// es un binario que el firmador rechaza (no está en su lista blanca) y que `musubi update` nunca baja.
func TestLaMatrizDelReleaseCompilaExactoLasPlataformas(t *testing.T) {
	b, err := os.ReadFile("../../.github/workflows/release.yml")
	if err != nil {
		t.Fatalf("no pude leer release.yml: %v", err)
	}
	enLaMatriz := map[string]bool{}
	for _, m := range regexp.MustCompile(`asset:\s*([A-Za-z0-9.-]+)\s*\}`).FindAllStringSubmatch(string(b), -1) {
		enLaMatriz[m[1]] = true
	}
	if len(enLaMatriz) == 0 {
		t.Fatal("no encontré ningún `asset:` en la matriz de release.yml: si cambió el formato, " +
			"este test dejó de vigilar nada y hay que arreglarlo")
	}
	for _, p := range plataformasSoportadas {
		nombre, _ := AssetName(p.goos, p.goarch)
		if !enLaMatriz[nombre] {
			t.Errorf("la matriz de release.yml no compila %q (%s/%s): esa plataforma no tendría binario en el release",
				nombre, p.goos, p.goarch)
		}
		delete(enLaMatriz, nombre)
	}
	if len(enLaMatriz) > 0 {
		sobran := make([]string, 0, len(enLaMatriz))
		for n := range enLaMatriz {
			sobran = append(sobran, n)
		}
		sort.Strings(sobran)
		t.Errorf("release.yml compila %v, que no es de ninguna plataforma de plataformasSoportadas", sobran)
	}
}
