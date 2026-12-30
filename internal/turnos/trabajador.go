package turnos

import (
	"slices"
	"sort"
)

type datosTrabajador struct {
	disponibilidad   []TramoHorario
	tareasPermitidas map[Tarea]struct{}
}

func newDatosTrabajador(disponibilidad []TramoHorario, tareas ...Tarea) datosTrabajador {
	permitidas := make(map[Tarea]struct{}, len(tareas))
	for _, tarea := range tareas {
		permitidas[tarea] = struct{}{}
	}

	tramos := slices.Clone(disponibilidad)

	sort.Slice(tramos, func(i, j int) bool {
		return tramos[i].inicio.Before(tramos[j].inicio)
	})

	return datosTrabajador{
		disponibilidad:   tramos,
		tareasPermitidas: permitidas,
	}
}

func (t datosTrabajador) disponibleDurante(hueco TramoHorario) bool {
	cubiertoHasta := hueco.inicio

	for _, tramo := range t.disponibilidad {
		if tramo.inicio.After(cubiertoHasta) {
			break
		}

		if tramo.fin.After(cubiertoHasta) {
			cubiertoHasta = tramo.fin
		}
	}

	return !cubiertoHasta.Before(hueco.fin)
}

func (t datosTrabajador) puedeRealizar(tarea Tarea) bool {
	_, permitida := t.tareasPermitidas[tarea]
	return permitida
}
