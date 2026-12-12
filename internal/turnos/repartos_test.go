package turnos

import (
	"slices"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func tramoDePrueba(t *testing.T, hi, mi, hf, mf int) TramoHorario {
	t.Helper()
	tramo, err := NuevoTramoHorario(
		time.Date(2026, 11, 24, hi, mi, 0, 0, time.UTC),
		time.Date(2026, 11, 24, hf, mf, 0, 0, time.UTC),
	)
	require.NoError(t, err)
	return tramo
}

func trabajadorDePrueba(nombre string, tramo TramoHorario, tareas ...Tarea) *Trabajador {
	return NuevoTrabajador(nombre, []TramoHorario{tramo}, tareas...)
}

func plantillaCon(t *testing.T, trabajadores ...*Trabajador) *Plantilla {
	t.Helper()
	plantilla := &Plantilla{}
	for _, trabajador := range trabajadores {
		require.True(t, plantilla.Agregar(trabajador))
	}
	return plantilla
}

func repartoConHuecos(t *testing.T, plantilla *Plantilla, dia Dia, huecos ...Hueco) *RepartosDeTareas {
	t.Helper()
	reparto := NuevoRepartosDeTareas(plantilla)
	for _, hueco := range huecos {
		require.NoError(t, reparto.AgregarHueco(dia, hueco.tarea, hueco.tramo, hueco.aplazable))
	}
	return reparto
}

func TestAsignar(t *testing.T) {
	dia := Dia{2026, time.November, 24}
	horario := tramoDePrueba(t, 10, 0, 12, 0)

	ana := trabajadorDePrueba("Ana", horario, "caja", "palés")
	luis := NuevoTrabajador("Luis", []TramoHorario{
		tramoDePrueba(t, 10, 0, 11, 0),
		tramoDePrueba(t, 11, 0, 12, 0),
	}, "palés")
	eva := trabajadorDePrueba("Eva", horario, "caja")
	pablo := trabajadorDePrueba("Pablo", tramoDePrueba(t, 10, 0, 10, 30), "palés")
	plantilla := plantillaCon(t, ana, luis, eva, pablo)

	huecos := []Hueco{
		{tarea: "caja", tramo: tramoDePrueba(t, 10, 0, 11, 0)},
		{tarea: "palés", tramo: horario},
		{tarea: "caja", tramo: tramoDePrueba(t, 11, 0, 12, 0)},
	}

	sinCambios := []*Trabajador{ana, nil, nil}

	casos := []struct {
		nombre     string
		dia        Dia
		indice     int
		trabajador *Trabajador
		esperado   error
		cubiertos  []*Trabajador
	}{
		{"disponible en dos tramos seguidos", dia, 1, luis, nil, []*Trabajador{ana, luis, nil}},
		{"tarea justo después de otra", dia, 2, ana, nil, []*Trabajador{ana, nil, ana}},
		{"trabajador ocupado", dia, 1, ana, ErrTrabajadorOcupado, sinCambios},
		{"tarea no permitida", dia, 1, eva, ErrTareaNoPermitida, sinCambios},
		{"no está disponible todo el hueco", dia, 1, pablo, ErrSinDisponibilidad, sinCambios},
		{"otro Luis que no es de la plantilla", dia, 1, trabajadorDePrueba("Luis", horario, "palés"), ErrTrabajadorAjeno, sinCambios},
		{"hueco cubierto", dia, 0, eva, ErrHuecoCubierto, sinCambios},
		{"hueco inexistente", dia, 3, luis, ErrHuecoNoExiste, sinCambios},
		{"índice negativo", dia, -1, luis, ErrHuecoNoExiste, sinCambios},
		{"día sin reparto", Dia{2026, time.November, 25}, 1, luis, ErrDiaSinReparto, sinCambios},
	}

	for _, caso := range casos {
		t.Run(caso.nombre, func(t *testing.T) {
			reparto := repartoConHuecos(t, plantilla, dia, huecos...)
			require.NoError(t, reparto.Asignar(dia, 0, ana))

			assert.ErrorIs(t, reparto.Asignar(caso.dia, caso.indice, caso.trabajador), caso.esperado)

			for indice, esperado := range caso.cubiertos {
				obtenido := reparto.huecosPorDia[dia][indice].cubiertoPor
				assert.True(t, obtenido == esperado, "hueco %d: esperado %v, obtenido %v", indice, esperado, obtenido)
			}
		})
	}
}

func TestCandidatos(t *testing.T) {
	dia := Dia{2026, time.November, 24}
	horario := tramoDePrueba(t, 10, 0, 12, 0)

	ana := trabajadorDePrueba("Ana", horario, "palés", "caja")
	luis := trabajadorDePrueba("Luis", horario, "palés")
	marta := trabajadorDePrueba("Marta", horario, "palés")
	eva := trabajadorDePrueba("Eva", horario, "caja")
	pablo := trabajadorDePrueba("Pablo", tramoDePrueba(t, 10, 0, 11, 0), "palés")

	reparto := repartoConHuecos(t, plantillaCon(t, ana, luis, marta, eva, pablo), dia,
		Hueco{tarea: "caja", tramo: horario},
		Hueco{tarea: "palés", tramo: horario},
	)
	require.NoError(t, reparto.Asignar(dia, 0, ana))

	candidatos, err := reparto.Candidatos(dia, 1)
	require.NoError(t, err)
	esperados := []*Trabajador{luis, marta}
	assert.True(t, slices.Equal(candidatos, esperados),
		"candidatos esperados %v, obtenidos %v", esperados, candidatos)

	_, err = reparto.Candidatos(dia, 2)
	assert.ErrorIs(t, err, ErrHuecoNoExiste)
}

func TestOcupadoDurante(t *testing.T) {
	dia := Dia{2026, time.November, 24}
	ana := trabajadorDePrueba("Ana", tramoDePrueba(t, 9, 0, 12, 0), "caja")
	reparto := repartoConHuecos(t, plantillaCon(t, ana), dia,
		Hueco{tarea: "caja", tramo: tramoDePrueba(t, 10, 0, 11, 0)})
	require.NoError(t, reparto.Asignar(dia, 0, ana))

	assert.True(t, reparto.ocupadoDurante(ana, tramoDePrueba(t, 10, 15, 10, 45)), "dentro de su tarea")
	assert.False(t, reparto.ocupadoDurante(ana, tramoDePrueba(t, 9, 0, 10, 0)), "termina justo cuando empieza su tarea")
}

func TestAgregarHuecoInvalido(t *testing.T) {
	dia := Dia{2026, time.November, 24}
	reparto := NuevoRepartosDeTareas(&Plantilla{})
	diezEnPunto := time.Date(2026, 11, 24, 10, 0, 0, 0, time.UTC)

	_, err := NuevoTramoHorario(diezEnPunto, diezEnPunto)
	assert.ErrorIs(t, err, ErrHorarioInvalido, "tramo sin duración")
	assert.ErrorIs(t, reparto.AgregarHueco(DiaDe(time.Time{}), "caja", TramoHorario{}, false), ErrHorarioInvalido,
		"tramo sin crear con NuevoTramoHorario")
	assert.ErrorIs(t, reparto.AgregarHueco(Dia{2026, time.November, 25}, "caja", tramoDePrueba(t, 10, 0, 12, 0), false),
		ErrHorarioInvalido, "el tramo es de otro día")

	assert.Empty(t, reparto.huecosPorDia, "se ha guardado un hueco inválido")

	_, err = reparto.PendientesObligatorios(dia)
	assert.ErrorIs(t, err, ErrDiaSinReparto)
}

func TestHU001RepartoDePales(t *testing.T) {
	dia := Dia{2026, time.November, 24}
	horario := tramoDePrueba(t, 10, 0, 12, 0)

	ana := trabajadorDePrueba("Ana", horario, "palés", "caja")
	luis := trabajadorDePrueba("Luis", horario, "palés")
	eva := trabajadorDePrueba("Eva", horario, "caja")

	casos := []struct {
		nombre         string
		trabajadores   []*Trabajador
		candidatosCaja []*Trabajador
		trabajadorCaja *Trabajador
		errorCaja      error
		pendientes     []int
	}{
		{"personal suficiente", []*Trabajador{ana, luis, eva}, []*Trabajador{eva}, eva, nil, nil},
		{"falta personal", []*Trabajador{ana, luis}, nil, ana, ErrTrabajadorOcupado, []int{2}},
	}

	for _, caso := range casos {
		t.Run(caso.nombre, func(t *testing.T) {
			reparto := repartoConHuecos(t, plantillaCon(t, caso.trabajadores...), dia,
				Hueco{tarea: "palés", tramo: horario},
				Hueco{tarea: "palés", tramo: horario},
				Hueco{tarea: "caja", tramo: horario},
				Hueco{tarea: "reposición", tramo: horario, aplazable: true},
			)

			for indice, trabajador := range []*Trabajador{ana, luis} {
				require.NoError(t, reparto.Asignar(dia, indice, trabajador))
			}

			candidatos, err := reparto.Candidatos(dia, 2)
			require.NoError(t, err)
			require.True(t, slices.Equal(candidatos, caso.candidatosCaja),
				"candidatos para caja: esperados %v, obtenidos %v", caso.candidatosCaja, candidatos)

			require.ErrorIs(t, reparto.Asignar(dia, 2, caso.trabajadorCaja), caso.errorCaja)

			pendientes, err := reparto.PendientesObligatorios(dia)
			require.NoError(t, err)
			require.True(t, slices.Equal(pendientes, caso.pendientes),
				"pendientes esperados %v, obtenidos %v", caso.pendientes, pendientes)

			require.Nil(t, reparto.huecosPorDia[dia][3].cubiertoPor, "la reposición debería seguir pendiente")
		})
	}
}
