package models

import "time"

// Usuario de la red social
type Usuario struct {
	Nombre        string
	Apellido      string
	DNI           int // El DNI se usa como ID único
	Email         string
	FechaRegistro time.Time
	Intereses     []string
	Activo        bool
} // La complejidad de espacio es O(1)

// NuevoUsuario crea un nuevo usuario
func NuevoUsuario(nombre, apellido, email string, dni int, intereses []string) *Usuario {
	return &Usuario{
		Nombre:        nombre,
		Apellido:      apellido,
		DNI:           dni,
		Email:         email,
		FechaRegistro: time.Now(),
		Intereses:     intereses,
		Activo:        true,
	}
} // La complejidad de espacio es O(1)
