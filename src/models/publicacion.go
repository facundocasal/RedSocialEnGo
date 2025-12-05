package models

import "time"

// Publicacion representa una publicación en la plataforma.
type Publicacion struct {
	ID            string
	UsuarioID     string
	Contenido     string
	Tags          []string
	FechaCreacion time.Time
	MeGusta       int
}

// NuevaPublicacion crea una nueva publicación.
func NewPublicacion(id, usuarioID, contenido string, tags []string) *Publicacion {
	return &Publicacion{
		ID:            id,
		UsuarioID:     usuarioID,
		Contenido:     contenido,
		Tags:          tags,
		FechaCreacion: time.Now(),
		MeGusta:       0,
	}
}
