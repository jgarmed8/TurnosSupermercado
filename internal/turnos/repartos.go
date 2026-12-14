package turnos

import "fmt"

type HuecoNoExisteError struct {
	Dia    Dia
	Indice int
}

func (e HuecoNoExisteError) Error() string {
	return fmt.Sprintf("el %d/%d/%d no tiene el hueco %d", e.Dia.numero, e.Dia.mes, e.Dia.anio, e.Indice)
}

type HuecoCubiertoError struct {
	CubiertoPor *Trabajador
}

func (e HuecoCubiertoError) Error() string {
	return fmt.Sprintf("el hueco ya lo cubre %s", e.CubiertoPor.nombre)
}

type HorarioInvalidoError struct {
	Dia   Dia
	Tramo TramoHorario
}

func (e HorarioInvalidoError) Error() string {
	return fmt.Sprintf("el tramo de %s a %s no vale para el %d/%d/%d", e.Tramo.inicio.Format("15:04"), e.Tramo.fin.Format("15:04"), e.Dia.numero, e.Dia.mes, e.Dia.anio)
}

type TrabajadorAjenoError struct {
	Trabajador *Trabajador
}

func (e TrabajadorAjenoError) Error() string {
	return fmt.Sprintf("%s no es de la plantilla", e.Trabajador.nombre)
}

type TareaNoPermitidaError struct {
	Trabajador *Trabajador
	Tarea      Tarea
}

func (e TareaNoPermitidaError) Error() string {
	return fmt.Sprintf("%s no puede hacer %s", e.Trabajador.nombre, e.Tarea)
}

type SinDisponibilidadError struct {
	Trabajador *Trabajador
	Tramo      TramoHorario
}

func (e SinDisponibilidadError) Error() string {
	return fmt.Sprintf("%s no está disponible de %s a %s", e.Trabajador.nombre, e.Tramo.inicio.Format("15:04"), e.Tramo.fin.Format("15:04"))
}

type TrabajadorOcupadoError struct {
	Trabajador *Trabajador
	Tarea      Tarea
}

func (e TrabajadorOcupadoError) Error() string {
	return fmt.Sprintf("%s ya está en %s a esa hora", e.Trabajador.nombre, e.Tarea)
}

type RepartosDeTareas struct {
	plantilla    map[*Trabajador]struct{}
	huecosPorDia map[Dia][]Hueco
}

func NewRepartosDeTareas(trabajadores ...*Trabajador) *RepartosDeTareas {
	plantilla := make(map[*Trabajador]struct{}, len(trabajadores))
	for _, trabajador := range trabajadores {
		if trabajador != nil {
			plantilla[trabajador] = struct{}{}
		}
	}

	return &RepartosDeTareas{plantilla: plantilla}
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

func (r RepartosDeTareas) tareaDurante(trabajador *Trabajador, tramo TramoHorario) (Tarea, bool) {
	for _, huecos := range r.huecosPorDia {
		for _, hueco := range huecos {
			if hueco.ocupaA(trabajador, tramo) {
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

	if hueco.cubiertoPor != nil {
		return nil, HuecoCubiertoError{CubiertoPor: hueco.cubiertoPor}
	}

	return hueco, nil
}

func (r RepartosDeTareas) comprobarTrabajador(hueco Hueco, trabajador *Trabajador) error {
	if !trabajador.puedeRealizar(hueco.tarea) {
		return TareaNoPermitidaError{Trabajador: trabajador, Tarea: hueco.tarea}
	}

	if !trabajador.disponibleDurante(hueco.tramo) {
		return SinDisponibilidadError{Trabajador: trabajador, Tramo: hueco.tramo}
	}

	if tarea, ocupado := r.tareaDurante(trabajador, hueco.tramo); ocupado {
		return TrabajadorOcupadoError{Trabajador: trabajador, Tarea: tarea}
	}

	return nil
}

func (r *RepartosDeTareas) Asignar(dia Dia, indice int, trabajador *Trabajador) error {
	hueco, err := r.huecoPendiente(dia, indice)

	if err != nil {
		return err
	}

	if _, esDeLaPlantilla := r.plantilla[trabajador]; !esDeLaPlantilla {
		return TrabajadorAjenoError{Trabajador: trabajador}
	}

	if err := r.comprobarTrabajador(*hueco, trabajador); err != nil {
		return err
	}

	hueco.cubiertoPor = trabajador

	return nil
}

func (r RepartosDeTareas) Candidatos(dia Dia, indice int) ([]*Trabajador, error) {
	hueco, err := r.huecoPendiente(dia, indice)

	if err != nil {
		return nil, err
	}

	var candidatos []*Trabajador

	for trabajador := range r.plantilla {
		if r.comprobarTrabajador(*hueco, trabajador) == nil {
			candidatos = append(candidatos, trabajador)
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
