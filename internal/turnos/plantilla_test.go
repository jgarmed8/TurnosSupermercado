package turnos

import (
	"github.com/stretchr/testify/assert"
	"slices"
	"testing"
)

func TestPlantilla(t *testing.T) {
	ana := &Trabajador{nombre: "Ana"}
	otraAna := &Trabajador{nombre: "Ana"}

	casos := []struct {
		nombre     string
		iniciales  []*Trabajador
		trabajador *Trabajador
		agregado   bool
		esperados  []*Trabajador
	}{
		{"primer trabajador", nil, ana, true, []*Trabajador{ana}},
		{"mismo nombre", []*Trabajador{ana}, otraAna, true, []*Trabajador{ana, otraAna}},
		{"duplicado", []*Trabajador{ana}, ana, false, []*Trabajador{ana}},
		{"sin trabajador", []*Trabajador{ana}, nil, false, []*Trabajador{ana}},
	}

	for _, caso := range casos {
		t.Run(caso.nombre, func(t *testing.T) {
			plantilla := Plantilla{trabajadores: slices.Clone(caso.iniciales)}

			obtenido := plantilla.Agregar(caso.trabajador)
			assert.Equal(t, caso.agregado, obtenido)

			assert.True(t, slices.Equal(plantilla.trabajadores, caso.esperados),
				"trabajadores esperados %v, obtenidos %v", caso.esperados, plantilla.trabajadores)
		})
	}
}

func TestPlantillaContiene(t *testing.T) {
	ana := &Trabajador{nombre: "Ana"}
	otraAna := &Trabajador{nombre: "Ana"}
	plantilla := Plantilla{trabajadores: []*Trabajador{ana, otraAna}}

	casos := []struct {
		nombre     string
		trabajador *Trabajador
		esperado   bool
	}{
		{"primera Ana", ana, true},
		{"otra Ana", otraAna, true},
		{"ajeno a plantilla", &Trabajador{nombre: "Ana"}, false},
		{"sin trabajador", nil, false},
	}

	for _, caso := range casos {
		t.Run(caso.nombre, func(t *testing.T) {
			assert.Equal(t, caso.esperado, plantilla.contiene(caso.trabajador))
		})
	}
}
