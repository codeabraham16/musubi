package main

import (
	"encoding/base64"
	"strconv"
	"strings"
	"testing"
	"unicode/utf16"

	"musubi/internal/fleet"
)

// LO QUE SE CUSTODIA ES EL TEXTO: el guion corre en la máquina de otra persona y lleva adentro un
// nombre que eligió quien se dio de alta. Ver el encabezado de avisador_guion.go.

func TestCuerpoDelAvisoSacaElPrefijoYElPunto(t *testing.T) {
	casos := map[string]string{
		"Musubi: davantis-planta está ejecutando comandos en esta máquina.": "davantis-planta está ejecutando comandos en esta máquina",
		"  Musubi: alguien mira la pantalla.  ":                             "alguien mira la pantalla",
		"texto sin prefijo":                                                 "texto sin prefijo",
		"Musubi: ":                                                          "Alguien está trabajando en esta máquina",
		"":                                                                  "Alguien está trabajando en esta máquina",
	}
	for entrada, quiero := range casos {
		if got := cuerpoDelAviso(entrada); got != quiero {
			t.Errorf("cuerpoDelAviso(%q) = %q, quería %q", entrada, got, quiero)
		}
	}
}

// lineasConLiteral devuelve las líneas del guion que llevan la cadena simple `'<literal>'`.
func asignacion(guion, variable string) string {
	for _, l := range strings.Split(guion, "\n") {
		if strings.HasPrefix(l, variable+" = '") {
			return strings.TrimPrefix(l, variable+" = ")
		}
	}
	return ""
}

func TestGuionAvisoNoDejaEscaparElNombre(t *testing.T) {
	for _, veneno := range []string{
		`Musubi: x'; Remove-Item C:\ -Recurse; '`,
		"Musubi: x\u2019; calc; \u2018",
		"Musubi: uno\n'; calc; '\ndos",
		`Musubi: <toast>&amp;</toast>`,
	} {
		g := guionAvisoWindows(veneno, `C:\ProgramData\Musubi\o'tro\actividad`)
		for _, v := range []string{"$cuerpo", "$ruta", "$titulo"} {
			a := asignacion(g, v)
			if a == "" {
				t.Fatalf("el guion no asigna %s en una línea propia: la prueba ya no mira lo que importa", v)
			}
			if comillasSueltas(a) {
				t.Errorf("con %q la asignación de %s queda %s, con una comilla sin par: el texto sale "+
					"de la cadena y corre como código en la PC de otra persona", veneno, v, a)
			}
		}
	}
}

// EL TEXTO NO SE PEGA EN EL XML DEL TOAST. Entra por CreateTextNode, que escapa siempre.
func TestElToastNoInterpolaTextoEnElXML(t *testing.T) {
	g := guionAvisoWindows("Musubi: <b>nombre</b>", `C:\x`)
	for _, l := range strings.Split(g, "\n") {
		if strings.Contains(l, "LoadXml(") && (strings.Contains(l, "$cuerpo") || strings.Contains(l, "$titulo") ||
			strings.Contains(l, "nombre")) {
			t.Errorf("el XML del toast se arma con el texto adentro: %s. Un `<` en el nombre rompe la "+
				"notificación o le cambia la forma; el texto va por CreateTextNode", l)
		}
	}
	if !strings.Contains(g, "CreateTextNode($cuerpo)") {
		t.Error("el cuerpo ya no entra al toast por CreateTextNode")
	}
}

// LA BANDA SE CIERRA CON EL MISMO SILENCIO QUE CIERRA LA TANDA DEL CEREBRO. Si fueran dos números,
// la banda se iría mientras el cerebro todavía considera viva la tanda (y no vuelve a avisar), o
// quedaría puesta cuando el cerebro ya cerró la tanda y avisa otra vez encima.
func TestLaBandaUsaElSilencioDelDominio(t *testing.T) {
	g := guionAvisoWindows("Musubi: x", `C:\x`)
	quiero := "$silencioMin = " + strconv.Itoa(int(fleet.SilencioQueCierraLaTanda.Minutes()))
	if !strings.Contains(g, quiero) {
		t.Errorf("el guion no toma el silencio de fleet.SilencioQueCierraLaTanda (buscaba %q)", quiero)
	}
}

func TestLaBandaNoTomaElFocoNiLosClics(t *testing.T) {
	// Los estilos son el diseño: sin TRANSPARENT tapa lo que está abajo, sin NOACTIVATE le corta
	// el tipeo a quien está escribiendo.
	for _, pedazo := range []string{"0x00000020", "0x08000000", "0x00000080", "ShowWithoutActivation { get { return true; } }", `Local\MusubiBanda`} {
		if !strings.Contains(guionBanda, pedazo) {
			t.Errorf("la banda perdió %q", pedazo)
		}
	}
}

func TestGuionPreguntaContestaPorCodigoDeSalida(t *testing.T) {
	g := guionPreguntaWindows("Musubi: ¿dejás entrar a x'; calc; '?")
	if !strings.Contains(g, "{ exit 0 } else { exit 1 }") {
		t.Error("la pregunta ya no contesta por código de salida: lanzada desde la sesión 0 no hay otra vía")
	}
	for _, l := range strings.Split(g, "\n") {
		if !strings.Contains(l, "MessageBox]::Show(") {
			continue
		}
		// La línea lleva dos cadenas simples: el texto y el título. Se recorta entre la primera
		// comilla y la última y se mira que adentro no haya una suelta fuera de esos dos pares.
		ini, fin := strings.Index(l, "'"), strings.LastIndex(l, "'")
		dentro := l[ini : fin+1]
		partes := strings.SplitN(dentro, "', '", 2)
		if len(partes) != 2 || comillasSueltas(partes[0]+"'") || comillasSueltas("'"+partes[1]) {
			t.Errorf("el texto de la pregunta escapó de su cadena: %s", l)
		}
	}
}

func TestCodificarPSEsUTF16LEEnBase64(t *testing.T) {
	guion := "Write-Host 'ñandú ● · ok'\n$x = 1"
	crudo, err := base64.StdEncoding.DecodeString(codificarPS(guion))
	if err != nil {
		t.Fatalf("no es base64: %v", err)
	}
	if len(crudo)%2 != 0 {
		t.Fatalf("largo impar (%d): no es UTF-16", len(crudo))
	}
	u := make([]uint16, len(crudo)/2)
	for i := range u {
		u[i] = uint16(crudo[2*i]) | uint16(crudo[2*i+1])<<8
	}
	if got := string(utf16.Decode(u)); got != guion {
		t.Errorf("ida y vuelta = %q, quería %q", got, guion)
	}
	args := argsPowerShellOculto(guion)
	if args[len(args)-2] != "-EncodedCommand" {
		t.Errorf("el guion ya no viaja por -EncodedCommand: %v", args[:len(args)-1])
	}
}
