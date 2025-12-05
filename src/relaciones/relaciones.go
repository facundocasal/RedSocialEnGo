package relaciones

import "errors"

// maneja las relaciones de seguimiento entre usuarios
type GestorRelaciones struct {
	seguidores map[string]map[string]bool 
	seguidos   map[string]map[string]bool 
}

func NewGestorRelaciones() *GestorRelaciones {
	return &GestorRelaciones{
		seguidores: make(map[string]map[string]bool),
		seguidos:   make(map[string]map[string]bool),
	}
}

// Seguir crea una relación de seguimiento de origen hacia destino
// Complejidad: O(1)
func (g *GestorRelaciones) Seguir(origenID, destinoID string) error {
	if origenID == destinoID {
		return errors.New("no puedes seguirte a ti mismo")
	}
	if g.seguidos[origenID] != nil && g.seguidos[origenID][destinoID] {
		return errors.New("ya estás siguiendo a este usuario")
	}
	if g.seguidores[destinoID] == nil {
		g.seguidores[destinoID] = make(map[string]bool)
	}
	if g.seguidos[origenID] == nil {
		g.seguidos[origenID] = make(map[string]bool)
	}

	g.seguidores[destinoID][origenID] = true
	g.seguidos[origenID][destinoID] = true

	return nil
}

// DejarDeSeguir elimina una relación de seguimiento
// Complejidad: O(1)
func (g *GestorRelaciones) DejarDeSeguir(origenID, destinoID string) error {
	if origenID == destinoID {
		return errors.New("no podes seguirte a ti mismo")
	}
	if g.seguidores[destinoID] != nil {
		delete(g.seguidores[destinoID], origenID)
	}
	if g.seguidos[origenID] != nil {
		delete(g.seguidos[origenID], destinoID)
	}

	return nil
}

// ObtenerSeguidores obtiene la lista de IDs de los seguidores de un usuario
// Complejidad: O(n) donde n es el número de seguidores
func (g *GestorRelaciones) ObtenerSeguidores(usuarioID string) []string {
	resultado := make([]string, 0)

	if seguidores, existe := g.seguidores[usuarioID]; existe {
		for seguidorID := range seguidores {
			resultado = append(resultado, seguidorID)
		}
	}

	return resultado
}

// ObtenerSeguidos obtiene la lista de IDs de los usuarios seguidos
// Complejidad: O(n) donde n es el número de seguidos
func (g *GestorRelaciones) ObtenerSeguidos(usuarioID string) []string {
	resultado := make([]string, 0)

	if seguidos, existe := g.seguidos[usuarioID]; existe {
		for seguidoID := range seguidos {
			resultado = append(resultado, seguidoID)
		}
	}

	return resultado
}

// obtiene usuarios que siguen a usuarioID y que usuarioID tambien sigue
// Complejidad: O(min(s, f)) donde s es seguidores y f es seguidos
func (g *GestorRelaciones) ObtenerSeguimientoMutuo(usuarioID string) []string {
	resultado := make([]string, 0)

	seguidores := g.seguidores[usuarioID]
	seguidos := g.seguidos[usuarioID]

	if seguidores == nil || seguidos == nil {
		return resultado
	}

	if len(seguidores) < len(seguidos) {
		for seguidorID := range seguidores {
			if seguidos[seguidorID] {
				resultado = append(resultado, seguidorID)
			}
		}
	} else {
		for seguidoID := range seguidos {
			if seguidores[seguidoID] {
				resultado = append(resultado, seguidoID)
			}
		}
	}

	return resultado
}

// SonSeguidoresMutuos verifica si dos usuarios se siguen mutuamente
// Complejidad: O(1)
func (g *GestorRelaciones) SonSeguidoresMutuos(usuario1ID, usuario2ID string) bool {
	if g.seguidos[usuario1ID] == nil || g.seguidos[usuario2ID] == nil {
		return false
	}
	return g.seguidos[usuario1ID][usuario2ID] && g.seguidos[usuario2ID][usuario1ID]
}

// SigueA verifica si un usuario sigue a otro
// Complejidad: O(1)
func (g *GestorRelaciones) SigueA(origenID, destinoID string) bool {
	if g.seguidos[origenID] == nil {
		return false
	}
	return g.seguidos[origenID][destinoID]
}

// CantidadSeguidores devuelve el número de seguidores de un usuario
// Complejidad: O(1)
func (g *GestorRelaciones) CantidadSeguidores(usuarioID string) int {
	if g.seguidores[usuarioID] == nil {
		return 0
	}
	return len(g.seguidores[usuarioID])
}

// CantidadSeguidos devuelve el número de usuarios que sigue un usuario
// Complejidad: O(1)
func (g *GestorRelaciones) CantidadSeguidos(usuarioID string) int {
	if g.seguidos[usuarioID] == nil {
		return 0
	}
	return len(g.seguidos[usuarioID])
}