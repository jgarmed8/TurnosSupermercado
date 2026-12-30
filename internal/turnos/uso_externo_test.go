package turnos_test

import (
	"errors"
	"slices"
	"testing"
	"time"

	"github.com/jgarmed8/TurnosSupermercado/internal/turnos"
)

func TestHU001RepartoDePales(t *testing.T) {
	martes := time.Date(2026, time.November, 24, 0, 0, 0, 0, time.UTC)
	dia := turnos.DiaDe(martes)
	tramo := func(hi, mi, hf, mf int) turnos.TramoHorario {
		t.Helper()
		tramo, err := turnos.NewTramoHorario(
			time.Date(2026, time.November, 24, hi, mi, 0, 0, time.UTC),
			time.Date(2026, time.November, 24, hf, mf, 0, 0, time.UTC),
		)
		if err != nil {
			t.Fatal(err)
		}
		return tramo
	}

	const ana, luis, eva, marta, diego = "600000001", "600000002", "600000003", "600000004", "600000005"
	tareas := map[string][]turnos.Tarea{
		ana:   {"caja", "reposición"},
		luis:  {"palés", "caja"},
		eva:   {"palés", "reposición"},
		marta: {"caja", "reposición"},
		diego: {"caja", "reposición"},
	}

	casos := []struct {
		nombre       string
		faltan       []string
		seVaALasDiez string
		pales        []string
		resto        []string
		esperado     error
	}{
		{"con los cinco que vinieron", nil, "", []string{luis, eva}, []string{ana, marta, diego}, nil},
		{"si Luis se tuviera que ir a las 10", nil, luis, nil, nil, turnos.SinSolucionError{Dia: dia}},
		{"si en la tienda solo hubiera dos", []string{diego}, "", []string{luis, eva}, []string{ana, marta, ""}, nil},
	}

	for _, caso := range casos {
		t.Run(caso.nombre, func(t *testing.T) {
			reparto := turnos.NewRepartosDeTareas()
			for telefono, suyas := range tareas {
				if slices.Contains(caso.faltan, telefono) {
					continue
				}
				disponibilidad := tramo(8, 0, 11, 30)
				if telefono == caso.seVaALasDiez {
					disponibilidad = tramo(8, 0, 10, 0)
				}
				if err := reparto.AgregarTrabajador(telefono, []turnos.TramoHorario{disponibilidad}, suyas...); err != nil {
					t.Fatal(err)
				}
			}
			huecos := []struct {
				tarea     turnos.Tarea
				tramo     turnos.TramoHorario
				aplazable bool
			}{
				{"caja", tramo(8, 0, 11, 30), false},
				{"caja", tramo(8, 0, 11, 30), false},
				{"palés", tramo(8, 0, 10, 30), false},
				{"palés", tramo(8, 0, 10, 30), false},
				{"reposición", tramo(9, 30, 11, 30), true},
			}
			for _, hueco := range huecos {
				if err := reparto.AgregarHueco(dia, hueco.tarea, hueco.tramo, hueco.aplazable); err != nil {
					t.Fatal(err)
				}
			}

			cubiertos, err := reparto.Repartir(dia)
			if !errors.Is(err, caso.esperado) {
				t.Fatalf("esperaba el error %v y ha salido %v", caso.esperado, err)
			}
			if err != nil {
				return
			}
			if len(cubiertos) != len(huecos) {
				t.Fatalf("ha salido %q", cubiertos)
			}
			if slices.Contains(cubiertos[:2], "") {
				t.Errorf("las dos cajas tienen que estar atendidas: %q", cubiertos)
			}
			tienda := []string{cubiertos[0], cubiertos[1], cubiertos[4]}
			if !slices.Equal(slices.Sorted(slices.Values(cubiertos[2:4])), slices.Sorted(slices.Values(caso.pales))) ||
				!slices.Equal(slices.Sorted(slices.Values(tienda)), slices.Sorted(slices.Values(caso.resto))) {
				t.Errorf("a Granada %v y en la tienda %v; ha salido %q", caso.pales, caso.resto, cubiertos)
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
