package recomendaciones

import (
	"red-social-nicho/src/comunidades"
	"red-social-nicho/src/models"
	"red-social-nicho/src/publicaciones"
	"red-social-nicho/src/relaciones"
	"red-social-nicho/src/usuarios"
	"strconv"
)

// GestorEstadisticas maneja las estadísticas de la red social
type GestorRecomendaciones struct {
	gestorRelaciones    *relaciones.GestorRelaciones
	gestorComunidades   *comunidades.GestorComunidades
	gestorUsuarios      *usuarios.UsuarioSistema
	gestorPublicaciones *publicaciones.GestorPublicaciones
}

func NewGestorRecomendaciones(us *usuarios.UsuarioSistema, gr *relaciones.GestorRelaciones, gc *comunidades.GestorComunidades, gp *publicaciones.GestorPublicaciones) *GestorRecomendaciones {
	return &GestorRecomendaciones{
		gestorRelaciones:    gr,
		gestorComunidades:   gc,
		gestorUsuarios:      us,
		gestorPublicaciones: gp,
	}
}

// devuelve un slice que contiene usuarios activos con al menos un interes en comun con el usuario propio
func (g *GestorRecomendaciones) SugerirUsuarios(usuarioID string) []string {
	usuarioID_int, err := strconv.Atoi(usuarioID)
	if err != nil {
		return nil
	}
	//convierte el ID del usuario de string a int

	usuario, err := g.gestorUsuarios.ConsultarUsuario(usuarioID_int)
	if err != nil || usuario == nil || !usuario.Activo {
		return nil
	}
	//verifica la existencia y estado del usuario

	interesesPropios := make(map[string]struct{})
	for _, interes := range usuario.Intereses {
		interesesPropios[interes] = struct{}{}
	}
	sugeridos := []string{}
	//de declara un mapa para la busqueda y se guardan los intereses del usuario propio

	for _, otroID := range g.gestorUsuarios.ListarUsuariosID() {
		if otroID == usuarioID {
			continue
		}
		//se recorren los ids de todos los usuarios y si es igual a la del usuario propio se omite

		otroID_int, err := strconv.Atoi(otroID)
		if err != nil {
			continue
		}
		otro, err := g.gestorUsuarios.ConsultarUsuario(otroID_int)
		if err != nil || otro == nil || !otro.Activo {
			continue
		}
		//convierte el ID del otro usuario a int, verifica su actividad y existencia

		interesComun := false
		for _, otroInteres := range otro.Intereses {
			if _, existe := interesesPropios[otroInteres]; existe {
			//se pregunta si el interes de otros usuarios esta presente en los intereses el usuario propio	
				
				interesComun = true
				break
			}
		}
		//se marca la bandera y si encuentra un interes en comun detiene el bucle

		if interesComun {
			sugeridos = append(sugeridos, otroID)
		}
		//se agrega id del usuario con un interes en comun en el slice
	}
	return sugeridos
	//retorno el slice con todos los ids de otros usuarios 
}

//complejidad O(N^2) dependiendo de N usuarios y sus N intereses

// devuelve los IDS de las comunidades que comparten un interes con el usuario propio
func (g *GestorRecomendaciones) SugerirComunidades(usuarioID string) []string {
	usuarioID_int, err := strconv.Atoi(usuarioID)
	if err != nil {
		return nil
	}
	//convierte el ID del usuario de string a int

	usuario, err := g.gestorUsuarios.ConsultarUsuario(usuarioID_int)
	if err != nil || usuario == nil || !usuario.Activo {
		return nil
	}
	//verifica la existencia y estado del usuario

	intereses := usuario.Intereses
	sugerencias := make(map[string]struct{})
	//se guardan los intereses del usuario y se declara un mapa para evitar duplicados

	for _, comunidad := range g.gestorComunidades.ObtenerTodasLasComunidades() {
		for _, interes := range intereses {
		//se recorren todas las comunidades y los intereses del usuario	

			if comunidad.Tema == interes {
				sugerencias[comunidad.Id] = struct{}{}
				break
			}
		}
	}
	//si el tema de la comunidad es igual al interes del usuario, se sugiere, con que haya una se detiene el bucle

	resultado := make([]string, 0, len(sugerencias))
	for id := range sugerencias {
		resultado = append(resultado, id)
		//se agregan las comunidades en un slice de tipo string
	}
	return resultado
	//retorna el slice
}

//complejidad O(N^2) dependiendo de N comunidades y sus N intereses

func (g *GestorRecomendaciones) SugerirUsuarioEnComun(usuarioID string) []string {
	seguidos := g.gestorRelaciones.ObtenerSeguidos(usuarioID)
	sugeridos := make(map[string]bool)
	//se declaran una lista de usuarios que sigue y un mapa para los sugeridos

	for _, seguido := range seguidos {
		seguidosDelQueSigo := g.gestorRelaciones.ObtenerSeguidos(seguido)
		//se obtienen los seguidores del usuario seguido

		for _, posible := range seguidosDelQueSigo {
			if posible != usuarioID {
				sugeridos[posible] = true
			}
		}
		//agrega seguidos de seguidos como sugerencias
	}
	for _, yaSigo := range seguidos {
		delete(sugeridos, yaSigo)
	}
	//si ya sigo a esos seguidos, se eliminan como sugerencias

	resultado := []string{}
	for id := range sugeridos {
		resultado = append(resultado, id)
	}
	//se agregan los usuarios en un slice de tipo string

	return resultado
	//retorna el slice
}

//complejidad O(N^2) dependiendo de N usuarios seguidos y los N seguidos de esos usuarios

func (g *GestorRecomendaciones) SugerirPublicaciones(usuarioID string) []*models.Publicacion {
	usuarioID_int, err := strconv.Atoi(usuarioID)
	if err != nil {
		return nil
	}
	//convierte el ID del usuario de string a int

	usuario, err := g.gestorUsuarios.ConsultarUsuario(usuarioID_int)
	if err != nil || usuario == nil {
		return nil
	}
	//verifica la existencia y estado del usuario

	publicacionesSugeridas := []*models.Publicacion{}
	vistos := make(map[string]bool)
	//se declaran una lista para guardar sugerencias y mapa para evitar duplicados

	for _, interes := range usuario.Intereses {
		posts := g.gestorPublicaciones.BuscarPorTag(interes)
		//se recorren los intereses del usuario propio y se declara una variable que contiene los tags con algun interes del usuario

		for _, post := range posts {
			if !vistos[post.ID] {
			//se recorren todos esos post y se verifica que ese post no haya sido visto

				publicacionesSugeridas = append(publicacionesSugeridas, post)
				vistos[post.ID] = true
			}
			//se añade a la lista y se marca como vista
		}
	}
	

	return publicacionesSugeridas
	//retorna las publicaciones sugeridas sin repetirse
}

//complejidad O(N) dependiendo linealmente de N intereses y N posts
