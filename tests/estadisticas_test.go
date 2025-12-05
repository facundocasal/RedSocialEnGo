package tests

import (
	"red-social-nicho/src/comunidades"
	"red-social-nicho/src/estadisticas"
	"red-social-nicho/src/publicaciones"
	"red-social-nicho/src/relaciones"
	"red-social-nicho/src/usuarios"
	"strconv"
	"testing"

	"github.com/stretchr/testify/assert"
)

func setupEstadisticas() (*estadisticas.GestorEstadisticas, *usuarios.UsuarioSistema, *relaciones.GestorRelaciones, *comunidades.GestorComunidades, *publicaciones.GestorPublicaciones) {
	sistemaUsuarios := usuarios.NewUsuarioSistema()
	gestorRelaciones := relaciones.NewGestorRelaciones()
	gestorComunidades := comunidades.NuevoGestorComunidades(sistemaUsuarios)
	gestorPublicaciones := publicaciones.NewGestorPublicaciones()

	gestorEstadisticas := estadisticas.NewGestorEstadisticas(sistemaUsuarios, gestorRelaciones, gestorComunidades, gestorPublicaciones)

	sistemaUsuarios.AgregarUsuario("Juan", "Pérez", "juan@test.com", 11111111, []string{"programación"})
	sistemaUsuarios.AgregarUsuario("María", "González", "maria@test.com", 22222222, []string{"arte"})
	sistemaUsuarios.AgregarUsuario("Pedro", "Sánchez", "pedro@test.com", 33333333, []string{"deportes"})
	sistemaUsuarios.AgregarUsuario("Ana", "Martínez", "ana@test.com", 44444444, []string{"música"})
	sistemaUsuarios.AgregarUsuario("Luis", "Rodríguez", "luis@test.com", 55555555, []string{"cine"})

	return gestorEstadisticas, sistemaUsuarios, gestorRelaciones, gestorComunidades, gestorPublicaciones
}

func TestNewGestorEstadisticas(t *testing.T) {
	sistemaUsuarios := usuarios.NewUsuarioSistema()
	gestorRelaciones := relaciones.NewGestorRelaciones()
	gestorComunidades := comunidades.NuevoGestorComunidades(sistemaUsuarios)
	gestorPublicaciones := publicaciones.NewGestorPublicaciones()

	gestor := estadisticas.NewGestorEstadisticas(sistemaUsuarios, gestorRelaciones, gestorComunidades, gestorPublicaciones)

	assert.NotNil(t, gestor)
}

func TestCantidadPublicacionesPorUsuario(t *testing.T) {
	_, sistemaUsuarios, _, _, gestorPublicaciones := setupEstadisticas()

	gestorPublicaciones.CrearPublicacion("pub1", "11111111", "Mi primera publicación", []string{"programación"})
	gestorPublicaciones.CrearPublicacion("pub2", "11111111", "Mi segunda publicación", []string{"go"})
	gestorPublicaciones.CrearPublicacion("pub3", "22222222", "Publicación de arte", []string{"arte"})

	resultado := estadisticas.CantidadPublicacionesPorUsuario(gestorPublicaciones, sistemaUsuarios)

	assert.Equal(t, 2, resultado["11111111"])
	assert.Equal(t, 1, resultado["22222222"])
	assert.Equal(t, 0, resultado["33333333"])
}

func TestCantidadPublicacionesPorUsuario_SinPublicaciones(t *testing.T) {
	_, sistemaUsuarios, _, _, gestorPublicaciones := setupEstadisticas()

	resultado := estadisticas.CantidadPublicacionesPorUsuario(gestorPublicaciones, sistemaUsuarios)

	for id, cantidad := range resultado {
		assert.Equal(t, 0, cantidad, "usuario %s debería tener 0 publicaciones", id)
	}
}

func TestUsuariosConMasSeguidores(t *testing.T) {
	_, sistemaUsuarios, gestorRelaciones, _, _ := setupEstadisticas()

	gestorRelaciones.Seguir("22222222", "11111111")
	gestorRelaciones.Seguir("33333333", "11111111")
	gestorRelaciones.Seguir("44444444", "11111111")

	gestorRelaciones.Seguir("33333333", "22222222")
	gestorRelaciones.Seguir("44444444", "22222222")

	gestorRelaciones.Seguir("44444444", "33333333")

	resultado := estadisticas.UsuariosConMasSeguidores(gestorRelaciones, sistemaUsuarios)

	assert.NotEmpty(t, resultado)
	assert.Equal(t, "11111111", resultado[0])
	if len(resultado) >= 2 {
		assert.GreaterOrEqual(t,
			len(gestorRelaciones.ObtenerSeguidores(resultado[0])),
			len(gestorRelaciones.ObtenerSeguidores(resultado[1])),
		)
	}
}

func TestUsuariosConMasSeguidores_MenosDeCincoUsuarios(t *testing.T) {
	sistemaUsuarios := usuarios.NewUsuarioSistema()
	gestorRelaciones := relaciones.NewGestorRelaciones()

	sistemaUsuarios.AgregarUsuario("Juan", "Pérez", "juan@test.com", 11111111, []string{"programación"})
	sistemaUsuarios.AgregarUsuario("María", "González", "maria@test.com", 22222222, []string{"arte"})
	sistemaUsuarios.AgregarUsuario("Pedro", "Sánchez", "pedro@test.com", 33333333, []string{"deportes"})

	gestorRelaciones.Seguir("22222222", "11111111")

	resultado := estadisticas.UsuariosConMasSeguidores(gestorRelaciones, sistemaUsuarios)
	assert.LessOrEqual(t, len(resultado), 3)
}

func TestUsuariosConMasSeguidores_SinSeguidores(t *testing.T) {
	_, sistemaUsuarios, gestorRelaciones, _, _ := setupEstadisticas()

	resultado := estadisticas.UsuariosConMasSeguidores(gestorRelaciones, sistemaUsuarios)

	assert.NotEmpty(t, resultado)
}

func TestGruposMasActivos(t *testing.T) {
	gestorEstadisticas, _, _, gestorComunidades, gestorPublicaciones := setupEstadisticas()

	gestorComunidades.CrearGrupo("grupo1", "Programadores", "programación", "11111111")
	gestorComunidades.CrearGrupo("grupo2", "Artistas", "arte", "22222222")

	gestorComunidades.UnirseAGrupo(33333333, "grupo1")
	gestorComunidades.UnirseAGrupo(44444444, "grupo2")

	gestorPublicaciones.CrearPublicacion("pub1", "11111111", "Pub 1", []string{"go"})
	gestorPublicaciones.CrearPublicacion("pub2", "11111111", "Pub 2", []string{"java"})
	gestorPublicaciones.CrearPublicacion("pub3", "11111111", "Pub 3", []string{"python"})
	gestorPublicaciones.CrearPublicacion("pub4", "33333333", "Pub 4", []string{"deportes"})
	gestorPublicaciones.CrearPublicacion("pub5", "33333333", "Pub 5", []string{"futbol"})
	gestorPublicaciones.CrearPublicacion("pub6", "22222222", "Pub 6", []string{"pintura"})
	gestorPublicaciones.CrearPublicacion("pub7", "22222222", "Pub 7", []string{"escultura"})
	gestorPublicaciones.CrearPublicacion("pub8", "44444444", "Pub 8", []string{"música"})

	resultado := gestorEstadisticas.GruposMasActivos()

	assert.Len(t, resultado, 2)
	assert.Equal(t, "grupo1", resultado[0])
	assert.Equal(t, "grupo2", resultado[1])
}

func TestGruposMasActivos_SinPublicaciones(t *testing.T) {
	gestorEstadisticas, _, _, gestorComunidades, _ := setupEstadisticas()

	gestorComunidades.CrearGrupo("grupo1", "Programadores", "programación", "11111111")

	resultado := gestorEstadisticas.GruposMasActivos()

	assert.Len(t, resultado, 1)
	assert.Equal(t, "grupo1", resultado[0])
}

func TestGruposMasActivos_SinGrupos(t *testing.T) {
	gestorEstadisticas, _, _, _, _ := setupEstadisticas()

	resultado := gestorEstadisticas.GruposMasActivos()

	assert.Len(t, resultado, 0)
}

func TestObtenerEstadisticasGenerales(t *testing.T) {
	gestorEstadisticas, _, gestorRelaciones, gestorComunidades, gestorPublicaciones := setupEstadisticas()

	gestorComunidades.CrearGrupo("grupo1", "Programadores", "programación", "11111111")
	gestorComunidades.CrearGrupo("grupo2", "Artistas", "arte", "22222222")

	gestorRelaciones.Seguir("22222222", "11111111")
	gestorRelaciones.Seguir("33333333", "11111111")

	gestorPublicaciones.CrearPublicacion("pub1", "11111111", "Pub 1", []string{"go"})
	gestorPublicaciones.CrearPublicacion("pub2", "22222222", "Pub 2", []string{"arte"})
	gestorPublicaciones.CrearPublicacion("pub3", "33333333", "Pub 3", []string{"deportes"})

	stats := gestorEstadisticas.ObtenerEstadisticasGenerales()

	assert.NotNil(t, stats)
	assert.Equal(t, 5, stats.TotalUsuarios)
	assert.Equal(t, 2, stats.TotalGrupos)
	assert.Equal(t, 3, stats.TotalPublicaciones)
	assert.Equal(t, 2, stats.TotalRelaciones)
}

func TestObtenerEstadisticasGenerales_SistemaVacio(t *testing.T) {
	sistemaUsuarios := usuarios.NewUsuarioSistema()
	gestorRelaciones := relaciones.NewGestorRelaciones()
	gestorComunidades := comunidades.NuevoGestorComunidades(sistemaUsuarios)
	gestorPublicaciones := publicaciones.NewGestorPublicaciones()

	gestorEstadisticas := estadisticas.NewGestorEstadisticas(sistemaUsuarios, gestorRelaciones, gestorComunidades, gestorPublicaciones)

	stats := gestorEstadisticas.ObtenerEstadisticasGenerales()

	assert.NotNil(t, stats)
	assert.Equal(t, 0, stats.TotalUsuarios)
	assert.Equal(t, 0, stats.TotalGrupos)
	assert.Equal(t, 0, stats.TotalPublicaciones)
	assert.Equal(t, 0, stats.TotalRelaciones)
}

func TestObtenerEstadisticasGenerales_RelacionesComplejas(t *testing.T) {
	gestorEstadisticas, _, gestorRelaciones, _, _ := setupEstadisticas()

	gestorRelaciones.Seguir("22222222", "11111111")
	gestorRelaciones.Seguir("33333333", "11111111")
	gestorRelaciones.Seguir("44444444", "11111111")
	gestorRelaciones.Seguir("33333333", "22222222")
	gestorRelaciones.Seguir("44444444", "22222222")

	stats := gestorEstadisticas.ObtenerEstadisticasGenerales()

	assert.Equal(t, 5, stats.TotalRelaciones)
}

func TestObtenerEstadisticasGenerales_MultiplesPublicaciones(t *testing.T) {
	gestorEstadisticas, _, _, _, gestorPublicaciones := setupEstadisticas()

	for i := 1; i <= 10; i++ {
		usuarioID := "11111111"
		if i > 5 {
			usuarioID = "22222222"
		}
		gestorPublicaciones.CrearPublicacion(
			"pub"+strconv.Itoa(i),
			usuarioID,
			"Publicación de prueba",
			[]string{"test"},
		)
	}

	stats := gestorEstadisticas.ObtenerEstadisticasGenerales()

	assert.Equal(t, 10, stats.TotalPublicaciones)
}
