package tests

import (
	"github.com/stretchr/testify/assert"
	"red-social-nicho/src/usuarios"
	"strings"
	"testing"
)

func setupSistema() *usuarios.UsuarioSistema {
	return usuarios.NewUsuarioSistema()
}

func TestAgregarUsuario_Exitoso(t *testing.T) {
	sistema := setupSistema()

	email := strings.TrimSpace("test@test.com")

	err, ok := sistema.AgregarUsuario("Facundo", "Casal", email, 123, []string{"programación", "viajes"})
	assert.NoError(t, err, "No debería haber error al registrar usuario")
	assert.True(t, ok, "El registro debería ser exitoso")
	assert.Equal(t, 1, sistema.CantidadUsuarios(), "Debe haber exactamente 1 usuario registrado")
}

func TestAgregarUsuario_EmailInvalido(t *testing.T) {
	sistema := setupSistema()

	err, ok := sistema.AgregarUsuario("Jennifer", "Coceres", "correo-invalido", 321, []string{"arte"})
	assert.Error(t, err, "Se esperaba error por correo inválido")
	assert.False(t, ok, "No debería registrarse el usuario con email inválido")
}

func TestAgregarUsuario_UsuarioDuplicado(t *testing.T) {
	sistema := setupSistema()

	sistema.AgregarUsuario("Martin", "Cordoba", "martoxenieze@mail.com", 111, []string{"cine"})
	err, ok := sistema.AgregarUsuario("Martin", "Cordoba", "martoxenieze@mail.com", 111, []string{"cine"})

	assert.Error(t, err, "Se esperaba error por usuario duplicado")
	assert.False(t, ok, "No debería registrarse un usuario duplicado")
}

func TestConsultarUsuario(t *testing.T) {
	sistema := setupSistema()
	sistema.AgregarUsuario("Hernan", "Piancatelli", "herno@mail.com", 222, []string{"deportes"})

	u, err := sistema.ConsultarUsuario(222)
	assert.NoError(t, err, "No debería haber error al consultar usuario")
	assert.NotNil(t, u, "El usuario debería existir")
	assert.Equal(t, "Hernan", u.Nombre, "El nombre no coincide")
}

func TestDarDeBajaUsuario(t *testing.T) {
	sistema := setupSistema()
	sistema.AgregarUsuario("Rodrigo", "Castañeda", "rodrigo@mail.com", 333, []string{"música"})

	err := sistema.DarDeBajaUsuario(333)
	assert.NoError(t, err, "No debería haber error al dar de baja")

	u, _ := sistema.ConsultarUsuario(333)
	assert.False(t, u.Activo, "El usuario debería quedar inactivo")
}

func TestListarUsuarioPorInteres(t *testing.T) {
	sistema := setupSistema()
	sistema.AgregarUsuario("Martin", "Cordoba", "cordoba@mail.com", 444, []string{"tecnología"})
	sistema.AgregarUsuario("Hernan", "Piancatelli", "piancatelli@mail.com", 555, []string{"arte"})
	sistema.AgregarUsuario("Facundo", "Casal", "casal@mail.com", 666, []string{"tecnología"})

	result := sistema.ListarUsuarioPorInteres("tecnología")
	assert.Equal(t, 2, len(result), "Se esperaban 2 usuarios con ese interés")
}

func TestBuscarPorNombre(t *testing.T) {
	sistema := setupSistema()
	sistema.AgregarUsuario("Guido", "Rombola", "guido@mail.com", 777, []string{"fútbol"})

	u := sistema.BuscarPorNombre("Guido")
	assert.NotNil(t, u, "El usuario debería existir")
	assert.Equal(t, "Guido", u.Nombre, "El nombre no coincide")
}
