package comunidades

import (
	"errors"
	"fmt"
	"red-social-nicho/src/estructuras"
	"red-social-nicho/src/models"
	"red-social-nicho/src/usuarios"
	"strconv"
)

// GestorComunidades maneja los grupos y las comunidades de usuarios
type GestorComunidades struct {
	grupos          map[string]*models.Grupo
	unionFind       *estructuras.UnionFind
	grupoUsuario    map[int]map[string]bool
	sistemaUsuarios *usuarios.UsuarioSistema
}

// Inicializo el gestor de comunidades - Complejidad computacional O(1)
func NuevoGestorComunidades(sistema *usuarios.UsuarioSistema) *GestorComunidades {
	return &GestorComunidades{
		grupos:          make(map[string]*models.Grupo),
		unionFind:       estructuras.NuevoUnionFind(),
		grupoUsuario:    make(map[int]map[string]bool),
		sistemaUsuarios: sistema,
	}
}

// CrearGrupo crea un nuevo grupo y lo añade al gestor - Complejidad computacional O(1)
func (gc *GestorComunidades) CrearGrupo(id, nombre, tema, dniUsuarioCreador string) error {

	if id == "" {
		return errors.New("Se debe asignar un ID al grupo")
	}

	if _, existe := gc.grupos[id]; existe {
		return errors.New("El grupo ya existe. Ingrese otro ID por favor.")
	}

	// Crear el grupo
	nuevoGrupo := models.NuevoGrupo(id, nombre, tema, dniUsuarioCreador)

	// Agregar al creador como el primer miembro del grupo
	nuevoGrupo.AgregarMiembro(dniUsuarioCreador)

	// Lo almaceno en el gestor
	gc.grupos[id] = nuevoGrupo

	// Registrar el grupo en la estructura Union-Find
	gc.unionFind.Agregar(id)

	//Registrar el grupo en el mapa de grupos del usuario
	dniInt, err := strconv.Atoi(dniUsuarioCreador)
	if err != nil {
		// Esto solo debería ocurrir si el DNI del usuario no es un número válido.
		return errors.New("Error interno al convertir DNI de creador a número")
	}

	// Inicializo un mapa si no existe
	if _, ok := gc.grupoUsuario[dniInt]; !ok {
		gc.grupoUsuario[dniInt] = make(map[string]bool)
	}

	gc.grupoUsuario[dniInt][id] = true

	return nil
}

// UnirseAGrupo añade un usuario por DNI a un grupo, validando que exista en el sistema de usuarios - Complejidad computacional O(1)
func (gc *GestorComunidades) UnirseAGrupo(dniUsuario int, idGrupo string) error {

	// Verifico grupo existente
	grupo, existe := gc.grupos[idGrupo]
	if !existe {
		return errors.New("El grupo no existe")
	}

	// Verifico si el usuario existe en el sistema
	usuario, err := gc.sistemaUsuarios.ConsultarUsuario(dniUsuario)
	if err != nil || usuario == nil {
		return errors.New("El usuario igresado no existe en el sistema")
	}

	// Inicializo un mapa si no existe
	if _, ok := gc.grupoUsuario[dniUsuario]; !ok {
		gc.grupoUsuario[dniUsuario] = make(map[string]bool)
	}

	// Evito duplicados
	if gc.grupoUsuario[dniUsuario][idGrupo] {
		return errors.New("El usuario ya es miembro del grupo")
	}

	// Agregar miembro
	grupo.AgregarMiembro(strconv.Itoa(dniUsuario))
	gc.grupoUsuario[dniUsuario][idGrupo] = true

	// Registrar acción del usuario
	gc.sistemaUsuarios.RegistrarAccion(dniUsuario, "Unión", "El usuario se unió al grupo "+grupo.Nombre)
	return nil
}

// AbandonarGrupo elimina un usuario de un grupo por DNI - Complejidad computacional O(n)
func (gc *GestorComunidades) AbandonarGrupo(dniUsuario int, idGrupo string) error {

	grupo, existe := gc.grupos[idGrupo]
	if !existe {
		return errors.New("El grupo no existe")
	}

	usuario, err := gc.sistemaUsuarios.ConsultarUsuario(dniUsuario)
	if err != nil || usuario == nil {
		return errors.New("El usuario no existe en el sistema")
	}

	dniUsuarioStr := strconv.Itoa(dniUsuario)

	// RESTRICCIÓN: El creador no puede abandonar el grupo directamente
	if dniUsuarioStr == grupo.CreadorDelGrupoDNI {
		return errors.New("El creador/administrador debe transferir la administración o eliminar la comunidad antes de abandonarla.")
	}

	nuevosMiembros := make([]string, 0, len(grupo.Miembros))
	encontrado := false

	for _, miembro := range grupo.Miembros {
		if miembro == dniUsuarioStr {
			encontrado = true
			continue
		}
		nuevosMiembros = append(nuevosMiembros, miembro)
	}

	if !encontrado {
		return errors.New("El usuario no es miembro del grupo")
	}

	grupo.Miembros = nuevosMiembros

	// Quitar del mapa usuario -> grupos
	delete(gc.grupoUsuario[dniUsuario], idGrupo)
	if len(gc.grupoUsuario[dniUsuario]) == 0 {
		delete(gc.grupoUsuario, dniUsuario)
	}

	gc.sistemaUsuarios.RegistrarAccion(dniUsuario, "Salida", "El usuario abandonó el grupo "+grupo.Nombre)
	return nil
}

// EliminarComunidad permite al creador del grupo eliminarlo completamente
func (gc *GestorComunidades) EliminarComunidad(idGrupo string, dniAdmin int) error {
	grupo, existe := gc.grupos[idGrupo]
	if !existe {
		return errors.New("El grupo no existe")
	}

	dniAdminStr := strconv.Itoa(dniAdmin)

	// Verificar si el usuario es el creador
	if dniAdminStr != grupo.CreadorDelGrupoDNI {
		return errors.New("Solo el creador de la comunidad puede eliminarla")
	}

	// Eliminar referencias del grupo en todos los miembros
	for dni := range gc.grupoUsuario {
		if _, esMiembro := gc.grupoUsuario[dni][idGrupo]; esMiembro {
			delete(gc.grupoUsuario[dni], idGrupo)
			// Limpiar la entrada si el usuario ya no tiene grupos
			if len(gc.grupoUsuario[dni]) == 0 {
				delete(gc.grupoUsuario, dni)
			}
		}
	}

	//Eliminar el grupo de las estructuras principales
	delete(gc.grupos, idGrupo)

	// Registrar acción
	gc.sistemaUsuarios.RegistrarAccion(dniAdmin, "Eliminación", "El administrador eliminó la comunidad "+grupo.Nombre)

	return nil
}

// TransferirAdministracion permite al creador cambiar el administrador del grupo
func (gc *GestorComunidades) TransferirAdministracion(idGrupo string, dniActualAdmin int, dniNuevoAdmin int) error {
	grupo, existe := gc.grupos[idGrupo]
	if !existe {
		return errors.New("El grupo no existe")
	}

	dniActualAdminStr := strconv.Itoa(dniActualAdmin)
	dniNuevoAdminStr := strconv.Itoa(dniNuevoAdmin)

	// Verificar si el usuario actual es el administrador/creador
	if dniActualAdminStr != grupo.CreadorDelGrupoDNI {
		return errors.New("Solo el administrador actual puede transferir la administración")
	}

	// Verificar que el nuevo administrador sea un miembro actual del grupo
	esMiembro := false
	for _, miembroDNI := range grupo.Miembros {
		if miembroDNI == dniNuevoAdminStr {
			esMiembro = true
			break
		}
	}

	if !esMiembro {
		return errors.New("El nuevo administrador debe ser un miembro actual de la comunidad")
	}

	// Transferir administración
	grupo.CreadorDelGrupoDNI = dniNuevoAdminStr

	// Registrar acción
	gc.sistemaUsuarios.RegistrarAccion(dniActualAdmin, "Transferencia Admin", fmt.Sprintf("Transferió la administración del grupo %s a DNI %s", grupo.Nombre, dniNuevoAdminStr))

	return nil
}

// Uno dos grupos en uno solo usando la estructura Union-Find. Los grupos
// se van a unir siempre y cuando coincidan en temas - Complejidad computacional O(1)
func (gc *GestorComunidades) UnirGrupos(idGrupo1, idGrupo2 string) error {
	// Verificar existencia de ambos grupos
	grupo1, existe1 := gc.grupos[idGrupo1]

	if !existe1 {
		return errors.New("El primer grupo ingresado no existe")
	}

	grupo2, existe2 := gc.grupos[idGrupo2]
	if !existe2 {
		return errors.New("El segundo grupo ingresado no existe")
	}

	// Verificar coincidencia de temas
	if grupo1.Tema != grupo2.Tema {
		return errors.New("Los grupos no pueden unirse porque tienen temas distintos")
	}

	// Unir en la estructura Union-Find
	gc.unionFind.Unir(idGrupo1, idGrupo2)
	representante := gc.unionFind.Encontrar(idGrupo1)

	if _, existe := gc.grupos[representante]; !existe {
		gc.grupos[representante] = models.NuevoGrupo(
			representante,
			grupo1.Nombre+"-"+grupo2.Nombre,
			grupo1.Tema,
			grupo1.CreadorDelGrupoDNI,
		)
	}

	grupoResultante := gc.grupos[representante]

	miembrosSet := make(map[string]bool)

	for _, m := range grupo1.Miembros {
		miembrosSet[m] = true
	}
	for _, m := range grupo2.Miembros {
		miembrosSet[m] = true
	}

	grupoResultante.Miembros = grupoResultante.Miembros[:0]
	for m := range miembrosSet {
		grupoResultante.Miembros = append(grupoResultante.Miembros, m)
	}

	for _, grupos := range gc.grupoUsuario {
		_, estabaG1 := grupos[idGrupo1]
		_, estabaG2 := grupos[idGrupo2]

		if estabaG1 || estabaG2 {
			delete(grupos, idGrupo1)
			delete(grupos, idGrupo2)
			grupos[representante] = true
		}
	}

	if idGrupo1 != representante {
		delete(gc.grupos, idGrupo1)
	}
	if idGrupo2 != representante {
		delete(gc.grupos, idGrupo2)
	}

	return nil
}

// ObternerMiembros devuelve la lista de miembros de un grupo - Complejidad computacional O(1)
func (gc *GestorComunidades) ObtenerMiembros(idGrupo string) []string {

	// Verifico que exista el id del grupo
	if grupo, existe := gc.grupos[idGrupo]; existe {
		return grupo.Miembros
	}

	// Si no existe, devolver slice vacío
	return []string{}
}

// ObtenerComunidad busca y devuelve un grupo por su ID - Complejidad computacional O(1)
func (gc *GestorComunidades) ObtenerComunidad(id string) (*models.Grupo, error) {

	grupo, existe := gc.grupos[id]
	if !existe {
		return nil, errors.New("la comunidad con el ID especificado no existe")
	}
	return grupo, nil
}

// GruposDeUsuario devuelve los grupos a los que pertenece un usuario por DNI - - Complejidad computacional O(n)
func (gc *GestorComunidades) GruposDeUsuario(dni int) []string {

	grupos, existe := gc.grupoUsuario[dni]
	if !existe {
		return []string{}
	}
	lista := make([]string, 0, len(grupos))
	for idGrupo := range grupos {
		lista = append(lista, idGrupo)
	}
	return lista
}

// ObtenerTodasLasComunidades retorna un slice que contiene a todas las comunidades - Complejidad computacional O(n)
func (gc *GestorComunidades) ObtenerTodasLasComunidades() []*models.Grupo {
	grupos := []*models.Grupo{}
	for _, g := range gc.grupos {
		grupos = append(grupos, g)
	}
	return grupos
}

// ListarTodos devuelve una lista de ids de todos los grupos - Complejidad computacional O(n)
func (gc *GestorComunidades) ListarGrupos() []string {

	lista := make([]string, 0, len(gc.grupos))
	for id := range gc.grupos {
		lista = append(lista, id)
	}
	return lista
}

// // GrupoLider devuelve el ID del usuario creador del grupo - Complejidad computacional O(1)
func (gc *GestorComunidades) CreadorDelGrupo(idGrupo string) string {

	grupo, existe := gc.grupos[idGrupo]

	if !existe {

		return "No existe el grupo"
	}

	return grupo.CreadorDelGrupoDNI
}

// Obtengo la cantidad de grupos - - Complejidad computacional O(1)
func (gc *GestorComunidades) CantidadDeGrupos() int {
	return len(gc.grupos)
}
