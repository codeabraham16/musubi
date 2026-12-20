package main

import (
	"bytes"
	"errors"
	"strings"
	"testing"
)

// `musubi update --help` HACÍA la actualización (medido 2026-12-20): runUpdate no leía sus
// argumentos. La ayuda tiene que volver errAyudaUpdate —que runUpdate convierte en salida 0 sin
// tocar la red— y un argumento que no se entiende tiene que ser un error, nunca un «seguí».
//
// Sabotaje: en parsearUpdate, devolver `o, nil` cuando fs.Parse da flag.ErrHelp.
// arnes: archivo="cmd/musubi/update.go"
// arnes: de="\t\t\treturn o, errAyudaUpdate"
// arnes: a="\t\t\treturn o, nil"
func TestUpdateHelpNoActualiza(t *testing.T) {
	for _, arg := range []string{"--help", "-h", "-help"} {
		var out bytes.Buffer
		_, err := parsearUpdate([]string{arg}, &out)
		if !errors.Is(err, errAyudaUpdate) {
			t.Fatalf("parsearUpdate(%q) = %v; quiero errAyudaUpdate (la ayuda no actualiza)", arg, err)
		}
		if !strings.Contains(out.String(), "uso: musubi update") {
			t.Errorf("parsearUpdate(%q) no imprimió la ayuda; salió %q", arg, out.String())
		}
	}
}

// Sabotaje: apagar el chequeo de fs.NArg() en parsearUpdate.
// arnes: archivo="cmd/musubi/update.go"
// arnes: de="\tif fs.NArg() > 0 {"
// arnes: a="\tif false && fs.NArg() > 0 {"
func TestUpdateArgumentoDesconocidoFrena(t *testing.T) {
	for _, args := range [][]string{{"--forzar"}, {"ahora"}, {"--check", "extra"}} {
		var out bytes.Buffer
		if _, err := parsearUpdate(args, &out); err == nil || errors.Is(err, errAyudaUpdate) {
			t.Errorf("parsearUpdate(%q) = %v; quiero un error que frene", args, err)
		}
	}
	o, err := parsearUpdate([]string{"--check", "--force"}, &bytes.Buffer{})
	if err != nil || !o.soloMirar || !o.forzar {
		t.Errorf("parsearUpdate(--check --force) = %+v, %v; quiero las dos banderas prendidas", o, err)
	}
	if o, err := parsearUpdate(nil, &bytes.Buffer{}); err != nil || o.soloMirar || o.forzar {
		t.Errorf("parsearUpdate(sin args) = %+v, %v; quiero todo apagado y sin error", o, err)
	}
}

// El caso que lo abrió: un build de operador (`v0.149.0-4-g8ebdfd3e-main`) nunca se llama igual que
// un tag, y la comparación por TEXTO lo reemplazaba por el último release aunque fuera más viejo.
//
// Sabotaje: volver a decidir comparando el texto de la versión.
// arnes: archivo="cmd/musubi/update.go"
// arnes: de="\tif escritaPorUnoMasNuevo(ultimo, actual) {"
// arnes: a="\tif selfupdate.NormalizeVersion(ultimo) != selfupdate.NormalizeVersion(actual) {"
func TestUpdateNoBajaDeVersion(t *testing.T) {
	cases := []struct {
		actual, ultimo string
		forzar, quiero bool
	}{
		{"v0.149.0-4-g8ebdfd3e-main", "v0.149.0", false, false}, // EL BUG: mismo release, 4 commits encima
		{"v0.149.0-4-g8ebdfd3e-main", "v0.148.2", false, false}, // release más viejo: nunca bajar
		{"0.149.0-main.6094f12", "v0.149.0", false, false},      // forma de construir.sh, mismo núcleo
		{"v0.149.0-4-g8ebdfd3e-main", "v0.150.0", false, true},  // release más nuevo: sí
		{"0.149.0-main.6094f12", "v0.149.1", false, true},
		{"v0.149.0", "v0.149.0", false, false}, // idéntico
		{"v0.149.0", "v0.149.1", false, true},
		{"dev", "v0.150.0", false, false},                     // sin núcleo: no se inventa un orden
		{"0.139.6.7e2d211", "v0.150.0", false, false},         // cuatro componentes: no se compara
		{"v0.149.0-4-g8ebdfd3e-main", "v0.149.0", true, true}, // --force sí reinstala
		{"dev", "v0.150.0", true, true},
	}
	for _, c := range cases {
		got, motivo := decidirUpdate(c.actual, c.ultimo, c.forzar)
		if got != c.quiero {
			t.Errorf("decidirUpdate(%q, %q, force=%v) = %v (%s); quiero %v", c.actual, c.ultimo, c.forzar, got, motivo, c.quiero)
		}
		if motivo == "" {
			t.Errorf("decidirUpdate(%q, %q) sin motivo: el usuario tiene que saber por qué", c.actual, c.ultimo)
		}
	}
}
