package api

import (
	"bufio"
	"fmt"
	"red-social-nicho/src/models"
	"red-social-nicho/src/publicaciones"
	"red-social-nicho/src/utils"
	"strings"
)

func GestionPublicaciones(reader *bufio.Reader, usuario *models.Usuario, gestorPublicaciones *publicaciones.GestorPublicaciones) {
	flag := false
	for !flag {
		fmt.Println("=========================================================================")
		fmt.Println("=== GESTIÓN DE PUBLICACIONES ===")
		fmt.Println("=========================================================================")
		fmt.Println("1. Ver mis publicaciones")
		fmt.Println("2. Crear nueva publicación")
		fmt.Println("3. Buscar publicaciones")
		fmt.Println("4. Ver feed personalizado")
		fmt.Println("5. Ver publicaciones por tag")
		fmt.Println("6. Volver al menú principal")
		fmt.Println("=========================================================================")
		fmt.Print("Selecciona una opción: ")

		inputUsuario, _ := reader.ReadString('\n')
		inputUsuario = strings.TrimSpace(inputUsuario)

		switch inputUsuario {
		case "1":
			verMisPublicaciones(usuario, gestorPublicaciones, reader)
			utils.PrecioneEnter(reader)
		case "2":
			crearPublicacion(usuario, gestorPublicaciones, reader)
			utils.PrecioneEnter(reader)
		case "3":
			buscarPublicaciones(usuario, gestorPublicaciones, reader)
			utils.PrecioneEnter(reader)
		case "4":
			verFeedPersonalizado(usuario, gestorPublicaciones, reader)
			utils.PrecioneEnter(reader)
		case "5":
			buscarPorTag(gestorPublicaciones, reader)
			utils.PrecioneEnter(reader)
		case "6":
			flag = true
		default:
			fmt.Println("⚠️ Opción inválida. Intenta nuevamente.")
		}
	}
}
