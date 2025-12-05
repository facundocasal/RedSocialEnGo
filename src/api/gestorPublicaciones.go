package api

import (
	"bufio"
	"fmt"
	"red-social-nicho/src/models"
	"red-social-nicho/src/publicaciones"
	"strconv"
	"strings"
	"time"
)

func verMisPublicaciones(usuario *models.Usuario, gestor *publicaciones.GestorPublicaciones, reader *bufio.Reader) {
	fmt.Println("=== MIS PUBLICACIONES ===")

	publicacionesUsuario := gestor.BuscarPorUsuario(strconv.Itoa(usuario.DNI))
	if len(publicacionesUsuario) == 0 {
		fmt.Println("Aún no tienes publicaciones.")
		reader.ReadString('\n')
		return
	}

	for i, pub := range publicacionesUsuario {
		fmt.Printf("%d. \"%s\"\n", i+1, pub.Contenido)
		fmt.Printf("   Tags: %s\n", strings.Join(pub.Tags, ", "))
		fmt.Printf("   Fecha: %v\n\n", pub.FechaCreacion.Format("2006-01-02 15:04:05"))
	}
}

func crearPublicacion(usuario *models.Usuario, gestor *publicaciones.GestorPublicaciones, reader *bufio.Reader) {
	fmt.Println("=== CREAR NUEVA PUBLICACIÓN ===")

	fmt.Print("Ingrese el contenido de la publicación:\n> ")
	contenido, _ := reader.ReadString('\n')
	contenido = strings.TrimSpace(contenido)

	fmt.Print("Ingrese los tags (separados por comas): ")
	tagsInput, _ := reader.ReadString('\n')

	tagsCrudos := strings.Split(strings.TrimSpace(tagsInput), ",")

	tags := make([]string, 0, len(tagsCrudos))

	// 3. Iterar sobre cada tag crudo y limpiar los espacios.
	for _, tag := range tagsCrudos {
		tagLimpio := strings.TrimSpace(tag)
		if tagLimpio != "" {
			tags = append(tags, tagLimpio)
		}
	}

	id := strconv.FormatInt(time.Now().UnixNano(), 10)
	err := gestor.CrearPublicacion(id, strconv.Itoa(usuario.DNI), contenido, tags)
	if err != nil {
		fmt.Println("❌ Error al crear la publicación:", err)
		return
	}

	fmt.Println("✅ Publicación creada exitosamente!")
	fmt.Printf("   ID: %s\n", id)
	fmt.Printf("   Contenido: \"%s\"\n", contenido)
	fmt.Printf("   Tags: %s\n", strings.Join(tags, ", "))
	fmt.Printf("   Fecha: %s\n", time.Now().Format("2006-01-02 15:04:05"))
	fmt.Println("\n🔍 La publicación será indexada para búsquedas por contenido y tags.")
}

func buscarPublicaciones(usuario *models.Usuario, gestor *publicaciones.GestorPublicaciones, reader *bufio.Reader) {
	fmt.Println("=== BUSCAR PUBLICACIONES ===")
	fmt.Print("Ingrese una palabra clave o texto a buscar: ")
	query, _ := reader.ReadString('\n')
	query = strings.TrimSpace(strings.ToLower(query))

	resultados := []*models.Publicacion{}
	for _, pub := range gestor.BuscarPorRangoTemporal(time.Unix(0, 0), time.Now()) {
		if strings.Contains(strings.ToLower(pub.Contenido), query) {
			resultados = append(resultados, pub)
		}
	}

	if len(resultados) == 0 {
		fmt.Println("No se encontraron publicaciones que coincidan.")
	} else {
		fmt.Printf("📝 Se encontraron %d publicaciones:\n\n", len(resultados))
		for i, pub := range resultados {
			fmt.Printf("%d. [%v] - \"%s\"\n", i+1, pub.UsuarioID, pub.Contenido)
			fmt.Printf("   Tags: %s\n", strings.Join(pub.Tags, ", "))
			fmt.Printf("   Fecha: %v\n\n", pub.FechaCreacion.Format("2006-01-02 15:04:05"))
		}
	}

}
func verFeedPersonalizado(usuario *models.Usuario, gestor *publicaciones.GestorPublicaciones, reader *bufio.Reader) {
	fmt.Println("=== FEED PERSONALIZADO ===")

	publicaciones := gestor.BuscarPorRangoTemporal(time.Now().Add(-24*time.Hour), time.Now())
	if len(publicaciones) == 0 {
		fmt.Println("No hay publicaciones recientes.")
	} else {
		for i, pub := range publicaciones {
			fmt.Printf("%d. [%s] - \"%s\"\n", i+1, pub.UsuarioID, pub.Contenido)
			fmt.Printf("   Tags: %s\n", strings.Join(pub.Tags, ", "))
			fmt.Printf("   Fecha: %s\n\n", pub.FechaCreacion.Format("2006-01-02 15:04:05"))
		}
	}

	fmt.Print("Presiona Enter para continuar...")
	reader.ReadString('\n')
}
func buscarPorTag(gestor *publicaciones.GestorPublicaciones, reader *bufio.Reader) {
	fmt.Println("=== BUSCAR PUBLICACIONES POR TAG ===")
	fmt.Print("Ingrese el tag a buscar: ")
	tag, _ := reader.ReadString('\n')
	tag = strings.TrimSpace(tag)

	resultados := gestor.BuscarPorTag(tag)
	if len(resultados) == 0 {
		fmt.Println("No se encontraron publicaciones con ese tag.")
	} else {
		fmt.Printf("=== PUBLICACIONES CON TAG \"%s\" ===\n\n", tag)
		fmt.Printf("📝 Se encontraron %d publicaciones:\n\n", len(resultados))
		for i, pub := range resultados {
			fmt.Printf("%d. [%s] - \"%s\"\n", i+1, pub.UsuarioID, pub.Contenido)
			fmt.Printf("   Tags: %s\n", strings.Join(pub.Tags, ", "))
			fmt.Printf("   Fecha: %s\n\n", pub.FechaCreacion.Format("2006-01-02 15:04:05"))
		}
	}

	fmt.Print("Presiona Enter para continuar...")
	reader.ReadString('\n')
}
