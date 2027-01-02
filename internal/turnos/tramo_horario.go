package turnos

import "time"

type TramoHorario struct {
	inicio time.Time
	fin    time.Time
}

func (t TramoHorario) Inicio() time.Time {
	return t.inicio
}

func (t TramoHorario) Fin() time.Time {
	return t.fin
}

func (t TramoHorario) valido() bool {
	return t.inicio.Before(t.fin)
}

func (t TramoHorario) incluye(instante time.Time) bool {
	return !instante.Before(t.inicio) && instante.Before(t.fin)
}

func (t TramoHorario) solapa(otro TramoHorario) bool {
	return t.inicio.Before(otro.fin) && otro.inicio.Before(t.fin)
}

func NewTramoHorario(inicio, fin time.Time) (TramoHorario, error) {
	tramo := TramoHorario{inicio: inicio, fin: fin}
	if !tramo.valido() {
		return TramoHorario{}, HorarioInvalidoError{Dia: DiaDe(inicio), Tramo: tramo}
	}
	return tramo, nil
}
