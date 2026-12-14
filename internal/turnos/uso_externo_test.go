package turnos_test

import (
	"errors"
	"slices"
	"testing"
	"time"

	"github.com/jgarmed8/TurnosSupermercado/internal/turnos"
)

func TestHU001RepartoDePales(t *testing.T) {
	inicio := time.Date(2026, time.November, 24, 10, 0, 0, 0, time.UTC)
	horario, err := turnos.NewTramoHorario(inicio, inicio.Add(2*time.Hour))
	if err != nil {
		t.Fatal(err)
	}
	dia := turnos.DiaDe(inicio)
	disponibilidad := []turnos.TramoHorario{horario}

	ana := turnos.NewTrabajador("Ana", disponibilidad, "palés", "caja")
	luis := turnos.NewTrabajador("Luis", disponibilidad, "palés")
	eva := turnos.NewTrabajador("Eva", disponibilidad, "caja")

	casos := []struct {
		nombre         string
		trabajadores   []*turnos.Trabajador
		candidatosCaja []*turnos.Trabajador
		trabajadorCaja *turnos.Trabajador
		errorCaja      error
		pendientes     []int
	}{
		{"personal suficiente", []*turnos.Trabajador{ana, luis, eva}, []*turnos.Trabajador{eva}, eva, nil, nil},
		{"falta personal", []*turnos.Trabajador{ana, luis}, nil, ana, turnos.TrabajadorOcupadoError{Trabajador: ana, Tarea: "palés"}, []int{2}},
	}

	for _, caso := range casos {
		t.Run(caso.nombre, func(t *testing.T) {
			reparto := turnos.NewRepartosDeTareas(caso.trabajadores...)
			for _, tarea := range []turnos.Tarea{"palés", "palés", "caja"} {
				if err := reparto.AgregarHueco(dia, tarea, horario, false); err != nil {
					t.Fatal(err)
				}
			}
			if err := reparto.AgregarHueco(dia, "reposición", horario, true); err != nil {
				t.Fatal(err)
			}

			for indice, trabajador := range []*turnos.Trabajador{ana, luis} {
				if err := reparto.Asignar(dia, indice, trabajador); err != nil {
					t.Fatal(err)
				}
			}

			candidatos, err := reparto.Candidatos(dia, 2)
			if err != nil || !slices.Equal(candidatos, caso.candidatosCaja) {
				t.Fatalf("candidatos para caja: esperados %v, obtenidos %v (error %v)", caso.candidatosCaja, candidatos, err)
			}

			if err := reparto.Asignar(dia, 2, caso.trabajadorCaja); !errors.Is(err, caso.errorCaja) {
				t.Fatalf("asignar la caja: error esperado %v, obtenido %v", caso.errorCaja, err)
			}

			if pendientes := reparto.PendientesObligatorios(dia); !slices.Equal(pendientes, caso.pendientes) {
				t.Errorf("pendientes esperados %v, obtenidos %v", caso.pendientes, pendientes)
			}

			if _, err := reparto.Candidatos(dia, 3); err != nil {
				t.Errorf("la reposición debería seguir guardada y sin cubrir: %v", err)
			}
		})
	}
}
