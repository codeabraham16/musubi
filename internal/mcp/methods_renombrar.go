package mcp

// methods_renombrar.go es `musubi_fleet_rename` (A64): cambiarle el nombre a una máquina sin
// perder su historial — y sin cambiarle la autorización por accidente.
//
// ────────────────────────────────────────────────────────────────────────────────────────────
// RENOMBRAR NO ES COSMÉTICO: ES UN CAMBIO DE AUTORIZACIÓN DISFRAZADO
//
// Tres cosas de este repo indexan por NOMBRE de máquina y ninguna por id:
//
//	tieneGrant        → las concesiones de capacidad de `principals.yaml`
//	argvPermitido     → la allowlist de comandos por máquina (`exec_allow`)
//	Politica.Alcanza  → a qué máquinas alcanza una política (`config.yaml`)
//
// Los tres leen el nombre con la MISMA gramática del dominio —fleet.SelectorAlcanza los dos de los
// extremos, fleet.EntradaDeAllowlist el del medio—, y el informe de abajo pregunta con esas mismas
// funciones (A131·T3 y sus dos revisiones): si el informe leyera un selector distinto que quien lo
// aplica, avisaría que se rompe algo que no se rompe, o callaría lo que sí.
//
// Así que renombrar puede SACARLE `exec` a alguien, DÁRSELO, o meter una máquina adentro del
// alcance de una política que la va a tocar sola — todo en silencio, y con el síntoma apareciendo
// días después como «esto dejó de andar».
//
// Por eso la tool NO renombra en el primer llamado. Informa el impacto y se planta. Es la misma
// forma que tiene todo lo caro de este track: el default de «no lo pensé» es «no pasa nada».
//
// ────────────────────────────────────────────────────────────────────────────────────────────
// POR QUÉ NO ARREGLA `principals.yaml` SOLO
//
// Sería un cerebro editando la credencial de una persona. La regla del track es la contraria:
// las concesiones se escriben a mano, y ni siquiera hay tool para otorgarlas (B3). Lo que sí se
// puede hacer —y es lo que falta hoy— es DECIR exactamente qué quedó apuntando a un nombre que ya
// no existe, para que el arreglo sea de dos minutos en vez de una tarde de desconcierto.

import (
	"context"
	"encoding/json"
	"strings"
	"unicode"

	"musubi/internal/fleet"
	"musubi/internal/logx"
)

func (s *McpServer) toolFleetRename(ctx context.Context, raw json.RawMessage) (interface{}, *RpcError) {
	p := principalFrom(ctx)
	if !p.isAdmin() {
		return nil, rpcErrorf(codeUnauthorized,
			"renombrar una máquina es admin: cambia a qué apuntan las concesiones de principals.yaml")
	}
	var args struct {
		Device    string `json:"device"`
		Nuevo     string `json:"nuevo"`
		Project   string `json:"project"`
		Confirmar bool   `json:"confirmar"`
		// Tags es puntero para distinguir «no las toco» (ausente) de «borralas» (lista vacía).
		Tags *[]string `json:"tags"`
	}
	if len(raw) > 0 {
		if err := json.Unmarshal(raw, &args); err != nil {
			return nil, rpcErrorf(codeInvalidParams, "argumentos inválidos: %v", err)
		}
	}
	viejo, nuevo := strings.TrimSpace(args.Device), strings.TrimSpace(args.Nuevo)
	if viejo == "" || (nuevo == "" && args.Tags == nil) {
		return nil, rpcErrorf(codeInvalidParams, "faltan `device` (el nombre actual) y `nuevo` o `tags`")
	}
	var tags []string
	if args.Tags != nil {
		var rpcErr *RpcError
		if tags, rpcErr = validarTags(*args.Tags); rpcErr != nil {
			return nil, rpcErr
		}
	}
	// SÓLO ETIQUETAS: se aplican en el primer llamado, sin `confirmar`. Las etiquetas no dan
	// permisos —las concesiones, la allowlist y las políticas eligen por NOMBRE (fleet.SelectorAlcanza),
	// nunca por etiqueta—, así que no hay impacto que informar antes. Si algún día un selector lee
	// etiquetas, esta rama tiene que pasar a informar y plantarse como el rename.
	if nuevo == "" {
		return s.etiquetar(p, viejo, args.Project, tags)
	}
	if !fleet.NombreDeDeviceValido(nuevo) {
		return nil, rpcErrorf(codeInvalidParams,
			"%q no sirve como nombre de máquina: 1..%d runas, sin caracteres de control y sin comas (la columna de tags es CSV)",
			nuevo, fleet.NombreDeviceMax)
	}
	device, proyecto, rpcErr := s.resolverDeviceUnico(p, viejo, args.Project)
	if rpcErr != nil {
		return nil, rpcErr
	}

	// ── El impacto, ANTES de tocar nada ──────────────────────────────────────────────────────
	//
	// Se mira el nombre VIEJO —lo que va a dejar de existir— y también el NUEVO: si algo ya
	// nombraba el nombre nuevo, la máquina renombrada HEREDA esa autorización sin que nadie se
	// la haya dado. Ése es el sentido peligroso, y el que a nadie se le ocurre mirar.
	pierde := s.impactoDe(viejo)
	hereda := s.impactoDe(nuevo)
	politicasViejo := s.politicasQueNombran(viejo)
	politicasNuevo := s.politicasQueNombran(nuevo)

	informe := map[string]interface{}{
		"device":  device.Name,
		"nuevo":   nuevo,
		"project": proyecto,
		"pierden_de_vista": map[string]interface{}{
			"concesiones": pierde.Concesiones,
			"allowlists":  pierde.Allowlists,
			"politicas":   politicasViejo,
		},
		"hereda_del_nombre_nuevo": map[string]interface{}{
			"concesiones": hereda.Concesiones,
			"allowlists":  hereda.Allowlists,
			"politicas":   politicasNuevo,
		},
		// LO QUE NO CAMBIA SE DICE TAMBIÉN. La mitad del miedo a renombrar es no saber qué se
		// lleva puesto, y enumerar sólo los riesgos deja creer que se pierde todo.
		"conserva": []string{
			"el id de la máquina, y con él su bitácora de comandos entera",
			"sus sesiones de pantalla y de shell",
			"su inventario de servicios y la salud de cada uno",
			"su token: el agente sigue latiendo sin reinstalar nada",
		},
		// LO QUE ESTE INFORME NO PUEDE VER SE DICE, EN VEZ DE CALLARLO (A66).
		//
		// El informe enumera lo que nombra a esta máquina DENTRO del cerebro —`principals.yaml` y
		// `config.yaml`— y con eso da la impresión de ser exhaustivo. No lo es: `device` es también
		// una ETIQUETA de Prometheus, y ahí el nombre viejo no se migra ni se borra. Sus series
		// dejan de actualizarse y envejecen con la retención; las nuevas arrancan sin historia. Una
		// consulta, un panel o una alerta que filtre por el nombre viejo no falla — deja de
		// disparar, que es peor.
		//
		// El cerebro no puede COMPROBARLO: le empuja métricas a Prometheus, no le consulta. Así que
		// se declara el hecho en vez de inventarle una verificación que no puede hacer. Un informe
		// que calla lo que no mira se lee como si lo hubiera mirado.
		"no_puedo_ver": []string{
			"Prometheus: `device` es una etiqueta, así que las series del nombre viejo quedan " +
				"huérfanas (envejecen con la retención) y las del nuevo arrancan sin historia. " +
				"Revisá consultas, paneles y alertas que filtren por el nombre viejo: no fallan, " +
				"dejan de disparar.",
		},
	}

	if args.Tags != nil {
		informe["tags_nuevas"] = tags
	}
	if !args.Confirmar {
		informe["renombrado"] = false
		informe["que_hacer"] = queHacerAntesDeRenombrar(pierde, hereda, politicasViejo, politicasNuevo)
		return jsonResult(informe)
	}

	renombrado, err := s.engine.RenombrarDevice(proyecto, viejo, nuevo)
	if err != nil {
		return nil, rpcErrorf(codeInvalidParams, "%v", err)
	}
	// QUEDA EN EL LOG DEL CEREBRO con las dos puntas. Un rename es de las pocas operaciones que
	// no deja rastro en ninguna tabla —cambia una columna y listo—, así que sin esta línea la
	// pregunta «¿por qué esta máquina se llama distinto?» no tiene respuesta en ningún lado.
	logx.Info("flota: máquina renombrada", "proyecto", proyecto, "de", viejo, "a", nuevo,
		"device_id", renombrado.ID, "principal", nombrePrincipal(p),
		"concesiones_que_la_nombraban", len(pierde.Concesiones),
		"politicas_que_la_nombraban", len(politicasViejo))
	informe["renombrado"] = true
	informe["device"] = renombrado.Name
	if args.Tags != nil {
		etiquetado, err := s.engine.EtiquetarDevice(proyecto, renombrado.Name, tags)
		if err != nil {
			// El rename ya quedó: se dice, en vez de devolver un error que lo haga parecer fallido.
			informe["tags_error"] = err.Error()
		} else {
			informe["tags"] = etiquetado.Tags
		}
	}
	return jsonResult(informe)
}

// etiquetar reemplaza las etiquetas de una máquina sin renombrarla (F6.1 de la Sala). Devuelve el
// antes y el después: una etiqueta que se pierde sin que nadie la vea irse es la que después falta
// en un panel.
func (s *McpServer) etiquetar(p *Principal, nombre, declarado string, tags []string) (interface{}, *RpcError) {
	device, proyecto, rpcErr := s.resolverDeviceUnico(p, nombre, declarado)
	if rpcErr != nil {
		return nil, rpcErr
	}
	etiquetado, err := s.engine.EtiquetarDevice(proyecto, device.Name, tags)
	if err != nil {
		return nil, rpcErrorf(codeInvalidParams, "%v", err)
	}
	logx.Info("flota: etiquetas cambiadas", "proyecto", proyecto, "device", device.Name,
		"device_id", etiquetado.ID, "antes", strings.Join(device.Tags, ","),
		"despues", strings.Join(etiquetado.Tags, ","), "principal", nombrePrincipal(p))
	return jsonResult(map[string]interface{}{
		"device":         etiquetado.Name,
		"project":        proyecto,
		"etiquetado":     true,
		"tags_antes":     device.Tags,
		"tags":           etiquetado.Tags,
		"no_da_permisos": "las etiquetas agrupan: ni principals.yaml ni las políticas las leen",
	})
}

// validarTags normaliza como el alta (limpiarTags), pero RECHAZA en vez de descartar: en el alta,
// una etiqueta mala que se cae pasa desapercibida; acá alguien pidió esa etiqueta a propósito, y
// tirarla en silencio le haría creer que quedó puesta.
func validarTags(in []string) ([]string, *RpcError) {
	for _, t := range in {
		if strings.Contains(t, ",") {
			return nil, rpcErrorf(codeInvalidParams, "la etiqueta %q tiene una coma: la columna es CSV", t)
		}
		for _, r := range t {
			if unicode.IsControl(r) {
				return nil, rpcErrorf(codeInvalidParams, "la etiqueta %q tiene un carácter de control", t)
			}
		}
	}
	return limpiarTags(in), nil
}

// impactoDe consulta el registro vigente. Sin registro —stdio local, bearer legacy— no hay
// concesiones por nombre que romper, y devolver vacío es la verdad y no una omisión.
func (s *McpServer) impactoDe(nombre string) ImpactoDeNombre {
	if s.buscarPrincipal == nil {
		return ImpactoDeNombre{}
	}
	return s.buscarPrincipal.impactoDeNombre(nombre)
}

// politicasQueNombran lista las políticas cuyo alcance nombra esta máquina. El comodín no cuenta,
// por el mismo motivo que en las concesiones: una política sobre todas sobrevive al rename, y
// listarla sería ruido que tapa lo que sí se rompe.
func (s *McpServer) politicasQueNombran(nombre string) []string {
	var out []string
	for _, pol := range s.politicas {
		// SelectorNombra y no `Alcanza`: `Alcanza` también acepta el comodín, y acá interesa lo que
		// NOMBRA a esta máquina — una política sobre todas sobrevive al rename. Es la misma gramática
		// que decide el alcance (fleet.SelectorAlcanza), así que el informe no puede listar como
		// «se rompe» algo que la política en realidad no alcanzaba, ni callar algo que sí (A131·T3).
		for _, sel := range pol.Sobre {
			if fleet.SelectorNombra(sel, nombre) {
				out = append(out, pol.Nombre)
				break
			}
		}
	}
	return out
}

// queHacerAntesDeRenombrar convierte el impacto en instrucciones. Un informe que enumera riesgos
// y no dice qué hacer con ellos se lee, se asiente y no se actúa.
func queHacerAntesDeRenombrar(pierde, hereda ImpactoDeNombre, polViejo, polNuevo []string) []string {
	var pasos []string
	if len(pierde.Concesiones) > 0 {
		pasos = append(pasos, "En `principals.yaml`, cambiá el nombre viejo por el nuevo en la sección `fleet:` de: "+
			strings.Join(pierde.Concesiones, ", ")+". Si no, esas credenciales dejan de alcanzar esta máquina.")
	}
	if len(pierde.Allowlists) > 0 {
		pasos = append(pasos, "En `principals.yaml`, renombrá la entrada de `exec_allow` de: "+
			strings.Join(pierde.Allowlists, ", ")+
			". OJO: con la sección presente y sin entrada para esta máquina, NO se le puede correr NINGÚN comando — se deniega en silencio.")
	}
	if len(polViejo) > 0 {
		pasos = append(pasos, "En `config.yaml`, actualizá el `devices:` de las políticas: "+
			strings.Join(polViejo, ", ")+". Si no, dejan de actuar sobre esta máquina.")
	}
	if len(hereda.Concesiones) > 0 || len(hereda.Allowlists) > 0 || len(polNuevo) > 0 {
		pasos = append(pasos, "⚠ EL NOMBRE NUEVO YA ESTÁ NOMBRADO por otras credenciales o políticas: al renombrar, "+
			"esta máquina HEREDA esa autorización sin que nadie se la haya dado. Revisá que sea lo que querés antes de confirmar.")
	}
	if len(pasos) == 0 {
		pasos = append(pasos, "Nada nombra a esta máquina por su nombre: el rename no cambia ninguna autorización. "+
			"Volvé a llamar con `confirmar: true`.")
	} else {
		pasos = append(pasos, "Hecho eso, volvé a llamar con `confirmar: true`. El registro recarga solo en ≤10 s.")
	}
	return pasos
}
