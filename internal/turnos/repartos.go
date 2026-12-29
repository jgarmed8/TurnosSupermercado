package turnos

import (
	"fmt"
	"maps"
	"slices"
	"strings"
)

type HorarioInvalidoError struct {
	Dia   Dia
	Tramo TramoHorario
}

func (e HorarioInvalidoError) Error() string {
	return fmt.Sprintf("el tramo de %s a %s no vale para el %d/%d/%d", e.Tramo.inicio.Format("15:04"), e.Tramo.fin.Format("15:04"), e.Dia.numero, e.Dia.mes, e.Dia.anio)
}

type TelefonoInvalidoError struct {
	Telefono string
}

func (e TelefonoInvalidoError) Error() string {
	return fmt.Sprintf("el teléfono %q no tiene 9 cifras", e.Telefono)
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
	plantilla    map[string]Trabajador
	huecosPorDia map[Dia][]Hueco
}

func NewRepartosDeTareas() *RepartosDeTareas {
	return &RepartosDeTareas{
		plantilla:    make(map[string]Trabajador),
		huecosPorDia: make(map[Dia][]Hueco),
	}
}

func (r *RepartosDeTareas) AgregarTrabajador(telefono string, disponibilidad []TramoHorario, tareas ...Tarea) error {
	if len(telefono) != 9 || strings.Trim(telefono, "0123456789") != "" {
		return TelefonoInvalidoError{Telefono: telefono}
	}

	if _, repetido := r.plantilla[telefono]; repetido {
		return TrabajadorRepetidoError{Telefono: telefono}
	}

	r.plantilla[telefono] = nuevoTrabajador(disponibilidad, tareas...)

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

func (r *RepartosDeTareas) Repartir(dia Dia) ([]string, error) {
	huecos := r.huecosPorDia[dia]
	anteriores := slices.Clone(huecos)

	for indice := range huecos {
		huecos[indice].cubiertoPor = ""
	}

	if !r.cubrirObligatoriosDesde(dia, 0) {
		copy(huecos, anteriores)
		return nil, SinSolucionError{Dia: dia}
	}

	r.cubrirAplazables(dia)

	cubiertos := make([]string, len(huecos))

	for indice, hueco := range huecos {
		cubiertos[indice] = hueco.cubiertoPor
	}

	return cubiertos, nil
}

func (r *RepartosDeTareas) cubrirAplazables(dia Dia) {
	huecos := r.huecosPorDia[dia]

	for indice := range huecos {
		if huecos[indice].cubiertoPor == "" {
			if candidatos := r.candidatos(huecos[indice]); len(candidatos) > 0 {
				huecos[indice].cubiertoPor = candidatos[0]
			}
		}
	}
}

func (r *RepartosDeTareas) cubrirObligatoriosDesde(dia Dia, indice int) bool {
	huecos := r.huecosPorDia[dia]

	for indice < len(huecos) && !huecos[indice].pendienteObligatorio() {
		indice++
	}

	if indice == len(huecos) {
		return true
	}

	for _, telefono := range r.candidatos(huecos[indice]) {
		huecos[indice].cubiertoPor = telefono

		if r.cubrirObligatoriosDesde(dia, indice+1) {
			return true
		}
	}

	huecos[indice].cubiertoPor = ""

	return false
}
