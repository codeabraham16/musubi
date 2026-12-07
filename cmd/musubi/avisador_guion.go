package main

// avisador_guion.go arma lo que el agente de Windows DIBUJA cuando alguien trabaja en la máquina.
//
// ════════════════════════════════════════════════════════════════════════════════════════════
// UNA TARJETA Y UNA BOLITA EN LA BANDEJA (rediseño del dueño, 2026-12-07)
//
// La primera versión ponía un toast de Windows y una BANDA de lado a lado arriba de la pantalla,
// visible toda la tanda. El dueño la vio y la descartó: «no me gusta, está durando mucho ahí
// arriba; prefiero algo arriba a la derecha de la pantalla principal y menos invasivo, un recuadro
// que al cerrarlo se mantenga en la barra de tareas, en segundo plano, con una bolita verde
// titilando, como diciendo "estoy en vivo", por si lo deseás cerrar». Quedan dos piezas:
//
//   - La TARJETA: un recuadro chico arriba a la derecha de la pantalla principal (dentro del área
//     de trabajo, sin tapar la barra de tareas). Entra con un fundido, dice quién y desde qué hora,
//     y se va sola a los pocos segundos —o cuando se la cierra con la ✕ o con un clic—. Mientras
//     el mouse está encima no se va.
//   - La BOLITA: un ícono verde que titila en la bandeja del sistema SÓLO MIENTRAS HAY COMANDOS
//     CORRIENDO. Se apaga cuando pasa fleet.GraciaDeLaBolita sin una marca nueva, y se vuelve a
//     prender sola si llega otro comando en la misma tanda (que no trae aviso nuevo del cerebro).
//     Un clic vuelve a mostrar la tarjeta; el menú del botón derecho trae «Cerrar», que la saca.
//     Segundo pedido del dueño, el mismo día: «la bolita debe estar activa sólo cuando está
//     ejecutando comandos; al irse tiene que desaparecer, para más control visual y saber».
//
// El PROCESO del aviso vive lo que dura la tanda (fleet.SilencioQueCierraLaTanda sin actividad),
// aunque la bolita esté apagada: es el que la vuelve a prender si la Sala sigue trabajando.
//
// La tarjeta no toma el foco ni aparece en la barra de tareas ni en Alt+Tab: aparecer no le corta
// el tipeo a quien está escribiendo.
//
// ════════════════════════════════════════════════════════════════════════════════════════════
// ESTE ARCHIVO NO LLEVA BUILD TAG, A PROPÓSITO
//
// Sólo lo usa Windows, pero es texto puro. Sin tag se compila y se prueba en el Linux de la CI.
// Lo que de verdad hay que custodiar es el texto: que lo que manda el cerebro no pueda escaparse
// de la cadena de PowerShell, y que la bolita lea la marca de actividad que escribe el agente.
//
// EL C# SE ESCRIBE EN C# 5. Add-Type de Windows PowerShell 5.1 compila con el csc del .NET
// Framework, que no conoce `$"..."`, `?.` ni los miembros con `=>`. Uno de esos y no se dibuja
// nada, en silencio, en la PC de otra persona.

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

// tituloAviso es el título de la tarjeta y de la bolita de la bandeja.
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

// guionAvisoWindows arma el guion de PowerShell que muestra la tarjeta y la bolita de la bandeja.
//
// `rutaActividad` es el archivo cuya fecha de modificación el agente renueva con cada comando
// (marcarActividad). La bolita la mira cada dos segundos: se ve mientras la marca tenga menos de
// fleet.GraciaDeLaBolita, y el proceso termina cuando pasa fleet.SilencioQueCierraLaTanda.
//
// EL TEXTO VIAJA COMO ARGUMENTO, NO PEGADO EN EL C#. Las cuatro asignaciones de arriba son
// cadenas simples de PowerShell, escapadas con escaparPS, y el C# las recibe como parámetros de
// MusubiAviso.Correr. Un nombre raro en el texto del cerebro no puede cambiar el código que se
// compila.
//
// UNA SOLA TARJETA POR SESIÓN. Un mutex con nombre (`Local\` es por sesión de Windows) hace que
// un segundo aviso mientras el primero sigue vivo no dibuje otra encima.
func guionAvisoWindows(texto, rutaActividad string) string {
	cuerpo := escaparPS(cuerpoDelAviso(texto))
	ruta := escaparPS(rutaActividad)
	minutos := strconv.Itoa(int(fleet.SilencioQueCierraLaTanda.Minutes()))
	gracia := strconv.Itoa(int(fleet.GraciaDeLaBolita.Seconds()))
	return strings.Join([]string{
		`$ErrorActionPreference = 'SilentlyContinue'`,
		`$titulo = '` + escaparPS(tituloAviso) + `'`,
		`$cuerpo = '` + cuerpo + `'`,
		`$ruta = '` + ruta + `'`,
		`$silencioMin = ` + minutos,
		`$graciaSeg = ` + gracia,
		guionTarjeta,
	}, "\n")
}

// limiteTextoBandeja es lo más largo que acepta NotifyIcon.Text en el .NET Framework. Pasarse no
// recorta: tira una excepción, y la bolita no aparece. El C# recorta a este número.
const limiteTextoBandeja = 63

// guionTarjeta dibuja la tarjeta y la bolita, y las mantiene mientras haya actividad.
//
// LOS ESTILOS DE LA VENTANA SON PARTE DEL DISEÑO:
//   - WS_EX_NOACTIVATE (0x08000000) y ShowWithoutActivation: aparecer no le roba el foco a quien
//     está escribiendo.
//   - WS_EX_TOOLWINDOW (0x00000080): no ocupa lugar en la barra de tareas ni en Alt+Tab.
//   - WS_EX_TOPMOST (0x00000008): queda adelante de las ventanas abiertas.
//   - CS_DROPSHADOW (0x00020000): la sombra suave que la despega del fondo.
//
// LAS ESQUINAS REDONDEADAS las pone Windows 11 (DWMWA_WINDOW_CORNER_PREFERENCE), con borde
// suavizado. Si el sistema no lo sabe hacer (Windows 10 contesta con error), se recorta la ventana
// con una región redondeada: el borde sale un poco más duro, pero sale.
//
// SE DECLARA CONSCIENTE DE LOS DPI antes de crear nada. Si no, en una pantalla escalada Windows
// estira el texto y se ve borroso. Las medidas en píxeles pasan por P(), con la escala real.
const guionTarjeta = `$mutex = New-Object System.Threading.Mutex($false, 'Local\MusubiAviso')
if (-not $mutex.WaitOne(0)) { exit 0 }
Add-Type -AssemblyName System.Windows.Forms
Add-Type -AssemblyName System.Drawing
Add-Type -ReferencedAssemblies System.Windows.Forms, System.Drawing -TypeDefinition @'
using System;
using System.Drawing;
using System.Drawing.Drawing2D;
using System.IO;
using System.Runtime.InteropServices;
using System.Windows.Forms;

public class MusubiTarjeta : Form {
  [DllImport("user32.dll")] public static extern bool SetProcessDPIAware();
  [DllImport("dwmapi.dll")] static extern int DwmSetWindowAttribute(IntPtr hwnd, int atributo, ref int valor, int largo);

  static readonly Color Fondo = Color.FromArgb(17, 24, 39);
  static readonly Color Borde = Color.FromArgb(55, 65, 81);
  static readonly Color FondoCerrar = Color.FromArgb(31, 41, 55);
  static readonly Color Verde = Color.FromArgb(34, 197, 94);
  static readonly Color VerdeFondo = Color.FromArgb(20, 83, 45);
  static readonly Color TextoClaro = Color.FromArgb(243, 244, 246);
  static readonly Color TextoMedio = Color.FromArgb(209, 213, 219);
  static readonly Color TextoTenue = Color.FromArgb(156, 163, 175);

  readonly string titulo;
  readonly string cuerpo;
  readonly string desde;
  readonly float k;
  readonly Font fuenteTitulo = new Font("Segoe UI Semibold", 10.5f);
  readonly Font fuenteCuerpo = new Font("Segoe UI", 9.5f);
  readonly Font fuenteChica = new Font("Segoe UI", 8.5f);
  readonly Font fuentePildora = new Font("Segoe UI Semibold", 7f);
  readonly Timer pulso = new Timer();
  readonly Timer fundido = new Timer();
  readonly Timer vida = new Timer();
  Rectangle zonaCerrar;
  bool sobreCerrar;
  bool esquinasDelSistema;
  double opacidadDestino;
  float fase;

  public MusubiTarjeta(string titulo, string cuerpo, DateTime inicio, float k) {
    this.titulo = titulo;
    this.cuerpo = cuerpo;
    this.desde = "desde " + inicio.ToString("HH:mm");
    this.k = k;
    FormBorderStyle = FormBorderStyle.None;
    ShowInTaskbar = false;
    TopMost = true;
    StartPosition = FormStartPosition.Manual;
    BackColor = Fondo;
    DoubleBuffered = true;
    Opacity = 0;
    Size = new Size(P(344), P(92));
    zonaCerrar = new Rectangle(Width - P(36), P(10), P(26), P(26));
    pulso.Interval = 50;
    pulso.Tick += delegate {
      fase += 0.036f;
      if (fase >= 1f) { fase -= 1f; }
      Invalidate(new Rectangle(0, 0, P(44), P(48)));
    };
    fundido.Interval = 15;
    fundido.Tick += delegate {
      double paso = 0.08;
      if (Opacity < opacidadDestino) {
        Opacity = Math.Min(opacidadDestino, Opacity + paso);
      } else if (Opacity > opacidadDestino) {
        Opacity = Math.Max(opacidadDestino, Opacity - paso);
      }
      if (Math.Abs(Opacity - opacidadDestino) < 0.001) {
        fundido.Stop();
        if (opacidadDestino <= 0) { Hide(); pulso.Stop(); }
      }
    };
    vida.Interval = 9000;
    vida.Tick += delegate {
      if (!Bounds.Contains(Cursor.Position)) { Ocultar(); }
    };
  }

  int P(float x) { return (int)Math.Round(x * k); }

  protected override bool ShowWithoutActivation { get { return true; } }

  protected override CreateParams CreateParams {
    get {
      CreateParams cp = base.CreateParams;
      cp.ExStyle |= 0x08000000 | 0x00000080 | 0x00000008;
      cp.ClassStyle |= 0x00020000;
      return cp;
    }
  }

  protected override void OnHandleCreated(EventArgs e) {
    base.OnHandleCreated(e);
    try {
      int redondo = 2;
      int color = Borde.R | (Borde.G << 8) | (Borde.B << 16);
      esquinasDelSistema = DwmSetWindowAttribute(Handle, 33, ref redondo, 4) == 0;
      if (esquinasDelSistema) { DwmSetWindowAttribute(Handle, 34, ref color, 4); }
    } catch (Exception) {
      esquinasDelSistema = false;
    }
    if (!esquinasDelSistema) {
      Region = new Region(Redondeado(new RectangleF(0, 0, Width, Height), P(12)));
    }
  }

  public void Mostrar() {
    Rectangle area = Screen.PrimaryScreen.WorkingArea;
    Location = new Point(area.Right - Width - P(16), area.Top + P(16));
    if (!Visible) { Opacity = 0; Show(); }
    opacidadDestino = 0.97;
    fundido.Start();
    pulso.Start();
    vida.Stop();
    vida.Start();
  }

  public void Ocultar() {
    vida.Stop();
    opacidadDestino = 0;
    fundido.Start();
  }

  static GraphicsPath Redondeado(RectangleF r, float radio) {
    float d = radio * 2;
    GraphicsPath camino = new GraphicsPath();
    camino.AddArc(r.X, r.Y, d, d, 180, 90);
    camino.AddArc(r.Right - d, r.Y, d, d, 270, 90);
    camino.AddArc(r.Right - d, r.Bottom - d, d, d, 0, 90);
    camino.AddArc(r.X, r.Bottom - d, d, d, 90, 90);
    camino.CloseFigure();
    return camino;
  }

  protected override void OnPaint(PaintEventArgs e) {
    Graphics g = e.Graphics;
    g.SmoothingMode = SmoothingMode.AntiAlias;
    if (!esquinasDelSistema) {
      using (GraphicsPath borde = Redondeado(new RectangleF(0.5f, 0.5f, Width - 1.5f, Height - 1.5f), P(12)))
      using (Pen lapiz = new Pen(Borde, 1f)) { g.DrawPath(lapiz, borde); }
    }
    float cx = P(25);
    float cy = P(25);
    float radio = P(5);
    float halo = radio + P(7) * fase;
    int alfa = (int)(110 * (1f - fase));
    using (SolidBrush b = new SolidBrush(Color.FromArgb(alfa, Verde))) {
      g.FillEllipse(b, cx - halo, cy - halo, halo * 2, halo * 2);
    }
    using (SolidBrush b = new SolidBrush(Verde)) {
      g.FillEllipse(b, cx - radio, cy - radio, radio * 2, radio * 2);
    }
    TextFormatFlags una = TextFormatFlags.NoPadding | TextFormatFlags.SingleLine;
    Size tTitulo = TextRenderer.MeasureText(g, titulo, fuenteTitulo, Size.Empty, una);
    int yTitulo = (int)cy - tTitulo.Height / 2;
    TextRenderer.DrawText(g, titulo, fuenteTitulo, new Point(P(42), yTitulo), TextoClaro, una);
    string etiqueta = "EN VIVO";
    Size tEtiqueta = TextRenderer.MeasureText(g, etiqueta, fuentePildora, Size.Empty, una);
    RectangleF pildora = new RectangleF(P(42) + tTitulo.Width + P(8), cy - P(8), tEtiqueta.Width + P(12), P(16));
    using (GraphicsPath camino = Redondeado(pildora, P(8)))
    using (SolidBrush b = new SolidBrush(VerdeFondo)) { g.FillPath(b, camino); }
    TextRenderer.DrawText(g, etiqueta, fuentePildora, Rectangle.Round(pildora), Verde,
      una | TextFormatFlags.HorizontalCenter | TextFormatFlags.VerticalCenter);
    Size tDesde = TextRenderer.MeasureText(g, desde, fuenteChica, Size.Empty, una);
    TextRenderer.DrawText(g, desde, fuenteChica, new Point(zonaCerrar.Left - P(6) - tDesde.Width, (int)cy - tDesde.Height / 2), TextoTenue, una);
    if (sobreCerrar) {
      using (GraphicsPath camino = Redondeado(zonaCerrar, P(6)))
      using (SolidBrush b = new SolidBrush(FondoCerrar)) { g.FillPath(b, camino); }
    }
    float m = P(9);
    using (Pen x = new Pen(sobreCerrar ? TextoClaro : TextoTenue, Math.Max(1f, 1.5f * k))) {
      x.StartCap = LineCap.Round;
      x.EndCap = LineCap.Round;
      g.DrawLine(x, zonaCerrar.Left + m, zonaCerrar.Top + m, zonaCerrar.Right - m, zonaCerrar.Bottom - m);
      g.DrawLine(x, zonaCerrar.Right - m, zonaCerrar.Top + m, zonaCerrar.Left + m, zonaCerrar.Bottom - m);
    }
    Rectangle texto = new Rectangle(P(42), P(44), Width - P(42) - P(20), Height - P(44) - P(12));
    TextRenderer.DrawText(g, cuerpo, fuenteCuerpo, texto, TextoMedio,
      TextFormatFlags.NoPadding | TextFormatFlags.WordBreak | TextFormatFlags.EndEllipsis);
  }

  protected override void OnMouseMove(MouseEventArgs e) {
    base.OnMouseMove(e);
    bool ahora = zonaCerrar.Contains(e.Location);
    if (ahora != sobreCerrar) { sobreCerrar = ahora; Invalidate(); }
    Cursor = ahora ? Cursors.Hand : Cursors.Default;
  }

  protected override void OnMouseLeave(EventArgs e) {
    base.OnMouseLeave(e);
    if (sobreCerrar) { sobreCerrar = false; Invalidate(); }
    vida.Stop();
    vida.Start();
  }

  protected override void OnMouseClick(MouseEventArgs e) {
    base.OnMouseClick(e);
    Ocultar();
  }
}

public static class MusubiAviso {
  public static void Correr(string titulo, string cuerpo, string ruta, int silencioMin, int graciaSeg) {
    MusubiTarjeta.SetProcessDPIAware();
    Application.EnableVisualStyles();
    float k = 1f;
    using (Graphics g = Graphics.FromHwnd(IntPtr.Zero)) { k = g.DpiY / 96f; }
    DateTime inicio = DateTime.Now;
    MusubiTarjeta tarjeta = new MusubiTarjeta(titulo, cuerpo, inicio, k);
    Icon prendida = Bolita(true);
    Icon apagada = Bolita(false);
    NotifyIcon bandeja = new NotifyIcon();
    bandeja.Icon = prendida;
    string ayuda = titulo + " en vivo: " + cuerpo;
    if (ayuda.Length > 63) { ayuda = ayuda.Substring(0, 60) + "..."; }
    bandeja.Text = ayuda;
    ContextMenuStrip menu = new ContextMenuStrip();
    menu.Items.Add("Mostrar aviso", null, delegate { tarjeta.Mostrar(); });
    menu.Items.Add("Cerrar", null, delegate { Application.ExitThread(); });
    bandeja.ContextMenuStrip = menu;
    bandeja.MouseClick += delegate(object s, MouseEventArgs e) {
      if (e.Button == MouseButtons.Left) { tarjeta.Mostrar(); }
    };
    bandeja.Visible = true;
    bool encendida = true;
    Timer titila = new Timer();
    titila.Interval = 700;
    titila.Tick += delegate {
      encendida = !encendida;
      bandeja.Icon = encendida ? prendida : apagada;
    };
    titila.Start();
    Timer tanda = new Timer();
    tanda.Interval = 2000;
    tanda.Tick += delegate {
      DateTime ultima = inicio;
      try {
        if (File.Exists(ruta)) {
          DateTime marca = File.GetLastWriteTime(ruta);
          if (marca > ultima) { ultima = marca; }
        }
      } catch (Exception) { }
      DateTime ahora = DateTime.Now;
      if ((ahora - ultima).TotalMinutes >= silencioMin || (ahora - inicio).TotalHours >= 12) {
        Application.ExitThread();
        return;
      }
      bool trabajando = (ahora - ultima).TotalSeconds < graciaSeg;
      if (trabajando != bandeja.Visible) {
        bandeja.Visible = trabajando;
        if (trabajando) { titila.Start(); } else { titila.Stop(); }
      }
    };
    tanda.Start();
    tarjeta.Mostrar();
    Application.Run();
    titila.Stop();
    tanda.Stop();
    bandeja.Visible = false;
    bandeja.Dispose();
    tarjeta.Dispose();
  }

  static Icon Bolita(bool prendida) {
    Size t = SystemInformation.SmallIconSize;
    using (Bitmap lienzo = new Bitmap(t.Width, t.Height))
    using (Graphics g = Graphics.FromImage(lienzo)) {
      g.SmoothingMode = SmoothingMode.AntiAlias;
      g.Clear(Color.Transparent);
      float d = t.Width * 0.6f;
      float x = (t.Width - d) / 2f;
      float y = (t.Height - d) / 2f;
      if (prendida) {
        using (SolidBrush halo = new SolidBrush(Color.FromArgb(80, 34, 197, 94))) {
          g.FillEllipse(halo, 0.5f, 0.5f, t.Width - 1f, t.Height - 1f);
        }
      }
      Color centro = prendida ? Color.FromArgb(34, 197, 94) : Color.FromArgb(21, 128, 61);
      using (SolidBrush b = new SolidBrush(centro)) { g.FillEllipse(b, x, y, d, d); }
      return Icon.FromHandle(lienzo.GetHicon());
    }
  }
}
'@
[MusubiAviso]::Correr($titulo, $cuerpo, $ruta, $silencioMin, $graciaSeg)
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
