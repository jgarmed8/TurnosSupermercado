package turnos

import "testing"

func TestSolapa(t *testing.T) {
	caja := tramoDePrueba(t, 10, 0, 11, 0)

	casos := []struct {
		nombre   string
		otro     TramoHorario
		esperado bool
	}{
		{"palés de 10:30 a 12:00", tramoDePrueba(t, 10, 30, 12, 0), true},
		{"una dentro de la otra", tramoDePrueba(t, 10, 15, 10, 45), true},
		{"una acaba justo cuando empieza la otra", tramoDePrueba(t, 11, 0, 12, 0), false},
	}

	for _, caso := range casos {
		t.Run(caso.nombre, func(t *testing.T) {
			if caja.solapa(caso.otro) != caso.esperado || caso.otro.solapa(caja) != caso.esperado {
				t.Errorf("se esperaba %v en los dos sentidos", caso.esperado)
			}
		})
	}
}
