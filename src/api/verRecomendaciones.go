package api

import (
	"bufio"
	"fmt"
	"red-social-nicho/src/comunidades"
	"red-social-nicho/src/models"
	"red-social-nicho/src/recomendaciones"
	"red-social-nicho/src/usuarios"
	"strconv"
	"strings"
)

// VerRecomendaciones muestra las sugerencias personalizadas para un usuario
func VerRecomendaciones(reader *bufio.Reader, 
	usuario *models.Usuario, 
	gestor *recomendaciones.GestorRecomendaciones, 
	baseUsuarios *usuarios.UsuarioSistema, 
	gestorComunidades *comunidades.GestorComunidades,) {
	fmt.Println("===================================================================")
	fmt.Println("=== RECOMENDACIONES PERSONALIZADAS ===")
	fmt.Println("===================================================================")
	fmt.Println("🎯 Recomendaciones basadas en tus intereses y actividad:")

	// === USUARIOS RECOMENDADOS ===
	fmt.Println("👥 USUARIOS RECOMENDADOS:")

	usuariosPorInteres := gestor.SugerirUsuarios(fmt.Sprint(usuario.DNI))
	usuariosEnComun := gestor.SugerirUsuarioEnComun(fmt.Sprint(usuario.DNI))
	usuariosMostrados := make(map[string]bool)

	if len(usuariosPorInteres) == 0 && len(usuariosEnComun) == 0 {
		fmt.Println("No se encontraron usuarios recomendados por el momento.")
	} else {
		indice := 1
		for _, id := range append(usuariosPorInteres, usuariosEnComun...) {
			if usuariosMostrados[id] || id == fmt.Sprint(usuario.DNI) {
				continue
			}
			usuariosMostrados[id] = true
			dni, _ := strconv.Atoi(id)
			usuarioEncontrado, _ := baseUsuarios.ConsultarUsuario(dni)
			if usuarioEncontrado == nil {
				continue
			}

			fmt.Printf("%d. %v (%v)\n", indice, usuarioEncontrado.Nombre, usuarioEncontrado.Email)
			fmt.Println("   Intereses compartidos:", strings.Join(usuarioEncontrado.Intereses, ", "))
			indice++
		}
	}

	// === PUBLICACIONES RECOMENDADAS ===
	fmt.Println("📝 PUBLICACIONES RECOMENDADAS:")
	publicaciones := gestor.SugerirPublicaciones(strconv.Itoa(usuario.DNI))
	if len(publicaciones) == 0 {
		fmt.Println("No se encontraron publicaciones recomendadas.")
	} else {
		for i, publicacion := range publicaciones {
			dni, _ := strconv.Atoi(publicacion.UsuarioID)
			usuarioEncontrado, _ := baseUsuarios.ConsultarUsuario(dni)
			fmt.Printf("%d. \"%v\" - Autor: %v %v\n", i+1, publicacion.Contenido, usuarioEncontrado.Nombre , usuarioEncontrado.Apellido)
			fmt.Println("   Tags:", strings.Join(publicacion.Tags, ", "))
			fmt.Printf("   Fecha: %v \n", publicacion.FechaCreacion.Format("2006-01-02 15:04:05"))
		}
	}

	// === COMUNIDADES RECOMENDADAS ===
	fmt.Println("🏘️ COMUNIDADES RECOMENDADAS:")
	comunidades := gestor.SugerirComunidades(fmt.Sprint(usuario.DNI))
	if len(comunidades) == 0 {
		fmt.Println("No se encontraron comunidades recomendadas.")
	} else {
		for i, id := range comunidades {
			comunidad , _ := gestorComunidades.ObtenerComunidad(id)
			if comunidad == nil {
				continue
			}
			fmt.Printf("%d. %v\n", i+1, comunidad.Nombre)
			fmt.Printf("   Miembros actuales: %v\n\n", strings.Join(comunidad.Miembros, ", "))
		}
	}
}
