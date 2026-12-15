package turnos

import (
	"fmt"
	"maps"
	"slices"
	"strings"
)

type HuecoNoExisteError struct {
	Dia    Dia
	Indice int
}

func (e HuecoNoExisteError) Error() string {
	return fmt.Sprintf("el %d/%d/%d no tiene el hueco %d", e.Dia.numero, e.Dia.mes, e.Dia.anio, e.Indice)
}

type HuecoCubiertoError struct {
	CubiertoPor string
	Nombre      string
}

func (e HuecoCubiertoError) Error() string {
	return fmt.Sprintf("el hueco ya lo cubre %s (%s)", e.Nombre, e.CubiertoPor)
}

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

type TrabajadorAjenoError struct {
	Telefono string
}

func (e TrabajadorAjenoError) Error() string {
	return fmt.Sprintf("no hay ningún trabajador con teléfono %s en la plantilla", e.Telefono)
}

type TareaNoPermitidaError struct {
	Telefono string
	Nombre   string
	Tarea    Tarea
}

func (e TareaNoPermitidaError) Error() string {
	return fmt.Sprintf("%s (%s) no puede hacer %s", e.Nombre, e.Telefono, e.Tarea)
}

type SinDisponibilidadError struct {
	Telefono string
	Nombre   string
	Tramo    TramoHorario
}

func (e SinDisponibilidadError) Error() string {
	return fmt.Sprintf("%s (%s) no está disponible de %s a %s", e.Nombre, e.Telefono, e.Tramo.inicio.Format("15:04"), e.Tramo.fin.Format("15:04"))
}

type TrabajadorOcupadoError struct {
	Telefono string
	Nombre   string
	Tarea    Tarea
}

func (e TrabajadorOcupadoError) Error() string {
	return fmt.Sprintf("%s (%s) ya está en %s a esa hora", e.Nombre, e.Telefono, e.Tarea)
}

type RepartosDeTareas struct {
	plantilla    map[string]Trabajador
	huecosPorDia map[Dia][]Hueco
}

func (r *RepartosDeTareas) AgregarTrabajador(telefono, nombre string, disponibilidad []TramoHorario, tareas ...Tarea) error {
	if len(telefono) != 9 || strings.Trim(telefono, "0123456789") != "" {
		return TelefonoInvalidoError{Telefono: telefono}
	}

	if _, repetido := r.plantilla[telefono]; repetido {
		return TrabajadorRepetidoError{Telefono: telefono}
	}

	if r.plantilla == nil {
		r.plantilla = make(map[string]Trabajador)
	}

	r.plantilla[telefono] = nuevoTrabajador(nombre, disponibilidad, tareas...)

	return nil
}

func (r *RepartosDeTareas) AgregarHueco(dia Dia, tarea Tarea, tramo TramoHorario, aplazable bool) error {
	if !tramo.valido() || dia != DiaDe(tramo.inicio) {
		return HorarioInvalidoError{Dia: dia, Tramo: tramo}
	}

	if r.huecosPorDia == nil {
		r.huecosPorDia = make(map[Dia][]Hueco)
	}

	r.huecosPorDia[dia] = append(r.huecosPorDia[dia], Hueco{
		tarea:     tarea,
		tramo:     tramo,
		aplazable: aplazable,
	})

	return nil
}

func (r RepartosDeTareas) tareaDurante(telefono string, tramo TramoHorario) (Tarea, bool) {
	for _, huecos := range r.huecosPorDia {
		for _, hueco := range huecos {
			if hueco.ocupaA(telefono, tramo) {
				return hueco.tarea, true
			}
		}
	}

	return "", false
}

func (r RepartosDeTareas) huecoPendiente(dia Dia, indice int) (*Hueco, error) {
	huecos := r.huecosPorDia[dia]

	if indice < 0 || indice >= len(huecos) {
		return nil, HuecoNoExisteError{Dia: dia, Indice: indice}
	}

	hueco := &huecos[indice]

	if hueco.cubiertoPor != "" {
		return nil, HuecoCubiertoError{CubiertoPor: hueco.cubiertoPor, Nombre: r.plantilla[hueco.cubiertoPor].nombre}
	}

	return hueco, nil
}

func (r RepartosDeTareas) comprobarTrabajador(hueco Hueco, telefono string) error {
	trabajador := r.plantilla[telefono]

	if !trabajador.puedeRealizar(hueco.tarea) {
		return TareaNoPermitidaError{Telefono: telefono, Nombre: trabajador.nombre, Tarea: hueco.tarea}
	}

	if !trabajador.disponibleDurante(hueco.tramo) {
		return SinDisponibilidadError{Telefono: telefono, Nombre: trabajador.nombre, Tramo: hueco.tramo}
	}

	if tarea, ocupado := r.tareaDurante(telefono, hueco.tramo); ocupado {
		return TrabajadorOcupadoError{Telefono: telefono, Nombre: trabajador.nombre, Tarea: tarea}
	}

	return nil
}

func (r *RepartosDeTareas) Asignar(dia Dia, indice int, telefono string) error {
	hueco, err := r.huecoPendiente(dia, indice)

	if err != nil {
		return err
	}

	if _, esDeLaPlantilla := r.plantilla[telefono]; !esDeLaPlantilla {
		return TrabajadorAjenoError{Telefono: telefono}
	}

	if err := r.comprobarTrabajador(*hueco, telefono); err != nil {
		return err
	}

	hueco.cubiertoPor = telefono

	return nil
}

func (r RepartosDeTareas) Candidatos(dia Dia, indice int) ([]string, error) {
	hueco, err := r.huecoPendiente(dia, indice)

	if err != nil {
		return nil, err
	}

	var candidatos []string

	for _, telefono := range slices.Sorted(maps.Keys(r.plantilla)) {
		if r.comprobarTrabajador(*hueco, telefono) == nil {
			candidatos = append(candidatos, telefono)
		}
	}

	return candidatos, nil
}

func (r RepartosDeTareas) PendientesObligatorios(dia Dia) []int {
	var pendientes []int

	for indice, hueco := range r.huecosPorDia[dia] {
		if hueco.pendienteObligatorio() {
			pendientes = append(pendientes, indice)
		}
	}

	return pendientes
}
