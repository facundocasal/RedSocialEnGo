package api

import (
	"bufio"
	"fmt"
	"red-social-nicho/src/comunidades"
	"red-social-nicho/src/models"
	"red-social-nicho/src/utils"
	"strconv"
	"strings"
)

// ExplorarComunidades muestra las comunidades según el tipo de vista
func ExplorarComunidades(
	usuario *models.Usuario,
	tipo string,
	reader *bufio.Reader,
	gestorComunidades *comunidades.GestorComunidades,
) {
	var (
		listaGrupos []string
		titulo      string
	)

	switch tipo {
	case "Mis comunidades":
		listaGrupos = gestorComunidades.GruposDeUsuario(usuario.DNI)
		titulo = "=== MIS COMUNIDADES ==="

	case "Comunidades disponibles":
		todos := gestorComunidades.ListarGrupos()
		mis := gestorComunidades.GruposDeUsuario(usuario.DNI)
		listaGrupos = utils.DiferenciaEntreSlices(todos, mis)
		titulo = "=== COMUNIDADES DISPONIBLES ==="
	}

	fmt.Println()
	fmt.Println("===================================================================")
	fmt.Println(titulo)
	fmt.Println("===================================================================")

	if len(listaGrupos) == 0 {
		fmt.Println("No hay comunidades para mostrar.")
		return
	}

	// Mostrar comunidades
	for i, id := range listaGrupos {
		grupo, err := gestorComunidades.ObtenerComunidad(id)
		if err == nil {
			fmt.Printf("\n%v. 🏷️ %v (%v)\n", i+1, grupo.Nombre, grupo.Tema)
			// Usar el creador del grupo para mostrar el DNI/nombre
			fmt.Printf("👤 Creador: %v\n", gestorComunidades.CreadorDelGrupo(grupo.Id))
			fmt.Printf("👥 Miembros (%d): %v\n", len(grupo.Miembros), strings.Join(grupo.Miembros, ", "))
		}
	}
}

// CrearComunidad permite crear una comunidad desde consola
func CrearComunidad(
	reader *bufio.Reader,
	usuario *models.Usuario,
	gestorComunidades *comunidades.GestorComunidades,
) bool {
	fmt.Println("\n=== CREAR NUEVA COMUNIDAD ===")
	fmt.Print("Ingrese un ID único para la comunidad: ")
	id, _ := reader.ReadString('\n')
	id = strings.TrimSpace(id)

	fmt.Print("Ingrese el nombre del grupo: ")
	nombre, _ := reader.ReadString('\n')
	nombre = strings.TrimSpace(nombre)

	fmt.Print("Ingrese el tema o categoría: ")
	tema, _ := reader.ReadString('\n')
	tema = strings.TrimSpace(tema)

	err := gestorComunidades.CrearGrupo(id, nombre, tema, strconv.Itoa(usuario.DNI))
	if err != nil {
		fmt.Println("❌ Error:", err)
		return false
	}
	fmt.Println("✅ Comunidad creada correctamente!")
	return true
}

// --- Funciones auxiliares ---

func unirseAComunidad(
	reader *bufio.Reader,
	usuario *models.Usuario,
	gestorComunidades *comunidades.GestorComunidades,
) {
	fmt.Print("\nIngrese el ID de la comunidad a la que desea unirse (o 0 para salir): ")
	input, _ := reader.ReadString('\n')
	input = strings.TrimSpace(input)

	if input == "0" {
		fmt.Println("🚪 No te uniste a ninguna comunidad.")
		return
	}

	err := gestorComunidades.UnirseAGrupo(usuario.DNI, input)
	if err != nil {
		fmt.Println("❌ Error:", err)
	} else {
		fmt.Printf("✅ Te uniste a la comunidad '%v'\n", input)
	}
}

func abandonarComunidad(
	reader *bufio.Reader,
	usuario *models.Usuario,
	gestorComunidades *comunidades.GestorComunidades,
) {
	fmt.Print("\nIngrese el ID de la comunidad que desea abandonar (o 0 para salir): ")
	input, _ := reader.ReadString('\n')
	input = strings.TrimSpace(input)

	if input == "0" {
		fmt.Println("🚪 No abandonaste ninguna comunidad.")
		return
	}

	err := gestorComunidades.AbandonarGrupo(usuario.DNI, input)
	if err != nil {
		fmt.Println("❌ Error:", err)
	} else {
		fmt.Printf("🚫 Abandonaste la comunidad '%v'\n", input)
	}
}

func eliminarComunidad(
	reader *bufio.Reader,
	usuario *models.Usuario,
	gestorComunidades *comunidades.GestorComunidades,
) {
	fmt.Println("\n=== ELIMINAR COMUNIDAD ===")
	fmt.Print("Ingrese el ID de la comunidad a eliminar: ")
	idComunidad, _ := reader.ReadString('\n')
	idComunidad = strings.TrimSpace(idComunidad)

	err := gestorComunidades.EliminarComunidad(idComunidad, usuario.DNI)
	if err != nil {
		fmt.Println("❌ Error al intentar eliminar la comunidad:", err)
	} else {
		fmt.Printf("✅ La comunidad '%s' ha sido eliminada correctamente.\n", idComunidad)
	}
}

func transferirAdministracion(
	reader *bufio.Reader,
	usuario *models.Usuario,
	gestorComunidades *comunidades.GestorComunidades,
) {
	fmt.Println("\n=== TRANSFERIR ADMINISTRACIÓN ===")
	fmt.Print("Ingrese el ID de la comunidad: ")
	idComunidad, _ := reader.ReadString('\n')
	idComunidad = strings.TrimSpace(idComunidad)

	fmt.Print("Ingrese el DNI del nuevo administrador: ")
	dniNuevoAdminStr, _ := reader.ReadString('\n')
	dniNuevoAdminStr = strings.TrimSpace(dniNuevoAdminStr)

	dniNuevoAdmin, err := strconv.Atoi(dniNuevoAdminStr)
	if err != nil {
		fmt.Println("❌ Error: El DNI del nuevo administrador debe ser un número válido.")
		return
	}

	err = gestorComunidades.TransferirAdministracion(idComunidad, usuario.DNI, dniNuevoAdmin)
	if err != nil {
		fmt.Println("❌ Error al transferir la administración:", err)
	} else {
		fmt.Printf("✅ La administración de la comunidad '%s' ha sido transferida al DNI %d.\n", idComunidad, dniNuevoAdmin)
	}
}

func unirComunidades(
	reader *bufio.Reader,
	gestorComunidades *comunidades.GestorComunidades,
) {
	fmt.Println("\n=== UNIR DOS COMUNIDADES ===")

	fmt.Print("Ingrese el ID de la PRIMERA comunidad (Grupo 1): ")
	idGrupo1, _ := reader.ReadString('\n')
	idGrupo1 = strings.TrimSpace(idGrupo1)

	fmt.Print("Ingrese el ID de la SEGUNDA comunidad (Grupo 2): ")
	idGrupo2, _ := reader.ReadString('\n')
	idGrupo2 = strings.TrimSpace(idGrupo2)

	if idGrupo1 == idGrupo2 {
		fmt.Println("❌ Error: No puedes unir un grupo consigo mismo.")
		return
	}

	err := gestorComunidades.UnirGrupos(idGrupo1, idGrupo2)

	if err != nil {
		fmt.Println("❌ Error al intentar unir las comunidades:", err)
		if strings.Contains(err.Error(), "temas distintos") {
			fmt.Println("💡 Solo se pueden unir comunidades que compartan el mismo tema.")
		}
	} else {
		fmt.Printf("✅ Las comunidades '%s' y '%s' han sido unidas bajo su tema común.\n", idGrupo1, idGrupo2)
	}
}
