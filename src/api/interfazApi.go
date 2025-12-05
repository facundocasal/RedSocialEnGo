package api

import (
	"bufio"
	"fmt"
	"red-social-nicho/src/comunidades"
	"red-social-nicho/src/estadisticas"
	"red-social-nicho/src/publicaciones"
	"red-social-nicho/src/recomendaciones"
	"red-social-nicho/src/relaciones"
	"red-social-nicho/src/usuarios"
	"red-social-nicho/src/utils"
	"strings"
)

func InterfazApi(reader *bufio.Reader,
	baseUsuarios *usuarios.UsuarioSistema,
	gestorRelaciones *relaciones.GestorRelaciones,
	gestorComunidades *comunidades.GestorComunidades,
	gestorPublicaciones *publicaciones.GestorPublicaciones,
	gestorRecomendaciones *recomendaciones.GestorRecomendaciones,
	gestorEstadisticas *estadisticas.GestorEstadisticas,
) {
	flag := false

	fmt.Println("===============================================================================")
	fmt.Println("MENÚ PRINCIPAL INICIAL")
	fmt.Println("===============================================================================")
	fmt.Println("=== Red Social de Nicho ===")
	fmt.Println("Sistema de gestión de usuarios, comunidades y publicaciones")
	fmt.Println("Bienvenido al sistema. Para comenzar, puedes crear datos de ejemplo o empezar con un sistema vacío.")

	for !flag {
		fmt.Println("=== MENÚ PRINCIPAL ===")
		fmt.Println("1. Registrar nuevo usuario")
		fmt.Println("2. Iniciar sesión")
		fmt.Println("3. Listar usuarios")
		fmt.Println("4. Ver estadísticas generales")
		fmt.Println("5. Crear datos de ejemplo")
		fmt.Println("6. Salir")

		inputUsuario, _ := reader.ReadString('\n')
		inputUsuario = strings.TrimSpace(inputUsuario)
		switch inputUsuario {
		case "1":
			ok := RegistrarNuevoUsuario(reader, baseUsuarios)
			if !ok {
				fmt.Println("No se creo ningun usuario.")
				fmt.Println("===============================================================================")
			}
		case "2":
			usuario, ok := IniciarSesion(reader, baseUsuarios)
			if ok {
				fmt.Printf(`Usuario encontrado! Bienvenido %v %v `, usuario.Nombre, usuario.Apellido)
				fmt.Println("===============================================================================")
				UsuarioMenu(usuario, baseUsuarios, reader, gestorRelaciones, gestorComunidades, gestorPublicaciones, gestorRecomendaciones)
			}
		case "3":
			ListarUsuarios(baseUsuarios.ObtenerUsusarios())
			utils.PrecioneEnter(reader)
		case "4":
			VerEstadisticasGenerales(reader, gestorEstadisticas, gestorComunidades, gestorRelaciones, baseUsuarios)
			utils.PrecioneEnter(reader)
		case "5":
			ok := CreadorDeDatos(baseUsuarios, gestorComunidades, gestorPublicaciones, gestorRelaciones)
			if !ok {
				fmt.Println("Error al crear usuarios de prueba")
			}
		case "6":
			flag = true
		default:
			fmt.Println("Ingrese una opcion Valida")
		}
	}
}
