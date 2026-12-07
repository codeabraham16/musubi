package main

import (
	"encoding/base64"
	"strconv"
	"strings"
	"testing"
	"time"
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

// EL TEXTO NO SE PEGA EN EL C#. Entra como argumento de MusubiAviso.Correr, desde las cadenas
// simples escapadas de arriba. Si se interpolara en el bloque que compila Add-Type, un nombre raro
// cambiaría el código que corre en la PC de otra persona.
func TestElTextoNoEntraAlCodigoQueSeCompila(t *testing.T) {
	g := guionAvisoWindows("Musubi: nombre-trampa", `C:\x`)
	ini := strings.Index(g, "-TypeDefinition @'")
	fin := strings.Index(g, "\n'@")
	if ini < 0 || fin < ini {
		t.Fatal("no encuentro el bloque de C#: la prueba ya no mira lo que importa")
	}
	if strings.Contains(g[ini:fin], "nombre-trampa") {
		t.Error("el texto del cerebro quedó adentro del C# que se compila")
	}
	if !strings.Contains(g, "[MusubiAviso]::Correr($titulo, $cuerpo, $ruta, $silencioMin, $graciaSeg)") {
		t.Error("el texto ya no le llega al C# como argumento")
	}
}

// LA BOLITA SE APAGA CON EL MISMO SILENCIO QUE CIERRA LA TANDA DEL CEREBRO. Si fueran dos números,
// se iría mientras el cerebro todavía considera viva la tanda (y no vuelve a avisar), o quedaría
// prendida cuando el cerebro ya cerró la tanda y avisa otra vez encima.
func TestLaBolitaUsaElSilencioDelDominio(t *testing.T) {
	g := guionAvisoWindows("Musubi: x", `C:\x`)
	quiero := "$silencioMin = " + strconv.Itoa(int(fleet.SilencioQueCierraLaTanda.Minutes()))
	if !strings.Contains(g, quiero) {
		t.Errorf("el guion no toma el silencio de fleet.SilencioQueCierraLaTanda (buscaba %q)", quiero)
	}
}

// LA BOLITA ES «AHORA MISMO»: se apaga con fleet.GraciaDeLaBolita, no con la tanda. Y la gracia
// tiene que ser mayor que la renovación que hace el agente mientras un comando corre; si no, la
// bolita parpadea apagándose entre dos marcas con el trabajo en curso.
func TestLaBolitaSoloSeVeMientrasHayTrabajo(t *testing.T) {
	g := guionAvisoWindows("Musubi: x", `C:\x`)
	quiero := "$graciaSeg = " + strconv.Itoa(int(fleet.GraciaDeLaBolita.Seconds()))
	if !strings.Contains(g, quiero) {
		t.Errorf("el guion no toma la gracia de fleet.GraciaDeLaBolita (buscaba %q)", quiero)
	}
	if !strings.Contains(guionTarjeta, "bandeja.Visible = trabajando;") {
		t.Error("la bolita ya no se prende y se apaga según haya trabajo")
	}
	if fleet.GraciaDeLaBolita < fleet.RenovacionDeActividad+5*time.Second {
		t.Errorf("la gracia (%v) no le saca margen a la renovación (%v): la bolita parpadearía "+
			"con un comando largo corriendo", fleet.GraciaDeLaBolita, fleet.RenovacionDeActividad)
	}
}

func TestLaTarjetaNoTomaElFoco(t *testing.T) {
	// Sin NOACTIVATE le corta el tipeo a quien está escribiendo; sin TOOLWINDOW aparece en la barra
	// de tareas y en Alt+Tab, que es justo lo invasivo que el dueño pidió sacar.
	for _, pedazo := range []string{"0x08000000", "0x00000080", "ShowWithoutActivation { get { return true; } }", `Local\MusubiAviso`} {
		if !strings.Contains(guionTarjeta, pedazo) {
			t.Errorf("la tarjeta perdió %q", pedazo)
		}
	}
	// La banda de lado a lado ya no existe: el dueño la descartó el 2026-12-07.
	if strings.Contains(guionTarjeta, "PrimaryScreen.Bounds") {
		t.Error("vuelve a haber algo del ancho de la pantalla entera")
	}
}

// NotifyIcon.Text del .NET Framework NO RECORTA: con más de 63 caracteres tira una excepción y la
// bolita no aparece. El nombre de quien trabaja lo eligió otro, así que el largo no está acotado.
func TestElTextoDeLaBandejaSeRecortaAlLimite(t *testing.T) {
	if !strings.Contains(guionTarjeta, "ayuda.Length > "+strconv.Itoa(limiteTextoBandeja)) {
		t.Errorf("la bolita ya no recorta su texto a %d caracteres", limiteTextoBandeja)
	}
}

// EL C# VA EN C# 5: Add-Type de Windows PowerShell 5.1 compila con el csc del .NET Framework. Una
// sintaxis más nueva no compila y no se dibuja nada, sin ningún error a la vista.
func TestElCSharpNoUsaSintaxisNueva(t *testing.T) {
	ini := strings.Index(guionTarjeta, "-TypeDefinition @'")
	fin := strings.Index(guionTarjeta, "\n'@")
	cs := guionTarjeta[ini:fin]
	for _, nuevo := range []string{"$\"", "?.", ") =>", "nameof(", "?? "} {
		if strings.Contains(cs, nuevo) {
			t.Errorf("el C# usa %q, que el compilador del .NET Framework no conoce", nuevo)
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
