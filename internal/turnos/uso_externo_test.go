package turnos_test

import (
	"slices"
	"testing"
	"time"

	"github.com/jgarmed8/TurnosSupermercado/internal/turnos"
)

func TestRepartoDesdeOtroPaquete(t *testing.T) {
	inicio := time.Date(2026, time.November, 24, 10, 0, 0, 0, time.UTC)
	tramo, err := turnos.NuevoTramoHorario(inicio, inicio.Add(2*time.Hour))
	if err != nil {
		t.Fatal(err)
	}

	ana := turnos.NuevoTrabajador("Ana", []turnos.TramoHorario{tramo}, "caja")
	plantilla := &turnos.Plantilla{}
	plantilla.Agregar(ana)
	reparto := turnos.NuevoRepartosDeTareas(plantilla)
	dia := turnos.DiaDe(inicio)
	if err := reparto.AgregarHueco(dia, "caja", tramo, false); err != nil {
		t.Fatal(err)
	}

	candidatos, err := reparto.Candidatos(dia, 0)
	if err != nil || !slices.Equal(candidatos, []*turnos.Trabajador{ana}) {
		t.Fatalf("se esperaba a Ana como única candidata, se obtuvo %v (error %v)", candidatos, err)
	}
	if err := reparto.Asignar(dia, 0, ana); err != nil {
		t.Fatal(err)
	}

	pendientes, err := reparto.PendientesObligatorios(dia)
	if err != nil || len(pendientes) != 0 {
		t.Errorf("no deberían quedar pendientes, quedan %v (error %v)", pendientes, err)
	}
}
