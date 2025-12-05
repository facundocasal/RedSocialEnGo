package utils

import (
	"bufio"
	"fmt"
	"strings"
)

func ListaIntereses(reader *bufio.Reader, tipoDeLista string) []string {
	flagInteres := true
	listaIntereses := []string{}
	for flagInteres {
		fmt.Printf(`Desea agregar un %v ? 
				1- Si.
				2- No , salir.`, tipoDeLista)
		entradaUsuario, _ := reader.ReadString('\n')
		entradaUsuario = strings.TrimSpace(entradaUsuario)
		switch entradaUsuario {
		case "1":
			interes, okInteres := ValidadorEntradaUsuario(reader, tipoDeLista, 1)
			if !okInteres || interes == "Salir" {
				return listaIntereses
			}
			listaIntereses = append(listaIntereses, interes)
		case "2":
			fmt.Println("Saliendo")
			flagInteres = false
			return listaIntereses
		default:
			fmt.Println("Ingrese una opcion Valida")
		}
	}
	return listaIntereses
}

func PrecioneEnter(reader *bufio.Reader) {
	fmt.Println("Presiona Enter para continuar... ")
	_, _ = reader.ReadString('\n')
}

func DiferenciaEntreSlices(slice1 []string, slice2 []string) []string {
	respuesta := []string{}
	mapaAux := make(map[string]bool)
	for _, elemento := range slice2 {
		mapaAux[elemento] = true
	}
	for _, elemento := range slice1 {
		if !mapaAux[elemento] {
			respuesta = append(respuesta, elemento)
		}
	}
	return respuesta
}
