package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"runtime"
	"time"

	"musubi/internal/fleet"
	"musubi/internal/selfupdate"
)

// Repositorio público de releases de Musubi.
const (
	repoOwner = "codeabraham16"
	repoName  = "musubi"
)

// metaLastUpdateCheck es la clave de throttle del chequeo de versión al arrancar.
const metaLastUpdateCheck = "last_update_check"

// notifyIfOutdated consulta el último release y, si hay una versión nueva, avisa
// por stderr (nunca stdout). Best-effort y silencioso ante errores; pensado para
// correr en una goroutine al arrancar el daemon (no bloquea ni descarga nada).
func notifyIfOutdated() {
	u := selfupdate.New(repoOwner, repoName)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	latest, err := u.LatestVersion(ctx)
	if err != nil {
		return
	}
	if escritaPorUnoMasNuevo(latest, version) {
		fmt.Fprintf(os.Stderr, "musubi: hay una versión nueva (%s; tenés %s). Actualizá con: musubi update\n", latest, version)
	}
}

// opcionesUpdate son las banderas de `musubi update`.
type opcionesUpdate struct {
	soloMirar bool // --check: dice qué haría y no baja nada
	forzar    bool // --force: instala el último release aunque no sea más nuevo
}

// errAyudaUpdate dice que se pidió la ayuda: se imprime y se sale con 0, sin tocar la red.
var errAyudaUpdate = errors.New("ayuda")

// ── LAS BANDERAS SE LEEN ANTES QUE NADA, Y LO QUE NO SE ENTIENDE FRENA ──────────────────────────
//
// Medido el 2026-12-20: `runUpdate` no leía sus argumentos, así que `musubi update --help`
// —lo que cualquiera tipea para ver qué hace un comando— HACÍA la actualización: bajaba el
// release y reemplazaba el binario. Ahora `--help` imprime la ayuda sin tocar la red, y un
// argumento desconocido es un error con salida 2: un comando que reemplaza el ejecutable no
// adivina qué se le quiso pedir.
func parsearUpdate(args []string, salida io.Writer) (opcionesUpdate, error) {
	var o opcionesUpdate
	fs := flag.NewFlagSet("update", flag.ContinueOnError)
	fs.SetOutput(salida)
	fs.BoolVar(&o.soloMirar, "check", false, "sólo dice si hay un release más nuevo; no descarga nada")
	fs.BoolVar(&o.forzar, "force", false, "instala el último release aunque no sea más nuevo que este binario")
	fs.Usage = func() {
		fmt.Fprintln(salida, "uso: musubi update [--check] [--force]")
		fmt.Fprintln(salida, "Baja el último release, verifica la firma y el checksum, y reemplaza este binario")
		fmt.Fprintln(salida, "SÓLO si el release es de una versión más nueva que la de este binario.")
		fs.PrintDefaults()
	}
	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return o, errAyudaUpdate
		}
		return o, err
	}
	if fs.NArg() > 0 {
		return o, fmt.Errorf("update no recibe argumentos sueltos: %q", fs.Args())
	}
	return o, nil
}

// ── SE COMPARA EL NÚCLEO DE LA VERSIÓN, NO EL TEXTO ─────────────────────────────────────────────
//
// Medido el 2026-12-20: la decisión era «si el texto de la versión es igual al del último release,
// no hago nada; si no, actualizo». Un build de operador nunca se llama igual que un tag
// (`v0.149.0-4-g8ebdfd3e-main` contra `v0.149.0`), así que `musubi update` lo reemplazaba por el
// último release publicado AUNQUE ese release fuera más viejo: una bajada de versión silenciosa.
//
// Ahora se instala sólo si el release es de un núcleo MAJOR.MINOR.PATCH POSTERIOR, con el mismo
// criterio que ya usa `escritaPorUnoMasNuevo` (y `fleet.NucleoDeVersion` por debajo). Si este binario
// no tiene núcleo legible (`dev`, un build sin ldflags), no se inventa un orden: no se toca sin
// `--force`.
func decidirUpdate(actual, ultimo string, forzar bool) (instalar bool, motivo string) {
	if escritaPorUnoMasNuevo(ultimo, actual) {
		return true, fmt.Sprintf("hay un release más nuevo (%s; tenés %s)", ultimo, actual)
	}
	if forzar {
		return true, fmt.Sprintf("--force: se instala %s aunque no es más nuevo que %s", ultimo, actual)
	}
	if _, ok := fleet.NucleoDeVersion(actual); !ok {
		return false, fmt.Sprintf("este binario (%s) no tiene una versión comparable; no se reemplaza sin --force", actual)
	}
	return false, fmt.Sprintf("ya estás en el release %s o en uno más nuevo (tenés %s)", ultimo, actual)
}

// runUpdate descarga el último release, verifica su SHA-256 y reemplaza el
// binario en ejecución. Es un proceso one-shot (stdout para el reporte al usuario).
func runUpdate(args []string) {
	opc, err := parsearUpdate(args, os.Stdout)
	if errors.Is(err, errAyudaUpdate) {
		return
	}
	if err != nil {
		fmt.Fprintf(os.Stderr, "musubi update: %v\n", err)
		fmt.Fprintln(os.Stderr, "uso: musubi update [--check] [--force]")
		os.Exit(2)
	}

	exe, err := os.Executable()
	if err != nil {
		fmt.Fprintf(os.Stderr, "No se pudo resolver el ejecutable: %v\n", err)
		os.Exit(1)
	}

	asset, err := selfupdate.AssetName(runtime.GOOS, runtime.GOARCH)
	if err != nil {
		fmt.Fprintf(os.Stderr, "%v\n", err)
		os.Exit(1)
	}

	u := selfupdate.New(repoOwner, repoName)
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	latest, err := u.LatestVersion(ctx)
	if err != nil {
		fmt.Fprintf(os.Stderr, "No se pudo consultar el último release: %v\n", err)
		os.Exit(1)
	}

	if opc.soloMirar {
		// --check informa lo que haría un `update` SIN --force, y nunca baja nada.
		if hay, motivo := decidirUpdate(version, latest, false); hay {
			fmt.Printf("Hay que actualizar: %s.\n", motivo)
		} else {
			fmt.Printf("No hace falta: %s.\n", motivo)
		}
		return
	}
	instalar, motivo := decidirUpdate(version, latest, opc.forzar)
	if !instalar {
		fmt.Printf("No se actualiza: %s.\n", motivo)
		return
	}

	fmt.Printf("Actualizando de %s a %s ...\n", version, latest)
	bin, err := u.Download(ctx, latest, asset)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error al descargar %s: %v\n", asset, err)
		os.Exit(1)
	}
	// ── PROCEDENCIA ANTES QUE INTEGRIDAD (Ola 2) ────────────────────────────────────────────
	//
	// El `.sha256` lo publica quien publica el binario, así que verificarlo sólo dice que el
	// archivo llegó entero — no que lo hayamos hecho nosotros. El manifiesto firmado sí: la clave
	// privada no vive en el CI ni en el repo, y la pública va embebida acá.
	//
	// Primero la firma y DESPUÉS el hash: el hash es la integridad de un dato cuya procedencia
	// recién establece la firma. Al revés, el segundo paso no agrega nada al primero.
	manifiesto, err := u.Download(ctx, latest, nombreDelManifiesto)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error al descargar el manifiesto del release: %v\n", err)
		fmt.Fprintln(os.Stderr, "Un release sin manifiesto firmado no se instala: no hay forma de saber si lo publicamos nosotros.")
		os.Exit(1)
	}
	firma, err := u.Download(ctx, latest, nombreDelManifiesto+".sig")
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error al descargar la firma del manifiesto: %v\n", err)
		os.Exit(1)
	}
	if err := selfupdate.VerificarFirma(clavePublicaDeRelease(), manifiesto, string(firma)); err != nil {
		fmt.Fprintf(os.Stderr, "FIRMA INVÁLIDA: %v\n", err)
		os.Exit(1)
	}
	man, err := selfupdate.ParsearManifiesto(manifiesto)
	if err != nil {
		fmt.Fprintf(os.Stderr, "%v\n", err)
		os.Exit(1)
	}
	// EL HASH SALE DEL MANIFIESTO FIRMADO, no de un `.sha256` suelto del release. Bajar el hash
	// por separado sería volver a confiar en quien publica.
	sha, err := man.ShaDeAsset(asset)
	if err != nil {
		fmt.Fprintf(os.Stderr, "%v\n", err)
		os.Exit(1)
	}
	if err := selfupdate.VerifyChecksum(bin, sha); err != nil {
		fmt.Fprintf(os.Stderr, "Verificación de integridad fallida: %v\n", err)
		os.Exit(1)
	}
	if err := selfupdate.Apply(exe, bin); err != nil {
		fmt.Fprintf(os.Stderr, "Error al reemplazar el binario: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("Listo: actualizado a %s en %s.\n", latest, exe)
	fmt.Println("Reiniciá la sesión (o el daemon) para usar la nueva versión.")
}
