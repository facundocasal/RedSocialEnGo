package api

import (
	"bufio"
	"fmt"
	"red-social-nicho/src/models"
	"red-social-nicho/src/relaciones"
	"red-social-nicho/src/usuarios"
	"red-social-nicho/src/utils"
	"strings"
)

func GestionRelaciones(reader *bufio.Reader, baseUsuarios *usuarios.UsuarioSistema, usuario *models.Usuario, gestorRelaciones *relaciones.GestorRelaciones) {
	flag := false

	for !flag {
		fmt.Println("=========================================================================")
		fmt.Println("=== GESTIÓN DE RELACIONES ===")
		fmt.Println("=========================================================================")
		fmt.Println("1. Ver usuarios que sigo")
		fmt.Println("2. Ver mis seguidores")
		fmt.Println("3. Ver seguimiento mutuo")
		fmt.Println("4. Seguir usuario")
		fmt.Println("5. Dejar de seguir usuario")
		fmt.Println("6. Volver al menú principal")
	
	fmt.Println("Selecciona una opción:")
	inputUsuario, _ := reader.ReadString('\n')
	inputUsuario = strings.TrimSpace(inputUsuario)
	switch inputUsuario {
	case "1":
		VerRelaciones(usuario, baseUsuarios, "Sigo", reader, gestorRelaciones)
		utils.PrecioneEnter(reader)
	case "2":
		VerRelaciones(usuario, baseUsuarios, "Seguidores", reader, gestorRelaciones)
		utils.PrecioneEnter(reader)
	case "3":
		VerRelaciones(usuario, baseUsuarios, "Seguimiento Mutuo", reader, gestorRelaciones)
		utils.PrecioneEnter(reader)
	case "4":
		VerRelaciones(usuario, baseUsuarios, "seguir", reader, gestorRelaciones)
		utils.PrecioneEnter(reader)
	case "5":
		VerRelaciones(usuario, baseUsuarios, "Dejar de Seguir", reader, gestorRelaciones)
	case "6":
		flag = true
	default:
		fmt.Println("Ingrese una opcion Valida")
	}
}
}
