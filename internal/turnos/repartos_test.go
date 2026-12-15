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

type trabajadorDePrueba struct {
	telefono, nombre string
	disponibilidad   []TramoHorario
	tareas           []Tarea
}

func repartoDePrueba(t *testing.T, trabajadores []trabajadorDePrueba, dia Dia, huecos ...Hueco) *RepartosDeTareas {
	t.Helper()
	reparto := &RepartosDeTareas{}
	for _, trabajador := range trabajadores {
		if err := reparto.AgregarTrabajador(trabajador.telefono, trabajador.nombre, trabajador.disponibilidad, trabajador.tareas...); err != nil {
			t.Fatal(err)
		}
	}
	for _, hueco := range huecos {
		if err := reparto.AgregarHueco(dia, hueco.tarea, hueco.tramo, hueco.aplazable); err != nil {
			t.Fatal(err)
		}
	}
	return reparto
}

const (
	ana      = "600000001"
	luis     = "600000002"
	eva      = "600000003"
	pablo    = "600000004"
	otroLuis = "600000005"
)

func TestAsignar(t *testing.T) {
	dia := Dia{2026, time.November, 24}
	horario := tramoDePrueba(t, 10, 0, 12, 0)

	trabajadores := []trabajadorDePrueba{
		{ana, "Ana", []TramoHorario{horario}, []Tarea{"caja", "palés"}},
		{luis, "Luis", []TramoHorario{tramoDePrueba(t, 10, 0, 11, 0), tramoDePrueba(t, 11, 0, 12, 0)}, []Tarea{"palés"}},
		{eva, "Eva", []TramoHorario{horario}, []Tarea{"caja"}},
		{pablo, "Pablo", []TramoHorario{tramoDePrueba(t, 10, 0, 11, 0)}, []Tarea{"palés"}},
	}

	huecos := []Hueco{
		{tarea: "caja", tramo: tramoDePrueba(t, 10, 0, 11, 0)},
		{tarea: "palés", tramo: tramoDePrueba(t, 10, 30, 12, 0)},
		{tarea: "caja", tramo: tramoDePrueba(t, 11, 0, 12, 0)},
	}

	sinCambios := []string{ana, "", ""}

	casos := []struct {
		nombre     string
		dia        Dia
		indice     int
		trabajador string
		esperado   error
		cubiertos  []string
	}{
		{"disponible en dos tramos seguidos", dia, 1, luis, nil, []string{ana, luis, ""}},
		{"tarea justo después de otra", dia, 2, ana, nil, []string{ana, "", ana}},
		{"trabajador ocupado", dia, 1, ana, TrabajadorOcupadoError{ana, "Ana", "caja"}, sinCambios},
		{"tarea no permitida", dia, 1, eva, TareaNoPermitidaError{eva, "Eva", "palés"}, sinCambios},
		{"no está disponible todo el hueco", dia, 1, pablo, SinDisponibilidadError{pablo, "Pablo", huecos[1].tramo}, sinCambios},
		{"otro Luis que no es de la plantilla", dia, 1, otroLuis, TrabajadorAjenoError{otroLuis}, sinCambios},
		{"hueco cubierto", dia, 0, eva, HuecoCubiertoError{ana, "Ana"}, sinCambios},
		{"hueco inexistente", dia, 3, luis, HuecoNoExisteError{dia, 3}, sinCambios},
		{"índice negativo", dia, -1, luis, HuecoNoExisteError{dia, -1}, sinCambios},
		{"día sin huecos", Dia{2026, time.November, 25}, 1, luis, HuecoNoExisteError{Dia{2026, time.November, 25}, 1}, sinCambios},
	}

	for _, caso := range casos {
		t.Run(caso.nombre, func(t *testing.T) {
			reparto := repartoDePrueba(t, trabajadores, dia, huecos...)
			if err := reparto.Asignar(dia, 0, ana); err != nil {
				t.Fatal(err)
			}

			if err := reparto.Asignar(caso.dia, caso.indice, caso.trabajador); !errors.Is(err, caso.esperado) {
				t.Errorf("error esperado %v, obtenido %v", caso.esperado, err)
			}

			for indice, esperado := range caso.cubiertos {
				if obtenido := reparto.huecosPorDia[dia][indice].cubiertoPor; obtenido != esperado {
					t.Errorf("hueco %d: esperado %v, obtenido %v", indice, esperado, obtenido)
				}
			}
		})
	}
}

func TestCandidatos(t *testing.T) {
	dia := Dia{2026, time.November, 24}
	horario := tramoDePrueba(t, 10, 0, 12, 0)

	reparto := repartoDePrueba(t, []trabajadorDePrueba{
		{ana, "Ana", []TramoHorario{horario}, []Tarea{"palés", "caja"}},
		{luis, "Luis", []TramoHorario{horario}, []Tarea{"palés"}},
		{otroLuis, "Luis", []TramoHorario{horario}, []Tarea{"palés"}},
		{eva, "Eva", []TramoHorario{horario}, []Tarea{"caja"}},
		{pablo, "Pablo", []TramoHorario{tramoDePrueba(t, 10, 0, 11, 0)}, []Tarea{"palés"}},
	}, dia,
		Hueco{tarea: "caja", tramo: horario},
		Hueco{tarea: "palés", tramo: horario},
	)
	if err := reparto.Asignar(dia, 0, ana); err != nil {
		t.Fatal(err)
	}

	candidatos, err := reparto.Candidatos(dia, 1)
	esperados := []string{luis, otroLuis}
	if err != nil || !slices.Equal(candidatos, esperados) {
		t.Errorf("candidatos esperados %v, obtenidos %v (error %v)", esperados, candidatos, err)
	}

	if _, err := reparto.Candidatos(dia, 2); !errors.Is(err, HuecoNoExisteError{dia, 2}) {
		t.Errorf("hueco inexistente: error esperado %v, obtenido %v", HuecoNoExisteError{dia, 2}, err)
	}
}

func TestAgregarTrabajador(t *testing.T) {
	horario := tramoDePrueba(t, 10, 0, 12, 0)

	casos := []struct {
		nombre, telefono string
		esperado         error
	}{
		{"teléfono repetido", ana, TrabajadorRepetidoError{ana}},
		{"sin teléfono", "", TelefonoInvalidoError{""}},
		{"con prefijo", "+34" + ana, TelefonoInvalidoError{"+34" + ana}},
		{"con espacios", "600 00 00 01", TelefonoInvalidoError{"600 00 00 01"}},
		{"con letras", "60000000A", TelefonoInvalidoError{"60000000A"}},
	}

	for _, caso := range casos {
		t.Run(caso.nombre, func(t *testing.T) {
			reparto := repartoDePrueba(t, []trabajadorDePrueba{
				{ana, "Ana", []TramoHorario{horario}, []Tarea{"caja"}},
			}, Dia{})

			if err := reparto.AgregarTrabajador(caso.telefono, "Ana", []TramoHorario{horario}, "palés"); !errors.Is(err, caso.esperado) {
				t.Errorf("error esperado %v, obtenido %v", caso.esperado, err)
			}

			if guardada := reparto.plantilla[ana]; len(reparto.plantilla) != 1 || !guardada.puedeRealizar("caja") || guardada.puedeRealizar("palés") {
				t.Errorf("Ana tendría que seguir guardada una sola vez y con sus datos de antes: %v", reparto.plantilla)
			}
		})
	}
}

func TestAgregarHuecoInvalido(t *testing.T) {
	reparto := repartoDePrueba(t, nil, Dia{})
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
	if pendientes := reparto.PendientesObligatorios(Dia{2026, time.November, 24}); len(pendientes) != 0 {
		t.Errorf("un día sin huecos no debería tener pendientes: %v", pendientes)
	}
}
