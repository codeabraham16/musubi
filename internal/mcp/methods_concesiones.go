package mcp

// methods_concesiones.go es musubi_fleet_grants: QUÉ PUEDE CADA CREDENCIAL SOBRE CADA MÁQUINA,
// leído del mismo registro que autentica. Lo pidió el dueño para el panel de la flota (etapa 2,
// 2026-12-22): ver de un vistazo qué llave entra a qué máquina y con qué poder.
//
// LA COMPUERTA ES `audit` SOBRE LA MÁQUINA. Saber quién puede correr comandos en un servidor es
// información sensible por sí sola —es el mapa de a quién robarle la llave—, así que sólo la ve
// quien tiene concedido auditar esa máquina. Las que no, se cuentan en `ocultas` sin nombrarlas,
// igual que el resto de las lecturas de flota.
//
// NO DEVUELVE NADA DEL SECRETO: ni token, ni hash, ni prefijo, ni proyecto de la credencial. Sólo
// su nombre y las capacidades EFECTIVAS (capsQuePuede: concesión ∩ tenencia ∩ aparato, más
// `audit`), que es lo que de verdad puede hacer y no lo que dice su YAML.

import (
	"context"
	"encoding/json"
	"sort"

	"musubi/internal/fleet"
)

// ConcesionDeLlave es lo que una credencial puede hacer sobre UNA máquina.
type ConcesionDeLlave struct {
	Nombre string   `json:"name"`
	Caps   []string `json:"caps"`
	// ViveEn es la máquina donde corre quien usa la llave, si se declaró (principals.yaml,
	// `vive_en`). Es lo que deja dibujar de qué máquina salió cada orden.
	ViveEn string `json:"vive_en,omitempty"`
}

// concesionesSobre invierte el registro para UNA máquina: cada credencial vigente con lo que
// puede ejercer ahí. Las vencidas no cuentan, por el mismo motivo que en accesoSobre: ya no abren
// ninguna puerta.
func (r *PrincipalRegistry) concesionesSobre(d fleet.Device) []ConcesionDeLlave {
	out := []ConcesionDeLlave{}
	if r == nil {
		return out
	}
	ahora := ahoraParaVencimiento()
	for i := range r.principals {
		p := &r.principals[i]
		if p.Vencida(ahora) {
			continue
		}
		caps := capsQuePuede(p, d)
		if len(caps) == 0 {
			continue
		}
		nombres := make([]string, len(caps))
		for j, c := range caps {
			nombres[j] = string(c)
		}
		out = append(out, ConcesionDeLlave{Nombre: p.Name, Caps: nombres, ViveEn: p.ViveEn})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Nombre < out[j].Nombre })
	return out
}

func (s *McpServer) toolFleetGrants(ctx context.Context, raw json.RawMessage) (interface{}, *RpcError) {
	p := principalFrom(ctx)
	var args struct {
		Project string `json:"project"`
	}
	if len(raw) > 0 {
		if err := json.Unmarshal(raw, &args); err != nil {
			return nil, rpcErrorf(codeInvalidParams, "argumentos inválidos: %v", err)
		}
	}
	proyectos, truncado, vacioLegitimo := s.proyectosParaLeer(p, args.Project)
	if len(proyectos) == 0 {
		if vacioLegitimo {
			return jsonResult(map[string]interface{}{"maquinas": []interface{}{}, "ocultas": 0})
		}
		return nil, rpcErrorf(codeInvalidParams, "no se pudo determinar de qué proyecto leer la flota: declaralo en `project`")
	}
	type maquina struct {
		Nombre string             `json:"name"`
		Llaves []ConcesionDeLlave `json:"llaves"`
	}
	maquinas := []maquina{}
	ocultas := 0
	for _, pr := range proyectos {
		devices, err := s.engine.ListarDevices(pr, false)
		if err != nil {
			return nil, rpcErrorf(codeInternalError, "%v", err)
		}
		for _, d := range devices {
			if !PuedeAuditarDevice(p, d) {
				ocultas++
				continue
			}
			// Sin registro (modo legacy) no hay credenciales nombradas: la máquina se lista con
			// la lista vacía, que es la verdad, y no como error.
			llaves := []ConcesionDeLlave{}
			if s.buscarPrincipal != nil {
				llaves = s.buscarPrincipal.concesionesSobre(d)
			}
			maquinas = append(maquinas, maquina{Nombre: d.Name, Llaves: llaves})
		}
	}
	sort.Slice(maquinas, func(i, j int) bool { return maquinas[i].Nombre < maquinas[j].Nombre })
	return jsonResult(map[string]interface{}{
		"maquinas": maquinas, "ocultas": ocultas, "proyectos_truncados": truncado,
	})
}
