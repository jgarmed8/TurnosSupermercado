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

	huecosIniciales := []Hueco{
		{tarea: "caja", tramo: tramoDePrueba(10, 0, 11, 0), cubiertoPor: ana},
		{tarea: "palés", tramo: horario},
		{tarea: "palés", tramo: tramoDePrueba(10, 0, 10, 0)},
		{tarea: "caja", tramo: tramoDePrueba(11, 0, 12, 0)},
	}

	conLuis := slices.Clone(huecosIniciales)
	conLuis[1].cubiertoPor = luis

	conAna := slices.Clone(huecosIniciales)
	conAna[3].cubiertoPor = ana

	casos := []struct {
		nombre          string
		dia             Dia
		indice          int
		trabajador      *Trabajador
		esperado        error
		huecosEsperados []Hueco
	}{
		{"asignación válida", dia, 1, luis, nil, conLuis},
		{"trabajador ocupado", dia, 1, ana, ErrTrabajadorOcupado, huecosIniciales},
		{"tarea no permitida", dia, 1, eva, ErrTareaNoPermitida, huecosIniciales},
		{"horario incompleto", dia, 1, corto, ErrSinDisponibilidad, huecosIniciales},
		{"ajeno a plantilla", dia, 1, trabajadorDePrueba("Luis", horario, "palés"), ErrTrabajadorAjeno, huecosIniciales},
		{"sin trabajador", dia, 1, nil, ErrTrabajadorAjeno, huecosIniciales},
		{"hueco cubierto", dia, 0, eva, ErrHuecoCubierto, huecosIniciales},
		{"hueco inexistente", dia, 4, luis, ErrHuecoNoExiste, huecosIniciales},
		{"índice negativo", dia, -1, luis, ErrHuecoNoExiste, huecosIniciales},
		{"día sin reparto", Dia{2026, time.November, 25}, 1, luis, ErrDiaSinReparto, huecosIniciales},
		{"horario inválido", dia, 2, luis, ErrHorarioInvalido, huecosIniciales},
		{"tarea consecutiva", dia, 3, ana, nil, conAna},
	}

	for _, caso := range casos {
		t.Run(caso.nombre, func(t *testing.T) {
			reparto := RepartosDeTareas{
				plantilla:    &plantilla,
				huecosPorDia: map[Dia][]Hueco{dia: slices.Clone(huecosIniciales)},
			}

			err := reparto.Asignar(caso.dia, caso.indice, caso.trabajador)

			if !errors.Is(err, caso.esperado) {
				t.Fatalf("esperado %v, obtenido %v", caso.esperado, err)
			}

			obtenidos := reparto.huecosPorDia[dia]

			if !slices.Equal(obtenidos, caso.huecosEsperados) {
				t.Errorf("huecos esperados: %+v; obtenidos: %+v", caso.huecosEsperados, obtenidos)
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
			t.Errorf("hueco %d: candidatos esperados %v, obtenidos %v; error esperado %v, obtenido %v", caso.indice, caso.esperados, candidatos, caso.err, err)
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
		t.Errorf("huecos esperados: %+v; obtenidos: %+v", esperados, reparto.huecosPorDia[dia])
	}
}

func TestAgregarHuecoInvalido(t *testing.T) {
	dia := Dia{2026, time.November, 24}
	horario := tramoDePrueba(10, 0, 12, 0)
	esperados := []Hueco{{tarea: "palés", tramo: horario}}

	casos := []struct {
		nombre string
		dia    Dia
		tramo  TramoHorario
	}{
		{"sin duración", dia, tramoDePrueba(10, 0, 10, 0)},
		{"otro día", Dia{2026, time.November, 25}, horario},
	}

	for _, caso := range casos {
		t.Run(caso.nombre, func(t *testing.T) {
			reparto := RepartosDeTareas{
				huecosPorDia: map[Dia][]Hueco{dia: slices.Clone(esperados)},
			}

			if err := reparto.AgregarHueco(caso.dia, "caja", caso.tramo, false); !errors.Is(err, ErrHorarioInvalido) {
				t.Fatalf("esperado %v, obtenido %v", ErrHorarioInvalido, err)
			}

			if len(reparto.huecosPorDia) != 1 || !slices.Equal(reparto.huecosPorDia[dia], esperados) {
				t.Errorf("el reparto cambió: esperados %v, obtenidos %v", esperados, reparto.huecosPorDia)
			}
		})
	}
}

func TestHU001RepartoDePales(t *testing.T) {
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
			reparto := RepartosDeTareas{
				plantilla: &Plantilla{trabajadores: caso.trabajadores},
				huecosPorDia: map[Dia][]Hueco{
					dia: {
						{tarea: "palés", tramo: horario},
						{tarea: "palés", tramo: horario},
						{tarea: "caja", tramo: horario},
						{tarea: "reposición", tramo: horario, aplazable: true},
					},
				},
			}

			for indice, trabajador := range []*Trabajador{ana, luis} {
				if err := reparto.Asignar(dia, indice, trabajador); err != nil {
					t.Fatal(err)
				}
			}

			candidatos, err := reparto.Candidatos(dia, 2)
			if err != nil || !slices.Equal(candidatos, caso.candidatosCaja) {
				t.Fatalf("candidatos para caja: esperados %v, obtenidos %v; error %v", caso.candidatosCaja, candidatos, err)
			}

			if err := reparto.Asignar(dia, 2, caso.trabajadorCaja); !errors.Is(err, caso.errorCaja) {
				t.Fatalf("esperado %v, obtenido %v", caso.errorCaja, err)
			}

			pendientes, err := reparto.PendientesObligatorios(dia)
			if err != nil || !slices.Equal(pendientes, caso.pendientes) {
				t.Fatalf("pendientes esperados %v, obtenidos %v, error %v", caso.pendientes, pendientes, err)
			}

			if reparto.huecosPorDia[dia][3].cubiertoPor != nil {
				t.Error("la reposición debería seguir pendiente")
			}
		})
	}
}

func TestPendientesSinReparto(t *testing.T) {
	dia := Dia{2026, time.November, 24}

	if _, err := (RepartosDeTareas{}).PendientesObligatorios(dia); !errors.Is(err, ErrDiaSinReparto) {
		t.Errorf("esperado día sin reparto, obtenido %v", err)
	}
}
