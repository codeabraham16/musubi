package main

// avisador_guion.go arma lo que el agente de Windows DIBUJA cuando alguien trabaja en la máquina.
// Pedido del dueño el 2026-12-07: «que se vean bien, sin textos locos, todo limpio, con nombre y
// buen diseño».
//
// ════════════════════════════════════════════════════════════════════════════════════════════
// DOS PIEZAS, Y CADA UNA CONTESTA UNA PREGUNTA DISTINTA
//
//   - La NOTIFICACIÓN NATIVA (un toast de Windows) contesta «¿qué pasó?». Sale una vez por
//     tanda y queda en el Centro de notificaciones para leerla después.
//   - La BANDA, una franja fina arriba de la pantalla, contesta «¿sigue pasando?». Queda visible
//     mientras dura la tanda y se va sola cuando pasa fleet.SilencioQueCierraLaTanda sin
//     actividad. No se puede clickear, no toma el foco y no aparece en la barra de tareas.
//
// La notificación sola se pierde: dura unos segundos y quien no miraba en ese momento no se
// entera. La banda sola no dice quién ni desde cuándo, y ésa es la información.
//
// ════════════════════════════════════════════════════════════════════════════════════════════
// ESTE ARCHIVO NO LLEVA BUILD TAG, A PROPÓSITO
//
// Sólo lo usa Windows, pero es texto puro. Sin tag se compila y se prueba en el Linux de la CI.
// Lo que de verdad hay que custodiar es el texto: que lo que manda el cerebro no pueda escaparse
// de la cadena de PowerShell, y que la banda lea la marca de actividad que escribe el agente.

import (
	"encoding/base64"
	"strconv"
	"strings"
	"unicode/utf16"

	"musubi/internal/fleet"
)

// prefijoAvisoDelCerebro es cómo empieza el texto que arma el cerebro (encolarAvisoDeAcceso):
// «Musubi: <quien> <haciendo>». El agente lo saca, porque «Musubi» ya va de título. Repetirlo en el
// cuerpo es exactamente el texto recargado que el dueño pidió que no haya.
const prefijoAvisoDelCerebro = "Musubi:"

// tituloAviso es el título de la notificación y el arranque de la banda.
const tituloAviso = "Musubi"

// cuerpoDelAviso limpia el texto del cerebro para dibujarlo: sin el prefijo y sin el punto final.
// Lo que queda es «davantis-planta está ejecutando comandos en esta máquina».
func cuerpoDelAviso(texto string) string {
	s := strings.TrimSpace(texto)
	s = strings.TrimSpace(strings.TrimPrefix(s, prefijoAvisoDelCerebro))
	s = strings.TrimSpace(strings.TrimSuffix(s, "."))
	if s == "" {
		return "Alguien está trabajando en esta máquina"
	}
	return s
}

// guionAvisoWindows arma el guion de PowerShell que muestra la notificación y la banda.
//
// `rutaActividad` es el archivo cuya fecha de modificación el agente renueva con cada comando
// (marcarActividad). La banda la mira cada cinco segundos: mientras siga fresca, la banda sigue.
//
// UNA SOLA BANDA POR SESIÓN. Un mutex con nombre (`Local\` es por sesión de Windows) hace que un
// segundo aviso en la misma tanda muestre sólo la notificación. Dos franjas encimadas serían el
// ruido que la banda viene a evitar.
func guionAvisoWindows(texto, rutaActividad string) string {
	cuerpo := escaparPS(cuerpoDelAviso(texto))
	ruta := escaparPS(rutaActividad)
	minutos := strconv.Itoa(int(fleet.SilencioQueCierraLaTanda.Minutes()))
	return strings.Join([]string{
		`$ErrorActionPreference = 'SilentlyContinue'`,
		`$titulo = '` + escaparPS(tituloAviso) + `'`,
		`$cuerpo = '` + cuerpo + `'`,
		`$ruta = '` + ruta + `'`,
		`$silencioMin = ` + minutos,
		guionToast,
		guionBanda,
	}, "\n")
}

// guionToast muestra la notificación nativa.
//
// EL TEXTO ENTRA COMO NODO DE TEXTO Y NO PEGADO EN EL XML. Lo arma el cerebro con el nombre de un
// principal; un `<` en ese nombre, interpolado en el XML, rompería la notificación o le cambiaría
// la forma. CreateTextNode lo escapa siempre.
//
// SE FIRMA CON EL AppUserModelID DE WINDOWS POWERSHELL, que viene registrado en todo Windows 10 y
// 11. Sin un AUMID registrado Windows descarta el toast en silencio. Si igual falla (un Windows
// sin WinRT, una política que bloquea notificaciones), `$toastOk` queda en falso y la banda muestra
// un globo clásico de la bandeja: que no se pierda el aviso.
const guionToast = `$toastOk = $false
try {
  [void][Windows.UI.Notifications.ToastNotificationManager, Windows.UI.Notifications, ContentType = WindowsRuntime]
  [void][Windows.Data.Xml.Dom.XmlDocument, Windows.Data.Xml.Dom.XmlDocument, ContentType = WindowsRuntime]
  $xml = New-Object Windows.Data.Xml.Dom.XmlDocument
  $xml.LoadXml('<toast scenario="default"><visual><binding template="ToastGeneric"><text></text><text></text></binding></visual><audio silent="true"/></toast>')
  $nodos = $xml.GetElementsByTagName('text')
  [void]$nodos.Item(0).AppendChild($xml.CreateTextNode($titulo))
  [void]$nodos.Item(1).AppendChild($xml.CreateTextNode($cuerpo))
  $toast = [Windows.UI.Notifications.ToastNotification]::new($xml)
  $aumid = '{1AC14E77-02E7-4E5D-B744-2EB1AE5198B7}\WindowsPowerShell\v1.0\powershell.exe'
  [Windows.UI.Notifications.ToastNotificationManager]::CreateToastNotifier($aumid).Show($toast)
  $toastOk = $true
} catch { $toastOk = $false }`

// guionBanda dibuja la franja de arriba y la mantiene mientras haya actividad.
//
// LOS ESTILOS DE LA VENTANA SON EL DISEÑO, no un detalle:
//   - WS_EX_TRANSPARENT y WS_EX_LAYERED: los clics la atraviesan. Lo que esté debajo se sigue
//     usando como si la banda no estuviera.
//   - WS_EX_NOACTIVATE y ShowWithoutActivation: aparecer no le roba el foco a quien está
//     escribiendo. Una banda que corta lo que tipeás es peor que ninguna.
//   - WS_EX_TOOLWINDOW: no ocupa lugar en la barra de tareas ni en Alt+Tab.
//
// SE DECLARA CONSCIENTE DE LOS DPI antes de crear la ventana. Si no, en una pantalla escalada
// Windows estira el texto y se ve borroso. El alto se calcula con la escala real.
const guionBanda = `$mutex = New-Object System.Threading.Mutex($false, 'Local\MusubiBanda')
if (-not $mutex.WaitOne(0)) { exit 0 }
Add-Type -AssemblyName System.Windows.Forms
Add-Type -AssemblyName System.Drawing
Add-Type -ReferencedAssemblies System.Windows.Forms, System.Drawing -TypeDefinition @'
using System;
using System.Runtime.InteropServices;
using System.Windows.Forms;
public class MusubiBanda : Form {
  [DllImport("user32.dll")] public static extern bool SetProcessDPIAware();
  protected override bool ShowWithoutActivation { get { return true; } }
  protected override CreateParams CreateParams {
    get {
      CreateParams cp = base.CreateParams;
      cp.ExStyle |= 0x00080000 | 0x00000020 | 0x00000080 | 0x08000000 | 0x00000008;
      return cp;
    }
  }
}
'@
[void][MusubiBanda]::SetProcessDPIAware()
[System.Windows.Forms.Application]::EnableVisualStyles()
$g = [System.Drawing.Graphics]::FromHwnd([IntPtr]::Zero)
$escala = $g.DpiY / 96.0
$g.Dispose()
$alto = [int](32 * $escala)
$pantalla = [System.Windows.Forms.Screen]::PrimaryScreen.Bounds
$inicio = Get-Date
$banda = New-Object MusubiBanda
$banda.FormBorderStyle = 'None'
$banda.ShowInTaskbar = $false
$banda.TopMost = $true
$banda.StartPosition = 'Manual'
$banda.Bounds = New-Object System.Drawing.Rectangle($pantalla.X, $pantalla.Y, $pantalla.Width, $alto)
$banda.BackColor = [System.Drawing.Color]::FromArgb(17, 24, 39)
$banda.Opacity = 0.94
$linea = New-Object System.Windows.Forms.Panel
$linea.Dock = 'Bottom'
$linea.Height = [Math]::Max(2, [int](2 * $escala))
$linea.BackColor = [System.Drawing.Color]::FromArgb(245, 158, 11)
$texto = New-Object System.Windows.Forms.Label
$texto.Dock = 'Fill'
$texto.TextAlign = 'MiddleCenter'
$texto.AutoEllipsis = $true
$texto.ForeColor = [System.Drawing.Color]::FromArgb(243, 244, 246)
$texto.Font = New-Object System.Drawing.Font('Segoe UI Semibold', 10)
$texto.Text = [string][char]0x25CF + '   ' + $titulo + '   ' + [string][char]0x00B7 + '   ' + $cuerpo + '   ' + [string][char]0x00B7 + '   desde ' + $inicio.ToString('HH:mm')
$banda.Controls.Add($texto)
$banda.Controls.Add($linea)
$globo = $null
if (-not $toastOk) {
  $globo = New-Object System.Windows.Forms.NotifyIcon
  $globo.Icon = [System.Drawing.SystemIcons]::Information
  $globo.Visible = $true
  $globo.ShowBalloonTip(10000, $titulo, $cuerpo, [System.Windows.Forms.ToolTipIcon]::Info)
}
$reloj = New-Object System.Windows.Forms.Timer
$reloj.Interval = 5000
$reloj.add_Tick({
  $ultima = $inicio
  if (Test-Path -LiteralPath $ruta) {
    $marca = (Get-Item -LiteralPath $ruta).LastWriteTime
    if ($marca -gt $ultima) { $ultima = $marca }
  }
  $ahora = Get-Date
  if ((($ahora - $ultima).TotalMinutes -ge $silencioMin) -or (($ahora - $inicio).TotalHours -ge 12)) {
    $reloj.Stop()
    $banda.Close()
  }
})
$reloj.Start()
[System.Windows.Forms.Application]::Run($banda)
if ($globo) { $globo.Dispose() }
$mutex.ReleaseMutex()`

// guionPreguntaWindows arma el diálogo de `pide`. LA RESPUESTA ES EL CÓDIGO DE SALIDA: 0 si
// apretó Sí, 1 si no.
//
// Va por código de salida y no por stdout porque, cuando el agente corre en la sesión 0, el diálogo
// se lanza en OTRA sesión (lanzarEnSesionDelUsuario). Ahí no hay tubería compartida que leer, pero
// el código de salida sí se puede pedir sobre el proceso.
//
// EL DUEÑO INVISIBLE CON TopMost hace que el diálogo salga ADELANTE. Un MessageBox lanzado desde un
// proceso sin ventana puede quedar detrás de lo que la persona tiene abierto. Ahí vence el plazo y
// termina en «nadie contestó» con alguien sentado enfrente.
func guionPreguntaWindows(texto string) string {
	return strings.Join([]string{
		`Add-Type -AssemblyName System.Windows.Forms`,
		`$duenio = New-Object System.Windows.Forms.Form -Property @{ TopMost = $true; ShowInTaskbar = $false }`,
		`$r = [System.Windows.Forms.MessageBox]::Show($duenio, '` + escaparPS(cuerpoDelAviso(texto)) + `', '` +
			escaparPS(tituloAviso) + `', [System.Windows.Forms.MessageBoxButtons]::YesNo, ` +
			`[System.Windows.Forms.MessageBoxIcon]::Question)`,
		`$duenio.Dispose()`,
		`if ($r -eq [System.Windows.Forms.DialogResult]::Yes) { exit 0 } else { exit 1 }`,
	}, "\n")
}

// codificarPS lo deja listo para `-EncodedCommand`: UTF-16LE en base64, que es lo que PowerShell
// espera.
//
// SE CODIFICA EN VEZ DE PASARLO POR `-Command` porque el guion lleva comillas, saltos de línea y
// un bloque de C#. Por la línea de comandos de Windows, cada uno de esos es una regla de escape
// distinta, y el guion tiene que llegar entero, byte por byte.
func codificarPS(guion string) string {
	u := utf16.Encode([]rune(guion))
	b := make([]byte, 2*len(u))
	for i, r := range u {
		b[2*i] = byte(r)
		b[2*i+1] = byte(r >> 8)
	}
	return base64.StdEncoding.EncodeToString(b)
}

// argsPowerShellOculto son los argumentos con los que se lanza un guion del avisador.
func argsPowerShellOculto(guion string) []string {
	return []string{"-NoProfile", "-NonInteractive", "-ExecutionPolicy", "Bypass",
		"-WindowStyle", "Hidden", "-EncodedCommand", codificarPS(guion)}
}
