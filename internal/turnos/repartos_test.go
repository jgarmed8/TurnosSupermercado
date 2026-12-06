package turnos

import (
	"slices"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func trabajadorDePrueba(nombre string, tramo TramoHorario, tareas ...Tarea) *Trabajador {
	return NuevoTrabajador(nombre, []TramoHorario{tramo}, tareas...)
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
	horario := tramoDePrueba(10, 0, 12, 0)

	ana := trabajadorDePrueba("Ana", horario, "caja", "palés")
	luis := NuevoTrabajador("Luis", []TramoHorario{
		tramoDePrueba(10, 0, 11, 0),
		tramoDePrueba(11, 0, 12, 0),
	}, "palés")
	eva := trabajadorDePrueba("Eva", horario, "caja")
	corto := trabajadorDePrueba("Pablo", tramoDePrueba(10, 0, 10, 30), "palés")

	plantilla := &Plantilla{}
	for _, trabajador := range []*Trabajador{ana, luis, eva, corto} {
		require.True(t, plantilla.Agregar(trabajador))
	}

	huecosIniciales := []Hueco{
		{tarea: "caja", tramo: tramoDePrueba(10, 0, 11, 0)},
		{tarea: "palés", tramo: horario},
		{tarea: "caja", tramo: tramoDePrueba(11, 0, 12, 0)},
	}

	casos := []struct {
		nombre        string
		dia           Dia
		indice        int
		trabajador    *Trabajador
		esperado      error
		asignadoPales *Trabajador
		asignadoCaja  *Trabajador
	}{
		{"asignación válida", dia, 1, luis, nil, luis, nil},
		{"trabajador ocupado", dia, 1, ana, ErrTrabajadorOcupado, nil, nil},
		{"tarea no permitida", dia, 1, eva, ErrTareaNoPermitida, nil, nil},
		{"horario incompleto", dia, 1, corto, ErrSinDisponibilidad, nil, nil},
		{"ajeno a plantilla", dia, 1, trabajadorDePrueba("Luis", horario, "palés"), ErrTrabajadorAjeno, nil, nil},
		{"sin trabajador", dia, 1, nil, ErrTrabajadorAjeno, nil, nil},
		{"hueco cubierto", dia, 0, eva, ErrHuecoCubierto, nil, nil},
		{"hueco inexistente", dia, 3, luis, ErrHuecoNoExiste, nil, nil},
		{"índice negativo", dia, -1, luis, ErrHuecoNoExiste, nil, nil},
		{"día sin reparto", Dia{2026, time.November, 25}, 1, luis, ErrDiaSinReparto, nil, nil},
		{"tarea consecutiva", dia, 2, ana, nil, nil, ana},
	}

	for _, caso := range casos {
		t.Run(caso.nombre, func(t *testing.T) {
			reparto := repartoConHuecos(t, plantilla, dia, huecosIniciales...)
			require.NoError(t, reparto.Asignar(dia, 0, ana))

			err := reparto.Asignar(caso.dia, caso.indice, caso.trabajador)
			require.ErrorIs(t, err, caso.esperado)

			esperados := slices.Clone(huecosIniciales)
			esperados[0].cubiertoPor = ana
			esperados[1].cubiertoPor = caso.asignadoPales
			esperados[2].cubiertoPor = caso.asignadoCaja

			assert.True(t, slices.Equal(reparto.huecosPorDia[dia], esperados),
				"huecos esperados: %+v; obtenidos: %+v", esperados, reparto.huecosPorDia[dia])
		})
	}
}

func TestCandidatos(t *testing.T) {
	dia := Dia{2026, time.November, 24}
	horario := tramoDePrueba(10, 0, 12, 0)

	ana := trabajadorDePrueba("Ana", horario, "palés", "caja")
	luis := trabajadorDePrueba("Luis", horario, "palés")
	marta := trabajadorDePrueba("Marta", horario, "palés")
	eva := trabajadorDePrueba("Eva", horario, "caja")
	corto := trabajadorDePrueba("Pablo", tramoDePrueba(10, 0, 11, 0), "palés")
	plantilla := &Plantilla{}
	for _, trabajador := range []*Trabajador{ana, luis, marta, eva, corto} {
		require.True(t, plantilla.Agregar(trabajador))
	}

	reparto := repartoConHuecos(t, plantilla, dia,
		Hueco{tarea: "caja", tramo: horario},
		Hueco{tarea: "palés", tramo: horario},
		Hueco{tarea: "inventario", tramo: horario},
	)
	require.NoError(t, reparto.Asignar(dia, 0, ana))

	casos := []struct {
		indice    int
		esperados []*Trabajador
		err       error
	}{
		{1, []*Trabajador{luis, marta}, nil},
		{2, nil, nil},
		{0, nil, ErrHuecoCubierto},
		{3, nil, ErrHuecoNoExiste},
	}

	for _, caso := range casos {
		candidatos, err := reparto.Candidatos(dia, caso.indice)
		assert.ErrorIs(t, err, caso.err, "hueco %d", caso.indice)
		assert.True(t, slices.Equal(candidatos, caso.esperados),
			"hueco %d: candidatos esperados %v, obtenidos %v", caso.indice, caso.esperados, candidatos)
	}
}

func tramoDePrueba(hi, mi, hf, mf int) TramoHorario {
	return TramoHorario{
		inicio: time.Date(2026, 11, 24, hi, mi, 0, 0, time.UTC),
		fin:    time.Date(2026, 11, 24, hf, mf, 0, 0, time.UTC),
	}
}

func TestOcupadoDurante(t *testing.T) {
	dia := Dia{2026, time.November, 24}
	ana := trabajadorDePrueba("Ana", tramoDePrueba(9, 0, 12, 0), "caja")
	luis := trabajadorDePrueba("Luis", tramoDePrueba(9, 0, 12, 0), "caja")
	plantilla := &Plantilla{}
	require.True(t, plantilla.Agregar(ana))
	require.True(t, plantilla.Agregar(luis))
	reparto := repartoConHuecos(t, plantilla, dia, Hueco{tarea: "caja", tramo: tramoDePrueba(10, 0, 11, 0)})
	require.NoError(t, reparto.Asignar(dia, 0, ana))

	casos := []struct {
		nombre     string
		trabajador *Trabajador
		tramo      TramoHorario
		esperado   bool
	}{
		{"se solapa", ana, tramoDePrueba(10, 30, 12, 0), true},
		{"mismo horario", ana, tramoDePrueba(10, 0, 11, 0), true},
		{"horario contenido", ana, tramoDePrueba(10, 15, 10, 45), true},
		{"empieza al terminar", ana, tramoDePrueba(11, 0, 12, 0), false},
		{"termina al empezar", ana, tramoDePrueba(9, 0, 10, 0), false},
		{"otro trabajador", luis, tramoDePrueba(10, 0, 11, 0), false},
	}

	for _, caso := range casos {
		t.Run(caso.nombre, func(t *testing.T) {
			assert.Equal(t, caso.esperado, reparto.ocupadoDurante(caso.trabajador, caso.tramo))
		})
	}
}

func TestAgregarHueco(t *testing.T) {
	dia := Dia{2026, time.November, 24}
	horario := tramoDePrueba(10, 0, 12, 0)
	reparto := NuevoRepartosDeTareas(&Plantilla{})

	esperados := []Hueco{
		{tarea: "palés", tramo: horario},
		{tarea: "palés", tramo: horario},
		{tarea: "caja", tramo: tramoDePrueba(10, 0, 11, 0)},
		{tarea: "reposición", tramo: horario, aplazable: true},
	}

	for _, hueco := range esperados {
		require.NoError(t, reparto.AgregarHueco(dia, hueco.tarea, hueco.tramo, hueco.aplazable))
	}

	assert.True(t, slices.Equal(reparto.huecosPorDia[dia], esperados),
		"huecos esperados: %+v; obtenidos: %+v", esperados, reparto.huecosPorDia[dia])
}

func TestAgregarHuecoInvalido(t *testing.T) {
	dia := Dia{2026, time.November, 24}
	horario := tramoDePrueba(10, 0, 12, 0)
	esperados := []Hueco{{tarea: "palés", tramo: horario}}

	casos := []struct {
		nombre string
		dia    Dia
		tramo  TramoHorario
	}{
		{"sin duración", dia, tramoDePrueba(10, 0, 10, 0)},
		{"otro día", Dia{2026, time.November, 25}, horario},
	}

	for _, caso := range casos {
		t.Run(caso.nombre, func(t *testing.T) {
			reparto := repartoConHuecos(t, &Plantilla{}, dia, esperados...)
			err := reparto.AgregarHueco(caso.dia, "caja", caso.tramo, false)
			require.ErrorIs(t, err, ErrHorarioInvalido)

			assert.Len(t, reparto.huecosPorDia, 1)
			assert.True(t, slices.Equal(reparto.huecosPorDia[dia], esperados),
				"huecos esperados %v, obtenidos %v", esperados, reparto.huecosPorDia[dia])
		})
	}
}

func TestHU001RepartoDePales(t *testing.T) {
	dia := Dia{2026, time.November, 24}
	horario := tramoDePrueba(10, 0, 12, 0)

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
			plantilla := &Plantilla{}
			for _, trabajador := range caso.trabajadores {
				require.True(t, plantilla.Agregar(trabajador))
			}
			reparto := repartoConHuecos(t, plantilla, dia,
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

func TestPendientesSinReparto(t *testing.T) {
	dia := Dia{2026, time.November, 24}
	_, err := NuevoRepartosDeTareas(&Plantilla{}).PendientesObligatorios(dia)
	require.ErrorIs(t, err, ErrDiaSinReparto)
}
