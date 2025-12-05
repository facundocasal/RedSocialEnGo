package api

import (
	"bufio"
	"fmt"
	"red-social-nicho/src/usuarios"
	"red-social-nicho/src/utils"
	"strconv"
	"strings"
)

func RegistrarNuevoUsuario(reader *bufio.Reader, datosUsuarios *usuarios.UsuarioSistema) bool {
	fmt.Println("==== REGISTRAR NUEVO USUARIO ====")
	nombre, okNombre := utils.ValidadorEntradaUsuario(reader, "nombre", 2)
	if !okNombre || nombre == "Salir" {
		return false
	}
	apellido, okApellido := utils.ValidadorEntradaUsuario(reader, "apellido", 2)
	if !okApellido || nombre == "Salir" {
		return false
	}
	email, okEmail := utils.ValidadorEntradaUsuario(reader, "email", 4)
	if !okEmail || email == "Salir" {
		return false
	}
	dniStr, okDNI := utils.ValidadorEntradaUsuario(reader, "dni", 7)
	if !okDNI || dniStr == "Salir" {
		return false
	}
	dni, _ := strconv.Atoi(dniStr)
	intereses := utils.ListaIntereses(reader, "Interes")
	respuesta , _ := datosUsuarios.AgregarUsuario( nombre, apellido, email, dni, intereses)
	if respuesta == nil {
		listaIntereses := strings.Join(intereses, ", ")
		listaIntereses += "."
		fmt.Printf(`✅ Usuario registrado exitosamente! 
		ID: %v
		Nombre: %v
		Apellido: %v
		Email: %v
		Intereses: %v 
		`, dni, nombre, apellido, email, listaIntereses)
		fmt.Println("===============================================================================")
		return true
	}
	fmt.Printf("%v" , respuesta.Error() )
	return false
}
