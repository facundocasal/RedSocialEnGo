package api

import (
	"bufio"
	"fmt"
	"red-social-nicho/src/comunidades"
	"red-social-nicho/src/models"
	"red-social-nicho/src/utils"
	"strings"
)

func GestionComunidades(reader *bufio.Reader, usuario *models.Usuario, gestorComunidades *comunidades.GestorComunidades) {
	flag := false

	for !flag {
		fmt.Println("=========================================================================")
		fmt.Println("=== GESTIÓN DE COMUNIDADES ===")
		fmt.Println("=========================================================================")
		fmt.Println("1. Ver mis comunidades")
		fmt.Println("2. Explorar comunidades")
		fmt.Println("3. Crear nueva comunidad")
		fmt.Println("4. Unirse a comunidad")
		fmt.Println("5. Abandonar comunidad")
		fmt.Println("6. Eliminar comunidad")
		fmt.Println("7. Transferir administración")
		fmt.Println("8. Unir dos comunidades")
		fmt.Println("9. Volver al menú principal")
		fmt.Println("Selecciona una opción:")
		inputUsuario, _ := reader.ReadString('\n')
		inputUsuario = strings.TrimSpace(inputUsuario)
		switch inputUsuario {
		case "1":
			ExplorarComunidades(usuario, "Mis comunidades", reader, gestorComunidades)
			utils.PrecioneEnter(reader)
		case "2":
			ExplorarComunidades(usuario, "Comunidades disponibles", reader, gestorComunidades)
			utils.PrecioneEnter(reader)
		case "3":
			CrearComunidad(reader, usuario, gestorComunidades)
			utils.PrecioneEnter(reader)
		case "4":
			unirseAComunidad(reader, usuario, gestorComunidades)
			utils.PrecioneEnter(reader)
		case "5":
			abandonarComunidad(reader, usuario, gestorComunidades)
			utils.PrecioneEnter(reader)
		case "6":
			eliminarComunidad(reader, usuario, gestorComunidades)
			utils.PrecioneEnter(reader)
		case "7":
			transferirAdministracion(reader, usuario, gestorComunidades)
			utils.PrecioneEnter(reader)
		case "8": 
			unirComunidades(reader, gestorComunidades)
			utils.PrecioneEnter(reader)
		case "9": 
			flag = true
		default:
			fmt.Println("Ingrese una opcion Valida")
		}
	}
}
