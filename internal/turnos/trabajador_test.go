package turnos

import (
	"testing"
	"time"
)

func TestDisponibilidadCompleta(t *testing.T) {
	hueco := tramoDePrueba(t, 10, 0, 11, 0)
	otroDia, err := NuevoTramoHorario(
		time.Date(2026, 11, 25, 10, 0, 0, 0, time.UTC),
		time.Date(2026, 11, 25, 11, 0, 0, 0, time.UTC),
	)
	if err != nil {
		t.Fatal(err)
	}

	casos := []struct {
		nombre         string
		disponibilidad []TramoHorario
		esperado       bool
	}{
		{"horario exacto", []TramoHorario{hueco}, true},
		{"tramos consecutivos", []TramoHorario{
			tramoDePrueba(t, 10, 0, 10, 30),
			tramoDePrueba(t, 10, 30, 11, 0),
		}, true},
		{"tramos solapados, uno dentro de otro y desordenados", []TramoHorario{
			tramoDePrueba(t, 10, 40, 11, 0),
			tramoDePrueba(t, 10, 0, 10, 45),
			tramoDePrueba(t, 10, 10, 10, 20),
		}, true},
		{"hay un hueco sin disponibilidad", []TramoHorario{
			tramoDePrueba(t, 10, 0, 10, 30),
			tramoDePrueba(t, 10, 45, 11, 0),
		}, false},
		{"solo cubre una parte", []TramoHorario{tramoDePrueba(t, 10, 0, 10, 30)}, false},
		{"disponible otro día", []TramoHorario{otroDia}, false},
	}

	for _, caso := range casos {
		t.Run(caso.nombre, func(t *testing.T) {
			trabajador := NuevoTrabajador("Ana", caso.disponibilidad)
			if obtenido := trabajador.disponibleDurante(hueco); obtenido != caso.esperado {
				t.Errorf("esperado %v, obtenido %v", caso.esperado, obtenido)
			}
		})
	}
}
