package api

import (
	"bufio"
	"fmt"
	"red-social-nicho/src/comunidades"
	"red-social-nicho/src/models"
	"red-social-nicho/src/publicaciones"
	"red-social-nicho/src/recomendaciones"
	"red-social-nicho/src/relaciones"
	"red-social-nicho/src/usuarios"
	"red-social-nicho/src/utils"
	"strings"
)

func UsuarioMenu(usuario *models.Usuario,
	baseUsuarios *usuarios.UsuarioSistema,
	reader *bufio.Reader,
	gestorRelaciones *relaciones.GestorRelaciones,
	gestorComunidades *comunidades.GestorComunidades,
	gestorPublicaciones *publicaciones.GestorPublicaciones,
	gestorRecomendaciones *recomendaciones.GestorRecomendaciones) {
	flag := false
	for !flag {
		fmt.Println("====================================================")
		fmt.Printf("=== MENÚ PRINCIPAL === \n")
		fmt.Println("====================================================")
		fmt.Println("1. Ver mi perfil")
		fmt.Println("2. Gestionar relaciones")
		fmt.Println("3. Gestionar comunidades")
		fmt.Println("4. Gestionar publicaciones")
		fmt.Println("5. Ver recomendaciones")
		fmt.Println("6. Ver mis estadísticas")
		fmt.Println("7. Cerrar sesión")
		fmt.Println("Selecciona una opción:")
		inputUsuario, _ := reader.ReadString('\n')
		inputUsuario = strings.TrimSpace(inputUsuario)
		switch inputUsuario {
		case "1":
			UsuarioPerfil(reader, usuario, gestorPublicaciones)
			utils.PrecioneEnter(reader)
		case "2":
			GestionRelaciones(reader, baseUsuarios, usuario, gestorRelaciones)
			utils.PrecioneEnter(reader)
		case "3":
			GestionComunidades(reader, usuario, gestorComunidades)
			utils.PrecioneEnter(reader)
		case "4":
			GestionPublicaciones(reader, usuario, gestorPublicaciones)
			utils.PrecioneEnter(reader)
		case "5":
			VerRecomendaciones(reader, usuario, gestorRecomendaciones, baseUsuarios, gestorComunidades)
			utils.PrecioneEnter(reader)
		case "6":
			VerMisEstadisticas(reader, usuario, gestorRelaciones, gestorComunidades, gestorPublicaciones)
			utils.PrecioneEnter(reader)
		case "7":
			fmt.Println("Sesión cerrada exitosamente.")
			fmt.Printf("¡Hasta luego, %v %v! \n", usuario.Nombre, usuario.Apellido)
			flag = true
		default:
			fmt.Println("Ingrese una opcion Valida")
		}
	}
}
