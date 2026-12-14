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

func trabajadorDePrueba(nombre string, tramo TramoHorario, tareas ...Tarea) *Trabajador {
	return NewTrabajador(nombre, []TramoHorario{tramo}, tareas...)
}

func repartoDePrueba(t *testing.T, trabajadores []*Trabajador, dia Dia, huecos ...Hueco) *RepartosDeTareas {
	t.Helper()
	reparto := NewRepartosDeTareas(trabajadores...)
	for _, hueco := range huecos {
		if err := reparto.AgregarHueco(dia, hueco.tarea, hueco.tramo, hueco.aplazable); err != nil {
			t.Fatal(err)
		}
	}
	return reparto
}

func mismosTrabajadores(obtenidos, esperados []*Trabajador) bool {
	return len(obtenidos) == len(esperados) && !slices.ContainsFunc(esperados, func(esperado *Trabajador) bool {
		return !slices.Contains(obtenidos, esperado)
	})
}

func TestAsignar(t *testing.T) {
	dia := Dia{2026, time.November, 24}
	horario := tramoDePrueba(t, 10, 0, 12, 0)

	ana := trabajadorDePrueba("Ana", horario, "caja", "palés")
	luis := NewTrabajador("Luis", []TramoHorario{
		tramoDePrueba(t, 10, 0, 11, 0),
		tramoDePrueba(t, 11, 0, 12, 0),
	}, "palés")
	eva := trabajadorDePrueba("Eva", horario, "caja")
	pablo := trabajadorDePrueba("Pablo", tramoDePrueba(t, 10, 0, 11, 0), "palés")
	otroLuis := trabajadorDePrueba("Luis", horario, "palés")
	trabajadores := []*Trabajador{ana, luis, eva, pablo}

	huecos := []Hueco{
		{tarea: "caja", tramo: tramoDePrueba(t, 10, 0, 11, 0)},
		{tarea: "palés", tramo: tramoDePrueba(t, 10, 30, 12, 0)},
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
		{"trabajador ocupado", dia, 1, ana, TrabajadorOcupadoError{ana, "caja"}, sinCambios},
		{"tarea no permitida", dia, 1, eva, TareaNoPermitidaError{eva, "palés"}, sinCambios},
		{"no está disponible todo el hueco", dia, 1, pablo, SinDisponibilidadError{pablo, huecos[1].tramo}, sinCambios},
		{"otro Luis que no es de la plantilla", dia, 1, otroLuis, TrabajadorAjenoError{otroLuis}, sinCambios},
		{"hueco cubierto", dia, 0, eva, HuecoCubiertoError{ana}, sinCambios},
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

	ana := trabajadorDePrueba("Ana", horario, "palés", "caja")
	luis := trabajadorDePrueba("Luis", horario, "palés")
	otroLuis := trabajadorDePrueba("Luis", horario, "palés")
	eva := trabajadorDePrueba("Eva", horario, "caja")
	pablo := trabajadorDePrueba("Pablo", tramoDePrueba(t, 10, 0, 11, 0), "palés")

	reparto := repartoDePrueba(t, []*Trabajador{ana, luis, luis, otroLuis, eva, pablo, nil}, dia,
		Hueco{tarea: "caja", tramo: horario},
		Hueco{tarea: "palés", tramo: horario},
	)
	if err := reparto.Asignar(dia, 0, ana); err != nil {
		t.Fatal(err)
	}

	candidatos, err := reparto.Candidatos(dia, 1)
	esperados := []*Trabajador{luis, otroLuis}
	if err != nil || !mismosTrabajadores(candidatos, esperados) {
		t.Errorf("candidatos esperados %v, obtenidos %v (error %v)", esperados, candidatos, err)
	}

	if _, err := reparto.Candidatos(dia, 2); !errors.Is(err, HuecoNoExisteError{dia, 2}) {
		t.Errorf("hueco inexistente: error esperado %v, obtenido %v", HuecoNoExisteError{dia, 2}, err)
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

func TestMensajesDeError(t *testing.T) {
	ana := NewTrabajador("Ana", nil, "caja")
	dia := Dia{2026, time.November, 24}
	tramo := tramoDePrueba(t, 9, 0, 11, 0)

	casos := []struct {
		err      error
		esperado string
	}{
		{HuecoNoExisteError{dia, 3}, "el 24/11/2026 no tiene el hueco 3"},
		{HuecoCubiertoError{ana}, "el hueco ya lo cubre Ana"},
		{HorarioInvalidoError{dia, tramo}, "el tramo de 09:00 a 11:00 no vale para el 24/11/2026"},
		{TrabajadorAjenoError{ana}, "Ana no es de la plantilla"},
		{TareaNoPermitidaError{ana, "palés"}, "Ana no puede hacer palés"},
		{SinDisponibilidadError{ana, tramo}, "Ana no está disponible de 09:00 a 11:00"},
		{TrabajadorOcupadoError{ana, "caja"}, "Ana ya está en caja a esa hora"},
	}

	for _, caso := range casos {
		if caso.err.Error() != caso.esperado {
			t.Errorf("obtenido %q, esperado %q", caso.err.Error(), caso.esperado)
		}
	}
}
