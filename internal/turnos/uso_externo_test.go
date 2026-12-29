package turnos_test

import (
	"errors"
	"slices"
	"testing"
	"time"

	"github.com/jgarmed8/TurnosSupermercado/internal/turnos"
)

func TestHU001RepartoDePales(t *testing.T) {
	diez := time.Date(2026, time.November, 24, 10, 0, 0, 0, time.UTC)
	horario, err := turnos.NewTramoHorario(diez, diez.Add(2*time.Hour))
	if err != nil {
		t.Fatal(err)
	}
	hastaLasOnce, err := turnos.NewTramoHorario(diez, diez.Add(time.Hour))
	if err != nil {
		t.Fatal(err)
	}
	dia := turnos.DiaDe(diez)

	const ana, luis, eva, marta = "600000001", "600000002", "600000003", "600000004"

	casos := []struct {
		nombre       string
		trabajadores map[string][]turnos.Tarea
		seVaALasOnce string
		pales        []string
		caja         string
		reposicion   []string
		esperado     error
	}{
		{"Ana se queda en caja", map[string][]turnos.Tarea{
			ana: {"palés", "caja"}, luis: {"palés"}, eva: {"palés"},
		}, "", []string{luis, eva}, ana, []string{"", ""}, nil},
		{"Marta repone, pero no dos cosas a la vez", map[string][]turnos.Tarea{
			ana: {"palés", "caja"}, luis: {"palés"}, eva: {"palés"}, marta: {"reposición"},
		}, "", []string{luis, eva}, ana, []string{marta, ""}, nil},
		{"Eva se va a las 11", map[string][]turnos.Tarea{
			ana: {"palés", "caja"}, luis: {"palés"}, eva: {"palés"},
		}, eva, nil, "", nil, turnos.SinSolucionError{Dia: dia}},
	}

	for _, caso := range casos {
		t.Run(caso.nombre, func(t *testing.T) {
			reparto := turnos.NewRepartosDeTareas()
			for telefono, tareas := range caso.trabajadores {
				disponibilidad := horario
				if telefono == caso.seVaALasOnce {
					disponibilidad = hastaLasOnce
				}
				if err := reparto.AgregarTrabajador(telefono, []turnos.TramoHorario{disponibilidad}, tareas...); err != nil {
					t.Fatal(err)
				}
			}
			for _, tarea := range []turnos.Tarea{"palés", "palés"} {
				if err := reparto.AgregarHueco(dia, tarea, horario, false); err != nil {
					t.Fatal(err)
				}
			}
			if _, err := reparto.Repartir(dia); err != nil {
				t.Fatal(err)
			}
			if err := reparto.AgregarHueco(dia, "caja", horario, false); err != nil {
				t.Fatal(err)
			}
			for range 2 {
				if err := reparto.AgregarHueco(dia, "reposición", horario, true); err != nil {
					t.Fatal(err)
				}
			}

			cubiertos, err := reparto.Repartir(dia)
			if !errors.Is(err, caso.esperado) {
				t.Fatalf("error esperado %v, obtenido %v", caso.esperado, err)
			}
			if err != nil {
				return
			}

			if len(cubiertos) != 5 {
				t.Fatalf("esperado quién cubre cada uno de los 5 huecos, obtenido %v", cubiertos)
			}
			pales := slices.Sorted(slices.Values(cubiertos[:2]))
			if !slices.Equal(pales, caso.pales) || cubiertos[2] != caso.caja || !slices.Equal(cubiertos[3:], caso.reposicion) {
				t.Errorf("esperado palés %v, caja %q y reposición %q; obtenido %q", caso.pales, caso.caja, caso.reposicion, cubiertos)
			}
		})
	}
}

func TestSinSolucionSeQuedaElRepartoAnterior(t *testing.T) {
	lunes := time.Date(2026, time.November, 23, 0, 0, 0, 0, time.UTC)
	martes := lunes.AddDate(0, 0, 1)
	tramo := func(desde, hasta time.Duration) turnos.TramoHorario {
		t.Helper()
		tramo, err := turnos.NewTramoHorario(lunes.Add(desde), lunes.Add(hasta))
		if err != nil {
			t.Fatal(err)
		}
		return tramo
	}

	const ana, luis = "600000001", "600000002"
	reparto := turnos.NewRepartosDeTareas()
	for _, telefono := range []string{ana, luis} {
		if err := reparto.AgregarTrabajador(telefono, []turnos.TramoHorario{tramo(22*time.Hour, 26*time.Hour)}, "palés"); err != nil {
			t.Fatal(err)
		}
	}

	if err := reparto.AgregarHueco(turnos.DiaDe(lunes), "palés", tramo(23*time.Hour, 25*time.Hour), false); err != nil {
		t.Fatal(err)
	}
	if cubiertos, err := reparto.Repartir(turnos.DiaDe(lunes)); err != nil || !slices.Equal(cubiertos, []string{ana}) {
		t.Fatalf("el lunes los palés tendrían que ser para Ana: %v, %v", cubiertos, err)
	}

	if err := reparto.AgregarHueco(turnos.DiaDe(lunes), "caja", tramo(23*time.Hour, 24*time.Hour), false); err != nil {
		t.Fatal(err)
	}
	if _, err := reparto.Repartir(turnos.DiaDe(lunes)); !errors.Is(err, turnos.SinSolucionError{Dia: turnos.DiaDe(lunes)}) {
		t.Fatalf("nadie puede hacer la caja, error obtenido: %v", err)
	}

	if err := reparto.AgregarHueco(turnos.DiaDe(martes), "palés", tramo(24*time.Hour+30*time.Minute, 25*time.Hour+30*time.Minute), false); err != nil {
		t.Fatal(err)
	}
	if cubiertos, err := reparto.Repartir(turnos.DiaDe(martes)); err != nil || !slices.Equal(cubiertos, []string{luis}) {
		t.Errorf("Ana sigue con los palés del lunes hasta la 1, así que los del martes a las 00:30 son para Luis: %v, %v", cubiertos, err)
	}
}
