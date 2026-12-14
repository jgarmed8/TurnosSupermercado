package turnos

import "testing"

func TestPlantilla(t *testing.T) {
	ana := NuevoTrabajador("Ana", nil)
	plantilla := &Plantilla{}

	if !plantilla.Agregar(ana) || !plantilla.Agregar(NuevoTrabajador("Ana", nil)) {
		t.Error("debería agregar a Ana y a otra trabajadora que también se llama Ana")
	}
	if plantilla.Agregar(ana) || plantilla.Agregar(nil) {
		t.Error("no debería agregar a Ana por segunda vez ni un trabajador nulo")
	}
}
