package main

// fleet_caps.go es `musubi fleet-caps`: el SEGUNDO CANDADO de pasar archivos (decisión 4c-5 del
// dueño, 2026-12-23). Agrega o quita capacidades del APARATO —la columna `caps` de `devices`—
// de UNA máquina, a mano.
//
// NO HAY TOOL MCP QUE HAGA ESTO, y es el diseño: si una credencial pudiera darle `files:get` a
// una máquina por la red, los dos candados serían uno solo. Este comando abre la base LOCAL del
// workspace, así que sólo sirve corrido DENTRO del server donde vive el cerebro, por alguien que
// ya tiene esa máquina en la mano.

import (
	"flag"
	"fmt"
	"os"
	"strings"

	"musubi/internal/fleet"
	"musubi/internal/memory"
)

func runFleetCaps(args []string) {
	fs := flag.NewFlagSet("fleet-caps", flag.ExitOnError)
	proyecto := fs.String("project", "", "project_id de la máquina (obligatorio)")
	maquina := fs.String("device", "", "nombre de la máquina (obligatorio)")
	agregar := fs.String("agregar", "", "capacidades a agregar, separadas por coma (ej. files:put,files:get)")
	quitar := fs.String("quitar", "", "capacidades a quitar, separadas por coma")
	_ = fs.Parse(args)

	if strings.TrimSpace(*proyecto) == "" || strings.TrimSpace(*maquina) == "" {
		fmt.Fprintln(os.Stderr, "uso: musubi fleet-caps --project <id> --device <nombre> [--agregar a,b] [--quitar c]")
		os.Exit(2)
	}
	sumar, err := fleet.NormalizarCaps(partirCaps(*agregar))
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error en --agregar: %v\n", err)
		os.Exit(2)
	}
	restar, err := fleet.NormalizarCaps(partirCaps(*quitar))
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error en --quitar: %v\n", err)
		os.Exit(2)
	}

	root := workspaceDir()
	engine, err := memory.NewDbEngine(root)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error al abrir la base: %v\n", err)
		os.Exit(1)
	}
	defer engine.Close()

	d, ok, err := engine.DevicePorNombre(*proyecto, *maquina)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error al leer la máquina: %v\n", err)
		os.Exit(1)
	}
	if !ok {
		fmt.Fprintf(os.Stderr, "No hay una máquina %q en el proyecto %q.\n", *maquina, *proyecto)
		os.Exit(1)
	}
	nuevas := combinarCaps(d.Caps, sumar, restar)
	fmt.Printf("máquina: %s (%s, tier %s)\nantes:   %s\n", d.Name, d.ProjectID, d.Tier, fleet.CapsComoTexto(d.Caps))
	if len(sumar) == 0 && len(restar) == 0 {
		return // sólo mirar
	}
	if _, err := engine.FijarCapsDevice(d.ID, nuevas); err != nil {
		fmt.Fprintf(os.Stderr, "Error al fijar las capacidades: %v\n", err)
		os.Exit(1)
	}
	fmt.Printf("después: %s\n", fleet.CapsComoTexto(nuevas))
}

func partirCaps(s string) []string {
	var out []string
	for _, p := range strings.Split(s, ",") {
		if p = strings.TrimSpace(p); p != "" {
			out = append(out, p)
		}
	}
	return out
}

// combinarCaps aplica primero lo que se suma y después lo que se quita: pedir las dos cosas con la
// misma capacidad la deja afuera, que es la lectura cerrada.
func combinarCaps(tiene, sumar, restar []fleet.Cap) []fleet.Cap {
	set := map[fleet.Cap]bool{}
	for _, c := range tiene {
		set[c] = true
	}
	for _, c := range sumar {
		set[c] = true
	}
	for _, c := range restar {
		delete(set, c)
	}
	lista := make([]string, 0, len(set))
	for c := range set {
		lista = append(lista, string(c))
	}
	out, _ := fleet.NormalizarCaps(lista)
	return out
}
