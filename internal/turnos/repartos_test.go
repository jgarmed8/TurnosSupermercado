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
	const ana = "600000001"
	horario := []TramoHorario{tramoDePrueba(t, 10, 0, 12, 0)}

	casos := []struct {
		nombre, telefono string
		esperado         error
	}{
		{"teléfono repetido", ana, TrabajadorRepetidoError{ana}},
		{"sin las 9 cifras", "", TelefonoInvalidoError{""}},
		{"con letras", "60000000A", TelefonoInvalidoError{"60000000A"}},
	}

	for _, caso := range casos {
		t.Run(caso.nombre, func(t *testing.T) {
			reparto := NewRepartosDeTareas()
			if err := reparto.AgregarTrabajador(ana, horario, "caja"); err != nil {
				t.Fatal(err)
			}

			if err := reparto.AgregarTrabajador(caso.telefono, horario, "palés"); !errors.Is(err, caso.esperado) {
				t.Errorf("error esperado %v, obtenido %v", caso.esperado, err)
			}

			if guardada := reparto.plantilla[ana]; len(reparto.plantilla) != 1 || !guardada.puedeRealizar("caja") || guardada.puedeRealizar("palés") {
				t.Errorf("Ana tendría que seguir guardada una sola vez y con sus datos de antes: %v", reparto.plantilla)
			}
		})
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
	if len(reparto.huecosPorDia) != 0 {
		t.Errorf("se ha guardado un hueco inválido: %v", reparto.huecosPorDia)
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
