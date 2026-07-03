# Plan de tareas

Desglose del trabajo para el Ejercicio 1 (API REST de gestión de tareas). Se
trabajó por fases, priorizando calidad y dejando cada capa cubierta con pruebas
antes de avanzar.

## Fase 0 — Setup + Docker
- [x] Inicializar el módulo Go y las dependencias (Gin, GORM, JWT, bcrypt, godotenv).
- [x] `Dockerfile` multi-stage (compilación en `golang`, runtime en `alpine` sin CGO).
- [x] `docker-compose.yml` con `api` + `db` (Postgres 16), healthcheck y `depends_on`.
- [x] `.env.example`, `.dockerignore`, `.gitignore`, `Makefile`.
- [x] Carga de configuración por entorno, conexión a Postgres con reintentos,
      migraciones automáticas y seed del administrador inicial.

## Fase 1 — Dominio y persistencia
- [x] Modelos GORM: `User`, `Task`, `Comment`, `RevokedToken`.
- [x] Interfaces de repositorio + implementación con GORM.
- [x] Pruebas SQL de los repositorios contra SQLite en memoria.

## Fase 2 — Autenticación y autorización
- [x] Hash de contraseñas con bcrypt y firma/validación de JWT.
- [x] `AuthService`: login, logout (denylist) y cambio de contraseña.
- [x] Middlewares: autenticación (JWT + denylist), autorización por rol y
      bloqueo por contraseña temporal pendiente.
- [x] Pruebas unitarias de auth y de la máquina de tokens.

## Fase 3 — Usuarios (CRUD admin)
- [x] `UserService`: alta con contraseña temporal, rechazo del rol admin en
      creación y edición, listado, detalle, edición y borrado.
- [x] Handlers y rutas protegidas para el perfil administrador.
- [x] Pruebas unitarias (no crear admin, no promover a admin, email duplicado).

## Fase 4 — Tareas y máquina de estados
- [x] Máquina de estados con códigos canónicos y transiciones válidas.
- [x] `TaskService`: crear/asignar validando ejecutor, editar/eliminar solo en
      estado asignado, cambio de estado con ownership y bloqueo por vencimiento,
      comentarios sobre tareas vencidas, listados por rol.
- [x] Handlers y rutas por rol (admin, ejecutor, auditor).
- [x] Pruebas unitarias: transiciones, vencimiento, ownership y permisos.

## Fase 5 — Documentación y cierre
- [x] `README.md`: instalación, uso con Docker, creación de usuarios de prueba,
      ejemplos con `curl`, diagramas, decisiones de diseño, seguridad y nota de IA.
- [x] `gofmt`, `go vet` y `go test ./...` en verde.

## Fuera de alcance (posibles mejoras)
- Refresh tokens y rotación de credenciales.
- Rate limiting y bloqueo por intentos fallidos.
- Paginación y filtros avanzados en los listados.
- Pruebas de integración end-to-end sobre HTTP.
