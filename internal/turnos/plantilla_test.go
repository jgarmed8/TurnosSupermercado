package turnos

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestPlantilla(t *testing.T) {
	ana := NuevoTrabajador("Ana", nil)
	plantilla := &Plantilla{}

	assert.True(t, plantilla.Agregar(ana), "Ana")
	assert.True(t, plantilla.Agregar(NuevoTrabajador("Ana", nil)), "otra trabajadora que también se llama Ana")
	assert.False(t, plantilla.Agregar(ana), "Ana por segunda vez")
	assert.False(t, plantilla.Agregar(nil), "sin trabajador")
}
