package tests

import (
	"bufio"
	"github.com/stretchr/testify/assert"
	"red-social-nicho/src/utils"
	"strings"
	"testing"
)

func TestValidadorEntradaUsuario(t *testing.T) {
	tests := []struct {
		name           string
		input          string
		nombreEntrada  string
		caracteresMin  int
		expectedOutput string
		expectedBool   bool
	}{
		{
			name:           "Ingreso correcto de nombre",
			input:          "Facundo\n1\n",
			nombreEntrada:  "nombre",
			caracteresMin:  3,
			expectedOutput: "Facundo",
			expectedBool:   true,
		},
		{
			name:           "Salir al inicio",
			input:          "Salir\n",
			nombreEntrada:  "nombre",
			caracteresMin:  3,
			expectedOutput: "",
			expectedBool:   false,
		},
		{
			name:           "Email valido",
			input:          "facundo@example.com\n1\n",
			nombreEntrada:  "email",
			caracteresMin:  5,
			expectedOutput: "facundo@example.com",
			expectedBool:   true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			reader := bufio.NewReader(strings.NewReader(tt.input))

			result, ok := utils.ValidadorEntradaUsuario(reader, tt.nombreEntrada, tt.caracteresMin)

			assert.Equal(t, tt.expectedOutput, result, "El resultado no coincide")
			assert.Equal(t, tt.expectedBool, ok, "El valor booleano no coincide")
		})
	}
}
