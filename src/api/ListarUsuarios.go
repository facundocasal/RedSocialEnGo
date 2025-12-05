package api

import (
	"fmt"
	"red-social-nicho/src/models"
	"strings"
)


func ListarUsuarios (usuarios  []models.Usuario) {
	for _, usuario := range usuarios {
				fmt.Printf("Nombre: %v %v | Email: %v \n" , usuario.Nombre, usuario.Apellido , usuario.Email)
				fmt.Println("Intereses: " , strings.Join(usuario.Intereses,","))
				fmt.Printf("\n Estado: %v | Fecha de Registro :  %v \n", usuario.Activo , usuario.FechaRegistro)
			}
			fmt.Printf("Total de usuarios:  %v \n" , len(usuarios))
}