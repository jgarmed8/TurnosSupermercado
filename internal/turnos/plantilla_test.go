package turnos

import (
	"slices"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestPlantilla(t *testing.T) {
	ana := NuevoTrabajador("Ana", nil)
	otraAna := NuevoTrabajador("Ana", nil)
	plantilla := &Plantilla{}

	require.True(t, plantilla.Agregar(ana))
	require.True(t, plantilla.Agregar(otraAna))
	assert.False(t, plantilla.Agregar(ana))
	assert.False(t, plantilla.Agregar(nil))

	assert.True(t, plantilla.contiene(ana))
	assert.True(t, plantilla.contiene(otraAna))
	assert.False(t, plantilla.contiene(NuevoTrabajador("Ana", nil)))
	assert.False(t, plantilla.contiene(nil))

	assert.True(t, slices.Equal(plantilla.trabajadores, []*Trabajador{ana, otraAna}),
		"la plantilla no contiene los trabajadores esperados")
}
