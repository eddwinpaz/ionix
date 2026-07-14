# Gestor de Tareas — API REST

API REST para la gestión de tareas con tres perfiles de usuario (Administrador,
Ejecutor y Auditor), autenticación por JWT y una máquina de estados para el
ciclo de vida de las tareas. Corresponde al **Ejercicio 1** de la prueba técnica.

**Stack:** Go · [Gin](https://gin-gonic.com/) · [GORM](https://gorm.io/) ·
PostgreSQL · JWT · bcrypt.

---

## Entregables de la prueba

La prueba técnica consta de tres ejercicios. Este repositorio contiene los tres:

| Ejercicio | Descripción | Entregable |
|---|---|---|
| **1 — Desarrollo** | API REST de gestión de tareas (este proyecto) | El código de este repo + este `README.md` |
| **2 — Preventa** | Evaluación técnica de la app mobile para "Maletas Martínez": plan de actividades y propuesta de arquitectura | [`EJERCICIO_2_PREVENTA.md`](EJERCICIO_2_PREVENTA.md) |
| **3 — Liderazgo** | Buenas prácticas sugeridas a un equipo junior/middle (diseño, desarrollo y metodología) | [`EJERCICIO_3_BUENAS_PRACTICAS.md`](EJERCICIO_3_BUENAS_PRACTICAS.md) |

> El resto de este documento corresponde al **Ejercicio 1**.

---

## Índice
- [Requisitos](#requisitos)
- [Instalación y ejecución](#instalación-y-ejecución)
- [Configuración](#configuración)
- [Roles y permisos](#roles-y-permisos)
- [Crear usuarios de prueba](#crear-usuarios-de-prueba-mock-users)
- [Referencia de la API](#referencia-de-la-api)
- [Máquina de estados](#máquina-de-estados-de-las-tareas)
- [Arquitectura](#arquitectura)
- [Modelo de datos](#modelo-de-datos)
- [Pruebas](#pruebas)
- [Decisiones de diseño](#decisiones-de-diseño)
- [Seguridad](#medidas-de-seguridad)
- [Publicar en un repositorio público](#publicar-en-un-repositorio-público)

---

## Requisitos
- [Docker](https://www.docker.com/) y Docker Compose (forma recomendada).
- Alternativa local: Go 1.25+ y un PostgreSQL accesible.

## Instalación y ejecución

### Opción 1 — Docker (recomendada)

Un solo comando levanta la API y la base de datos:

```bash
docker compose up --build
```

La API queda disponible en `http://localhost:8080`. Al arrancar migra el
esquema y crea el administrador inicial. Verificá que está viva:

```bash
curl http://localhost:8080/health
# {"status":"ok"}
```

Para detener todo:

```bash
docker compose down          # conserva los datos
docker compose down -v       # borra también el volumen de la base
```

### Opción 2 — Local

```bash
cp .env.example .env         # ajustá DATABASE_URL a tu Postgres
make run                     # equivale a: go run ./cmd/api
```

## Configuración

Todas las variables tienen valores por defecto razonables (ver `.env.example`):

| Variable | Descripción | Default |
|---|---|---|
| `PORT` | Puerto de la API | `8080` |
| `DATABASE_URL` | Cadena de conexión a Postgres (modo local) | ver `.env.example` |
| `JWT_SECRET` | Secreto para firmar los JWT | `cambia-este-secreto-en-produccion` |
| `TOKEN_TTL` | Duración del token (ej. `1h`, `30m`) | `1h` |
| `ADMIN_EMAIL` | Email del administrador inicial | `admin@tareas.local` |
| `ADMIN_PASSWORD` | Contraseña del administrador inicial | `Admin123!` |

## Roles y permisos

| Acción | Admin | Ejecutor | Auditor |
|---|:---:|:---:|:---:|
| Login / logout / cambio de contraseña | ✅ | ✅ | ✅ |
| CRUD de usuarios (solo ejecutor/auditor) | ✅ | — | — |
| CRUD de tareas | ✅ | — | — |
| Ver **sus** tareas y detalle | — | ✅ | — |
| Cambiar el estado de una tarea propia (si no está vencida) | — | ✅ | — |
| Comentar una tarea propia vencida | — | ✅ | — |
| Ver **todas** las tareas y su estado | ✅ | — | ✅ |

## Crear usuarios de prueba (mock users)

El sistema arranca con un único administrador (el seed). El resto de usuarios se
crea desde la API. Flujo completo:

**1. Login como administrador**

```bash
curl -s -X POST http://localhost:8080/api/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{"email":"admin@tareas.local","password":"Admin123!"}'
```

Respuesta:

```json
{ "token": "eyJhbGc...", "role": "admin", "must_change_password": false }
```

Guardá el token en una variable para las siguientes llamadas:

```bash
ADMIN_TOKEN="eyJhbGc..."
```

**2. Crear un ejecutor (con contraseña temporal)**

```bash
curl -s -X POST http://localhost:8080/api/v1/users \
  -H "Authorization: Bearer $ADMIN_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"name":"Juan Ejecutor","email":"juan@tareas.local","role":"ejecutor","password":"Temporal123"}'
```

**3. Primer login del ejecutor → debe cambiar la contraseña**

Al loguearse, `must_change_password` viene en `true`. Mientras no la cambie, no
puede usar el resto de la API:

```bash
# login del ejecutor
curl -s -X POST http://localhost:8080/api/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{"email":"juan@tareas.local","password":"Temporal123"}'

EJECUTOR_TOKEN="eyJhbGc..."

# cambio de contraseña obligatorio
curl -s -X POST http://localhost:8080/api/v1/auth/change-password \
  -H "Authorization: Bearer $EJECUTOR_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"current_password":"Temporal123","new_password":"NuevaClave123"}'
```

Después de esto (y volviendo a loguearse), el ejecutor ya opera con normalidad.
Para crear un **auditor** es igual, cambiando `"role":"auditor"`.

## Referencia de la API

Base: `http://localhost:8080/api/v1`. Todas las rutas (salvo login y health)
requieren el header `Authorization: Bearer <token>`.

### Autenticación
| Método | Ruta | Descripción | Perfil |
|---|---|---|---|
| `POST` | `/auth/login` | Inicia sesión y devuelve el token | Público |
| `POST` | `/auth/logout` | Revoca el token actual | Autenticado |
| `POST` | `/auth/change-password` | Cambia la contraseña propia | Autenticado |

### Usuarios (solo admin)
| Método | Ruta | Descripción |
|---|---|---|
| `POST` | `/users` | Crea un ejecutor o auditor |
| `GET` | `/users` | Lista usuarios |
| `GET` | `/users/:id` | Detalle de un usuario |
| `PUT` | `/users/:id` | Edita nombre y rol |
| `DELETE` | `/users/:id` | Elimina un usuario |

### Tareas
| Método | Ruta | Descripción | Perfil |
|---|---|---|---|
| `POST` | `/tasks` | Crea una tarea y la asigna a un ejecutor | Admin |
| `GET` | `/tasks` | Lista tareas (ejecutor: solo las suyas) | Admin, Auditor, Ejecutor |
| `GET` | `/tasks/:id` | Detalle de una tarea | Admin, Auditor, Ejecutor (propia) |
| `PUT` | `/tasks/:id` | Edita una tarea (solo en estado asignado) | Admin |
| `DELETE` | `/tasks/:id` | Elimina una tarea (solo en estado asignado) | Admin |
| `PATCH` | `/tasks/:id/status` | Cambia el estado de una tarea propia | Ejecutor |
| `POST` | `/tasks/:id/comments` | Comenta una tarea propia vencida | Ejecutor |

**Ejemplo — crear y asignar una tarea:**

```bash
curl -s -X POST http://localhost:8080/api/v1/tasks \
  -H "Authorization: Bearer $ADMIN_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
        "title":"Preparar informe",
        "description":"Informe mensual de ventas",
        "due_date":"2026-12-31T23:59:59Z",
        "assignee_id":2
      }'
```

**Ejemplo — el ejecutor inicia la tarea:**

```bash
curl -s -X PATCH http://localhost:8080/api/v1/tasks/1/status \
  -H "Authorization: Bearer $EJECUTOR_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"status":"iniciado"}'
```

Estados válidos (código que se envía): `asignado`, `iniciado`, `en_espera`,
`finalizado_exito`, `finalizado_error`.

## Máquina de estados de las tareas

```mermaid
stateDiagram-v2
    [*] --> asignado : el admin crea y asigna
    asignado --> iniciado : el ejecutor inicia
    iniciado --> finalizado_exito
    iniciado --> finalizado_error
    iniciado --> en_espera
    en_espera --> iniciado
    finalizado_exito --> [*]
    finalizado_error --> [*]
```

Reglas asociadas: una tarea vencida no admite cambios de estado (pero sí
comentarios), y el admin solo puede editar o eliminar tareas que sigan en
`asignado`.

## Arquitectura

Arquitectura en capas con dependencias hacia adentro. Cada capa depende de
abstracciones de la de abajo, lo que mantiene el dominio libre de detalles de
infraestructura (Gin, GORM).

```mermaid
flowchart TD
    Cliente -->|HTTP/JSON| Handler
    Handler -->|DTOs| Service
    Service -->|interfaces| Repository
    Repository -->|GORM| DB[(PostgreSQL)]
    Middleware -. auth/RBAC .-> Handler
    Service --> Domain[Dominio: roles y máquina de estados]
```

```
cmd/api            # arranque y wiring de dependencias
internal/
  config           # carga de configuración por entorno
  domain           # roles y máquina de estados (sin dependencias externas)
  models           # entidades GORM
  repository       # interfaces + implementación con GORM
  service          # reglas de negocio
  auth             # JWT y hashing de contraseñas
  middleware       # autenticación, RBAC y gate de contraseña temporal
  handler          # handlers Gin, DTOs y router
  database         # conexión, migraciones y seed
  testutil         # utilidades para las pruebas
```

## Modelo de datos

```mermaid
erDiagram
    USER ||--o{ TASK : "asignado (assignee)"
    TASK ||--o{ COMMENT : tiene
    USER {
        uint id
        string name
        string email
        string role
        bool must_change_password
    }
    TASK {
        uint id
        string title
        string description
        time due_date
        string status
        uint assignee_id
        uint created_by_id
    }
    COMMENT {
        uint id
        uint task_id
        uint author_id
        string body
    }
    REVOKED_TOKEN {
        string jti
        time expires_at
    }
```

## Pruebas

```bash
make test        # o: go test ./...
```

Incluye pruebas **unitarias** (dominio, servicios y JWT, en estilo table-driven)
y pruebas **SQL** de los repositorios contra SQLite en memoria, que ejercitan las
consultas reales de GORM sin necesidad de levantar Postgres.

## Decisiones de diseño

- **Gin** por ser un framework HTTP maduro, liviano y con validación de entrada
  integrada, adecuado para una API de este tamaño.
- **GORM** para el mapeo y las migraciones automáticas, con repositorios detrás
  de interfaces para no acoplar la lógica de negocio al ORM.
- **JWT + denylist**: el token es stateless para autorizar, pero el logout es un
  requisito explícito. Se resuelve guardando el `jti` del token revocado en una
  tabla hasta su expiración; el middleware la consulta en cada request. Es el
  equilibrio entre un JWT puro (sin logout real) y sesiones en base (más I/O).
- **PostgreSQL en producción, SQLite en las pruebas**: Postgres es el motor real;
  SQLite en memoria hace que las pruebas corran sin dependencias y en milisegundos.
- **Estados como códigos canónicos** (`finalizado_exito`) en la base, con etiqueta
  legible (`Finalizado Éxito`) resuelta en la capa de presentación.

## Medidas de seguridad

- Contraseñas con **bcrypt**; nunca se devuelven ni se registran.
- **JWT** firmado con secreto de entorno y expiración configurable. El
  `JWT_SECRET` es **obligatorio** (mínimo 32 caracteres): la aplicación no
  arranca con un secreto ausente o débil, para no operar nunca con uno inseguro.
- **Logout** efectivo mediante denylist de tokens.
- Contraseña temporal de un solo uso: el usuario nuevo debe cambiarla antes de
  operar.
- **RBAC** por middleware y verificación de **propiedad** (un ejecutor solo accede
  a sus tareas).
- Login de **tiempo constante**: cuando el email no existe se hace igualmente una
  comparación bcrypt descartable, para no filtrar por tiempo qué emails están
  registrados.
- Validación de entrada en todos los endpoints.
- Consultas parametrizadas por GORM (mitiga inyección SQL) y borrado lógico.
- La base de datos se expone solo a `127.0.0.1` (no a toda la red).

### Valores por defecto y producción

Los valores por defecto de `docker-compose.yml` (`ADMIN_PASSWORD`, contraseña de
Postgres, `JWT_SECRET`) existen para poder **correr el proyecto en local con un
solo comando** y son intencionalmente conocidos. Para un despliegue real hay que
definirlos por entorno con valores fuertes. El administrador semilla nace sin
obligación de cambiar contraseña para agilizar la evaluación; en producción lo
recomendable es forzar el cambio en el primer login (igual que con el resto de
usuarios).

### Limitaciones conocidas / mejoras futuras

- **Invalidación de tokens ante cambio de contraseña o de rol:** hoy los tokens
  vigentes siguen siendo válidos hasta expirar (TTL corto). Se resolvería con un
  contador de "versión de sesión" por usuario, incluido en el JWT y verificado en
  el middleware. Se dejó fuera por alcance para no sobrecargar la solución.
- **Rate limiting / bloqueo por intentos fallidos** en el login.
- **Refresh tokens** y rotación de credenciales.

## Publicar en un repositorio público

El proyecto ya está versionado con Git. Para publicarlo:

```bash
git remote add origin https://github.com/<usuario>/<repositorio>.git
git push -u origin main
```

> El archivo `.env` está en `.gitignore` para no subir secretos; se versiona
> `.env.example` como plantilla.
