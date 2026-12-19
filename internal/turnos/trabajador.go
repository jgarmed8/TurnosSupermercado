package turnos

import (
	"slices"
	"sort"
)

type Trabajador struct {
	disponibilidad   []TramoHorario
	tareasPermitidas map[Tarea]struct{}
}

func nuevoTrabajador(disponibilidad []TramoHorario, tareas ...Tarea) Trabajador {
	permitidas := make(map[Tarea]struct{}, len(tareas))
	for _, tarea := range tareas {
		permitidas[tarea] = struct{}{}
	}

	return Trabajador{
		disponibilidad:   slices.Clone(disponibilidad),
		tareasPermitidas: permitidas,
	}
}

func (t Trabajador) disponibleDurante(hueco TramoHorario) bool {
	tramos := slices.Clone(t.disponibilidad)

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

func (t Trabajador) puedeRealizar(tarea Tarea) bool {
	_, permitida := t.tareasPermitidas[tarea]
	return permitida
}
