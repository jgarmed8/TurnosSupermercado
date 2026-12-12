package turnos

type Tarea string

type Hueco struct {
	tarea       Tarea
	tramo       TramoHorario
	aplazable   bool
	cubiertoPor *Trabajador
}

func (h Hueco) ocupaA(trabajador *Trabajador, tramo TramoHorario) bool {
	return h.cubiertoPor == trabajador && h.tramo.solapa(tramo)
}

func (h Hueco) pendienteObligatorio() bool {
	return !h.aplazable && h.cubiertoPor == nil
}
