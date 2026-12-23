package fleet

import (
	"errors"
	"strings"
	"testing"
)

// EL NOMBRE ES UN NOMBRE, NUNCA UNA RUTA (decisión 4c-1): el agente corre como root/SYSTEM, así
// que un nombre que se sale de la carpeta de entrega es leer o escribir cualquier archivo.
//
// Sabotaje que la hace fallar: dejar pasar las barras.
// arnes: archivo="internal/fleet/archivos.go"
// arnes: de="\t\tif r == '/' || r == '\\\\' || r == ':' ||"
// arnes: a="\t\tif r == ':' ||"
func TestUnNombreDeArchivoNoSaleDeLaCarpeta(t *testing.T) {
	malos := []string{
		"", ".", "..", "../etc/passwd", "a/b", `..\..\Windows\System32\x.dll`, `C:\x`, "a:flujo",
		"-rf", "con", "NUL.txt", "lpt1.log", "termina.", "termina ", "a\x00b", "a\nb", "a*b", "a?b",
		strings.Repeat("x", ArchivoNombreMax+1), "\xff\xfe",
	}
	for _, n := range malos {
		if _, err := ValidarNombreArchivo(n); !errors.Is(err, ErrNombreArchivo) {
			t.Errorf("%q se aceptó como nombre de archivo", n)
		}
	}
	buenos := []string{"informe.pdf", "foto de la obra 2026.jpg", "contrato_v2.docx", ".bashrc", "año-ñandú.txt", strings.Repeat("x", ArchivoNombreMax)}
	for _, n := range buenos {
		if got, err := ValidarNombreArchivo(n); err != nil || got != n {
			t.Errorf("%q se rechazó o se cambió: %q %v", n, got, err)
		}
	}
}

// LO QUE SE VE ES LO QUE HAY: un nombre con invisibles de formato se dibuja distinto de lo que es.
//
// Sabotaje que la hace fallar: no mirar los caracteres de formato.
// arnes: archivo="internal/fleet/archivos.go"
// arnes: de="\t\tif unicode.Is(unicode.Cf, r) {"
// arnes: a="\t\tif false && unicode.Is(unicode.Cf, r) {"
func TestUnNombreDeArchivoNoEscondeSuExtension(t *testing.T) {
	for _, n := range []string{"factura\u202Efdp.exe", "a\u200Bb.txt", "doc\u2066.pdf", "\uFEFFx.txt"} {
		if _, err := ValidarNombreArchivo(n); !errors.Is(err, ErrNombreArchivo) {
			t.Errorf("%q se aceptó: en el diálogo se vería distinto de lo que es", n)
		}
	}
}

// Cada sentido pide SU capacidad, y uno desconocido no pide ninguna (el llamador lo rechaza).
func TestCadaSentidoPideSuCapacidad(t *testing.T) {
	if c, ok := CapDeSentido(ArchivoPoner); !ok || c != CapFilesPut {
		t.Fatalf("poner pide %q", c)
	}
	if c, ok := CapDeSentido(ArchivoTraer); !ok || c != CapFilesGet {
		t.Fatalf("traer pide %q", c)
	}
	if _, ok := CapDeSentido("otro"); ok {
		t.Fatal("un sentido desconocido pidió una capacidad")
	}
	if CarpetaEntrega("windows") != `C:\ProgramData\Musubi\entrega` || CarpetaEntrega("linux") != "/var/lib/musubi/entrega" {
		t.Fatal("la carpeta fija cambió")
	}
}
