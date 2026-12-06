package turnos

import (
	"slices"
	"sort"
)

type Trabajador struct {
	nombre           string
	disponibilidad   []TramoHorario
	tareasPermitidas map[Tarea]struct{}
}

func NuevoTrabajador(nombre string, disponibilidad []TramoHorario, tareas ...Tarea) *Trabajador {
	permitidas := make(map[Tarea]struct{}, len(tareas))
	for _, tarea := range tareas {
		permitidas[tarea] = struct{}{}
	}

	return &Trabajador{
		nombre:           nombre,
		disponibilidad:   slices.Clone(disponibilidad),
		tareasPermitidas: permitidas,
	}
}

func (t *Trabajador) disponibleDurante(hueco TramoHorario) bool {
	if t == nil || !hueco.valido() {
		return false
	}

	tramos := append([]TramoHorario(nil), t.disponibilidad...)

	sort.Slice(tramos, func(i, j int) bool {
		return tramos[i].inicio.Before(tramos[j].inicio)
	})

	cubiertoHasta := hueco.inicio

	for _, tramo := range tramos {
		if tramo.inicio.After(cubiertoHasta) {
			break
		}

		if tramo.fin.After(cubiertoHasta) {
			cubiertoHasta = tramo.fin
		}
	}

	return !cubiertoHasta.Before(hueco.fin)
}

func (t *Trabajador) puedeRealizar(tarea Tarea) bool {
	if t == nil {
		return false
	}

	_, permitida := t.tareasPermitidas[tarea]
	return permitida
}
