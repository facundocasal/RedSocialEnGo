package api

import (
	"bufio"
	"fmt"
	"red-social-nicho/src/models"
	"red-social-nicho/src/relaciones"
	"red-social-nicho/src/usuarios"
	"red-social-nicho/src/utils"
	"strconv"
	"strings"
)

func VerRelaciones(usuario *models.Usuario, baseUsuarios *usuarios.UsuarioSistema, tipo string, reader *bufio.Reader, gestorRelaciones *relaciones.GestorRelaciones) {
	var relaciones = []string{}
	activarInput := false
	switch tipo {
	case "Seguidores":
		relaciones = gestorRelaciones.ObtenerSeguidores(strconv.Itoa(usuario.DNI))
		fmt.Println("=== MIS SEGUIDORES ===")
		fmt.Printf("👥 Te siguen %v usuarios: ", len(relaciones))
	case "Seguimiento mutuo":
		relaciones = gestorRelaciones.ObtenerSeguimientoMutuo(strconv.Itoa(usuario.DNI))
		fmt.Println("=== SEGUIMIENTO MUTUO ===")
		fmt.Println("Te sigues mutuamente con :")
	case "seguir":
		listaDniUsuarios := baseUsuarios.ListarUsuariosID()
		seguidos := gestorRelaciones.ObtenerSeguidos(strconv.Itoa(usuario.DNI))
		relaciones = utils.DiferenciaEntreSlices(listaDniUsuarios, seguidos)
		fmt.Println("=== USUARIOS DISPONIBLES PARA SEGUIR ===")
		fmt.Println("Usuarios disponibles para seguir:")
		activarInput = true
	case "Dejar de Seguir":
		relaciones = gestorRelaciones.ObtenerSeguidos(strconv.Itoa(usuario.DNI))
		fmt.Println("=== 🚫 DEJAR DE SEGUIR ===")
		activarInput = true
	default:
		relaciones = gestorRelaciones.ObtenerSeguidos(strconv.Itoa(usuario.DNI))
		fmt.Println("=== USUARIOS QUE SIGO ===")
	}
	if len(relaciones) == 0 {
		fmt.Println("No hay usuarios para mostrar.")
		return
	}
	for indice, usuarioSeguido := range relaciones {
		dni, _ := strconv.Atoi(usuarioSeguido)
		usuario, _ := baseUsuarios.ConsultarUsuario(dni)
		fmt.Printf("%v. ID :%v - \n  %v (%v) \n", indice+1, usuario.DNI, usuario.Nombre, usuario.Email)
		fmt.Printf("Intereses: %v \n", strings.Join(usuario.Intereses, ","))
		fmt.Println("Estado: Activo ")
	}
	if activarInput {
		flag := false
		for !flag {
			fmt.Printf("Ingrese el DNI del usuario que desea %v o 0 para salir: ", tipo)
			inputUsuario, _ := reader.ReadString('\n')
			inputUsuario = strings.TrimSpace(inputUsuario)
			inputUsuarioint, errorInt := strconv.Atoi(inputUsuario)
			for errorInt != nil {
				fmt.Println("Ingrese el Dni valido ")
				inputUsuario, _ = reader.ReadString('\n')
				inputUsuario = strings.TrimSpace(inputUsuario)
				inputUsuarioint, errorInt = strconv.Atoi(inputUsuario)
			}
			if inputUsuarioint == 0 {
				fmt.Println("🚪 No se realizó ninguna acción.")
				flag = true
			} else {
				usuarioEncontrado, _ := baseUsuarios.ConsultarUsuario(inputUsuarioint)
				if usuarioEncontrado == nil {
					fmt.Println("Usuario no encontrado  ")
				} else {
					if tipo == "seguir" {
						gestorRelaciones.Seguir(strconv.Itoa(usuario.DNI), strconv.Itoa(usuarioEncontrado.DNI))
						fmt.Printf("✅ Ahora sigues a %v %v", usuarioEncontrado.Nombre, usuarioEncontrado.Apellido)
						fmt.Println("📧 Se ha enviado una notificación al usuario ")
					} else {
						gestorRelaciones.DejarDeSeguir(strconv.Itoa(usuario.DNI), strconv.Itoa(usuarioEncontrado.DNI))
						fmt.Printf("🚫 Dejaste de seguir a %v %v", usuarioEncontrado.Nombre, usuarioEncontrado.Apellido)
					}
					flag = true
				}

			}
		}
	}

}
