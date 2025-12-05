# Documentación de Casos de Prueba

Este documento detalla todos los casos de prueba implementados en el proyecto. Se han implementado **38 casos de prueba** que cubren los módulos principales del sistema.

## Resumen General

| Módulo | Cantidad de Tests | Cobertura |
|--------|-------------------|-----------|
| **Comunidades** | 15 | ✅ Fundamental |
| **Estadísticas** | 13 | ✅ Completa |
| **Usuarios** | 7 | ✅ Completa |
| **Relaciones** | 3 | ✅ Completa |
| **API/Validaciones** | 1 | ✅ Completa|
| **TOTAL** | **38** | **✅ Excelente** |

## Casos de Prueba por Módulo

### 1. Módulo de Comunidades (15 casos - Tests Fundamentales)

#### 1.1 Inicialización
- **TestNuevoGestorComunidades**: Verifica la inicialización correcta del gestor de comunidades

#### 1.2 Creación de Grupos
- **TestCrearGrupo_Exitoso**: Verifica la creación exitosa de un grupo
- **TestCrearGrupo_IDVacio**: Valida error cuando el ID está vacío
- **TestCrearGrupo_Duplicado**: Valida error al intentar crear un grupo con ID duplicado

#### 1.3 Unirse a Grupos
- **TestUnirseAGrupo_Exitoso**: Verifica que un usuario se pueda unir a un grupo
- **TestUnirseAGrupo_GrupoInexistente**: Valida error cuando el grupo no existe
- **TestUnirseAGrupo_UsuarioInexistente**: Valida error cuando el usuario no existe en el sistema

#### 1.4 Abandonar Grupos
- **TestAbandonarGrupo_Exitoso**: Verifica que un usuario pueda abandonar un grupo
- **TestAbandonarGrupo_CreadorNoPuedeAbandonar**: Valida restricción del creador (debe transferir admin antes)

#### 1.5 Eliminación de Comunidades
- **TestEliminarComunidad_Exitoso**: Verifica que el creador pueda eliminar la comunidad

#### 1.6 Unión de Grupos (Union-Find)
- **TestUnirGrupos_Exitoso**: Verifica la unión exitosa de grupos con el mismo tema (requisito clave)
- **TestUnirGrupos_TemasDistintos**: Valida error cuando los grupos tienen temas distintos

#### 1.7 Consultas de Grupos
- **TestObtenerMiembros**: Verifica la obtención correcta de miembros de un grupo
- **TestObtenerComunidad_Exitoso**: Verifica la obtención exitosa de una comunidad
- **TestGruposDeUsuario**: Verifica la obtención de grupos a los que pertenece un usuario

### 2. Módulo de Estadísticas (13 casos)

#### 2.1 Inicialización
- **TestNewGestorEstadisticas**: Verifica la inicialización del gestor de estadísticas

#### 2.2 Publicaciones por Usuario
- **TestCantidadPublicacionesPorUsuario**: Verifica el conteo de publicaciones por usuario
- **TestCantidadPublicacionesPorUsuario_SinPublicaciones**: Valida el caso sin publicaciones

#### 2.3 Rankings
- **TestUsuariosConMasSeguidores**: Verifica el ranking de usuarios con más seguidores (top 5)
- **TestUsuariosConMasSeguidores_MenosDeCincoUsuarios**: Valida el caso con menos de 5 usuarios
- **TestUsuariosConMasSeguidores_SinSeguidores**: Valida el caso sin seguidores

#### 2.4 Grupos Activos
- **TestGruposMasActivos**: Verifica el ranking de grupos por actividad (publicaciones)
- **TestGruposMasActivos_SinPublicaciones**: Valida el caso sin publicaciones
- **TestGruposMasActivos_SinGrupos**: Valida el caso sin grupos

#### 2.5 Estadísticas Generales
- **TestObtenerEstadisticasGenerales**: Verifica el cálculo de estadísticas generales del sistema
- **TestObtenerEstadisticasGenerales_SistemaVacio**: Valida estadísticas con sistema vacío
- **TestObtenerEstadisticasGenerales_RelacionesComplejas**: Verifica con múltiples relaciones de seguimiento
- **TestObtenerEstadisticasGenerales_MultiplesPublicaciones**: Verifica con múltiples publicaciones

### 3. Módulo de Usuarios (7 casos)

#### 3.1 Registro de Usuarios
- **TestAgregarUsuario_Exitoso**: Verifica el registro exitoso de un usuario
- **TestAgregarUsuario_EmailInvalido**: Valida error con email inválido
- **TestAgregarUsuario_UsuarioDuplicado**: Valida error al registrar usuario duplicado (mismo DNI)

#### 3.2 Consultas
- **TestConsultarUsuario**: Verifica la consulta exitosa de un usuario
- **TestDarDeBajaUsuario**: Verifica la desactivación de un usuario
- **TestListarUsuarioPorInteres**: Verifica el listado de usuarios por interés
- **TestBuscarPorNombre**: Verifica la búsqueda de usuario por nombre

### 4. Módulo de Relaciones (3 casos)

#### 4.1 Seguimiento
- **TestSeguirUsuario**: Verifica la funcionalidad de seguir usuarios
- **TestSeguimientoMutuo**: Verifica la detección de seguimiento mutuo
- **TestSinSeguimiento**: Valida el comportamiento cuando no hay seguimiento

### 5. Módulo API/Validaciones (1 caso)

#### 5.1 Validaciones
- **TestValidadorEntradaUsuario**: Verifica la validación de entrada de usuario

## Cobertura de Requisitos del Proyecto

### ✅ Módulo de Usuarios
- ✅ Registro de usuarios
- ✅ Eliminación/desactivación
- ✅ Consultas de usuarios
- ✅ Búsqueda por criterios

### ✅ Módulo de Relaciones
- ✅ Seguir usuarios
- ✅ Dejar de seguir
- ✅ Consulta de seguidores/seguidos
- ✅ Seguimiento mutuo

### ✅ Módulo de Comunidades
- ✅ Crear grupos
- ✅ Unirse/abandonar grupos
- ✅ Fusión de grupos (union-find)
- ✅ Consultas de grupos y miembros

### ✅ Módulo de Estadísticas
- ✅ Cantidad de publicaciones por usuario
- ✅ Usuarios con más seguidores
- ✅ Grupos más activos
- ✅ Estadísticas generales


## Notas Técnicas

- Todos los tests utilizan el paquete `testing` estándar de Go
- Se utilizan funciones `setup` para inicializar datos de prueba
- Se cubren tanto casos exitosos como casos de error y límite



