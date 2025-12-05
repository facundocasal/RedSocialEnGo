package utils

import (
	"bufio"
	"fmt"
	"net/mail"
	"strconv"
	"strings"
)

func ValidadorEntradaUsuario(reader *bufio.Reader, nombreEntrada string, caracteresValidos int) (string, bool) {
	flagEntrada := true
	for flagEntrada {
		fmt.Printf("Ingrese el %v completo ( debe tener al menos %v caracteres). Ingrese 'Salir' si desea salir:", nombreEntrada, caracteresValidos)
		entradaUsuario, _ := reader.ReadString('\n')
		entradaUsuario = strings.TrimSpace(entradaUsuario)
		if entradaUsuario == "Salir" {
			return "", false
		}
		emailValido := true
		numeroValido := true
		if nombreEntrada == "email" {
			emailValido = ValidarEmail(entradaUsuario)
		}

		if nombreEntrada == "dni" {
			if _, err := strconv.Atoi(entradaUsuario); err != nil {
				numeroValido = false
			}
		}
		for entradaUsuario == "" || len(entradaUsuario) < caracteresValidos || !emailValido || !numeroValido {
			fmt.Printf("No ha ingresado un %v valido ", nombreEntrada)
			fmt.Println("Si desea salir ingrese 'Salir'")
			fmt.Printf("Ingrese un %v completo Valido:", nombreEntrada)
			entradaUsuario, _ = reader.ReadString('\n')
			entradaUsuario = strings.TrimSpace(entradaUsuario)
			numeroValido = true
			if nombreEntrada == "email" {
				emailValido = ValidarEmail(entradaUsuario)
			}
			if nombreEntrada == "dni" {
				if _, err := strconv.Atoi(entradaUsuario); err != nil {
					numeroValido = false
				}
			}
			if entradaUsuario == "Salir" {
				return "", false
			}
		}
		fmt.Printf(`El %v ingresado : %v , es correcto ? 
			1- Si.
			2- No. 
			`, nombreEntrada, entradaUsuario)
		confirmacionUsuario, _ := reader.ReadString('\n')
		confirmacionUsuario = strings.TrimSpace(confirmacionUsuario)
		if confirmacionUsuario == "1" || entradaUsuario == "Salir" {
			flagEntrada = false
			return entradaUsuario, true
		}
	}
	return "", false
}

func ValidarEmail(email string) bool {
	_, err := mail.ParseAddress(email)
	return err == nil
}
