package turnos

import (
	"fmt"
	"maps"
	"slices"
)

type HorarioInvalidoError struct {
	Dia   Dia
	Tramo TramoHorario
}

func (e HorarioInvalidoError) Error() string {
	return fmt.Sprintf("el tramo de %s a %s no vale para el %d/%d/%d", e.Tramo.inicio.Format("15:04"), e.Tramo.fin.Format("15:04"), e.Dia.numero, e.Dia.mes, e.Dia.anio)
}

type TrabajadorRepetidoError struct {
	Telefono string
}

func (e TrabajadorRepetidoError) Error() string {
	return fmt.Sprintf("ya hay un trabajador con teléfono %s en la plantilla", e.Telefono)
}

type SinSolucionError struct {
	Dia Dia
}

func (e SinSolucionError) Error() string {
	return fmt.Sprintf("con los trabajadores disponibles no se pueden cubrir todas las tareas necesarias del %d/%d/%d", e.Dia.numero, e.Dia.mes, e.Dia.anio)
}

type RepartosDeTareas struct {
	plantilla    map[string]datosTrabajador
	huecosPorDia map[Dia][]Hueco
}

func NewRepartosDeTareas() *RepartosDeTareas {
	return &RepartosDeTareas{
		plantilla:    make(map[string]datosTrabajador),
		huecosPorDia: make(map[Dia][]Hueco),
	}
}

func (r *RepartosDeTareas) AgregarTrabajador(telefono string, disponibilidad []TramoHorario, tareas ...Tarea) error {
	if _, repetido := r.plantilla[telefono]; repetido {
		return TrabajadorRepetidoError{Telefono: telefono}
	}

	r.plantilla[telefono] = newDatosTrabajador(disponibilidad, tareas...)

	return nil
}

func (r *RepartosDeTareas) AgregarHueco(dia Dia, tarea Tarea, tramo TramoHorario, aplazable bool) error {
	if !tramo.valido() || dia != DiaDe(tramo.inicio) {
		return HorarioInvalidoError{Dia: dia, Tramo: tramo}
	}

	r.huecosPorDia[dia] = append(r.huecosPorDia[dia], Hueco{
		tarea:     tarea,
		tramo:     tramo,
		aplazable: aplazable,
	})

	return nil
}

func (r RepartosDeTareas) ocupadoDurante(telefono string, tramo TramoHorario) bool {
	for _, huecos := range r.huecosPorDia {
		for _, hueco := range huecos {
			if hueco.ocupaA(telefono, tramo) {
				return true
			}
		}
	}

	return false
}

func (r RepartosDeTareas) candidatos(hueco Hueco) []string {
	var candidatos []string

	for _, telefono := range slices.Sorted(maps.Keys(r.plantilla)) {
		trabajador := r.plantilla[telefono]

		if trabajador.puedeRealizar(hueco.tarea) && trabajador.disponibleDurante(hueco.tramo) && !r.ocupadoDurante(telefono, hueco.tramo) {
			candidatos = append(candidatos, telefono)
		}
	}

	return candidatos
}

func (r *RepartosDeTareas) Repartir(dia Dia) ([]Asignacion, error) {
	huecos := r.huecosPorDia[dia]
	anteriores := slices.Clone(huecos)
	necesarios := make([]bool, len(huecos))

	for indice, hueco := range huecos {
		necesarios[indice] = !hueco.aplazable
	}

	if r.faltaGente(dia, necesarios) || !r.cubrir(dia, necesarios) {
		copy(huecos, anteriores)
		return nil, SinSolucionError{Dia: dia}
	}

	r.cubrirAplazables(dia, necesarios)

	asignaciones := make([]Asignacion, len(huecos))

	for indice, hueco := range huecos {
		asignaciones[indice] = Asignacion{Tarea: hueco.tarea, Tramo: hueco.tramo, Telefono: hueco.cubiertoPor}
	}

	return asignaciones, nil
}

func (r *RepartosDeTareas) cubrirAplazables(dia Dia, necesarios []bool) {
	huecos := r.huecosPorDia[dia]

	for indice := range huecos {
		if necesarios[indice] {
			continue
		}

		cubiertos := slices.Clone(huecos)
		necesarios[indice] = true

		if r.faltaGente(dia, necesarios) || !r.cubrir(dia, necesarios) {
			necesarios[indice] = false
			copy(huecos, cubiertos)
		}
	}
}

func (r RepartosDeTareas) faltaGente(dia Dia, necesarios []bool) bool {
	huecos := r.huecosPorDia[dia]

	for indice, hueco := range huecos {
		if !necesarios[indice] {
			continue
		}

		quienCubre := make(map[string]int)

		for indiceOtro, otro := range huecos {
			if !necesarios[indiceOtro] || !otro.tramo.incluye(hueco.tramo.inicio) {
				continue
			}

			if !r.alguienPara(huecos, indiceOtro, quienCubre, make(map[string]bool)) {
				return true
			}
		}
	}

	return false
}

func (r RepartosDeTareas) alguienPara(huecos []Hueco, indice int, quienCubre map[string]int, probados map[string]bool) bool {
	for telefono, trabajador := range r.plantilla {
		if probados[telefono] || !trabajador.puedeRealizar(huecos[indice].tarea) || !trabajador.disponibleDurante(huecos[indice].tramo) {
			continue
		}

		probados[telefono] = true
		anterior, ocupado := quienCubre[telefono]

		if !ocupado || r.alguienPara(huecos, anterior, quienCubre, probados) {
			quienCubre[telefono] = indice
			return true
		}
	}

	return false
}

func (r *RepartosDeTareas) cubrir(dia Dia, necesarios []bool) bool {
	huecos := r.huecosPorDia[dia]

	for indice := range huecos {
		huecos[indice].cubiertoPor = ""
	}

	return r.cubrirDesde(dia, necesarios)
}

func (r *RepartosDeTareas) cubrirDesde(dia Dia, necesarios []bool) bool {
	huecos := r.huecosPorDia[dia]
	elegido, opciones := -1, []string(nil)

	for indice, hueco := range huecos {
		if !necesarios[indice] || hueco.cubiertoPor != "" {
			continue
		}

		if candidatos := r.candidatos(hueco); elegido == -1 || len(candidatos) < len(opciones) {
			elegido, opciones = indice, candidatos
		}
	}

	if elegido == -1 {
		return true
	}

	for _, telefono := range opciones {
		huecos[elegido].cubiertoPor = telefono

		if r.cubrirDesde(dia, necesarios) {
			return true
		}
	}

	huecos[elegido].cubiertoPor = ""

	return false
}
