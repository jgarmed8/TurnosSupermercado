package turnos

import (
	"fmt"
	"slices"
	"testing"
	"time"

	"github.com/maargenton/go-testpredicate/pkg/require"
	"github.com/maargenton/go-testpredicate/pkg/verify"
)

func tramoDePrueba(t *testing.T, hi, mi, hf, mf int) TramoHorario {
	t.Helper()
	tramo, err := NewTramoHorario(
		time.Date(2026, 11, 24, hi, mi, 0, 0, time.UTC),
		time.Date(2026, 11, 24, hf, mf, 0, 0, time.UTC),
	)
	if err != nil {
		t.Fatal(err)
	}
	return tramo
}

func TestAgregarTrabajador(t *testing.T) {
	const ana = "+34 600 000 001"
	horario := []TramoHorario{tramoDePrueba(t, 10, 0, 12, 0)}
	reparto := NewRepartosDeTareas()
	require.That(t, reparto.AgregarTrabajador(ana, horario, "caja")).IsNil()

	verify.That(t, reparto.AgregarTrabajador(ana, horario, "reposición")).IsError(TrabajadorRepetidoError{ana})

	dia := DiaDe(time.Date(2026, 11, 24, 0, 0, 0, 0, time.UTC))
	require.That(t, reparto.AgregarHueco(dia, "caja", tramoDePrueba(t, 10, 0, 11, 0), false)).IsNil()
	require.That(t, reparto.AgregarHueco(dia, "reposición", tramoDePrueba(t, 11, 0, 12, 0), true)).IsNil()
	esperadas := []Asignacion{
		{Tarea: "caja", Tramo: tramoDePrueba(t, 10, 0, 11, 0), Telefono: ana},
		{Tarea: "reposición", Tramo: tramoDePrueba(t, 11, 0, 12, 0)},
	}
	asignaciones, err := reparto.Repartir(dia)
	require.That(t, err).IsNil()
	verify.That(t, asignaciones).Eq(esperadas)
}

func TestAgregarHuecoInvalido(t *testing.T) {
	reparto := NewRepartosDeTareas()
	diezEnPunto := time.Date(2026, 11, 24, 10, 0, 0, 0, time.UTC)
	otroDia := Dia{2026, time.November, 25}
	deDiezADoce := tramoDePrueba(t, 10, 0, 12, 0)

	_, err := NewTramoHorario(diezEnPunto, diezEnPunto)
	verify.That(t, err).IsError(HorarioInvalidoError{DiaDe(diezEnPunto), TramoHorario{diezEnPunto, diezEnPunto}})
	verify.That(t, reparto.AgregarHueco(DiaDe(time.Time{}), "caja", TramoHorario{}, false)).IsError(HorarioInvalidoError{DiaDe(time.Time{}), TramoHorario{}})
	verify.That(t, reparto.AgregarHueco(otroDia, "caja", deDiezADoce, false)).IsError(HorarioInvalidoError{otroDia, deDiezADoce})
	for _, dia := range []Dia{DiaDe(time.Time{}), otroDia} {
		asignaciones, err := reparto.Repartir(dia)
		verify.That(t, err).IsNil()
		verify.That(t, asignaciones, verify.Context{Name: "día", Value: dia}).IsEmpty()
	}
}

func TestCajaHastaLasOnceYLuegoPales(t *testing.T) {
	const ana = "600000001"
	reparto := NewRepartosDeTareas()
	require.That(t, reparto.AgregarTrabajador(ana, []TramoHorario{tramoDePrueba(t, 10, 0, 12, 0)}, "caja", "palés")).IsNil()
	dia := DiaDe(time.Date(2026, 11, 24, 0, 0, 0, 0, time.UTC))
	require.That(t, reparto.AgregarHueco(dia, "caja", tramoDePrueba(t, 10, 0, 11, 0), false)).IsNil()
	require.That(t, reparto.AgregarHueco(dia, "palés", tramoDePrueba(t, 11, 0, 12, 0), false)).IsNil()
	esperadas := []Asignacion{
		{Tarea: "caja", Tramo: tramoDePrueba(t, 10, 0, 11, 0), Telefono: ana},
		{Tarea: "palés", Tramo: tramoDePrueba(t, 11, 0, 12, 0), Telefono: ana},
	}
	asignaciones, err := reparto.Repartir(dia)
	require.That(t, err).IsNil()
	verify.That(t, asignaciones).Eq(esperadas)
}

func TestHuecoCubiertoConVariosTramos(t *testing.T) {
	const ana = "600000001"
	dia := DiaDe(time.Date(2026, 11, 24, 0, 0, 0, 0, time.UTC))
	elDiaSiguiente, err := NewTramoHorario(
		time.Date(2026, 11, 25, 10, 0, 0, 0, time.UTC),
		time.Date(2026, 11, 25, 11, 0, 0, 0, time.UTC),
	)
	if err != nil {
		t.Fatal(err)
	}
	cajaConAna := []Asignacion{{Tarea: "caja", Tramo: tramoDePrueba(t, 10, 0, 11, 0), Telefono: ana}}

	casos := []struct {
		nombre         string
		disponibilidad []TramoHorario
		asignaciones   []Asignacion
		esperado       error
	}{
		{"de 10:00 a 11:00", []TramoHorario{tramoDePrueba(t, 10, 0, 11, 0)}, cajaConAna, nil},
		{"de 10:30 a 11:00 y de 10:00 a 10:30", []TramoHorario{tramoDePrueba(t, 10, 30, 11, 0), tramoDePrueba(t, 10, 0, 10, 30)}, cajaConAna, nil},
		{"de 10:40 a 11:00, de 10:00 a 10:45 y de 10:10 a 10:20", []TramoHorario{tramoDePrueba(t, 10, 40, 11, 0), tramoDePrueba(t, 10, 0, 10, 45), tramoDePrueba(t, 10, 10, 10, 20)}, cajaConAna, nil},
		{"de 10:00 a 10:30 y de 10:45 a 11:00", []TramoHorario{tramoDePrueba(t, 10, 0, 10, 30), tramoDePrueba(t, 10, 45, 11, 0)}, nil, SinSolucionError{dia}},
		{"solo de 10:00 a 10:30", []TramoHorario{tramoDePrueba(t, 10, 0, 10, 30)}, nil, SinSolucionError{dia}},
		{"de 10:00 a 11:00 pero al día siguiente", []TramoHorario{elDiaSiguiente}, nil, SinSolucionError{dia}},
	}

	for _, caso := range casos {
		t.Run(caso.nombre, func(t *testing.T) {
			reparto := NewRepartosDeTareas()
			require.That(t, reparto.AgregarTrabajador(ana, caso.disponibilidad, "caja")).IsNil()
			require.That(t, reparto.AgregarHueco(dia, "caja", tramoDePrueba(t, 10, 0, 11, 0), false)).IsNil()
			asignaciones, err := reparto.Repartir(dia)
			verify.That(t, err).IsError(caso.esperado)
			verify.That(t, asignaciones).Eq(caso.asignaciones)
		})
	}
}

func TestCajaYPalesALaVez(t *testing.T) {
	const ana = "600000001"
	dia := DiaDe(time.Date(2026, 11, 24, 0, 0, 0, 0, time.UTC))

	casos := []struct {
		nombre string
		pales  TramoHorario
	}{
		{"palés de 10:30 a 12:00", tramoDePrueba(t, 10, 30, 12, 0)},
		{"palés de 10:15 a 10:45", tramoDePrueba(t, 10, 15, 10, 45)},
	}

	for _, caso := range casos {
		t.Run(caso.nombre, func(t *testing.T) {
			reparto := NewRepartosDeTareas()
			require.That(t, reparto.AgregarTrabajador(ana, []TramoHorario{tramoDePrueba(t, 10, 0, 12, 0)}, "caja", "palés")).IsNil()
			require.That(t, reparto.AgregarHueco(dia, "caja", tramoDePrueba(t, 10, 0, 11, 0), false)).IsNil()
			require.That(t, reparto.AgregarHueco(dia, "palés", caso.pales, false)).IsNil()
			_, err := reparto.Repartir(dia)
			verify.That(t, err).IsError(SinSolucionError{dia})
		})
	}
}

func TestReposicionConGenteSuficiente(t *testing.T) {
	dia := DiaDe(time.Date(2026, 11, 24, 0, 0, 0, 0, time.UTC))
	horario := []TramoHorario{tramoDePrueba(t, 10, 0, 11, 0)}

	casos := []struct {
		nombre    string
		ana, luis string
	}{
		{"Ana con el primer teléfono", "600000001", "600000002"},
		{"Luis con el primer teléfono", "600000002", "600000001"},
	}

	for _, caso := range casos {
		t.Run(caso.nombre, func(t *testing.T) {
			reparto := NewRepartosDeTareas()
			require.That(t, reparto.AgregarTrabajador(caso.ana, horario, "caja", "reposición")).IsNil()
			require.That(t, reparto.AgregarTrabajador(caso.luis, horario, "caja")).IsNil()
			require.That(t, reparto.AgregarHueco(dia, "caja", horario[0], false)).IsNil()
			require.That(t, reparto.AgregarHueco(dia, "reposición", horario[0], true)).IsNil()
			esperadas := []Asignacion{
				{Tarea: "caja", Tramo: horario[0], Telefono: caso.luis},
				{Tarea: "reposición", Tramo: horario[0], Telefono: caso.ana},
			}
			asignaciones, err := reparto.Repartir(dia)
			require.That(t, err).IsNil()
			verify.That(t, asignaciones).Eq(esperadas)
		})
	}
}

func TestUnaReposicionQueNoCabeNoQuitaLaSiguiente(t *testing.T) {
	const ana, luis, marta = "600000001", "600000002", "600000003"
	dia := DiaDe(time.Date(2026, 11, 24, 0, 0, 0, 0, time.UTC))
	deDiezADoce := tramoDePrueba(t, 10, 0, 12, 0)

	reparto := NewRepartosDeTareas()
	require.That(t, reparto.AgregarTrabajador(ana, []TramoHorario{deDiezADoce}, "caja", "palés")).IsNil()
	require.That(t, reparto.AgregarTrabajador(luis, []TramoHorario{deDiezADoce}, "caja", "palés")).IsNil()
	require.That(t, reparto.AgregarTrabajador(marta, []TramoHorario{tramoDePrueba(t, 10, 0, 13, 0)}, "caja", "reposición")).IsNil()
	require.That(t, reparto.AgregarHueco(dia, "caja", deDiezADoce, false)).IsNil()
	require.That(t, reparto.AgregarHueco(dia, "palés", tramoDePrueba(t, 10, 0, 11, 0), false)).IsNil()
	require.That(t, reparto.AgregarHueco(dia, "palés", deDiezADoce, false)).IsNil()
	for _, hora := range []int{10, 12, 11} {
		require.That(t, reparto.AgregarHueco(dia, "reposición", tramoDePrueba(t, hora, 0, hora+1, 0), true)).IsNil()
	}

	asignaciones, err := reparto.Repartir(dia)
	require.That(t, err).IsNil()
	sinCubrir := slices.DeleteFunc(slices.Clone(asignaciones), func(a Asignacion) bool { return a.Telefono != "" })
	verify.That(t, sinCubrir).Eq([]Asignacion{
		{Tarea: "reposición", Tramo: tramoDePrueba(t, 10, 0, 11, 0)},
		{Tarea: "reposición", Tramo: tramoDePrueba(t, 11, 0, 12, 0)},
	})
}

func cincoOcupadosDeOchoAOnce(t *testing.T, dia Dia) *RepartosDeTareas {
	t.Helper()
	reparto := NewRepartosDeTareas()
	for i := range 5 {
		require.That(t, reparto.AgregarTrabajador(fmt.Sprint(600000001+i), []TramoHorario{tramoDePrueba(t, 8, 0, 11, 0)}, "caja", "palés", "reposición")).IsNil()
	}
	for hora := 8; hora < 11; hora++ {
		for _, tarea := range []Tarea{"caja", "caja", "caja", "palés", "palés"} {
			require.That(t, reparto.AgregarHueco(dia, tarea, tramoDePrueba(t, hora, 0, hora+1, 0), false)).IsNil()
		}
	}
	return reparto
}

func TestConTodosOcupados(t *testing.T) {
	dia := DiaDe(time.Date(2026, 11, 24, 0, 0, 0, 0, time.UTC))
	deDiezAOnce := tramoDePrueba(t, 10, 0, 11, 0)

	t.Run("la reposición de las 10 se queda sin cubrir", func(t *testing.T) {
		reparto := cincoOcupadosDeOchoAOnce(t, dia)
		require.That(t, reparto.AgregarHueco(dia, "reposición", deDiezAOnce, true)).IsNil()

		asignaciones, err := reparto.Repartir(dia)
		require.That(t, err).IsNil()
		sinCubrir := slices.DeleteFunc(slices.Clone(asignaciones), func(a Asignacion) bool { return a.Telefono != "" })
		verify.That(t, asignaciones).Length().Eq(16)
		verify.That(t, sinCubrir).Eq([]Asignacion{{Tarea: "reposición", Tramo: deDiezAOnce}})
	})

	t.Run("con una caja más a las 10 no hay solución", func(t *testing.T) {
		reparto := cincoOcupadosDeOchoAOnce(t, dia)
		require.That(t, reparto.AgregarHueco(dia, "caja", deDiezAOnce, false)).IsNil()

		_, err := reparto.Repartir(dia)
		verify.That(t, err).IsError(SinSolucionError{dia})
	})
}

func TestReposicionQueSoloSabeHacerUno(t *testing.T) {
	dia := DiaDe(time.Date(2026, 11, 24, 0, 0, 0, 0, time.UTC))
	deOchoADoce := tramoDePrueba(t, 8, 0, 12, 0)

	reparto := NewRepartosDeTareas()
	require.That(t, reparto.AgregarTrabajador("600000001", []TramoHorario{deOchoADoce}, "caja", "palés", "reposición")).IsNil()
	for i := range 4 {
		require.That(t, reparto.AgregarTrabajador(fmt.Sprint(600000002+i), []TramoHorario{deOchoADoce}, "caja", "palés")).IsNil()
	}
	for hora := 8; hora < 12; hora++ {
		for _, tarea := range []Tarea{"caja", "caja", "palés", "palés"} {
			require.That(t, reparto.AgregarHueco(dia, tarea, tramoDePrueba(t, hora, 0, hora+1, 0), false)).IsNil()
		}
	}
	require.That(t, reparto.AgregarHueco(dia, "reposición", deOchoADoce, true)).IsNil()

	asignaciones, err := reparto.Repartir(dia)
	require.That(t, err).IsNil()
	sinCubrir := slices.DeleteFunc(slices.Clone(asignaciones), func(a Asignacion) bool { return a.Telefono != "" })
	verify.That(t, asignaciones).Length().Eq(17)
	verify.That(t, sinCubrir).IsEmpty()
	verify.That(t, asignaciones).IsSupersetOf([]Asignacion{{Tarea: "reposición", Tramo: deOchoADoce, Telefono: "600000001"}})
}
