package memory

import (
	"errors"
	"testing"
	"time"

	"musubi/internal/fleet"
)

// La transferencia nace, se contesta y se cierra UNA vez, y sólo en su máquina.
// Sabotaje que la hace fallar: sacar `AND device_id = ?` del UPDATE de TerminarTransferencia —
// otra máquina cerraría una transferencia ajena.
// arnes: archivo="internal/memory/archivos.go"
// arnes: de="\t\tWHERE id = ? AND device_id = ? AND estado = ?`,\n\t\tstring(estado), fleet.RecortarRunas(motivo, 500), horaTexto(ahora), id, deviceID, string(fleet.ArchivoPendiente))"
// arnes: a="\t\tWHERE id = ? AND (device_id = ? OR 1=1) AND estado = ?`,\n\t\tstring(estado), fleet.RecortarRunas(motivo, 500), horaTexto(ahora), id, deviceID, string(fleet.ArchivoPendiente))"
func TestUnaTransferenciaSeCierraUnaVezYSoloEnSuMaquina(t *testing.T) {
	e := newTestEngine(t)
	d, _ := altaDePrueba(t, e, "p1", "pc-1")
	otra, _ := altaDePrueba(t, e, "p1", "pc-2")
	ahora := time.Now().UTC()

	if _, err := e.AltaTransferencia(fleet.Transferencia{DeviceID: d.ID, ProjectID: "p1", Sentido: fleet.ArchivoPoner, Nombre: "../etc/passwd"}); !errors.Is(err, fleet.ErrNombreArchivo) {
		t.Fatalf("una ruta se aceptó como nombre: %v", err)
	}
	tr, err := e.AltaTransferencia(fleet.Transferencia{DeviceID: d.ID, ProjectID: "p1", Principal: "abraham",
		Sentido: fleet.ArchivoPoner, Nombre: "informe.pdf", Tamano: 10, SHA256: "ab", Estado: fleet.ArchivoTerminado})
	if err != nil {
		t.Fatal(err)
	}
	if tr.Estado != fleet.ArchivoPendiente {
		t.Fatalf("nació en %q: sólo puede nacer pendiente o esperando permiso", tr.Estado)
	}
	if err := e.TerminarTransferencia(otra.ID, tr.ID, fleet.ArchivoTerminado, "", ahora); !errors.Is(err, ErrArchivoAjeno) {
		t.Fatalf("otra máquina cerró la transferencia: %v", err)
	}
	if err := e.TerminarTransferencia(d.ID, tr.ID, fleet.ArchivoTerminado, "", ahora); err != nil {
		t.Fatal(err)
	}
	if err := e.TerminarTransferencia(d.ID, tr.ID, fleet.ArchivoFallido, "otra vez", ahora); !errors.Is(err, ErrArchivoAjeno) {
		t.Fatalf("una terminada se reescribió: %v", err)
	}
	got, ok, _ := e.Transferencia(tr.ID)
	if !ok || got.Estado != fleet.ArchivoTerminado || got.Nombre != "informe.pdf" || got.Principal != "abraham" {
		t.Fatalf("leída: %+v", got)
	}
	// Lo que se mandó y ya llegó no se guarda más en el cerebro.
	ids, err := e.ArchivosParaBorrar(ahora)
	if err != nil || len(ids) != 1 || ids[0] != tr.ID {
		t.Fatalf("para borrar: %v %v", ids, err)
	}
}

// Una máquina en `pide`: sólo el SÍ de ESA máquina la mueve a pendiente; el no la cierra.
func TestElPermisoDeUnArchivoLoContestaSuMaquina(t *testing.T) {
	e := newTestEngine(t)
	d, _ := altaDePrueba(t, e, "p1", "pc-1")
	otra, _ := altaDePrueba(t, e, "p1", "pc-2")
	ahora := time.Now().UTC()
	nueva := func() fleet.Transferencia {
		tr, err := e.AltaTransferencia(fleet.Transferencia{DeviceID: d.ID, ProjectID: "p1", Sentido: fleet.ArchivoTraer,
			Nombre: "foto.jpg", Estado: fleet.ArchivoEsperandoPermiso})
		if err != nil || tr.Estado != fleet.ArchivoEsperandoPermiso {
			t.Fatalf("alta: %+v %v", tr, err)
		}
		return tr
	}
	si := nueva()
	if err := e.ResponderConsentimientoDeArchivo(otra.ID, si.ID, fleet.RespuestaConcedida, ahora); !errors.Is(err, ErrArchivoAjeno) {
		t.Fatalf("otra máquina contestó: %v", err)
	}
	if err := e.ResponderConsentimientoDeArchivo(d.ID, si.ID, fleet.RespuestaConcedida, ahora); err != nil {
		t.Fatal(err)
	}
	if got, _, _ := e.Transferencia(si.ID); got.Estado != fleet.ArchivoPendiente {
		t.Fatalf("después del sí: %q", got.Estado)
	}
	no := nueva()
	if err := e.ResponderConsentimientoDeArchivo(d.ID, no.ID, fleet.RespuestaNegada, ahora); err != nil {
		t.Fatal(err)
	}
	if got, _, _ := e.Transferencia(no.ID); got.Estado != fleet.ArchivoSinPermiso {
		t.Fatalf("después del no: %q", got.Estado)
	}
	if err := e.ResponderConsentimientoDeArchivo(d.ID, no.ID, fleet.RespuestaConcedida, ahora); !errors.Is(err, ErrArchivoAjeno) {
		t.Fatalf("se contestó dos veces: %v", err)
	}
}

// El segundo candado: las capacidades del aparato se cambian, pero nunca fuera de la matriz del tier.
func TestFijarCapsDeviceRespetaElTier(t *testing.T) {
	e := newTestEngine(t)
	d, _ := altaDePrueba(t, e, "p1", "pc-1")
	ok, err := e.FijarCapsDevice(d.ID, []fleet.Cap{fleet.CapMetrics, fleet.CapFilesPut})
	if err != nil || !ok {
		t.Fatalf("fijar: %v %v", ok, err)
	}
	got, _, _ := e.DevicePorNombre("p1", "pc-1")
	if !got.Permite(fleet.CapFilesPut) || got.Permite(fleet.CapFilesGet) || got.Permite(fleet.CapExec) {
		t.Fatalf("caps leídas: %v", got.Caps)
	}
	b, err := e.AltaDevice(fleet.Device{Name: "sw", ProjectID: "p1", Tier: fleet.TierProtocolo, Caps: []fleet.Cap{fleet.CapMetrics}}, "")
	if err == nil {
		if _, err := e.FijarCapsDevice(b.ID, []fleet.Cap{fleet.CapFilesPut}); !errors.Is(err, fleet.ErrCapFueraDeTier) {
			t.Fatalf("un Tier B recibió files:put: %v", err)
		}
	}
}
