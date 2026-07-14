# Ejercicio 2 — Preventa: App mobile para "Maletas Martínez"

> Evaluación técnica del requerimiento de un nuevo canal de ventas mobile para
> Maletas Martínez. Escribo esto desde mi experiencia trabajando en backend
> (Go/microservicios sobre AWS) y en desarrollo mobile nativo, tratando de
> separar lo que **sé** de lo que **supongo**, tal como haría en una preventa real.

---

## 1. Entendimiento del requerimiento

Lo que entiendo del planteo del cliente:

- Maletas Martínez vende hoy por dos canales: **presencial** y **web**. Quiere un
  **tercer canal**: una app mobile.
- La app necesita un **backend propio** para sesiones, usuarios, estadísticas de
  uso y **sincronización con los demás canales**.
- Todo lo de **productos, stock y registro de la venta** vive en una **API
  Omnichannel externa**, que es responsabilidad del cliente. Nuestra app **no es
  la dueña** de esos datos: los consume.

De entrada esto define una frontera clave: nuestro backend es un **orquestador y
dueño de la experiencia del canal mobile**, no el sistema de registro de
inventario ni de ventas. Eso baja mucho el riesgo de negocio, pero mete una
dependencia dura con un sistema de terceros que no controlamos.

### Supuestos que validaría antes de comprometer nada

Los pongo explícitos porque en preventa las suposiciones no dichas son las que
después rompen la estimación:

1. La API Omnichannel **existe y está documentada** (contrato estable, ambiente
   de pruebas disponible). Si no, es lo primero a resolver.
2. Hay que confirmar si la API Omnichannel resuelve **pagos** o si el pago lo
   integramos nosotros (pasarela). Cambia mucho el alcance.
3. Volumen esperado (usuarios, transacciones/día) para dimensionar infra.
4. Necesidad de features "de app" que justifican el canal: **push
   notifications**, cámara (escaneo), geolocalización de tiendas, etc.
5. Requisitos legales/regulatorios locales (facturación, datos personales).

---

## 2. Recomendación técnica: ¿híbrida o nativa?

El cliente pide explícitamente que le indiquemos la mejor opción. No hay una
respuesta universal; depende de sus prioridades. Presento el trade-off honesto y
después mi recomendación.

| Criterio | Nativa (Swift + Kotlin) | Híbrida (React Native / Flutter) |
|---|---|---|
| Rendimiento y fluidez | Mejor, sobre todo en animaciones y listas grandes | Muy bueno hoy; suficiente para e-commerce |
| Acceso a hardware/SDKs nuevos | Inmediato y sin fricción | Depende de plugins/puentes |
| Time-to-market | Más lento (dos bases de código) | Más rápido (una base) |
| Costo de equipo | Dos perfiles (iOS/Android) | Un perfil transversal |
| Mantenimiento a largo plazo | Más código, pero menos sorpresas de terceros | Menos código, pero atado al ciclo del framework |
| UX "premium" / marca | Máximo control | Muy alto, con algunos límites |

**Mi recomendación: nativa (Swift para iOS, Kotlin para Android).** Lo sostengo
por dos razones concretas para *este* caso:

1. Es un **canal de ventas de una marca de producto físico premium**. La
   percepción de calidad de la app impacta directo en conversión; el pulido de
   una experiencia nativa (transiciones, cámara para escaneo de producto, pagos,
   wallet) es donde nativo se paga solo.
2. Es donde tengo experiencia real y donde puedo **liderar con criterio** al
   equipo (ver Ejercicio 3), en vez de recomendar algo que no podría sostener.

**Cuándo cambiaría a híbrido:** si el driver principal fuera *time-to-market*
agresivo o *presupuesto acotado* con un solo equipo pequeño, recomendaría
**Flutter** o **React Native** sin dudarlo. No es una postura religiosa: es una
decisión de contexto. Dejaría esta puerta abierta en la conversación con el
cliente y la ataría al resultado del descubrimiento (sección 3).

---

## 3. Plan de actividades

> Aclaración pedida en el enunciado: **esto no es una estimación**, es el listado
> de actividades que deberían realizarse para **tomar** el requerimiento. Las
> agrupo por fase para dar orden, no para dar tiempos.

### Fase 0 — Descubrimiento y preventa
- Levantar objetivos de negocio y **KPIs** del nuevo canal (conversión, ticket,
  recompra).
- Obtener y estudiar el **contrato de la API Omnichannel** (endpoints,
  autenticación, límites, SLAs, ambiente de pruebas).
- Definir alcance del **MVP** vs. fases posteriores.
- Confirmar responsabilidad de **pagos** y de **notificaciones**.
- Decisión formal **nativa vs. híbrida** con el cliente, ya con datos.
- Relevar requisitos **legales y de datos personales** del mercado.

### Fase 1 — Diseño y arquitectura
- Diseño de la **arquitectura de solución** (sección 4) y del **BFF/backend**.
- Diseño del **contrato de integración** con la API Omnichannel (mapeo de
  entidades, manejo de errores, estrategia de **sincronización** de stock/ventas).
- **UX/UI**: flujos, wireframes y prototipo navegable de los recorridos clave
  (catálogo, detalle, carrito, checkout, cuenta).
- Definición del **modelo de datos propio** (usuarios, sesiones, analítica) —
  cuidando no duplicar lo que ya es dueño el Omnichannel.
- Estrategia de **seguridad**: autenticación, manejo de tokens, cifrado en
  tránsito, protección de datos en el dispositivo.

### Fase 2 — Fundaciones (setup)
- Repos, ramas y **estándares de código**; CI/CD para app y backend.
- Provisionamiento de infraestructura base en **AWS** (IaC).
- Esqueleto de la app (nativa iOS/Android) y del backend con un **health-check**
  end-to-end contra un mock de la API Omnichannel.
- Ambientes **dev / staging / prod** y gestión de secretos.

### Fase 3 — Desarrollo del MVP
- Backend: **auth/sesiones**, perfil de usuario, **BFF** que consume el
  Omnichannel, captura de **estadísticas de uso**.
- App: onboarding/login, **catálogo y detalle de producto**, **carrito**,
  **checkout**, historial de pedidos, cuenta.
- Integración de **pagos** (según lo definido en Fase 0).
- **Push notifications**.
- Pruebas **unitarias y de integración** en paralelo al desarrollo.

### Fase 4 — Integración, QA y endurecimiento
- Integración real (no mocks) contra el ambiente del Omnichannel.
- Pruebas de **sincronización** y de **casos de error** (Omnichannel caído,
  stock desactualizado, timeouts).
- QA funcional en **dispositivos reales**, pruebas de **rendimiento** y
  **seguridad**.
- Accesibilidad y revisión de UX final.

### Fase 5 — Lanzamiento
- Preparación de fichas y publicación en **App Store** y **Google Play**
  (cuentas, políticas, revisión).
- **Observabilidad** en producción (logs, métricas, alertas, crash reporting).
- Estrategia de **release gradual** (rollout por porcentaje) y plan de rollback.

### Fase 6 — Post-lanzamiento
- Analítica de producto y **tablero de KPIs** del canal.
- Backlog de mejoras priorizado por datos de uso.
- Soporte, monitoreo de crashes y mantenimiento evolutivo.

---

## 4. Propuesta de arquitectura (alto nivel)

La idea central es un **Backend for Frontend (BFF)** propio que sea el dueño de
la experiencia mobile y actúe de **anticorrupción** frente a la API Omnichannel:
la app nunca habla directo con el sistema del cliente, siempre pasa por nuestro
backend. Así aislamos a la app de cambios del tercero y podemos cachear,
componer y degradar con elegancia.

```mermaid
flowchart TD
    subgraph Cliente["Dispositivos"]
        iOS["App iOS (Swift)"]
        Android["App Android (Kotlin)"]
    end

    iOS -->|HTTPS/JSON| GW
    Android -->|HTTPS/JSON| GW

    subgraph AWS["Backend propio (AWS)"]
        GW["API Gateway / BFF"]
        Auth["Servicio de Auth y Sesiones"]
        Users["Servicio de Usuarios/Perfil"]
        Sync["Servicio de Integración\n(Anticorrupción Omnichannel)"]
        Analytics["Servicio de Estadísticas de uso"]
        DB[("Base propia:\nusuarios, sesiones, analítica")]
        Cache[("Cache /\nlectura rápida")]
        Queue["Cola de eventos\n(sincronización asíncrona)"]
    end

    GW --> Auth
    GW --> Users
    GW --> Sync
    GW --> Analytics
    Auth --> DB
    Users --> DB
    Analytics --> DB
    Sync --> Cache
    Sync --> Queue

    Sync -->|HTTPS| Omni["API Omnichannel EXTERNA\n(cliente): productos, stock, ventas"]
    Push["Push Notifications\n(APNs / FCM)"] --> Cliente
    Analytics --> Push
```

### Decisiones y por qué

- **BFF como capa anticorrupción.** Todo lo de productos/stock/venta lo resuelve
  el Sync Service contra el Omnichannel; el resto del backend y la app trabajan
  con **nuestro** modelo, no con el del tercero. Si el Omnichannel cambia, el
  impacto queda contenido en un solo lugar.
- **Backend en Go, orientado a microservicios/servicios acotados.** Es mi stack
  (mismo criterio que apliqué en el Ejercicio 1): binarios livianos, buen
  rendimiento y arranque rápido, ideales para contenedores. Para un MVP puede
  empezar como un **monolito modular** y separarse solo cuando el dominio lo pida
  — no meter microservicios por moda.
- **Sincronización asíncrona con cola.** El stock y las ventas se sincronizan por
  eventos/colas para no acoplar la latencia de la app a la del Omnichannel y para
  **degradar con gracia** cuando el tercero esté lento o caído (mostrar cache,
  reintentar, no bloquear el checkout innecesariamente).
- **Auth y sesiones propias** (el requerimiento las pide explícitamente), con
  tokens y expiración corta — reutilizando el criterio de seguridad del
  Ejercicio 1 (JWT, hashing, logout real).
- **AWS** como nube (ECS/EKS o Lambda para servicios, RDS para la base propia,
  API Gateway al frente, colas gestionadas), por ser donde tengo más experiencia
  y por su ecosistema para observabilidad y despliegue.
- **Cache de lectura** para catálogo/stock: mejora la percepción de velocidad y
  reduce presión sobre el Omnichannel.

### Riesgos principales

1. **Dependencia del Omnichannel externo** (disponibilidad, latencia, contrato).
   Mitigación: capa anticorrupción, cache, colas, contratos y monitoreo del SLA.
2. **Consistencia de stock** entre canales (vender algo sin stock real).
   Mitigación: reserva/confirmación contra el Omnichannel en el checkout, no solo
   contra cache.
3. **Publicación en tiendas** (tiempos y políticas de App Store/Play) fuera de
   nuestro control. Mitigación: iniciar el proceso temprano.

---

## Nota sobre el uso de IA

Usé una herramienta de IA (Claude) como apoyo para **ordenar y redactar** este
documento a partir de mis respuestas: la recomendación de nativo, el stack Go/AWS,
el enfoque de BFF/anticorrupción y el plan por fases salen de mi criterio y
experiencia; la IA ayudó a estructurarlo y a pulir la redacción. Puedo sostener
y profundizar cada decisión en la entrevista.
