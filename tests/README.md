# Casos de Prueba

Esta carpeta contiene todos los casos de prueba del proyecto.

## 📊 Resumen

- **Total de casos de prueba implementados**: **38**
- **Requisito mínimo**: 10 casos
- **Estado**: ✅ **Cumplido (3.8x el mínimo requerido)**

## 📁 Estructura

- `*_test.go` - Pruebas unitarias por módulo
- `CASOS_PRUEBA.md` - **Documentación completa de todos los casos de prueba**

## 📋 Cobertura por Módulo

| Módulo | Tests | Estado |
|--------|-------|--------|
| Comunidades | 15 | ✅ Fundamental |
| Estadísticas | 13 | ✅ Completo |
| Usuarios | 7 | ✅ Completo |
| Relaciones | 3 | ✅ Completo |
| API/Validaciones | 1 | ✅ Completo |

## 📖 Documentación Completa

Para ver la documentación detallada de todos los casos de prueba, ver:
**[CASOS_PRUEBA.md](./CASOS_PRUEBA.md)**

Este documento incluye:
- Listado completo de los 38 casos de prueba
- Organización por módulo y funcionalidad
- Cobertura de requisitos del proyecto
- Instrucciones de ejecución

## 🎯 Requisitos Cubiertos

Los tests cubren los siguientes requisitos:

1. ✅ Registro y gestión de usuarios
2. ✅ Operaciones de seguimiento entre usuarios  
3. ✅ Creación y gestión de comunidades
4. ✅ Fusión automática de grupos (union-find)
5. ✅ Cálculo de estadísticas
6. ✅ Casos límite y manejo de errores

## 🚀 Ejecución

### Ejecutar todos los tests:
```bash
go test ./tests/... -v
```

### Ejecutar tests de un módulo específico:
```bash
go test ./tests -run TestComunidades -v
go test ./tests -run TestEstadisticas -v
go test ./tests -run TestUsuarios -v
go test ./tests -run TestRelaciones -v
```

### Ejecutar desde la aplicación:
Usa el menú de la aplicación y selecciona la opción de pruebas.