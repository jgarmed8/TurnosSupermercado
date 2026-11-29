package turnos

import (
	"errors"
	"slices"
	"testing"
	"time"
)

func trabajadorDePrueba(nombre string, tramo TramoHorario, tareas ...Tarea) *Trabajador {
	permitidas := make(map[Tarea]struct{})

	for _, tarea := range tareas {
		permitidas[tarea] = struct{}{}
	}

	return &Trabajador{
		nombre:           nombre,
		disponibilidad:   []TramoHorario{tramo},
		tareasPermitidas: permitidas,
	}
}

func TestAsignar(t *testing.T) {
	dia := Dia{2026, time.November, 24}
	horario := tramoDePrueba(10, 0, 12, 0)

	ana := trabajadorDePrueba("Ana", horario, "caja", "palés")
	luis := trabajadorDePrueba("Luis", horario, "palés")
	luis.disponibilidad = []TramoHorario{
		tramoDePrueba(10, 0, 11, 0),
		tramoDePrueba(11, 0, 12, 0),
	}
	eva := trabajadorDePrueba("Eva", horario, "caja")
	corto := trabajadorDePrueba("Pablo", tramoDePrueba(10, 0, 10, 30), "palés")

	plantilla := Plantilla{
		trabajadores: []*Trabajador{ana, luis, eva, corto},
	}

	casos := []struct {
		nombre     string
		dia        Dia
		indice     int
		trabajador *Trabajador
		esperado   error
	}{
		{"asignación válida", dia, 1, luis, nil},
		{"trabajador ocupado", dia, 1, ana, ErrTrabajadorOcupado},
		{"tarea no permitida", dia, 1, eva, ErrTareaNoPermitida},
		{"horario incompleto", dia, 1, corto, ErrSinDisponibilidad},
		{"ajeno a plantilla", dia, 1, trabajadorDePrueba("Luis", horario, "palés"), ErrTrabajadorAjeno},
		{"sin trabajador", dia, 1, nil, ErrTrabajadorAjeno},
		{"hueco cubierto", dia, 0, eva, ErrHuecoCubierto},
		{"hueco inexistente", dia, 4, luis, ErrHuecoNoExiste},
		{"índice negativo", dia, -1, luis, ErrHuecoNoExiste},
		{"día sin reparto", Dia{2026, time.November, 25}, 1, luis, ErrDiaSinReparto},
		{"horario inválido", dia, 2, luis, ErrHorarioInvalido},
		{"tarea consecutiva", dia, 3, ana, nil},
	}

	for _, caso := range casos {
		t.Run(caso.nombre, func(t *testing.T) {
			huecos := []Hueco{
				{tarea: "caja", tramo: tramoDePrueba(10, 0, 11, 0), cubiertoPor: ana},
				{tarea: "palés", tramo: horario},
				{tarea: "palés", tramo: tramoDePrueba(10, 0, 10, 0)},
				{tarea: "caja", tramo: tramoDePrueba(11, 0, 12, 0)},
			}

			esperado := slices.Clone(huecos)

			reparto := RepartosDeTareas{
				plantilla:    &plantilla,
				huecosPorDia: map[Dia][]Hueco{dia: huecos},
			}

			err := reparto.Asignar(caso.dia, caso.indice, caso.trabajador)

			if !errors.Is(err, caso.esperado) {
				t.Fatalf("esperado %v, obtenido %v", caso.esperado, err)
			}

			if caso.esperado == nil {
				esperado[caso.indice].cubiertoPor = caso.trabajador
			}

			if !slices.Equal(reparto.huecosPorDia[dia], esperado) {
				t.Error("el reparto no ha quedado como se esperaba")
			}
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

	reparto := RepartosDeTareas{
		plantilla: &Plantilla{
			trabajadores: []*Trabajador{ana, luis, marta, eva, corto},
		},
		huecosPorDia: map[Dia][]Hueco{
			dia: {
				{tarea: "caja", tramo: horario, cubiertoPor: ana},
				{tarea: "palés", tramo: horario},
				{tarea: "inventario", tramo: horario},
			},
		},
	}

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

		if !errors.Is(err, caso.err) || !slices.Equal(candidatos, caso.esperados) {
			t.Errorf("hueco %d: candidatos o error incorrectos", caso.indice)
		}
	}
}
func tramoDePrueba(hi, mi, hf, mf int) TramoHorario {
	return TramoHorario{
		inicio: time.Date(2026, 11, 24, hi, mi, 0, 0, time.UTC),
		fin:    time.Date(2026, 11, 24, hf, mf, 0, 0, time.UTC),
	}
}

func TestOcupadoDurante(t *testing.T) {
	ana := &Trabajador{nombre: "Ana"}
	luis := &Trabajador{nombre: "Luis"}
	dia := Dia{2026, time.November, 24}

	reparto := RepartosDeTareas{
		huecosPorDia: map[Dia][]Hueco{
			dia: {
				{
					tramo:       tramoDePrueba(10, 0, 11, 0),
					cubiertoPor: ana,
				},
			},
		},
	}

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
			obtenido := reparto.ocupadoDurante(caso.trabajador, caso.tramo)

			if obtenido != caso.esperado {
				t.Errorf("esperado %v, obtenido %v", caso.esperado, obtenido)
			}
		})
	}
}

func TestAgregarHueco(t *testing.T) {
	dia := Dia{2026, time.November, 24}
	horario := tramoDePrueba(10, 0, 12, 0)
	reparto := RepartosDeTareas{}

	esperados := []Hueco{
		{tarea: "palés", tramo: horario},
		{tarea: "palés", tramo: horario},
		{tarea: "caja", tramo: tramoDePrueba(10, 0, 11, 0)},
		{tarea: "reposición", tramo: horario, aplazable: true},
	}

	for _, hueco := range esperados {
		if err := reparto.AgregarHueco(dia, hueco.tarea, hueco.tramo, hueco.aplazable); err != nil {
			t.Fatal(err)
		}
	}

	if !slices.Equal(reparto.huecosPorDia[dia], esperados) {
		t.Fatal("los huecos no se han guardado como se esperaba")
	}

	if err := reparto.AgregarHueco(dia, "caja", tramoDePrueba(10, 0, 10, 0), false); !errors.Is(err, ErrHorarioInvalido) {
		t.Fatalf("esperado %v, obtenido %v", ErrHorarioInvalido, err)
	}

	otroDia := Dia{2026, time.November, 25}

	if err := reparto.AgregarHueco(otroDia, "caja", horario, false); !errors.Is(err, ErrHorarioInvalido) {
		t.Fatalf("esperado %v, obtenido %v", ErrHorarioInvalido, err)
	}

	if len(reparto.huecosPorDia) != 1 || !slices.Equal(reparto.huecosPorDia[dia], esperados) {
		t.Error("se ha modificado el reparto al rechazar un hueco")
	}
}

func TestRepartoDePales(t *testing.T) {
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
			plantilla := Plantilla{}

			for _, trabajador := range caso.trabajadores {
				if !plantilla.agregar(trabajador) {
					t.Fatal("no se ha podido añadir el trabajador")
				}
			}

			reparto := RepartosDeTareas{plantilla: &plantilla}

			for _, tarea := range []Tarea{"palés", "palés", "caja"} {
				if err := reparto.AgregarHueco(dia, tarea, horario, false); err != nil {
					t.Fatal(err)
				}
			}

			if err := reparto.AgregarHueco(dia, "reposición", horario, true); err != nil {
				t.Fatal(err)
			}

			pasos := []struct {
				candidatos []*Trabajador
				trabajador *Trabajador
				err        error
				pendientes []int
			}{
				{[]*Trabajador{ana, luis}, ana, nil, []int{1, 2}},
				{[]*Trabajador{luis}, luis, nil, []int{2}},
				{caso.candidatosCaja, caso.trabajadorCaja, caso.errorCaja, caso.pendientes},
			}

			for indice, paso := range pasos {
				candidatos, err := reparto.Candidatos(dia, indice)

				if err != nil || !slices.Equal(candidatos, paso.candidatos) {
					t.Fatalf("candidatos incorrectos para el hueco %d: %v, %v", indice, candidatos, err)
				}

				if err := reparto.Asignar(dia, indice, paso.trabajador); !errors.Is(err, paso.err) {
					t.Fatalf("hueco %d: esperado %v, obtenido %v", indice, paso.err, err)
				}

				pendientes, err := reparto.PendientesObligatorios(dia)

				if err != nil || !slices.Equal(pendientes, paso.pendientes) {
					t.Fatalf("pendientes esperados %v, obtenidos %v, error %v", paso.pendientes, pendientes, err)
				}
			}

			if reparto.huecosPorDia[dia][3].cubiertoPor != nil {
				t.Error("la reposición debería seguir pendiente")
			}
		})
	}

	if _, err := (RepartosDeTareas{}).PendientesObligatorios(dia); !errors.Is(err, ErrDiaSinReparto) {
		t.Errorf("esperado día sin reparto, obtenido %v", err)
	}
}
