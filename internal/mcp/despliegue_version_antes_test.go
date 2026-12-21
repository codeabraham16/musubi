package mcp

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"musubi/internal/guiones"
)

// EL BINARIO NUEVO DICE SU VERSIÓN ANTES DE QUE EL GUION TOQUE NADA.
//
// Medido el 2026-12-21 en el cerebro central, desplegando la 0.150.0. El binario se bajó con
// `curl -o`, que lo deja en 0644, y `redesplegar-cerebro.sh` hacía
//
//	VERSION_NUEVA="$("$NUEVO" version 2>&1 | head -1)"
//
// El `2>&1` metió el «Permission denied» de bash en la variable y el `| head -1` se comió el código
// de salida. El guion imprimió `▶ a:   …: Permission denied` y SIGUIÓ: respaldo, detener los tres
// servicios, instalar, arrancar. Recién en la verificación comparó versiones distintas y llamó a
// `volver_atras`, que RESTAURA LA BASE del cerebro. Todo por algo que se veía antes de empezar.
//
// La prueba CORRE el tramo real del guion (desde el comentario de esta guarda hasta el punto de
// retorno), con un `$NUEVO` de mentira por caso, y mira si llega al punto de retorno. Los dos
// controles positivos —los dos formatos de versión que de verdad imprimen nuestros binarios— están
// para que una guarda que frenara SIEMPRE no pase por buena.
func TestElBinarioNuevoDiceSuVersionAntesDeTocarNada(t *testing.T) {
	compuerta := guiones.Exigir(t, "corre el tramo de deploy/redesplegar-cerebro.sh que decide si el binario nuevo está en condiciones de reemplazar al cerebro central", "bash")

	const rel = "redesplegar-cerebro.sh"
	guion := leerGuionDeDespliegue(t, rel)
	bloque := bloqueEntreMarcas(t, guion, rel,
		"# ── EL BINARIO NUEVO TIENE QUE DECIR SU VERSIÓN",
		"# ── El punto de retorno")

	const llego = "LLEGO-AL-PUNTO-DE-RETORNO"
	casos := []struct {
		nombre string
		cuerpo string // cuerpo bash del binario nuevo de mentira
		modo   os.FileMode
		sigue  bool
		dice   string // lo que tiene que aparecer en la salida
		porque string
	}{
		{
			nombre: "el binario no es ejecutable (lo que pasó el 2026-12-21)",
			cuerpo: "echo 'musubi v0.150.0'\n",
			modo:   0o644,
			sigue:  false,
			dice:   "chmod +x",
			porque: "el binario nuevo no tiene el bit de ejecución y el guion siguió de largo hacia el " +
				"respaldo y el reemplazo. Eso es exactamente el despliegue del 2026-12-21, que terminó " +
				"restaurando la base del cerebro",
		},
		{
			nombre: "version sale con error",
			cuerpo: "echo 'error: no pude abrir algo' >&2; exit 3\n",
			modo:   0o755,
			sigue:  false,
			dice:   "no contestó",
			porque: "`version` salió con 3 y el guion lo tomó como una versión. El `| head -1` de antes " +
				"escondía justamente ese código de salida",
		},
		{
			nombre: "version sale en 0 pero no imprime una versión",
			cuerpo: "echo 'panic: runtime error'\n",
			modo:   0o755,
			sigue:  false,
			dice:   "no es una versión",
			porque: "el binario contestó algo que no es una versión y el guion siguió: un binario que " +
				"imprime un panic o la ayuda no está en condiciones de reemplazar al cerebro",
		},
		{
			nombre: "CONTROL: versión de release",
			cuerpo: "echo 'musubi v0.150.0'\n",
			modo:   0o755,
			sigue:  true,
			porque: "un binario de release sano (`musubi v0.150.0`) no pasó la guarda: así no se " +
				"despliega nunca nada",
		},
		{
			nombre: "CONTROL: versión de construir.sh",
			cuerpo: "echo 'musubi 0.149.0-main.250c750'\n",
			modo:   0o755,
			sigue:  true,
			porque: "el formato que imprime deploy/construir.sh (sin la «v») no pasó la guarda, y es " +
				"el que corre hoy en el cerebro",
		},
	}

	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			dir := t.TempDir()
			nuevo := filepath.Join(dir, "musubi-nuevo")
			if err := os.WriteFile(nuevo, []byte("#!/usr/bin/env bash\n"+c.cuerpo), c.modo); err != nil {
				t.Fatal(err)
			}
			if err := os.Chmod(nuevo, c.modo); err != nil { // el umask no decide el caso
				t.Fatal(err)
			}
			destino := filepath.Join(dir, "musubi-viejo")
			escribirStub(t, dir, "musubi-viejo", "echo 'musubi 0.149.0-main.250c750'\n")

			arnes := []string{
				"#!/usr/bin/env bash",
				"set -uo pipefail",
				funcionesDeSalida(t, guion, rel),
				"NUEVO=" + shQuote(nuevo),
				"DESTINO=" + shQuote(destino),
				bloque,
				"echo " + llego,
			}
			arnesP := filepath.Join(dir, "arnes.sh")
			if err := os.WriteFile(arnesP, []byte(strings.Join(arnes, "\n")+"\n"), 0o755); err != nil {
				t.Fatal(err)
			}

			salidaB, _ := compuerta.Comando("bash", arnesP).CombinedOutput()
			salida := string(salidaB)
			siguio := strings.Contains(salida, llego)

			if siguio != c.sigue {
				t.Fatalf("%s\n  esperaba seguir=%v, fue=%v\n  salida del guion:\n%s", c.porque, c.sigue, siguio, salida)
			}
			if c.dice != "" && !strings.Contains(salida, c.dice) {
				t.Fatalf("el guion frenó, pero sin decir %q: quien lo corre necesita saber qué arreglar.\n  salida:\n%s", c.dice, salida)
			}
			// Un arnés mudo no mide nada: cada camino termina en `die` o en el `log "a: …"`.
			if strings.TrimSpace(salida) == "" {
				t.Fatal("el bloque no imprimió nada: no se ejecutó")
			}
		})
	}
}
