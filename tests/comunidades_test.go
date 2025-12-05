package tests

import (
	"red-social-nicho/src/comunidades"
	"red-social-nicho/src/usuarios"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func setupComunidades() (*comunidades.GestorComunidades, *usuarios.UsuarioSistema) {
	sistemaUsuarios := usuarios.NewUsuarioSistema()
	gestor := comunidades.NuevoGestorComunidades(sistemaUsuarios)

	sistemaUsuarios.AgregarUsuario("Juan", "Pérez", "juan@test.com", 12345678, []string{"programación"})
	sistemaUsuarios.AgregarUsuario("María", "González", "maria@test.com", 87654321, []string{"arte"})
	sistemaUsuarios.AgregarUsuario("Pedro", "Sánchez", "pedro@test.com", 11223344, []string{"deportes"})

	return gestor, sistemaUsuarios
}

func TestNuevoGestorComunidades(t *testing.T) {
	sistemaUsuarios := usuarios.NewUsuarioSistema()
	gestor := comunidades.NuevoGestorComunidades(sistemaUsuarios)

	require.NotNil(t, gestor)
	assert.Equal(t, 0, gestor.CantidadDeGrupos())
}

func TestCrearGrupo_Exitoso(t *testing.T) {
	gestor, _ := setupComunidades()

	err := gestor.CrearGrupo("grupo1", "Programadores", "programación", "12345678")
	assert.NoError(t, err)
	assert.Equal(t, 1, gestor.CantidadDeGrupos())

	grupo, err := gestor.ObtenerComunidad("grupo1")
	assert.NoError(t, err)
	assert.Equal(t, "Programadores", grupo.Nombre)
	assert.Equal(t, "programación", grupo.Tema)

	miembros := gestor.ObtenerMiembros("grupo1")
	require.Len(t, miembros, 1)
	assert.Equal(t, "12345678", miembros[0])
}

func TestCrearGrupo_IDVacio(t *testing.T) {
	gestor, _ := setupComunidades()

	err := gestor.CrearGrupo("", "Grupo", "tema", "12345678")
	assert.Error(t, err)
}

func TestCrearGrupo_Duplicado(t *testing.T) {
	gestor, _ := setupComunidades()

	gestor.CrearGrupo("grupo1", "Grupo 1", "tema", "12345678")
	err := gestor.CrearGrupo("grupo1", "Grupo 2", "otro tema", "12345678")

	assert.Error(t, err)
	assert.Equal(t, 1, gestor.CantidadDeGrupos())
}

func TestUnirseAGrupo_Exitoso(t *testing.T) {
	gestor, _ := setupComunidades()

	gestor.CrearGrupo("grupo1", "Programadores", "programación", "12345678")
	err := gestor.UnirseAGrupo(87654321, "grupo1")

	assert.NoError(t, err)

	miembros := gestor.ObtenerMiembros("grupo1")
	assert.Len(t, miembros, 2)

	grupos := gestor.GruposDeUsuario(87654321)
	require.Len(t, grupos, 1)
	assert.Equal(t, "grupo1", grupos[0])
}

func TestUnirseAGrupo_GrupoInexistente(t *testing.T) {
	gestor, _ := setupComunidades()

	err := gestor.UnirseAGrupo(12345678, "grupo_inexistente")
	assert.Error(t, err)
}

func TestUnirseAGrupo_UsuarioInexistente(t *testing.T) {
	gestor, _ := setupComunidades()

	gestor.CrearGrupo("grupo1", "Programadores", "programación", "12345678")
	err := gestor.UnirseAGrupo(99999999, "grupo1")

	assert.Error(t, err)
}

func TestAbandonarGrupo_Exitoso(t *testing.T) {
	gestor, _ := setupComunidades()

	gestor.CrearGrupo("grupo1", "Programadores", "programación", "12345678")
	gestor.UnirseAGrupo(87654321, "grupo1")

	err := gestor.AbandonarGrupo(87654321, "grupo1")
	assert.NoError(t, err)

	miembros := gestor.ObtenerMiembros("grupo1")
	assert.Len(t, miembros, 1)

	grupos := gestor.GruposDeUsuario(87654321)
	assert.Len(t, grupos, 0)
}

func TestAbandonarGrupo_CreadorNoPuedeAbandonar(t *testing.T) {
	gestor, _ := setupComunidades()

	gestor.CrearGrupo("grupo1", "Programadores", "programación", "12345678")
	err := gestor.AbandonarGrupo(12345678, "grupo1")

	assert.Error(t, err)
}

func TestEliminarComunidad_Exitoso(t *testing.T) {
	gestor, _ := setupComunidades()

	gestor.CrearGrupo("grupo1", "Programadores", "programación", "12345678")
	gestor.UnirseAGrupo(87654321, "grupo1")
	gestor.UnirseAGrupo(11223344, "grupo1")

	err := gestor.EliminarComunidad("grupo1", 12345678)
	assert.NoError(t, err)

	assert.Equal(t, 0, gestor.CantidadDeGrupos())

	grupos := gestor.GruposDeUsuario(87654321)
	assert.Len(t, grupos, 0)
}

func TestUnirGrupos_Exitoso(t *testing.T) {
	gestor, _ := setupComunidades()

	gestor.CrearGrupo("grupo1", "Programadores Java", "programación", "12345678")
	gestor.CrearGrupo("grupo2", "Programadores Python", "programación", "87654321")

	err := gestor.UnirGrupos("grupo1", "grupo2")
	assert.NoError(t, err)
}

func TestUnirGrupos_TemasDistintos(t *testing.T) {
	gestor, _ := setupComunidades()

	gestor.CrearGrupo("grupo1", "Programadores", "programación", "12345678")
	gestor.CrearGrupo("grupo2", "Artistas", "arte", "87654321")

	err := gestor.UnirGrupos("grupo1", "grupo2")
	assert.Error(t, err)
}

func TestObtenerMiembros(t *testing.T) {
	gestor, _ := setupComunidades()

	gestor.CrearGrupo("grupo1", "Programadores", "programación", "12345678")
	gestor.UnirseAGrupo(87654321, "grupo1")
	gestor.UnirseAGrupo(11223344, "grupo1")

	miembros := gestor.ObtenerMiembros("grupo1")
	assert.Len(t, miembros, 3)
}

func TestObtenerComunidad_Exitoso(t *testing.T) {
	gestor, _ := setupComunidades()

	gestor.CrearGrupo("grupo1", "Programadores", "programación", "12345678")

	grupo, err := gestor.ObtenerComunidad("grupo1")
	require.NoError(t, err)
	require.NotNil(t, grupo)

	assert.Equal(t, "Programadores", grupo.Nombre)
}

func TestGruposDeUsuario(t *testing.T) {
	gestor, _ := setupComunidades()

	gestor.CrearGrupo("grupo1", "Programadores", "programación", "12345678")
	gestor.CrearGrupo("grupo2", "Arte", "arte", "87654321")

	gestor.UnirseAGrupo(11223344, "grupo1")
	gestor.UnirseAGrupo(11223344, "grupo2")

	grupos := gestor.GruposDeUsuario(11223344)
	assert.Len(t, grupos, 2)
}
