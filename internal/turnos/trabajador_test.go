package turnos

import (
	"github.com/stretchr/testify/assert"
	"slices"
	"testing"
	"time"
)

func TestDisponibilidadCompleta(t *testing.T) {

	hueco := tramoDePrueba(10, 0, 11, 0)

	casos := []struct {
		nombre         string
		disponibilidad []TramoHorario
		esperado       bool
	}{
		{
			"todo el horario",
			[]TramoHorario{tramoDePrueba(9, 0, 12, 0)},
			true,
		},
		{
			"horario exacto",
			[]TramoHorario{tramoDePrueba(10, 0, 11, 0)},
			true,
		},
		{
			"tramos repetidos",
			[]TramoHorario{
				tramoDePrueba(10, 0, 10, 30),
				tramoDePrueba(10, 0, 10, 30),
				tramoDePrueba(10, 30, 11, 0),
			},
			true,
		},
		{
			"tramos consecutivos",
			[]TramoHorario{
				tramoDePrueba(10, 0, 10, 30),
				tramoDePrueba(10, 30, 11, 0),
			},
			true,
		},
		{
			"tramos solapados",
			[]TramoHorario{
				tramoDePrueba(10, 20, 11, 0),
				tramoDePrueba(10, 0, 10, 35),
			},
			true,
		},
		{
			"hay un hueco sin disponibilidad",
			[]TramoHorario{
				tramoDePrueba(10, 0, 10, 30),
				tramoDePrueba(10, 45, 11, 0),
			},
			false,
		},
		{
			"solo cubre una parte",
			[]TramoHorario{tramoDePrueba(10, 0, 10, 30)},
			false,
		},
		{
			"sin disponibilidad",
			nil,
			false,
		},
		{
			"disponible otro dia",
			[]TramoHorario{
				{
					inicio: time.Date(2026, 11, 25, 10, 0, 0, 0, time.UTC),
					fin:    time.Date(2026, 11, 25, 11, 0, 0, 0, time.UTC),
				},
			},
			false,
		},
	}

	for _, caso := range casos {
		t.Run(caso.nombre, func(t *testing.T) {
			trabajador := Trabajador{
				disponibilidad: caso.disponibilidad,
			}

			original := append(
				[]TramoHorario(nil),
				trabajador.disponibilidad...,
			)

			obtenido := trabajador.disponibleDurante(hueco)

			assert.Equal(t, caso.esperado, obtenido)

			assert.True(t, slices.Equal(trabajador.disponibilidad, original),
				"se ha modificado la disponibilidad del trabajador")
		})
	}
}

func TestTareaPermitida(t *testing.T) {
	trabajador := NuevoTrabajador("Ana", nil, "caja", "inventario")
	sinTareas := NuevoTrabajador("Luis", nil)

	assert.True(t, trabajador.puedeRealizar("caja"), "caja")
	assert.True(t, trabajador.puedeRealizar("inventario"), "inventario")
	assert.False(t, trabajador.puedeRealizar("palés"), "palés")
	assert.False(t, sinTareas.puedeRealizar("caja"), "trabajador sin tareas permitidas")
}
