# Buenas prácticas del proyecto

Guía que seguí al construir la solución. Sirve como referencia de las
decisiones y del estilo de trabajo.

## Diseño y arquitectura
- Arquitectura en capas con dependencias hacia adentro:
  `handler → service → repository → base de datos`. El dominio no conoce Gin ni GORM.
- Los servicios dependen de **interfaces** de repositorio, no de GORM directamente
  (inversión de dependencias). Esto permite testear la lógica con SQLite en
  memoria o con dobles, sin acoplarse a la infraestructura.
- Interfaces solo en las fronteras que aportan (repositorio, servicio). No creo
  una interfaz por cada struct: eso agrega ruido sin beneficio.
- La máquina de estados se modela como **datos** (un mapa de transiciones), no
  como `if/switch` repartidos. Agregar un estado no toca la lógica de validación.
- DTOs de entrada/salida separados de los modelos de base de datos. La
  contraseña nunca se expone (`json:"-"`).

## Go idiomático
- Errores de negocio explícitos y comparables con `errors.Is`; la capa HTTP los
  traduce a códigos de estado en un solo lugar.
- `context.Context` se propaga hasta los repositorios.
- Nombres cortos y claros; comentarios que explican el porqué, no lo obvio.
- Configuración por variables de entorno; ningún secreto vive en el código.
  `.env` está en `.gitignore` y se versiona `.env.example`.
- Código siempre formateado con `gofmt` y validado con `go vet`.

## Seguridad
- Contraseñas con **bcrypt**; nunca se guardan ni se registran en texto plano.
- **JWT** firmado con un secreto de entorno y expiración corta.
- **Logout real**: los tokens se revocan agregando su identificador (`jti`) a una
  denylist en base de datos que el middleware consulta en cada request.
- Contraseña temporal obligatoria en el primer login (los usuarios nuevos no
  pueden operar hasta cambiarla).
- Autorización por rol en middleware (RBAC) y verificación de propiedad
  (ownership) para que un ejecutor solo toque sus propias tareas.
- Validación de entrada en todos los endpoints con los `binding` de Gin.
- GORM parametriza las consultas (evita inyección SQL); borrado lógico
  (soft delete) para conservar trazabilidad.

## Pruebas
- Estilo **table-driven** como estándar, con subtests descriptivos.
- **Pruebas unitarias** de dominio y servicios (máquina de estados, reglas de
  negocio, autenticación).
- **Pruebas SQL** de los repositorios contra SQLite en memoria, que ejercitan las
  consultas reales de GORM.
- Una prueba por regla clave del enunciado: transiciones de estado, "no crear
  admin", "no editar tarea fuera de asignado", "no cambiar estado si está vencida",
  ownership del ejecutor.

## Metodología
- Commits pequeños y descriptivos, en español, agrupados por fase.
- Preferir lo simple y legible antes que lo "completo". Documentar las
  limitaciones conocidas en lugar de esconderlas.
