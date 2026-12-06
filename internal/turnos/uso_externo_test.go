package turnos_test

import (
	"slices"
	"testing"
	"time"

	"github.com/jgarmed8/TurnosSupermercado/internal/turnos"
	"github.com/stretchr/testify/require"
)

func TestRepartoDesdeOtroPaquete(t *testing.T) {
	inicio := time.Date(2026, time.November, 24, 10, 0, 0, 0, time.UTC)
	tramo, err := turnos.NuevoTramoHorario(inicio, inicio.Add(2*time.Hour))
	require.NoError(t, err)

	ana := turnos.NuevoTrabajador("Ana", []turnos.TramoHorario{tramo}, "caja")
	plantilla := &turnos.Plantilla{}
	require.True(t, plantilla.Agregar(ana))
	reparto := turnos.NuevoRepartosDeTareas(plantilla)
	dia := turnos.DiaDe(inicio)
	require.NoError(t, reparto.AgregarHueco(dia, "caja", tramo, false))

	candidatos, err := reparto.Candidatos(dia, 0)
	require.NoError(t, err)
	require.True(t, slices.Equal(candidatos, []*turnos.Trabajador{ana}),
		"se esperaba a Ana como única candidata, se obtuvo %v", candidatos)
	require.NoError(t, reparto.Asignar(dia, 0, ana))

	pendientes, err := reparto.PendientesObligatorios(dia)
	require.NoError(t, err)
	require.Empty(t, pendientes)
}
