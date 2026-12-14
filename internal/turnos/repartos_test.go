package turnos

import (
	"errors"
	"slices"
	"testing"
	"time"
)

func tramoDePrueba(t *testing.T, hi, mi, hf, mf int) TramoHorario {
	t.Helper()
	tramo, err := NuevoTramoHorario(
		time.Date(2026, 11, 24, hi, mi, 0, 0, time.UTC),
		time.Date(2026, 11, 24, hf, mf, 0, 0, time.UTC),
	)
	if err != nil {
		t.Fatal(err)
	}
	return tramo
}

func trabajadorDePrueba(nombre string, tramo TramoHorario, tareas ...Tarea) *Trabajador {
	return NuevoTrabajador(nombre, []TramoHorario{tramo}, tareas...)
}

func repartoDePrueba(t *testing.T, trabajadores []*Trabajador, dia Dia, huecos ...Hueco) *RepartosDeTareas {
	t.Helper()
	plantilla := &Plantilla{}
	for _, trabajador := range trabajadores {
		plantilla.Agregar(trabajador)
	}
	reparto := NuevoRepartosDeTareas(plantilla)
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
	luis := NuevoTrabajador("Luis", []TramoHorario{
		tramoDePrueba(t, 10, 0, 11, 0),
		tramoDePrueba(t, 11, 0, 12, 0),
	}, "palés")
	eva := trabajadorDePrueba("Eva", horario, "caja")
	pablo := trabajadorDePrueba("Pablo", tramoDePrueba(t, 10, 0, 10, 30), "palés")
	trabajadores := []*Trabajador{ana, luis, eva, pablo}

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

	if _, err := reparto.Candidatos(dia, 2); !errors.Is(err, ErrHuecoNoExiste) {
		t.Errorf("hueco inexistente: error esperado %v, obtenido %v", ErrHuecoNoExiste, err)
	}
}

func TestOcupadoDurante(t *testing.T) {
	dia := Dia{2026, time.November, 24}
	ana := trabajadorDePrueba("Ana", tramoDePrueba(t, 9, 0, 12, 0), "caja")
	reparto := repartoDePrueba(t, []*Trabajador{ana}, dia,
		Hueco{tarea: "caja", tramo: tramoDePrueba(t, 10, 0, 11, 0)})
	if err := reparto.Asignar(dia, 0, ana); err != nil {
		t.Fatal(err)
	}

	if !reparto.ocupadoDurante(ana, tramoDePrueba(t, 10, 15, 10, 45)) {
		t.Error("dentro de su tarea debería estar ocupada")
	}
	if reparto.ocupadoDurante(ana, tramoDePrueba(t, 9, 0, 10, 0)) {
		t.Error("termina justo cuando empieza su tarea, no debería estar ocupada")
	}
}

func TestAgregarHuecoInvalido(t *testing.T) {
	reparto := repartoDePrueba(t, nil, Dia{})
	diezEnPunto := time.Date(2026, 11, 24, 10, 0, 0, 0, time.UTC)

	if _, err := NuevoTramoHorario(diezEnPunto, diezEnPunto); !errors.Is(err, ErrHorarioInvalido) {
		t.Errorf("tramo sin duración: error esperado %v, obtenido %v", ErrHorarioInvalido, err)
	}
	if err := reparto.AgregarHueco(DiaDe(time.Time{}), "caja", TramoHorario{}, false); !errors.Is(err, ErrHorarioInvalido) {
		t.Errorf("tramo sin crear con NuevoTramoHorario: error esperado %v, obtenido %v", ErrHorarioInvalido, err)
	}
	if err := reparto.AgregarHueco(Dia{2026, time.November, 25}, "caja", tramoDePrueba(t, 10, 0, 12, 0), false); !errors.Is(err, ErrHorarioInvalido) {
		t.Errorf("tramo de otro día: error esperado %v, obtenido %v", ErrHorarioInvalido, err)
	}
	if len(reparto.huecosPorDia) != 0 {
		t.Errorf("se ha guardado un hueco inválido: %v", reparto.huecosPorDia)
	}
	if _, err := reparto.PendientesObligatorios(Dia{2026, time.November, 24}); !errors.Is(err, ErrDiaSinReparto) {
		t.Errorf("día sin reparto: error esperado %v, obtenido %v", ErrDiaSinReparto, err)
	}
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
			reparto := repartoDePrueba(t, caso.trabajadores, dia,
				Hueco{tarea: "palés", tramo: horario},
				Hueco{tarea: "palés", tramo: horario},
				Hueco{tarea: "caja", tramo: horario},
				Hueco{tarea: "reposición", tramo: horario, aplazable: true},
			)

			for indice, trabajador := range []*Trabajador{ana, luis} {
				if err := reparto.Asignar(dia, indice, trabajador); err != nil {
					t.Fatal(err)
				}
			}

			candidatos, err := reparto.Candidatos(dia, 2)
			if err != nil || !mismosTrabajadores(candidatos, caso.candidatosCaja) {
				t.Fatalf("candidatos para caja: esperados %v, obtenidos %v (error %v)", caso.candidatosCaja, candidatos, err)
			}

			if err := reparto.Asignar(dia, 2, caso.trabajadorCaja); !errors.Is(err, caso.errorCaja) {
				t.Fatalf("asignar la caja: error esperado %v, obtenido %v", caso.errorCaja, err)
			}

			pendientes, err := reparto.PendientesObligatorios(dia)
			if err != nil || !slices.Equal(pendientes, caso.pendientes) {
				t.Fatalf("pendientes esperados %v, obtenidos %v (error %v)", caso.pendientes, pendientes, err)
			}

			if reparto.huecosPorDia[dia][3].cubiertoPor != nil {
				t.Error("la reposición debería seguir pendiente")
			}
		})
	}
}
