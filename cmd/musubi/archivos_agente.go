package main

// archivos_agente.go cablea el ejecutor del agente con internal/fleet/entrega (panel de la flota
// 4c, C2): `musubi:archivo:poner <id>` y `musubi:archivo:traer <id>`.

import (
	"context"
	"fmt"
	"runtime"

	"musubi/internal/fleet"
	"musubi/internal/fleet/entrega"
)

// carpetaDeEntrega es la carpeta fija de ESTE sistema (decisión 4c-1). Es una variable sólo para
// que las pruebas la apunten a un directorio temporal; el agente nunca la toma del cerebro.
var carpetaDeEntrega = fleet.CarpetaEntrega(runtime.GOOS)

func atenderArchivo(comandoID, base, token string, argv []string) resultadoDeComando {
	res := resultadoDeComando{ComandoID: comandoID}
	if len(argv) != 2 {
		res.Error = fmt.Sprintf("%s espera exactamente el id de la transferencia", argv[0])
		return res
	}
	// El plazo es el techo de un comando: el cerebro encola la operación con ComandoTimeoutMax y
	// la cota de `perdido` cuenta con eso (cuantoOcupaAlAgente, en internal/fleet).
	ctx, cancel := context.WithTimeout(context.Background(), fleet.ComandoTimeoutMax)
	defer cancel()
	cli := clienteHaciaElCerebro(nombreTLSDelCerebro(), fleet.ComandoTimeoutMax, nil)
	r, err := entrega.Atender(ctx, cli, normalizarBase(base), token, argv[0], argv[1], carpetaDeEntrega)
	if err != nil {
		res.Error = err.Error()
		return res
	}
	cero := 0
	res.ExitCode = &cero
	res.Stdout = fmt.Sprintf("%s · %d bytes · sha256 %s", r.Nombre, r.Tamano, r.SHA256)
	return res
}
