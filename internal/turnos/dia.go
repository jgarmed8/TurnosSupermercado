package turnos

import "time"

type Dia struct {
	anio   int
	mes    time.Month
	numero int
}

func DiaDe(fecha time.Time) Dia {
	anio, mes, numero := fecha.Date()
	return Dia{anio: anio, mes: mes, numero: numero}
}
