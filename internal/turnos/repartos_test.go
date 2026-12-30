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
	if cubiertos, err := reparto.Repartir(dia); err != nil || !slices.Equal(cubiertos, []string{ana, ""}) {
		t.Errorf("Ana tendría que seguir en caja y sin poder reponer: %v, %v", cubiertos, err)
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
		if cubiertos, err := reparto.Repartir(dia); err != nil || len(cubiertos) != 0 {
			t.Errorf("no tendría que haber huecos guardados el %v: %v, %v", dia, cubiertos, err)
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
	if cubiertos, err := reparto.Repartir(dia); err != nil || !slices.Equal(cubiertos, []string{ana, ana}) {
		t.Errorf("Ana puede hacer la caja hasta las 11 y luego los palés: %v, %v", cubiertos, err)
	}
}
