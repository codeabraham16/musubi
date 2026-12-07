//go:build windows

package main

// El avisador en Windows. Lo que DIBUJA está en avisador_guion.go; acá está DÓNDE y CÓMO se lanza.
//
// ════════════════════════════════════════════════════════════════════════════════════════════
// UN SERVICIO DE WINDOWS NO PUEDE DIBUJARLE A NADIE, Y NO DA ERROR
//
// Desde Vista, los servicios y las tareas que corren como SYSTEM viven en la SESIÓN 0, aislada de
// la del usuario. Un MessageBox lanzado desde ahí se crea sin problema, no falla, y NADIE LO VE:
// queda en un escritorio que no se muestra.
//
// Hasta el 2026-12-07 eso se resolvía declarando que no se podía. El agente de gio corre como
// SYSTEM al arranque (-AlArranque) y figuraba `puede_preguntar: false`: la Sala trabajaba en su PC
// y Gio no veía nada. El dueño decidió que la instalación de la flota es PRIVILEGIADA por defecto,
// así que «SYSTEM en la sesión 0» pasa a ser el caso normal y no la excepción.
//
// ════════════════════════════════════════════════════════════════════════════════════════════
// SYSTEM LANZA EL GUION ADENTRO DE LA SESIÓN DEL USUARIO
//
// SYSTEM puede pedir el token de quien tiene la sesión en la consola (WTSQueryUserToken) y crear
// un proceso con él en el escritorio `winsta0\default` (CreateProcessAsUser). Ese proceso es el
// que dibuja, y corre con los permisos del usuario, no con los de SYSTEM. Es lo mismo que hacen
// las herramientas de administración remota, y no hace falta una segunda tarea ni un canal entre
// procesos.
//
// Si nadie inició sesión, no hay a quién avisarle, y se dice: el aviso vuelve como falla con el
// motivo, y una pregunta vuelve `no_se_pudo`, que `pide` trata como negada.

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"syscall"
	"time"
	"unsafe"

	"musubi/internal/fleet"
)

// STDLIB PURA, IGUAL QUE EL COLECTOR DE WINDOWS. `golang.org/x/sys/windows` trae todo esto
// envuelto, pero usarla la promovería de INDIRECTA a DIRECTA: la séptima dependencia de un repo
// que tiene seis por decisión. `syscall.NewLazyDLL` resuelve el símbolo en tiempo de ejecución, y
// CreateProcessAsUser ya viene en `syscall`.
var (
	kernel32Aviso                    = syscall.NewLazyDLL("kernel32.dll")
	procProcessIdToSessionId         = kernel32Aviso.NewProc("ProcessIdToSessionId")
	procWTSGetActiveConsoleSessionId = kernel32Aviso.NewProc("WTSGetActiveConsoleSessionId")
	wtsapi32Aviso                    = syscall.NewLazyDLL("wtsapi32.dll")
	procWTSQueryUserToken            = wtsapi32Aviso.NewProc("WTSQueryUserToken")
	userenvAviso                     = syscall.NewLazyDLL("userenv.dll")
	procCreateEnvironmentBlock       = userenvAviso.NewProc("CreateEnvironmentBlock")
	procDestroyEnvironmentBlock      = userenvAviso.NewProc("DestroyEnvironmentBlock")
)

const (
	sidLocalSystem          = "S-1-5-18"
	sinSesionEnConsola      = 0xFFFFFFFF
	createNoWindow          = 0x08000000
	createUnicodeEnviroment = 0x00000400
	startfUseShowWindow     = 0x00000001
	swHide                  = 0
)

// Las dos formas de lanzar, que detectarAvisador elige una vez por proceso.
const (
	herramientaEnSesion    = "powershell"          // el agente ya corre en la sesión del usuario
	herramientaDesdeCero   = "powershell-sesion-0" // el agente es SYSTEM y lanza en la sesión del usuario
	motivoSinNadieEnSesion = "no hay nadie con la sesión iniciada en esta PC: no hay a quién avisarle"
)

// detectarAvisador decide si este proceso puede hacer que algo se vea en la pantalla del usuario.
//
// SE MIRA LA SESIÓN DEL PROCESO Y NO SI EL BINARIO EXISTE. Desde una sesión interactiva se lanza
// directo. Desde la sesión 0 sólo SYSTEM puede lanzar en la sesión del usuario: un servicio con
// otra cuenta no tiene ese privilegio, y declarar que puede sería la promesa vacía que este eje
// evita.
func detectarAvisador() fleet.CapacidadDeAvisar {
	if _, err := exec.LookPath("powershell.exe"); err != nil {
		return fleet.CapacidadDeAvisar{Motivo: "no hay powershell.exe en el PATH"}
	}
	sesion, err := sesionDelProceso()
	if err != nil {
		return fleet.CapacidadDeAvisar{Motivo: "no se pudo determinar la sesión del proceso: " + err.Error()}
	}
	if sesion != 0 {
		return fleet.CapacidadDeAvisar{Puede: true, Herramienta: herramientaEnSesion}
	}
	if !soySystem() {
		return fleet.CapacidadDeAvisar{Motivo: "el agente corre en la SESIÓN 0 con una cuenta que no es " +
			"SYSTEM: no puede lanzar nada en la sesión del usuario, así que nadie vería el aviso. " +
			"Reinstalalo con el instalador privilegiado (corre como SYSTEM al arranque)"}
	}
	return fleet.CapacidadDeAvisar{Puede: true, Herramienta: herramientaDesdeCero}
}

// sesionDelProceso devuelve la sesión de Windows de este proceso.
func sesionDelProceso() (uint32, error) {
	var sesion uint32
	// El valor de retorno es un BOOL: 0 = falló. `err` de Call() SIEMPRE trae algo (el último
	// error del hilo, que puede ser de una llamada anterior), así que se mira el retorno.
	ok, _, err := procProcessIdToSessionId.Call(uintptr(syscall.Getpid()), uintptr(unsafe.Pointer(&sesion)))
	if ok == 0 {
		return 0, err
	}
	return sesion, nil
}

// soySystem dice si el proceso corre como LocalSystem, la única cuenta que puede pedir el token de
// otra sesión.
func soySystem() bool {
	tok, err := syscall.OpenCurrentProcessToken()
	if err != nil {
		return false
	}
	defer tok.Close()
	u, err := tok.GetTokenUser()
	if err != nil {
		return false
	}
	sid, err := u.User.Sid.String()
	return err == nil && sid == sidLocalSystem
}

// correrAvisador muestra la tarjeta y la bolita de la bandeja SIN esperar. El guion queda corriendo solo
// mientras dura la tanda; el agente vuelve en el acto y sigue atendiendo comandos.
func correrAvisador(_ context.Context, c fleet.CapacidadDeAvisar, texto string) error {
	guion := guionAvisoWindows(texto, rutaDeActividad())
	if c.Herramienta == herramientaDesdeCero {
		h, err := lanzarEnSesionDelUsuario(argsPowerShellOculto(guion))
		if err != nil {
			return err
		}
		syscall.CloseHandle(h)
		return nil
	}
	cmd := exec.Command("powershell.exe", argsPowerShellOculto(guion)...)
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: createNoWindow}
	if err := cmd.Start(); err != nil {
		return err
	}
	// Se recoge el proceso cuando termine, para no dejar un zombi por aviso.
	go func() { _ = cmd.Wait() }()
	return nil
}

// correrPregunta muestra el diálogo de `pide` y espera. EL CÓDIGO DE SALIDA ES LA RESPUESTA: 0 =
// apretó Sí. Cualquier otra cosa es una negativa, incluida la ventana cerrada con la X.
func correrPregunta(ctx context.Context, c fleet.CapacidadDeAvisar, texto string) fleet.RespuestaAviso {
	guion := guionPreguntaWindows(texto)
	if c.Herramienta == herramientaDesdeCero {
		h, err := lanzarEnSesionDelUsuario(argsPowerShellOculto(guion))
		if err != nil {
			return fleet.RespuestaNoSePudo
		}
		defer syscall.CloseHandle(h)
		codigo, ok := esperarProceso(ctx, h)
		if ok && codigo == 0 {
			return fleet.RespuestaConcedida
		}
		// Si venció el plazo, el llamador mira el contexto y lo devuelve como `sin_respuesta`.
		return fleet.RespuestaNegada
	}
	cmd := exec.CommandContext(ctx, "powershell.exe", argsPowerShellOculto(guion)...)
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: createNoWindow}
	if err := cmd.Run(); err != nil {
		return fleet.RespuestaNegada
	}
	return fleet.RespuestaConcedida
}

// esperarProceso espera a que termine el proceso hasta el plazo del contexto. Si vence, lo mata:
// un diálogo que sigue abierto después de que el cerebro dejó de esperar respondería a una pregunta
// que ya nadie hace.
func esperarProceso(ctx context.Context, h syscall.Handle) (uint32, bool) {
	espera := uint32(syscall.INFINITE)
	if limite, hay := ctx.Deadline(); hay {
		resta := time.Until(limite)
		if resta < 0 {
			resta = 0
		}
		espera = uint32(resta / time.Millisecond)
	}
	ev, err := syscall.WaitForSingleObject(h, espera)
	if err != nil || ev != syscall.WAIT_OBJECT_0 {
		_ = syscall.TerminateProcess(h, 1)
		return 0, false
	}
	var codigo uint32
	if err := syscall.GetExitCodeProcess(h, &codigo); err != nil {
		return 0, false
	}
	return codigo, true
}

// lanzarEnSesionDelUsuario crea powershell.exe en el escritorio de quien tiene la sesión en la
// consola, con SU token. Devuelve el handle del proceso; lo cierra quien llama.
func lanzarEnSesionDelUsuario(args []string) (syscall.Handle, error) {
	r, _, _ := procWTSGetActiveConsoleSessionId.Call()
	sesion := uint32(r)
	if sesion == sinSesionEnConsola || sesion == 0 {
		return 0, errNoSePuedeAvisar{motivo: motivoSinNadieEnSesion}
	}
	var tok syscall.Token
	if ok, _, err := procWTSQueryUserToken.Call(uintptr(sesion), uintptr(unsafe.Pointer(&tok))); ok == 0 {
		// ERROR_NO_TOKEN: la consola está en la pantalla de inicio de sesión.
		if errors.Is(err, syscall.Errno(1008)) {
			return 0, errNoSePuedeAvisar{motivo: motivoSinNadieEnSesion}
		}
		return 0, errNoSePuedeAvisar{motivo: "no se pudo obtener el token de la sesión del usuario: " + err.Error()}
	}
	defer tok.Close()

	// EL ENTORNO DEL USUARIO, no el de SYSTEM. Sin él, el guion arranca con las variables de
	// SYSTEM (APPDATA, TEMP) y la notificación nativa puede no encontrar dónde registrarse.
	var entorno *uint16
	if ok, _, _ := procCreateEnvironmentBlock.Call(uintptr(unsafe.Pointer(&entorno)), uintptr(tok), 0); ok == 0 {
		entorno = nil
	} else {
		defer procDestroyEnvironmentBlock.Call(uintptr(unsafe.Pointer(entorno)))
	}

	ps, err := exec.LookPath("powershell.exe")
	if err != nil {
		return 0, err
	}
	linea := syscall.EscapeArg(ps)
	for _, a := range args {
		linea += " " + syscall.EscapeArg(a)
	}
	lineaW, err := syscall.UTF16PtrFromString(linea)
	if err != nil {
		return 0, err
	}
	escritorio, _ := syscall.UTF16PtrFromString(`winsta0\default`)
	si := syscall.StartupInfo{Desktop: escritorio, Flags: startfUseShowWindow, ShowWindow: swHide}
	si.Cb = uint32(unsafe.Sizeof(si))
	var pi syscall.ProcessInformation
	flags := uint32(createNoWindow)
	if entorno != nil {
		flags |= createUnicodeEnviroment
	}
	if err := syscall.CreateProcessAsUser(tok, nil, lineaW, nil, nil, false, flags, entorno, nil, &si, &pi); err != nil {
		return 0, errNoSePuedeAvisar{motivo: "no se pudo lanzar el aviso en la sesión del usuario: " + err.Error()}
	}
	syscall.CloseHandle(pi.Thread)
	return pi.Process, nil
}

// rutaDeActividad es el archivo cuya fecha renueva el agente con cada comando, y que la bolita de la bandeja mira
// para saber si la tanda sigue. Vive en ProgramData porque lo escribe SYSTEM y lo lee el usuario.
func rutaDeActividad() string {
	base := os.Getenv("ProgramData")
	if base == "" {
		base = `C:\ProgramData`
	}
	return filepath.Join(base, "Musubi", "actividad")
}

// marcarActividad renueva la fecha del archivo de actividad. Es best-effort: si falla, la bolita se
// cierra antes de tiempo, y eso no frena ningún comando.
//
// NO SIGUE ENLACES. El agente puede ser SYSTEM y la carpeta queda en ProgramData, donde un usuario
// común puede crear cosas. Si la carpeta o el archivo resultan ser un enlace o un punto de montaje,
// no se escribe: SYSTEM escribiendo a través de un enlace que armó otro es el ataque clásico.
// Sobre un archivo que ya existe sólo se tocan las fechas, nunca el contenido.
func marcarActividad() {
	ruta := rutaDeActividad()
	dir := filepath.Dir(ruta)
	if fi, err := os.Lstat(dir); err != nil {
		if !os.IsNotExist(err) || os.MkdirAll(dir, 0o755) != nil {
			return
		}
	} else if !fi.IsDir() {
		return
	}
	ahora := time.Now()
	fi, err := os.Lstat(ruta)
	if err == nil {
		if fi.Mode().IsRegular() {
			_ = os.Chtimes(ruta, ahora, ahora)
		}
		return
	}
	if !os.IsNotExist(err) {
		return
	}
	f, err := os.OpenFile(ruta, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o644)
	if err != nil {
		return
	}
	_ = f.Close()
}
