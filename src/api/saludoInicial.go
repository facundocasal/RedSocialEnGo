package api

import (
	"bufio"
	"fmt"
	"os"
	"red-social-nicho/src/comunidades"
	"red-social-nicho/src/estadisticas"
	"red-social-nicho/src/publicaciones"
	"red-social-nicho/src/recomendaciones"
	"red-social-nicho/src/relaciones"
	"red-social-nicho/src/usuarios"
	"strings"
)

func SaludoInicial() {
	baseUsuarios := usuarios.NewUsuarioSistema()
	gestorRelaciones := relaciones.NewGestorRelaciones()
	gestorComunidades := comunidades.NuevoGestorComunidades(baseUsuarios)
	gestorPublicaciones := publicaciones.NewGestorPublicaciones()
	gestorRecomendaciones := recomendaciones.NewGestorRecomendaciones(
		baseUsuarios,
		gestorRelaciones,
		gestorComunidades,
		gestorPublicaciones)

	gestorEstadisticas := estadisticas.NewGestorEstadisticas(
		baseUsuarios,
		gestorRelaciones,
		gestorComunidades,
		gestorPublicaciones,
	)
	reader := bufio.NewReader(os.Stdin)
	flag := false
	fmt.Println("===============================================================================")
	fmt.Println("INICIO DEL SISTEMA")
	fmt.Println("===============================================================================")
	for !flag {
		fmt.Println("🌐 Red Social de Nicho - Sistema Completo")
		fmt.Println("========================================")
		fmt.Println("1. Ejecutar interfaz CLI interactiva")
		fmt.Println("2. Ejecutar casos de prueba ")
		fmt.Println("3. Salir")
		inputUsuario, _ := reader.ReadString('\n')
		inputUsuario = strings.TrimSpace(inputUsuario)
		switch inputUsuario {
		case "1":
			fmt.Println("Iniciando Interfaz ... ⏰")
			InterfazApi(reader, baseUsuarios, gestorRelaciones, gestorComunidades, gestorPublicaciones, gestorRecomendaciones, gestorEstadisticas)
		case "2":
			fmt.Println("Iniciando Pruebas ... ⏰")
			Pruebas(reader)
		case "3":
			flag = true
		default:
			fmt.Println("Ingrese una opcion Valida")
		}
	}
	fmt.Println(`===============================================================================
SALIR DEL SISTEMA
===============================================================================

¡Gracias por usar Red Social de Nicho!

Desarrollado como Trabajo Práctico de Algoritmos y Programación II
Universidad Nacional de Tres de Febrero

Sistema implementado con:
✅ Estructuras de datos: Lista enlazada, Hash, Union-Find, Heap, Cola, Pila
✅ Algoritmos eficientes con análisis de complejidad
✅ Gestión completa de usuarios, relaciones, comunidades y publicaciones
✅ Sistema de recomendaciones inteligente
✅ Estadísticas y métricas en tiempo real
✅ Interfaz CLI intuitiva y completa

¡Hasta la próxima! 👋

===============================================================================
FIN DE LA EJECUCIÓN
=============================================================================== `)
}
