package mcp

import (
	"context"
	"os"
	"sync/atomic"
	"time"

	"musubi/internal/fleet"
	"musubi/internal/logx"
)

// principals_reload.go da RECARGA EN CALIENTE del registro de principals (Track 18). Sin esto
// loadPrincipals corría una sola vez al arranque, así que revocar o dar de alta a un miembro
// (editar principals.yaml) NO surtía efecto hasta reiniciar el daemon — una revocación que no es
// inmediata es un agujero: el token comprometido sigue autenticando hasta el próximo restart. Un
// goroutine de fondo vigila el mtime del archivo y re-lee cuando cambia. Es model-free y 0-deps
// (mtime-poll, no fsnotify), fiel al resto del repo.

// ImpactoDeNombre dice QUÉ AUTORIZACIONES NOMBRAN a una máquina, y existe porque renombrar un
// device NO es cosmético: es un cambio de autorización disfrazado (A64).
//
// Tres cosas de este repo indexan por NOMBRE de máquina y ninguna por id:
//
//	tieneGrant        → las concesiones de capacidad de `principals.yaml`
//	argvPermitido     → la allowlist de comandos por máquina (`exec_allow`)
//	Politica.Alcanza  → a qué máquinas alcanza una política (`config.yaml`)
//
// Los tres leen el nombre con la misma gramática (fleet.SelectorAlcanza y fleet.EntradaDeAllowlist),
// y este informe también: ver methods_renombrar.go.
//
// Así que un rename le puede SACAR `exec` a alguien, o DÁRSELO, o meter una máquina adentro del
// alcance de una política — sin que nadie lo haya pedido y sin que quede rastro de por qué. Este
// tipo es lo que permite decirlo ANTES, en vez de que se descubra cuando algo deja de andar.
type ImpactoDeNombre struct {
	// Concesiones son los principals cuya sección `fleet:` nombra esta máquina.
	Concesiones []string
	// Allowlists son los principals con una entrada de `exec_allow` que NOMBRA esta máquina: la
	// del comodín no cuenta, igual que en Concesiones, porque sobrevive al rename. Van aparte de
	// las concesiones porque se pierden distinto: quedarse sin concesión niega el
	// acceso —ruidoso, se nota—; quedarse sin entrada de allowlist con la SECCIÓN presente
	// deniega TODO comando por el paso 4 de argvPermitido, que es igual de silencioso y mucho
	// más confuso.
	Allowlists []string
}

func (i ImpactoDeNombre) Vacio() bool { return len(i.Concesiones) == 0 && len(i.Allowlists) == 0 }

// principalResolver abstrae "resolver un bearer a un principal": lo satisfacen el registro
// estático (*PrincipalRegistry, modo legacy sin archivo) y el recargable (*reloadableRegistry).
type principalResolver interface {
	resolve(token string) (*Principal, bool)
	// impactoDeNombre lista qué credenciales NOMBRAN esta máquina. Va en esta interfaz y no en
	// una aparte por el mismo motivo que porNombre: es la misma fuente de verdad, y dos
	// interfaces separadas invitarían a que el informe de impacto mire un registro más viejo que
	// el que autentica.
	impactoDeNombre(device string) ImpactoDeNombre
	// accesoSobre dice quién puede aprobar sobre esta máquina y a quién le queda `exec` sin
	// acotar. Va acá por el mismo motivo que impactoDeNombre: si mirara un registro distinto del
	// que autentica, el informe nombraría aprobadores que ya no pueden entrar.
	accesoSobre(d fleet.Device) AccesoDeDevice
	// concesionesSobre dice qué puede cada credencial sobre esta máquina (musubi_fleet_grants).
	// Mismo snapshot que autentica, por el mismo motivo que accesoSobre.
	concesionesSobre(d fleet.Device) []ConcesionDeLlave
	// porNombre resuelve SIN token: lo necesitan las políticas de flota (S10), que actúan con la
	// autoridad de alguien declarado en principals.yaml pero no presentan credencial ninguna.
	// Está en la misma interfaz que resolve a propósito — son la misma fuente de verdad, y dos
	// interfaces separadas invitarían a que una política mire un registro más viejo que el que
	// autentica a las personas. NIEGA LA CREDENCIAL VENCIDA, igual que resolve.
	porNombre(nombre string) (*Principal, bool)
	// porNombreAunqueVencida es el mismo lookup SIN la guarda de vencimiento. Es sólo para
	// DIAGNÓSTICO (explicar por qué algo no actúa, listar, validar al arrancar sin tumbar el
	// arranque). Nada que decida si alguien puede actuar debe llamarla: para eso está porNombre.
	porNombreAunqueVencida(nombre string) (*Principal, bool)
	// resumenDeVencimientos es lo que /metrics publica del registro (cuántas vencieron, cuánto le
	// falta a la próxima), sin nombres. Va acá por el mismo motivo que las otras: tiene que salir
	// del MISMO snapshot que autentica, o la alerta describiría un registro que ya no es el vigente.
	resumenDeVencimientos(ahora time.Time) ResumenVencimientos
	// usoDeIdentidades es la foto del uso por principal NOMBRADO (aciertos + último acierto). Va acá
	// por el mismo motivo que las otras: tiene que salir del MISMO snapshot que autentica, o
	// `token list` describiría un registro que ya no es el vigente. A diferencia de
	// resumenDeVencimientos, SÍ lleva nombres: es sólo para admin y NO alimenta /metrics.
	usoDeIdentidades() map[string]UsoIdentidad
}

// principalsReloadInterval es cada cuánto se chequea el mtime del registro. 10s da una revocación
// casi-inmediata sin costo perceptible (un os.Stat por intervalo).
//
// Es var y no const SÓLO para que una prueba pueda arrancar el servidor entero y ver una revocación
// sin esperar 10 s (TestRevocarSurteEfectoSinReiniciarElServidor). Se lee UNA vez, al armar el
// registro recargable, y queda en su campo: cambiarla con un servidor corriendo no le hace nada, y
// por eso tampoco hay carrera con el watch que ya está andando.
var principalsReloadInterval = 10 * time.Second

// reloadableRegistry envuelve el registro con recarga en caliente por mtime. El snapshot vigente
// vive en un atomic.Pointer (lectura lock-free desde cada request); solo el goroutine de watch lo
// reemplaza. Una recarga fallida (archivo a medio editar / malformado) CONSERVA el snapshot vigente
// (fail-safe: un typo transitorio no deja al equipo afuera) y se loguea.
type reloadableRegistry struct {
	path        string
	legacyToken string
	cur         atomic.Pointer[PrincipalRegistry]
	lastModNano int64         // mtime del último cargado; solo lo toca el goroutine de watch (sin carrera)
	intervalo   time.Duration // cada cuánto mira el mtime; se fija al construirlo
	// recargaFallando y recargasFallidas hacen VISIBLE el fail-safe de arriba.
	//
	// Conservar el snapshot ante un archivo roto es lo correcto, pero es silencioso por diseño:
	// una revocación escrita con un typo en OTRA línea no se aplica nunca, el token sigue
	// autenticando, y lo único que queda es un Warn en el journal. Peor, el registro de arranque
	// es fail-closed: el archivo que hoy se rechaza en caliente es el que mañana, en el próximo
	// reinicio, no deja arrancar al cerebro. El flag dice «ahora mismo el disco y lo que autentica
	// no coinciden»; el contador, cuántas relecturas se rechazaron desde que arrancó el proceso.
	recargaFallando  atomic.Bool
	recargasFallidas atomic.Uint64
}

// newReloadableRegistry crea el envoltorio sembrado con el registro ya cargado y su mtime.
func newReloadableRegistry(path, legacyToken string, initial *PrincipalRegistry, initialMod time.Time) *reloadableRegistry {
	rr := &reloadableRegistry{path: path, legacyToken: legacyToken, lastModNano: initialMod.UnixNano(),
		intervalo: principalsReloadInterval}
	rr.cur.Store(initial)
	return rr
}

// resolve autentica contra el snapshot vigente (lock-free).
func (rr *reloadableRegistry) resolve(token string) (*Principal, bool) {
	reg := rr.cur.Load()
	if reg == nil {
		return nil, false
	}
	return reg.resolve(token)
}

// impactoDeNombre delega en el snapshot VIGENTE, igual que las otras dos. Que las tres lean el
// mismo puntero es lo que impide que el informe de impacto de un rename describa un registro que
// ya no es el que autoriza.
func (rr *reloadableRegistry) impactoDeNombre(device string) ImpactoDeNombre {
	if reg := rr.cur.Load(); reg != nil {
		return reg.impactoDeNombre(device)
	}
	return ImpactoDeNombre{}
}

// concesionesSobre delega en el snapshot VIGENTE, igual que accesoSobre.
func (rr *reloadableRegistry) concesionesSobre(d fleet.Device) []ConcesionDeLlave {
	if reg := rr.cur.Load(); reg != nil {
		return reg.concesionesSobre(d)
	}
	return []ConcesionDeLlave{}
}

// accesoSobre delega en el snapshot VIGENTE, igual que impactoDeNombre: quien acaba de ser
// revocado en principals.yaml deja de figurar como aprobador en el mismo instante en que deja de
// autenticar.
func (rr *reloadableRegistry) accesoSobre(d fleet.Device) AccesoDeDevice {
	if reg := rr.cur.Load(); reg != nil {
		return reg.accesoSobre(d)
	}
	return AccesoDeDevice{PorCap: map[fleet.Cap][]string{}}
}

// porNombre busca en el snapshot vigente (lock-free), igual que resolve. Que las dos preguntas
// salgan del MISMO snapshot es lo que hace que revocar a alguien en principals.yaml apague, en el
// mismo instante, tanto su token como las políticas que actuaban en su nombre.
func (rr *reloadableRegistry) porNombre(nombre string) (*Principal, bool) {
	reg := rr.cur.Load()
	if reg == nil {
		return nil, false
	}
	return reg.porNombre(nombre)
}

// porNombreAunqueVencida delega en el snapshot vigente, igual que las otras. Sólo diagnóstico:
// ver porNombreAunqueVencida en principals.go.
func (rr *reloadableRegistry) porNombreAunqueVencida(nombre string) (*Principal, bool) {
	reg := rr.cur.Load()
	if reg == nil {
		return nil, false
	}
	return reg.porNombreAunqueVencida(nombre)
}

// resumenDeVencimientos resume el snapshot vigente y le suma el estado de la recarga, que es
// lo único que el registro pelado no puede saber.
func (rr *reloadableRegistry) resumenDeVencimientos(ahora time.Time) ResumenVencimientos {
	var res ResumenVencimientos
	if reg := rr.cur.Load(); reg != nil {
		res = reg.resumenDeVencimientos(ahora)
	}
	res.RecargaFallando = rr.recargaFallando.Load()
	res.RecargasFallidas = rr.recargasFallidas.Load()
	return res
}

// usoDeIdentidades delega en el snapshot VIGENTE, igual que las otras: el uso que ve `token list`
// sale del mismo registro que autentica, y la recarga en caliente conserva la cuenta (reloadIfChanged).
func (rr *reloadableRegistry) usoDeIdentidades() map[string]UsoIdentidad {
	if reg := rr.cur.Load(); reg != nil {
		return reg.usoDeIdentidades()
	}
	return nil
}

// watch re-lee el registro cuando cambia el mtime, hasta que ctx se cancela (shutdown del server).
func (rr *reloadableRegistry) watch(ctx context.Context) {
	t := time.NewTicker(rr.intervalo)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
			rr.reloadIfChanged()
		}
	}
}

// reloadIfChanged recarga si el mtime del archivo avanzó. Archivo ausente ⇒ no-op (un rm/rename
// transitorio no debe revocar a todos; la revocación real es editar el archivo quitando la línea).
// Un fallo de carga NO avanza lastModNano, así que se reintenta en el próximo tick.
func (rr *reloadableRegistry) reloadIfChanged() {
	fi, err := os.Stat(rr.path)
	if err != nil {
		return
	}
	if fi.ModTime().UnixNano() == rr.lastModNano {
		// EL DISCO VOLVIÓ A SER, POR MTIME, EL ARCHIVO QUE AUTENTICA, y eso también apaga el aviso.
		// Pasa al restaurar el respaldo con `cp -p`, `cp -a` o `rsync -a`: el archivo roto se va y
		// vuelve el que estaba cargado, con su mtime original. No hay nada que releer, así que la
		// relectura buena —el otro lugar donde el flag se apaga— no llega nunca, y sin esta línea
		// la alerta quedaba sonando hasta el próximo reinicio por algo que ya estaba arreglado.
		rr.recargaFallando.Store(false)
		return
	}
	reg, err := loadPrincipals(rr.path, rr.legacyToken)
	if err != nil {
		rr.recargasFallidas.Add(1)
		rr.recargaFallando.Store(true)
		logx.Warn("recarga en caliente del registro de principals falló; se conserva el vigente", "path", rr.path, "error", err)
		return
	}
	// EL CONTADOR DEL LEGACY Y LOS DE CADA PRINCIPAL PASAN AL SNAPSHOT NUEVO. loadPrincipals arma
	// uno en cero, y sin esto cada edición de principals.yaml borraría la cuenta de usos —la que
	// tiene que llegar a «siete días en cero» para poder retirar una credencial—. Para los nombrados
	// el carry es POR NOMBRE: el que sigue en el registro conserva su puntero (y con él su cuenta);
	// el que se agregó arranca en cero; al que se revocó, su contador se va con él.
	if prev := rr.cur.Load(); prev != nil {
		if prev.legacyAciertos != nil {
			reg.legacyAciertos = prev.legacyAciertos
		}
		for nombre, u := range prev.usos {
			if _, sigue := reg.usos[nombre]; sigue {
				reg.usos[nombre] = u
			}
		}
	}
	rr.lastModNano = fi.ModTime().UnixNano()
	rr.cur.Store(reg)
	rr.recargaFallando.Store(false)
	logx.Info("registro de principals recargado en caliente", "path", rr.path, "principals", len(reg.principals))
}
