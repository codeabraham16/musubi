package main

import (
	"testing"

	"musubi/internal/fleet"
)

// Sumar y quitar a la vez la misma capacidad la deja AFUERA: ante la duda, cerrado.
func TestFleetCapsQuitarGanaASumar(t *testing.T) {
	got := combinarCaps([]fleet.Cap{fleet.CapMetrics, fleet.CapExec},
		[]fleet.Cap{fleet.CapFilesPut, fleet.CapFilesGet}, []fleet.Cap{fleet.CapFilesGet, fleet.CapExec})
	if fleet.CapsComoTexto(got) != fleet.CapsComoTexto([]fleet.Cap{fleet.CapMetrics, fleet.CapFilesPut}) {
		t.Fatalf("quedó %v", got)
	}
}
