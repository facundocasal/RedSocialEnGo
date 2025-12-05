package usuarios

import (
	"red-social-nicho/src/estructuras"
	"time"
)

// Estructura para representar una acción en el historial del usuario
type AccionUsuario struct {
	Tipo        string
	Descripcion string
	TimeStamp   time.Time
}

// HistorialUsuario mantiene un historial de acciones del usuario utilizando una pila.
type HistorialUsuario struct {
	pila *estructuras.Stack
}

// NuevoHistorialUsuario crea y devuelve una nueva instancia de HistorialUsuario.
func NewHistorialUsuario() *HistorialUsuario {
	return &HistorialUsuario{
		pila: estructuras.NewStack(),
	}
}

// RegistrarAccion agrega una nueva acción al historial del usuario.
func (h *HistorialUsuario) RegistrarAccion(tipo, descripcion string) {
	accion := AccionUsuario{
		Tipo:        tipo,
		Descripcion: descripcion,
		TimeStamp:   time.Now(),
	}
	h.pila.Push(accion)
}


