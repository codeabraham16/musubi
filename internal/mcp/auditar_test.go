package mcp

import (
	"strings"
	"testing"

	"gopkg.in/yaml.v3"

	"musubi/internal/embedding"
	"musubi/internal/fleet"
)

// Etapa 2 del panel de la flota (decisión del dueño, 2026-12-22): la capacidad `audit` deja LEER
// lo registrado de una máquina y quién puede qué sobre ella, sin poder operarla.

func conAudit(proyecto string, maquinas ...string) *Principal {
	return &Principal{
		Name: "auditor", Role: RoleReader, Read: ReadOwn, Write: WriteNone, ProjectID: proyecto,
		Fleet: map[fleet.Cap][]string{fleet.CapAudit: maquinas},
	}
}

// LA CONCESIÓN MANDA: `audit` sobre una máquina no alcanza a otra, y sin concesión no hay nada.
// Sabotaje que la hace fallar: que auditar no mire la concesión.
// arnes: archivo="internal/mcp/fleet_authz.go"
// arnes: de="\treturn alcanzaElProyecto(p, d.ProjectID) && tieneGrant(p, fleet.CapAudit, d.Name)\n"
// arnes: a="\treturn alcanzaElProyecto(p, d.ProjectID)\n"
func TestAuditarEsPorMaquinaYPorConcesion(t *testing.T) {
	p := conAudit("casa", "pc-gio")
	if !PuedeAuditarDevice(p, devicePrueba("pc-gio", "casa")) {
		t.Fatal("audit sobre pc-gio no alcanzó a pc-gio")
	}
	if PuedeAuditarDevice(p, devicePrueba("nas", "casa")) {
		t.Error("audit sobre pc-gio alcanzó a otra máquina")
	}
	if PuedeAuditarDevice(conExec("casa"), devicePrueba("pc-gio", "casa")) {
		t.Error("`exec` no implica `audit`: sin la concesión no se audita")
	}
}

// LA TENENCIA SIGUE MANDANDO: `audit: ["*"]` no cruza al proyecto de otro.
// Sabotaje que la hace fallar: auditar sin mirar el proyecto.
// arnes: archivo="internal/mcp/fleet_authz.go"
// arnes: de="\treturn alcanzaElProyecto(p, d.ProjectID) && tieneGrant(p, fleet.CapAudit, d.Name)\n"
// arnes: a="\treturn tieneGrant(p, fleet.CapAudit, d.Name)\n"
func TestAuditarNoCruzaElProyecto(t *testing.T) {
	if PuedeAuditarDevice(conAudit("casa", "*"), devicePrueba("pc-gio", "otra-empresa")) {
		t.Fatal("audit con comodín alcanzó una máquina de otro proyecto")
	}
}

// SÓLO SUMA LECTURA: `audit` no da ninguna capacidad que toque la máquina, y una máquina
// revocada se sigue pudiendo auditar (la revocación apaga el OPERAR, no el leer).
func TestAuditarNoOperaYSobreviveALaRevocacion(t *testing.T) {
	p := conAudit("casa", "*")
	d := devicePrueba("pc-gio", "casa")
	d.Caps = append(d.Caps, fleet.CapShell, fleet.CapScreenView)
	for _, c := range []fleet.Cap{fleet.CapMetrics, fleet.CapExec, fleet.CapScreen, fleet.CapScreenView, fleet.CapShell} {
		if PuedeSobreDevice(p, d, c) {
			t.Errorf("audit dio %q", c)
		}
	}
	d.Revoked = true
	if !PuedeAuditarDevice(p, d) {
		t.Error("una máquina revocada dejó de poder auditarse: se pierde su bitácora")
	}
}

// `audit` ES DE LA CREDENCIAL, NO DEL APARATO: se acepta en principals.yaml y se rechaza al dar
// de alta una máquina.
func TestAuditSeDeclaraSoloEnLaCredencial(t *testing.T) {
	if _, err := fleet.NormalizarCaps([]string{"audit"}); err == nil {
		t.Error("`audit` se aceptó como capacidad de una máquina")
	}
	grants, err := parsearFleet("nucleo", map[string][]string{"audit": {"*"}, "metrics": {"*"}})
	if err != nil {
		t.Fatalf("`audit` no se aceptó en principals.yaml: %v", err)
	}
	if len(grants[fleet.CapAudit]) != 1 {
		t.Fatalf("concesiones: %v", grants)
	}
}

// LA BITÁCORA DE COMANDOS LA VE QUIEN AUDITA, SIN `exec`.
// Sabotaje que la hace fallar: sacar `audit` de la compuerta de la bitácora.
// arnes: archivo="internal/mcp/methods_exec.go"
// arnes: de="\t\t// `audit` (fleet.CapAudit) también la ve: leer lo que se corrió sin poder correr nada.\n\t\tif PuedeAuditarDevice(p, d) {"
// arnes: a="\t\tif false {"
func TestQuienAuditaVeLaBitacoraSinPoderEjecutar(t *testing.T) {
	s := newTestServer(t, embedding.NoopProvider{})
	enrolarConExec(t, s, "casa", "pc-gio")
	res, e := callAsPrincipal(t, s, conExec("casa"), "musubi_fleet_exec", map[string]any{
		"device": "pc-gio", "argv": []string{"echo", "auditable"}, "no_wait": true,
	})
	if e != nil {
		t.Fatalf("exec: %+v", e)
	}
	id, _ := jsonOf(t, res)["command_id"].(string)

	auditor := conAudit("casa", "pc-gio")
	if crudo := textOf(t, llamarComo(t, s, auditor, "musubi_fleet_log", map[string]any{})); !strings.Contains(crudo, id) {
		t.Fatalf("quien audita pc-gio no ve su bitácora:\n%s", crudo)
	}
	if _, e := callAsPrincipal(t, s, auditor, "musubi_fleet_exec", map[string]any{
		"device": "pc-gio", "argv": []string{"echo", "no"}, "no_wait": true,
	}); e == nil {
		t.Fatal("quien sólo audita pudo ejecutar")
	}
	if crudo := textOf(t, llamarComo(t, s, conAudit("casa", "nas"), "musubi_fleet_log", map[string]any{})); strings.Contains(crudo, id) {
		t.Fatal("audit sobre otra máquina dejó ver la bitácora de pc-gio")
	}
}

// LAS CONCESIONES: quien audita ve qué puede cada credencial sobre ESA máquina, y nada de su
// secreto. Las que no audita se cuentan sin nombrarse.
func TestLasConcesionesSePidenConAuditYNoTraenSecretos(t *testing.T) {
	s := newTestServer(t, embedding.NoopProvider{})
	enrolarConExec(t, s, "casa", "pc-gio")
	enrolarConExec(t, s, "casa", "nas")
	op := conExec("casa")
	auditor := conAudit("casa", "pc-gio")
	s.buscarPrincipal = &PrincipalRegistry{principals: []Principal{*op, *auditor}}

	crudo := textOf(t, llamarComo(t, s, auditor, "musubi_fleet_grants", map[string]any{}))
	for _, quiero := range []string{`"name":"pc-gio"`, `"name":"op"`, `"exec"`, `"audit"`, `"ocultas":1`} {
		if !strings.Contains(crudo, quiero) {
			t.Errorf("falta %s en las concesiones:\n%s", quiero, crudo)
		}
	}
	if strings.Contains(crudo, `"name":"nas"`) {
		t.Error("se nombró una máquina que la credencial no audita")
	}
	// Ni el proyecto de la credencial ni nada que se parezca a su secreto.
	for _, nunca := range []string{"casa", "token", "sha256", "prefix"} {
		if strings.Contains(crudo, nunca) {
			t.Errorf("las concesiones trajeron %q:\n%s", nunca, crudo)
		}
	}
	sinAudit := textOf(t, llamarComo(t, s, op, "musubi_fleet_grants", map[string]any{}))
	if !strings.Contains(sinAudit, `"maquinas":[]`) {
		t.Errorf("sin `audit` se vieron concesiones:\n%s", sinAudit)
	}
}

// `vive_en` (decisión del dueño, 2026-12-22): en qué máquina corre quien usa la llave. Se lee
// de principals.yaml, viaja en musubi_fleet_grants, y NO da ni quita ningún permiso.
// Sabotaje que la hace fallar: no copiar ViveEn al armar el Principal.
// arnes: archivo="internal/mcp/principals.go"
// arnes: de="\t\t\tViveEn:    viveEn,\n"
// arnes: a=""
func TestViveEnSeDeclaraYViajaEnLasConcesiones(t *testing.T) {
	tok := "msb_vive_en_prueba"
	body := "principals:\n  - name: sala\n    token_sha256: \"" + hashToken(tok) + "\"\n    project_id: casa\n    role: writer\n" +
		"    vive_en: davantis-planta\n    fleet:\n      exec: [\"pc-gio\"]\n"
	reg, err := loadPrincipals(writeRegistry(t, body), "")
	if err != nil {
		t.Fatal(err)
	}
	p, _ := reg.resolve(tok)
	if p == nil || p.ViveEn != "davantis-planta" {
		t.Fatalf("vive_en no se leyó: %+v", p)
	}
	ls := reg.concesionesSobre(devicePrueba("pc-gio", "casa"))
	if len(ls) != 1 || ls[0].ViveEn != "davantis-planta" {
		t.Fatalf("vive_en no viajó en las concesiones: %+v", ls)
	}
	// Declarar dónde vive no concede nada sobre esa máquina.
	if PuedeSobreDevice(p, devicePrueba("davantis-planta", "casa"), fleet.CapExec) || PuedeAuditarDevice(p, devicePrueba("davantis-planta", "casa")) {
		t.Fatal("vive_en dio un permiso sobre la máquina donde vive")
	}
}

// Un `vive_en` mal escrito es error de arranque, igual que el resto del archivo.
// Sabotaje que la hace fallar: que parsearViveEn acepte cualquier texto.
// arnes: archivo="internal/mcp/principals.go"
// arnes: de="\t\tif !ok {\n\t\t\treturn \"\", fmt.Errorf(\"principal %q: vive_en %q no es un nombre de máquina"
// arnes: a="\t\tif false {\n\t\t\treturn \"\", fmt.Errorf(\"principal %q: vive_en %q no es un nombre de máquina"
func TestViveEnMalEscritoNoArranca(t *testing.T) {
	for _, malo := range []string{"davantis planta", "[a, b]", "pc;rm"} {
		body := "principals:\n  - name: sala\n    token_sha256: \"" + hashToken("msb_x") + "\"\n    project_id: casa\n    role: writer\n    vive_en: \"" + malo + "\"\n"
		if _, err := loadPrincipals(writeRegistry(t, body), ""); err == nil {
			t.Errorf("vive_en %q se aceptó", malo)
		}
	}
}

// Reescribir el archivo (alta o baja de una llave por la CLI o la API) conserva `vive_en`: si el
// struct no lo tuviera, la primera alta lo borraría de todas las llaves en silencio.
func TestViveEnSobreviveAlReescribirElArchivo(t *testing.T) {
	in := "principals:\n  - name: sala\n    token_sha256: abc\n    role: reader\n    vive_en: davantis-planta\n"
	var f principalsFileYAML
	if err := yaml.Unmarshal([]byte(in), &f); err != nil {
		t.Fatal(err)
	}
	out, err := yaml.Marshal(f)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(out), "vive_en: davantis-planta") {
		t.Fatalf("se perdió vive_en al reescribir:\n%s", out)
	}
}
