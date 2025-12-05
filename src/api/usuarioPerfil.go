package api

import (
	"bufio"
	"fmt"
	"red-social-nicho/src/models"
	"red-social-nicho/src/publicaciones"
)

func UsuarioPerfil(
	reader *bufio.Reader,
	usuario *models.Usuario,
	gestorPublicaciones *publicaciones.GestorPublicaciones,
) {

	fmt.Println("=========================================================================")
	fmt.Println("VER MI PERFIL")
	fmt.Println("=========================================================================")
	fmt.Printf(`
	👤 Información Personal:
	Nombre: %v, %v
	Email: %v
	Fecha de registro: %v
	Estado: %v
	\n`, usuario.Apellido, usuario.Nombre, usuario.Email, usuario.FechaRegistro, usuario.Activo)
	fmt.Println(`
	🎯 Intereses:
	`)
	for _, interes := range usuario.Intereses {
		fmt.Printf(`
   		- %v
	\n`, interes)
	}
	fmt.Printf(`
	📊 Estadísticas:
	`)
	// Implementar

	fmt.Println(`📝 Últimas publicaciones:`)
	verMisPublicaciones(usuario, gestorPublicaciones, reader)
}
