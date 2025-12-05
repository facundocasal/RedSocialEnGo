package estadisticas

import (
	"red-social-nicho/src/comunidades"
	"red-social-nicho/src/publicaciones"
	"red-social-nicho/src/relaciones"
	"red-social-nicho/src/usuarios"
	"sort"
)

// GestorEstadisticas maneja las estadísticas de la red social
type GestorEstadisticas struct {
	gestorUsuarios      *usuarios.UsuarioSistema
	gestorRelaciones    *relaciones.GestorRelaciones
	gestorComunidades   *comunidades.GestorComunidades
	gestorPublicaciones *publicaciones.GestorPublicaciones
}

// NewGestorEstadisticas inicializa un nuevo gestor de estadísticas
// Complejidad: O(1)
func NewGestorEstadisticas(us *usuarios.UsuarioSistema, gr *relaciones.GestorRelaciones, gc *comunidades.GestorComunidades, gp *publicaciones.GestorPublicaciones) *GestorEstadisticas {
	return &GestorEstadisticas{
		gestorUsuarios:      us,
		gestorRelaciones:    gr,
		gestorComunidades:   gc,
		gestorPublicaciones: gp,
	}
}

// Cantidad de publicaciones por usuario retorna un mapa con la cantidad de publicaciones de cada usuario
// Complejidad: O(n)
func CantidadPublicacionesPorUsuario(gp *publicaciones.GestorPublicaciones, us *usuarios.UsuarioSistema) map[string]int {
	resultado := make(map[string]int)
	ids := us.ListarUsuariosID()
	return contarPublicacionesPorUsuario(ids, gp, resultado)
}

// función recursiva auxiliar para contar publicaciones por usuario
// Complejidad: O(n)
func contarPublicacionesPorUsuario(ids []string, gp *publicaciones.GestorPublicaciones, resultado map[string]int) map[string]int {
	if len(ids) == 0 {
		return resultado
	}
	actualID := ids[0]
	publicaciones := gp.ContarPublicacionesUsuario(actualID)
	resultado[actualID] = publicaciones
	return contarPublicacionesPorUsuario(ids[1:], gp, resultado)
}

// UsuariosConMasSeguidores retorna los top 5 usuarios con más seguidores ordenados de mayor a menor
// Complejidad: O(n*log(n))
func UsuariosConMasSeguidores(gr *relaciones.GestorRelaciones, us *usuarios.UsuarioSistema) []string {

	top := 5

	idUsuarios := us.ListarUsuariosID()
	contador := make(map[string]int)

	// Cuento los seguidores de cada usuario
	for _, id := range idUsuarios {
		contador[id] = len(gr.ObtenerSeguidores(id))
	}

	// Ordenar los IDs de mayor a menor
	sort.Slice(idUsuarios, func(i, j int) bool {
		return contador[idUsuarios[i]] > contador[idUsuarios[j]]
	})

	// Ajustar si hay menos de 5 usuarios
	limite := top
	if limite > len(idUsuarios) {
		limite = len(idUsuarios)
	}

	// Devuelvo los primeros 5 (o menos, si hay menos usuarios)
	return idUsuarios[:limite]
}

// GruposMasActivos devuelve la lista de grupos más activos según la cantidad de publicaciones total
// que tengan los usuarios del grupo. Devuelve todos los grupos ordenados por actividad.
// Complejidad: O(n log(n))
func (g *GestorEstadisticas) GruposMasActivos() []string {

	idsGrupos := g.gestorComunidades.ListarGrupos()

	actividad := make(map[string]int)

	// Itero sobre todos los grupos para calcular su actividad total.
	for _, idGrupo := range idsGrupos {

		totalDePublicaciones := 0

		integrantes := g.gestorComunidades.ObtenerMiembros(idGrupo)

		// Sumo las publicaciones de cada miembro.
		for _, integranteID := range integrantes {
			totalDePublicaciones += g.gestorPublicaciones.ContarPublicacionesUsuario(integranteID)
		}

		// Almaceno el total en el mapa.
		actividad[idGrupo] = totalDePublicaciones
	}

	sort.Slice(idsGrupos, func(i, j int) bool {
		// Ordeno de mayor a menor actividad.
		return actividad[idsGrupos[i]] > actividad[idsGrupos[j]]
	})

	// Devuelvo la lista completa de IDs de grupo.
	return idsGrupos
}

// SumaDeMiembros calcula recursivamente la suma de miembros de una lista de comunidades
// Complejidad: O(m) donde m es la cantidad de comunidades en idsComunidades
func (g *GestorEstadisticas) SumaDeMiembros(idsComunidades []string) int {
	if len(idsComunidades) == 0 {
		return 0
	}
	//caso base

	primerID := idsComunidades[0]
	miembros := g.gestorComunidades.ObtenerMiembros(primerID)
	//se guarda el ID del primer grupo y luego se obtienen todos sus miembros

	primerTamaño := len(miembros)
	restoDeTamaños := g.SumaDeMiembros(idsComunidades[1:])
	//se calcula la cant de miembros del grupo actual y luego el paso recursivo
	//se encarga de recorrer el resto del slice

	return primerTamaño + restoDeTamaños
	//se retorna la suma del tamaño del grupo actual mas la suma acumulada del resto
}

// EstadisticasGenerales estructura que contiene las estadísticas generales del sistema
type EstadisticasGenerales struct {
	TotalUsuarios      int
	TotalPublicaciones int
	TotalGrupos        int
	TotalRelaciones    int
	PromedioSeguidores float64
}

// ObtenerEstadisticasGenerales calcula y retorna las estadísticas generales del sistema
// Complejidad: O(n)
func (g *GestorEstadisticas) ObtenerEstadisticasGenerales() *EstadisticasGenerales {

	totalUsuarios := g.gestorUsuarios.CantidadUsuarios()
	totalGrupos := g.gestorComunidades.CantidadDeGrupos()

	// Calcular Total Publicaciones y Total Relaciones
	totalPublicaciones := 0
	totalRelaciones := 0 // Suma de todos los seguidos (o seguidores)

	idsUsuarios := g.gestorUsuarios.ListarUsuariosID()

	for _, id := range idsUsuarios {
		// Publicaciones
		totalPublicaciones += g.gestorPublicaciones.ContarPublicacionesUsuario(id)

		// Relaciones (Solo sumamos los seguidos para evitar contar doble)
		totalRelaciones += g.gestorRelaciones.CantidadSeguidos(id)

	}

	return &EstadisticasGenerales{
		TotalUsuarios:      totalUsuarios,
		TotalPublicaciones: totalPublicaciones,
		TotalGrupos:        totalGrupos,
		TotalRelaciones:    totalRelaciones,
	}
}
