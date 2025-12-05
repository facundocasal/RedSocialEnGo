package api

import (
	"fmt"
	"red-social-nicho/src/comunidades"
	"red-social-nicho/src/models"
	"red-social-nicho/src/publicaciones"
	"red-social-nicho/src/relaciones"
	"red-social-nicho/src/usuarios"
	"strings"
	"time"
)

func CreadorDeDatos(datosUsuarios *usuarios.UsuarioSistema,
	gestorComunidades *comunidades.GestorComunidades,
	gestorPublicaciones *publicaciones.GestorPublicaciones,
	gestorRelaciones *relaciones.GestorRelaciones) bool {
	fmt.Println("📊 Creando datos de ejemplo...")

	// =========================================================
	//Crear Usuarios
	usuariosDePrueba := []models.Usuario{
		{Nombre: "Facundo", Apellido: "Estevez", DNI: 40123456, Email: "facu@gmail.com", FechaRegistro: time.Now(), Intereses: []string{"go", "backend", "ayp2"}, Activo: true},
		{Nombre: "Marto", Apellido: "López", DNI: 38987654, Email: "marto@gmail.com", FechaRegistro: time.Now(), Intereses: []string{"fútbol", "música"}, Activo: true},
		{Nombre: "Rodri", Apellido: "Gómez", DNI: 41234567, Email: "rodri@gmail.com", FechaRegistro: time.Now(), Intereses: []string{"cine", "programación"}, Activo: true},
		{Nombre: "Hernan", Apellido: "Pérez", DNI: 39222444, Email: "hernan@gmail.com", FechaRegistro: time.Now(), Intereses: []string{"deportes", "ayp2"}, Activo: true},
		{Nombre: "Jeni", Apellido: "Torres", DNI: 40456789, Email: "jeni@gmail.com", FechaRegistro: time.Now(), Intereses: []string{"lectura", "viajes"}, Activo: true},
		{Nombre: "Lucía", Apellido: "Fernández", DNI: 39555444, Email: "lucia@gmail.com", FechaRegistro: time.Now(), Intereses: []string{"moda", "diseño"}, Activo: true},
		{Nombre: "Ariel", Apellido: "Giménez", DNI: 40111222, Email: "ariel@gmail.com", FechaRegistro: time.Now(), Intereses: []string{"ai", "robotica"}, Activo: true},
		{Nombre: "Clara", Apellido: "Sosa", DNI: 39888777, Email: "clara@gmail.com", FechaRegistro: time.Now(), Intereses: []string{"pintura", "arte"}, Activo: true},
		{Nombre: "Pablo", Apellido: "Ruiz", DNI: 40222333, Email: "pablo@gmail.com", FechaRegistro: time.Now(), Intereses: []string{"go", "data-science"}, Activo: true},
		{Nombre: "Sofia", Apellido: "Martinez", DNI: 40333999, Email: "sofia@gmail.com", FechaRegistro: time.Now(), Intereses: []string{"tecnología", "ux"}, Activo: true},
	}
	usuariosCreados := []models.Usuario{}
	for _, usuario := range usuariosDePrueba {
		errorNuevoUsuario, _ := datosUsuarios.AgregarUsuario(usuario.Nombre, usuario.Apellido, usuario.Email, usuario.DNI, usuario.Intereses)
		if errorNuevoUsuario != nil {
			fmt.Printf("El usuario de prueba  %v %v no pudo ser creado ", usuario.Nombre, usuario.Apellido)
			fmt.Printf("%v", errorNuevoUsuario.Error())
		} else {
			usuariosCreados = append(usuariosCreados, usuario)
		}
	}
	fmt.Println("✅ Usuarios creados:")
	for _, usuario := range usuariosCreados {
		fmt.Printf("- %v (%v) - Intereses: %v", usuario.Nombre, usuario.Email, strings.Join(usuario.Intereses, ", "))
	}

	// =========================================================
	// Crear relaciones

	fmt.Println("🤝 Creando relaciones de seguimientos...")

	// Relaciones simuladas
	_ = gestorRelaciones.Seguir("40123456", "40333999")
	_ = gestorRelaciones.Seguir("40333999", "40123456")
	_ = gestorRelaciones.Seguir("40222333", "38987654")
	_ = gestorRelaciones.Seguir("40456789", "40123456")
	_ = gestorRelaciones.Seguir("41234567", "40333999")
	_ = gestorRelaciones.Seguir("39555444", "40456789")

	fmt.Println("✅ Relaciones creadas entre usuarios.")

	// =========================================================
	//  Crear comunidades
	fmt.Println("🏘️ Creando comunidades...")

	err := gestorComunidades.CrearGrupo("1", "Tech Community", "tecnología", "40123456")
	if err != nil {
		fmt.Println("⚠️ Error creando comunidad Tech Community:", err)
	}
	err = gestorComunidades.CrearGrupo("2", "Design Hub", "diseño", "40333999")
	if err != nil {
		fmt.Println("⚠️ Error creando comunidad Design Hub:", err)
	}

	// Añadir miembros a las comunidades
	_ = gestorComunidades.UnirseAGrupo(38987654, "1")
	_ = gestorComunidades.UnirseAGrupo(40123456, "1")
	_ = gestorComunidades.UnirseAGrupo(41234567, "1")
	_ = gestorComunidades.UnirseAGrupo(40222333, "1")
	_ = gestorComunidades.UnirseAGrupo(40333999, "2")
	_ = gestorComunidades.UnirseAGrupo(39555444, "2")
	_ = gestorComunidades.UnirseAGrupo(40456789, "2")

	fmt.Println("✅ Comunidades creadas y pobladas con miembros.")

	// =========================================================
	// Crear publicaciones

	fmt.Println("📝 Creando publicaciones de ejemplo...")

	publicacionesDePrueba := []struct {
		ID        string
		UsuarioID string
		Contenido string
		Tags      []string
	}{
		{"p1", "40123456", "¡Aprendiendo Go con proyectos reales!", []string{"go", "backend", "ayp2"}},
		{"p2", "40333999", "Diseñar es comunicar, no decorar.", []string{"ux", "diseño"}},
		{"p3", "40222333", "Explorando inteligencia artificial aplicada a datos.", []string{"ai", "data-science"}},
		{"p4", "38987654", "Nueva playlist para programar 🔊", []string{"música", "focus"}},
	}

	for _, pub := range publicacionesDePrueba {
		_ = gestorPublicaciones.CrearPublicacion(pub.ID, pub.UsuarioID, pub.Contenido, pub.Tags)
	}

	fmt.Println("✅ Publicaciones creadas correctamente.")
	fmt.Println("¡Datos de ejemplo creados exitosamente!")
	return true
}
