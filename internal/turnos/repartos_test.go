package turnos

import (
	"errors"
	"slices"
	"testing"
	"time"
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
	if err := reparto.AgregarTrabajador(ana, horario, "caja"); err != nil {
		t.Fatal(err)
	}

	if err := reparto.AgregarTrabajador(ana, horario, "reposición"); !errors.Is(err, TrabajadorRepetidoError{ana}) {
		t.Errorf("teléfono repetido: error obtenido %v", err)
	}

	dia := DiaDe(time.Date(2026, 11, 24, 0, 0, 0, 0, time.UTC))
	if err := reparto.AgregarHueco(dia, "caja", tramoDePrueba(t, 10, 0, 11, 0), false); err != nil {
		t.Fatal(err)
	}
	if err := reparto.AgregarHueco(dia, "reposición", tramoDePrueba(t, 11, 0, 12, 0), true); err != nil {
		t.Fatal(err)
	}
	esperadas := []Asignacion{
		{Tarea: "caja", Tramo: tramoDePrueba(t, 10, 0, 11, 0), Telefono: ana},
		{Tarea: "reposición", Tramo: tramoDePrueba(t, 11, 0, 12, 0)},
	}
	if asignaciones, err := reparto.Repartir(dia); err != nil || !slices.Equal(asignaciones, esperadas) {
		t.Errorf("Ana tendría que seguir en caja y sin poder reponer: %v, %v", asignaciones, err)
	}
}

func TestAgregarHuecoInvalido(t *testing.T) {
	reparto := NewRepartosDeTareas()
	diezEnPunto := time.Date(2026, 11, 24, 10, 0, 0, 0, time.UTC)
	otroDia := Dia{2026, time.November, 25}
	deDiezADoce := tramoDePrueba(t, 10, 0, 12, 0)

	if _, err := NewTramoHorario(diezEnPunto, diezEnPunto); !errors.Is(err, HorarioInvalidoError{DiaDe(diezEnPunto), TramoHorario{diezEnPunto, diezEnPunto}}) {
		t.Errorf("tramo sin duración: error obtenido %v", err)
	}
	if err := reparto.AgregarHueco(DiaDe(time.Time{}), "caja", TramoHorario{}, false); !errors.Is(err, HorarioInvalidoError{DiaDe(time.Time{}), TramoHorario{}}) {
		t.Errorf("tramo sin crear con NewTramoHorario: error obtenido %v", err)
	}
	if err := reparto.AgregarHueco(otroDia, "caja", deDiezADoce, false); !errors.Is(err, HorarioInvalidoError{otroDia, deDiezADoce}) {
		t.Errorf("tramo de otro día: error obtenido %v", err)
	}
	for _, dia := range []Dia{DiaDe(time.Time{}), otroDia} {
		if asignaciones, err := reparto.Repartir(dia); err != nil || len(asignaciones) != 0 {
			t.Errorf("no tendría que haber huecos guardados el %v: %v, %v", dia, asignaciones, err)
		}
	}
}

func TestCajaHastaLasOnceYLuegoPales(t *testing.T) {
	const ana = "600000001"
	reparto := NewRepartosDeTareas()
	if err := reparto.AgregarTrabajador(ana, []TramoHorario{tramoDePrueba(t, 10, 0, 12, 0)}, "caja", "palés"); err != nil {
		t.Fatal(err)
	}
	dia := DiaDe(time.Date(2026, 11, 24, 0, 0, 0, 0, time.UTC))
	if err := reparto.AgregarHueco(dia, "caja", tramoDePrueba(t, 10, 0, 11, 0), false); err != nil {
		t.Fatal(err)
	}
	if err := reparto.AgregarHueco(dia, "palés", tramoDePrueba(t, 11, 0, 12, 0), false); err != nil {
		t.Fatal(err)
	}
	esperadas := []Asignacion{
		{Tarea: "caja", Tramo: tramoDePrueba(t, 10, 0, 11, 0), Telefono: ana},
		{Tarea: "palés", Tramo: tramoDePrueba(t, 11, 0, 12, 0), Telefono: ana},
	}
	if asignaciones, err := reparto.Repartir(dia); err != nil || !slices.Equal(asignaciones, esperadas) {
		t.Errorf("Ana puede hacer la caja hasta las 11 y luego los palés: %v, %v", asignaciones, err)
	}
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
			if err := reparto.AgregarTrabajador(ana, caso.disponibilidad, "caja"); err != nil {
				t.Fatal(err)
			}
			if err := reparto.AgregarHueco(dia, "caja", tramoDePrueba(t, 10, 0, 11, 0), false); err != nil {
				t.Fatal(err)
			}
			asignaciones, err := reparto.Repartir(dia)
			if !errors.Is(err, caso.esperado) || !slices.Equal(asignaciones, caso.asignaciones) {
				t.Errorf("caja de 10:00 a 11:00: esperaba %v, %v y he obtenido %v, %v", caso.asignaciones, caso.esperado, asignaciones, err)
			}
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
			if err := reparto.AgregarTrabajador(ana, []TramoHorario{tramoDePrueba(t, 10, 0, 12, 0)}, "caja", "palés"); err != nil {
				t.Fatal(err)
			}
			if err := reparto.AgregarHueco(dia, "caja", tramoDePrueba(t, 10, 0, 11, 0), false); err != nil {
				t.Fatal(err)
			}
			if err := reparto.AgregarHueco(dia, "palés", caso.pales, false); err != nil {
				t.Fatal(err)
			}
			if _, err := reparto.Repartir(dia); !errors.Is(err, SinSolucionError{dia}) {
				t.Errorf("Ana no puede estar en caja de 10:00 a 11:00 y a la vez en palés: error obtenido %v", err)
			}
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
			if err := reparto.AgregarTrabajador(caso.ana, horario, "caja", "reposición"); err != nil {
				t.Fatal(err)
			}
			if err := reparto.AgregarTrabajador(caso.luis, horario, "caja"); err != nil {
				t.Fatal(err)
			}
			if err := reparto.AgregarHueco(dia, "caja", horario[0], false); err != nil {
				t.Fatal(err)
			}
			if err := reparto.AgregarHueco(dia, "reposición", horario[0], true); err != nil {
				t.Fatal(err)
			}
			esperadas := []Asignacion{
				{Tarea: "caja", Tramo: horario[0], Telefono: caso.luis},
				{Tarea: "reposición", Tramo: horario[0], Telefono: caso.ana},
			}
			if asignaciones, err := reparto.Repartir(dia); err != nil || !slices.Equal(asignaciones, esperadas) {
				t.Errorf("Luis puede hacer la caja, así que Ana tendría que reponer: %v, %v", asignaciones, err)
			}
		})
	}
}
