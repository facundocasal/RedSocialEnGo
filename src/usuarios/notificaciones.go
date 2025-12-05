package usuarios

import (
	"red-social-nicho/src/estructuras"
	"time"
)

type Notificacion struct {
	Tipo      string    // "seguidor", "publicación", "grupo", etc.
	Mensaje   string    // Contenido de la notificación
	TimeStamp time.Time // Momento en que se creó
	Leida     bool      // Si la notificacion fue leida
}

type SistemaNotificaciones struct {
	cola *estructuras.Queue
}

// crea un nuevo sistema de notificaciones
func NewSistemaNotificaciones() *SistemaNotificaciones {
	return &SistemaNotificaciones{
		cola: estructuras.NewQueue(),
	}
}

// agrega una nueva notificacion a la cola
// Complejidad: O(1)
func (s *SistemaNotificaciones) AgregarNotificacion(tipo, mensaje string) int {
	nuevaNotificacion := Notificacion{
		Tipo:      tipo,
		Mensaje:   mensaje,
		TimeStamp: time.Now(),
		Leida:     false,      
	}
	s.cola.Enqueue(nuevaNotificacion)
	return s.cola.Size()
}

