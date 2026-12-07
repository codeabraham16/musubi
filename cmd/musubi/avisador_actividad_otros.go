//go:build !windows

package main

// marcarActividad no hace nada fuera de Windows: la bolita que mira esta marca sólo existe en el
// avisador de Windows (avisador_guion.go). En Linux y macOS el aviso es una notificación suelta,
// sin nada que mantener vivo.
func marcarActividad() {}
