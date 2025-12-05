package api

import (
	"bufio"
	"fmt"
	"os/exec"
)

func Pruebas(reader *bufio.Reader) {
	fmt.Println("==== Inicio Pruebas ====")
	fmt.Println("Ejecutando todos los tests de la carpeta tests/...")

	// Ejecutar todos los tests en la carpeta tests
	cmd := exec.Command("go", "test", "./tests/...", "-v")
	output, err := cmd.CombinedOutput()

	fmt.Println(string(output))

	if err != nil {
		fmt.Printf("\n❌ Error al ejecutar los tests: %v\n", err)
		fmt.Println("Algunos tests fallaron. Revisa la salida anterior para más detalles.")
	} else {
		fmt.Println("\n✅ Todos los tests se ejecutaron correctamente")
	}

	fmt.Println("==== Fin Pruebas ====")

}
