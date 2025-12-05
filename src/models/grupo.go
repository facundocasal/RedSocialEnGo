package models

// Grupo de usuarios con intereses comunes
type Grupo struct {
	Id                 string
	Nombre             string
	Tema               string
	CreadorDelGrupoDNI string
	Miembros           []string // IDs de usuarios
}

// NuevoGrupo crea un nuevo grupo
func NuevoGrupo(id, nombre, tema, creadorDelGrupoDNI string) *Grupo {
	return &Grupo{
		Id:                 id,
		Nombre:             nombre,
		Tema:               tema,
		CreadorDelGrupoDNI: creadorDelGrupoDNI,
		Miembros:           []string{},
	}
}

// AgregarMiembro añade un usuario al grupo
func (g *Grupo) AgregarMiembro(idUsuario string) {
	g.Miembros = append(g.Miembros, idUsuario)
}
