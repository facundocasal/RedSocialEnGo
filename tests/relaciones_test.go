package tests

import (
	"github.com/stretchr/testify/assert"
	"red-social-nicho/src/relaciones"
	"testing"
)

// TestSeguirUsuario prueba la funcionalidad de seguir usuarios
func TestSeguirUsuario(t *testing.T) {
	gestor := relaciones.NewGestorRelaciones()

	// Usuario1 sigue a Usuario2
	err := gestor.Seguir("user1", "user2")
	assert.NoError(t, err, "No debería haber error al seguir usuario")

	// Verificar seguidores de user2
	seguidores := gestor.ObtenerSeguidores("user2")
	assert.Equal(t, 1, len(seguidores), "user2 debería tener exactamente 1 seguidor")
	assert.Equal(t, "user1", seguidores[0], "user1 debería ser el seguidor de user2")

	// Verificar seguidos de user1
	seguidos := gestor.ObtenerSeguidos("user1")
	assert.Equal(t, 1, len(seguidos), "user1 debería seguir exactamente 1 usuario")
	assert.Equal(t, "user2", seguidos[0], "user2 debería estar en la lista de seguidos de user1")
}

// TestSeguimientoMutuo prueba la detección de seguimiento mutuo
func TestSeguimientoMutuo(t *testing.T) {
	gestor := relaciones.NewGestorRelaciones()

	// Establecer seguimiento mutuo
	err1 := gestor.Seguir("user1", "user2")
	assert.NoError(t, err1, "No debería haber error al seguir user2")

	err2 := gestor.Seguir("user2", "user1")
	assert.NoError(t, err2, "No debería haber error al seguir user1")

	// Verificar seguimiento mutuo
	assert.True(t, gestor.SonSeguidoresMutuos("user1", "user2"), "user1 y user2 deberían tener seguimiento mutuo")

	mutuos := gestor.ObtenerSeguimientoMutuo("user1")
	assert.Equal(t, 1, len(mutuos), "user1 debería tener exactamente 1 seguimiento mutuo")
	assert.Equal(t, "user2", mutuos[0], "user2 debería estar en el seguimiento mutuo de user1")
}

// TestSinSeguimiento prueba el comportamiento cuando no hay seguimiento entre usuarios
func TestSinSeguimiento(t *testing.T) {
	gestor := relaciones.NewGestorRelaciones()

	// Verificar que no hay seguimiento mutuo entre usuarios que no se siguen
	assert.False(t, gestor.SonSeguidoresMutuos("user1", "user2"), "user1 y user2 no deberían tener seguimiento mutuo")

	// Verificar que las listas están vacías para usuarios sin relaciones
	seguidores := gestor.ObtenerSeguidores("user1")
	assert.Equal(t, 0, len(seguidores), "user1 no debería tener seguidores")

	seguidos := gestor.ObtenerSeguidos("user1")
	assert.Equal(t, 0, len(seguidos), "user1 no debería seguir a nadie")

	mutuos := gestor.ObtenerSeguimientoMutuo("user1")
	assert.Equal(t, 0, len(mutuos), "user1 no debería tener seguimiento mutuo")
}
