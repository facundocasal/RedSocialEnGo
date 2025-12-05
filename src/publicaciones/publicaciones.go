package publicaciones

import (
	"errors"
	"red-social-nicho/src/models"
	"time"
)

type GestorPublicaciones struct {
	publicaciones        map[string]*models.Publicacion 
	indiceTags           map[string][]string            
	publicacionesUsuario map[string][]string            
}

func NewGestorPublicaciones() *GestorPublicaciones {
	return &GestorPublicaciones{
		publicaciones:        make(map[string]*models.Publicacion),
		indiceTags:           make(map[string][]string),
		publicacionesUsuario: make(map[string][]string),
	}
}

// crear publicacion
// Complejidad: O(n) donde n es el número de tags
func (g *GestorPublicaciones) CrearPublicacion(id, usuarioID, contenido string, tags []string) error {

	publicacion := models.NewPublicacion(id, usuarioID, contenido, tags)
	g.publicaciones[id] = publicacion
	// Indexar por tags
	for _, tag := range tags {
		if g.indiceTags[tag] == nil {
			g.indiceTags[tag] = make([]string, 0)
		}
		g.indiceTags[tag] = append(g.indiceTags[tag], id)
	}
	// Indexar por usuario
	if g.publicacionesUsuario[usuarioID] == nil {
		g.publicacionesUsuario[usuarioID] = make([]string, 0)
	}
	g.publicacionesUsuario[usuarioID] = append(g.publicacionesUsuario[usuarioID], id)
	return nil
}

// BuscarPorTag busca publicaciones que contengan un tag específico
// Complejidad: O(n) donde n es el número de publicaciones con ese tag
func (g *GestorPublicaciones) BuscarPorTag(tag string) []*models.Publicacion {
	resultado := make([]*models.Publicacion, 0)
	if ids, existe := g.indiceTags[tag]; existe {
		for _, id := range ids {
			if pub, existe := g.publicaciones[id]; existe {
				resultado = append(resultado, pub)
			}
		}
	}
	return resultado
}

// BuscarPorUsuario busca publicaciones de un usuario específico
// Complejidad: O(n) donde n es el número de publicaciones del usuario
func (g *GestorPublicaciones) BuscarPorUsuario(usuarioID string) []*models.Publicacion {
	resultado := make([]*models.Publicacion, 0)
	if ids, existe := g.publicacionesUsuario[usuarioID]; existe {
		for _, id := range ids {
			if pub, existe := g.publicaciones[id]; existe {
				resultado = append(resultado, pub)
			}
		}
	}
	return resultado
}

// Busca publicaciones en un rango de fechas
// Complejidad: O(n) donde n es el número total de publicaciones
func (g *GestorPublicaciones) BuscarPorRangoTemporal(inicio, fin time.Time) []*models.Publicacion {
	resultado := make([]*models.Publicacion, 0)
	for _, pub := range g.publicaciones {
		if pub.FechaCreacion.After(inicio) && pub.FechaCreacion.Before(fin) {
			resultado = append(resultado, pub)
		}
	}
	return resultado
}

// obtiene una publicación por su ID
// Complejidad: O(1)
func (g *GestorPublicaciones) ObtenerPublicacion(id string) (*models.Publicacion, error) {
	pub, existe := g.publicaciones[id]
	if !existe {
		return nil, errors.New("la publicacion no existe")
	}
	return pub, nil
}

// contar publicaciones de un usuario
// Complejidad: O(1)
func (g *GestorPublicaciones) ContarPublicacionesUsuario(usuarioID string) int {
	if pubs, existe := g.publicacionesUsuario[usuarioID]; existe {
		return len(pubs)
	}
	return 0
}
