package turnos

type Tarea string

type Hueco struct {
	tarea       Tarea
	tramo       TramoHorario
	aplazable   bool
	cubiertoPor string
}

func (h Hueco) ocupaA(telefono string, tramo TramoHorario) bool {
	return h.cubiertoPor == telefono && h.tramo.solapa(tramo)
}

func (h Hueco) pendienteObligatorio() bool {
	return !h.aplazable && h.cubiertoPor == ""
}

type Asignacion struct {
	Tarea    Tarea
	Tramo    TramoHorario
	Telefono string
}
