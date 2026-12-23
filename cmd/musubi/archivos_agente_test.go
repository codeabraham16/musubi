package main

import (
	"strings"
	"testing"

	"musubi/internal/fleet"
)

// Las ops de archivo NO llegan a exec.Command: un `musubi:archivo:poner` lanzado como binario
// daría «executable file not found» y la transferencia quedaría colgada hasta vencer.
//
// Sabotaje que la hace fallar: no interceptar las ops de archivo en el ejecutor.
// arnes: archivo="cmd/musubi/ejecutor.go"
// arnes: de="\t\tif argv[0] == fleet.OpArchivoPoner || argv[0] == fleet.OpArchivoTraer {"
// arnes: a="\t\tif argv[0] == \"nunca\" {"
func TestElEjecutorLeDaLasOpsDeArchivoAlAgenteDeArchivos(t *testing.T) {
	antes := carpetaDeEntrega
	t.Cleanup(func() { carpetaDeEntrega = antes })
	carpetaDeEntrega = t.TempDir()
	for _, op := range []string{fleet.OpArchivoPoner, fleet.OpArchivoTraer} {
		res := ejecutar(comandoRecibido{ID: "c1", Argv: []string{op, "no-es-un-uuid"}}, "http://127.0.0.1:1", "tok")
		if !strings.Contains(res.Error, "id de transferencia inválido") {
			t.Fatalf("%s: %q", op, res.Error)
		}
	}
}
