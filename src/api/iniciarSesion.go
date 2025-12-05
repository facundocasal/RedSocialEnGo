package api

import (
	"bufio"
	"fmt"
	"red-social-nicho/src/models"
	"red-social-nicho/src/usuarios"
	"red-social-nicho/src/utils"
	"strconv"
	"time"
)

func IniciarSesion(reader *bufio.Reader, datosUsuarios *usuarios.UsuarioSistema) (*models.Usuario, bool) {

	fmt.Printf(`=== INICIAR SESIÓN === `)
	dniStr, okDni := utils.ValidadorEntradaUsuario(reader, "dni", 4)
	if !okDni || dniStr == "Salir" {
		return nil, false
	}
	email, okEmail := utils.ValidadorEntradaUsuario(reader, "email", 4)
	if !okEmail || email == "Salir" {
		return nil, false
	}
	dni, _ := strconv.Atoi(dniStr)
	usuarioEncontrado, _ := datosUsuarios.ConsultarUsuario(dni)
	fmt.Println("Cargando ... ⏰")
	time.Sleep(2 * time.Second)
	if usuarioEncontrado != nil && usuarioEncontrado.Email == email {
		return usuarioEncontrado, true
	}
	fmt.Println("===============================================================================")
	fmt.Printf(` ❌ error de credenciales. `)
	fmt.Println("Volviendo al menu principal .... ⏰")
	fmt.Println("===============================================================================")
	return nil, false
}
