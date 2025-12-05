package usuarios

import (
	"errors"
	"fmt"
	"net/mail"
	"red-social-nicho/src/models"
	"strings"
)

type UsuarioSistema struct {
	usuarios       map[int]*models.Usuario
	historiales    map[int]*HistorialUsuario
	notificaciones map[int]*SistemaNotificaciones
}

func NewUsuarioSistema() *UsuarioSistema {
	return &UsuarioSistema{
		usuarios:       make(map[int]*models.Usuario),
		historiales:    make(map[int]*HistorialUsuario),
		notificaciones: make(map[int]*SistemaNotificaciones),
	}
}

func (s *UsuarioSistema) AgregarUsuario(nombre, apellido, email string, dni int, intereses []string) (error, bool) {
	// validar usuario
	if _, existe := s.usuarios[dni]; existe {
		return errors.New("el usuario con ese DNI ya existe"), false
	}
	// validar correo
	_, err := mail.ParseAddress(email)

	if err != nil {
		fmt.Printf("El correo '%s' es INVALíDO: %v\n", email, err)
		return err, false
	} else {
		fmt.Printf("El correo '%s' es VÁLIDO.\n", email)
	}

	if _, existe := s.usuarios[dni]; !existe {
		s.usuarios[dni] = models.NuevoUsuario(nombre, apellido, email, dni, intereses)
	}

	// crea el historial para el usuario
	s.historiales[dni] = NewHistorialUsuario()
	s.historiales[dni].RegistrarAccion("Registro", "Usuario Registrado en el sistema")

	// crea el sistema de notificaciones para el usuario
	s.notificaciones[dni] = NewSistemaNotificaciones()
	s.notificaciones[dni].AgregarNotificacion("Bienvenida", fmt.Sprintf("¡Bienvenido %s al Foro!", nombre))

	return nil, true
} // La complejidad de tiempo es O(1) debido al acceso directo al mapa por clave.

// ConsultarUsuario busca un usuario por su ID y devuelve el usuario si existe
func (s *UsuarioSistema) ConsultarUsuario(dni int) (*models.Usuario, error) {
	usuario := s.usuarios[dni]
	return usuario, nil
} // La complejidad de tiempo es O(1) debido al acceso directo al mapa por clave.

func (s *UsuarioSistema) DarDeBajaUsuario(dni int) error {
	usuario, existe := s.usuarios[dni]

	if !existe {
		return fmt.Errorf("el usuario con DNI %d no fue encontrado", dni)
	}
	usuario.Activo = false
	return nil
} // La complejidad de tiempo es O(1) debido al acceso directo al mapa por clave.

// Función auxiliar para ListarUsuarioPorInteres
func tieneInteres(usuario *models.Usuario, interesBuscado string) bool {
	for _, uInteres := range usuario.Intereses {
		if strings.EqualFold(uInteres, interesBuscado) {
			return true // Sale de la función auxiliar inmediatamente al encontrarlo
		}
	}
	return false
} // La complejidad es O(n) donde n es el número de intereses del usuario.

// Lista usuarios por interes
func (s *UsuarioSistema) ListarUsuarioPorInteres(interes string) []*models.Usuario {
	usuariosFiltrados := make([]*models.Usuario, 0)

	for _, usuario := range s.usuarios {
		if tieneInteres(usuario, interes) {
			usuariosFiltrados = append(usuariosFiltrados, usuario)
		}
	}
	return usuariosFiltrados
} // La complejidad es (O^n2) debido a que tiene dos for anidados.

// devuelve el numero total de usuarios
func (s *UsuarioSistema) CantidadUsuarios() int {
	return len(s.usuarios)
}

// RegistrarAccionUsuario registra una acción en el historial del usuario (usa stack)
func (s *UsuarioSistema) RegistrarAccion(usuarioID int, tipo, descripcion string) {

	if historial, existe := s.historiales[usuarioID]; existe {
		historial.RegistrarAccion(tipo, descripcion)
	} else {
		s.historiales[usuarioID] = NewHistorialUsuario()
		s.historiales[usuarioID].RegistrarAccion(tipo, descripcion)
	}
} // La complejidad de tiempo es O(1) debido al acceso directo al mapa por clave.

// obtener notificaciones
func (s *UsuarioSistema) ObtenerNotificaciones(usuarioID int) *SistemaNotificaciones {
	return s.notificaciones[usuarioID]
} // La complejidad de tiempo es O(1) debido al acceso directo al mapa por clave.

// agrega una notificacion al usuario (usa cola- FIFO)
func (s *UsuarioSistema) NotificarUsuario(usuarioID int, tipo, mensaje string) {
	if sistema, existe := s.notificaciones[usuarioID]; existe {
		sistema.AgregarNotificacion(tipo, mensaje)
	}
} // La complejidad de tiempo es O(1) debido al acceso directo al mapa por clave.

// listar usuarios por id
func (s *UsuarioSistema) ListarUsuariosID() []string {
	dnis := make([]string, 0, len(s.usuarios))

	for dni := range s.usuarios {
		dnis = append(dnis, fmt.Sprintf("%d", dni))
	}

	return dnis
} // La complejidad de tiempo es O(n) donde n es el número de usuarios en el sistema.

func (s *UsuarioSistema) ObtenerUsusarios() []models.Usuario {
	lista := make([]models.Usuario, 0, len(s.usuarios)) 
	for _, usuario := range s.usuarios {
		lista = append(lista, *usuario)
	}
	return lista
}

// buscar usuario por nombre
func (s *UsuarioSistema) BuscarPorNombre(nombre string) *models.Usuario {
	for _, usuario := range s.usuarios {
		if usuario.Nombre == nombre || usuario.Apellido == nombre {
			return usuario
		}
	}
	return nil
} // La complejidad de tiempo es O(n) donde n es el número de usuarios en el sistema.

func (s *UsuarioSistema) ObtenerInteres(usuarioID int) []string {
	usuario, existe := s.usuarios[usuarioID]
	if !existe || usuario == nil {
		return nil
	}
	return usuario.Intereses
} // La complejidad es O(1)
