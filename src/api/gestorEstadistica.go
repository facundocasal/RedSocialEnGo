package api

import (
	"bufio"
	"fmt"
	"red-social-nicho/src/comunidades"
	"red-social-nicho/src/estadisticas"
	"red-social-nicho/src/models"
	"red-social-nicho/src/publicaciones"
	"red-social-nicho/src/relaciones"
	"red-social-nicho/src/usuarios"
	"strconv"
)

// VerEstadisticasGenerales llama a los métodos del GestorEstadisticas para mostrar los datos.
func VerEstadisticasGenerales(
	reader *bufio.Reader,
	gestorEstadisticas *estadisticas.GestorEstadisticas,
	gestorComunidades *comunidades.GestorComunidades,
	gestorRelaciones *relaciones.GestorRelaciones,
	gestorUsuarios *usuarios.UsuarioSistema,
) {
	fmt.Println("\n===================================================================")
	fmt.Println("=== 📊 ESTADÍSTICAS GENERALES ===")
	fmt.Println("===================================================================")

	// Obtener Estadísticas Generales
	stats := gestorEstadisticas.ObtenerEstadisticasGenerales()

	if stats == nil {
		fmt.Println("❌ Error: No se pudieron obtener las estadísticas.")
		return
	}

	// Cálculo del promedio (se asume que TotalRelaciones es la suma de 'seguidos')
	promedioSeguidores := 0.0
	if stats.TotalUsuarios > 0 {
		promedioSeguidores = float64(stats.TotalRelaciones) / float64(stats.TotalUsuarios)
	}

	fmt.Printf("👥 Total de Usuarios en el Sistema: %d\n", stats.TotalUsuarios)
	fmt.Printf("📝 Total de Publicaciones Creadas: %d\n", stats.TotalPublicaciones)
	fmt.Printf("🏘️ Total de Grupos/Comunidades: %d\n", stats.TotalGrupos)
	fmt.Printf("🔗 Total de Relaciones (Seguidos): %d\n", stats.TotalRelaciones)
	fmt.Printf("📈 Promedio de Seguidos por Usuario: %.2f\n", promedioSeguidores)

	// --- Top 5 Usuarios con Más Seguidores ---
	fmt.Println("\n--- Top 5 Usuarios con Más Seguidores (DNI) ---")
	// La función UsuariosConMasSeguidores está definida FUERA de la estructura GestorEstadisticas,
	// por lo que se accede al paquete estadisticas y se le pasan los gestores necesarios.
	topUsuarios := estadisticas.UsuariosConMasSeguidores(gestorRelaciones, gestorUsuarios)
	if len(topUsuarios) == 0 {
		fmt.Println("No hay usuarios para mostrar.")
	} else {
		for i, dni := range topUsuarios {
			fmt.Printf("%d. DNI: %s\n", i+1, dni)
		}
	}

	// --- Grupos Más Activos ---
	fmt.Println("\n--- Grupos Más Activos (por publicaciones de miembros) ---")
	topGrupos := gestorEstadisticas.GruposMasActivos()
	if len(topGrupos) == 0 {
		fmt.Println("No hay grupos activos para mostrar.")
	} else {
		for i, idGrupo := range topGrupos {
			// Usar ObtenerComunidad del gestor interno para mostrar el nombre
			grupo, err := gestorComunidades.ObtenerComunidad(idGrupo)
			nombre := idGrupo
			if err == nil {
				nombre = grupo.Nombre
			}
			fmt.Printf("%d. %s (ID: %s)\n", i+1, nombre, idGrupo)
		}
	}
}

func VerMisEstadisticas(
	reader *bufio.Reader,
	usuario *models.Usuario,
	gestorRelaciones *relaciones.GestorRelaciones,
	gestorComunidades *comunidades.GestorComunidades,
	gestorPublicaciones *publicaciones.GestorPublicaciones,
) {
	fmt.Println("\n===================================================================")
	fmt.Printf("=== 📈 ESTADÍSTICAS DE %s %s ===\n", usuario.Nombre, usuario.Apellido)
	fmt.Println("===================================================================")

	dniInt := usuario.DNI
	dniStr := strconv.Itoa(dniInt)

	// 1. Cantidad de Publicaciones (Usando gestorPublicaciones)
	cantPublicaciones := gestorPublicaciones.ContarPublicacionesUsuario(dniStr)
	fmt.Printf("📝 Publicaciones realizadas: %d\n", cantPublicaciones)

	// 2. Grupos a los que pertenece (Usando gestorComunidades)
	gruposIDs := gestorComunidades.GruposDeUsuario(dniInt)
	fmt.Printf("🏘️ Grupos a los que pertenece (%d):\n", len(gruposIDs))

	if len(gruposIDs) == 0 {
		fmt.Println("   - No pertenece a ninguna comunidad.")
	} else {
		// Mostrar los nombres de los grupos
		for i, idGrupo := range gruposIDs {
			grupo, err := gestorComunidades.ObtenerComunidad(idGrupo)
			nombre := idGrupo
			if err == nil {
				nombre = grupo.Nombre
			}
			fmt.Printf("   %d. %s (ID: %s)\n", i+1, nombre, idGrupo)
		}
	}

	// 3. Relaciones (Usando gestorRelaciones)
	seguidos := gestorRelaciones.ObtenerSeguidos(dniStr)
	seguidores := gestorRelaciones.ObtenerSeguidores(dniStr)

	fmt.Printf("\n🔗 Relaciones:\n")
	fmt.Printf("   ➡️ Seguidos: %d\n", len(seguidos))
	fmt.Printf("   ⬅️ Seguidores: %d\n", len(seguidores))

	// 4. Administrador de grupos (Usando gestorComunidades)
	gruposAdmin := 0
	for _, idGrupo := range gruposIDs {
		grupo, err := gestorComunidades.ObtenerComunidad(idGrupo)
		if err == nil && grupo.CreadorDelGrupoDNI == dniStr {
			gruposAdmin++
		}
	}
	fmt.Printf("👑 Administra comunidades: %d\n", gruposAdmin)
}
