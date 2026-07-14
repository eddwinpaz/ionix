# Ejercicio 3 — Buenas prácticas para liderar el equipo

> Contexto: me piden liderar un equipo de desarrolladores **junior/middle** para
> construir la app mobile del Ejercicio 2 (Maletas Martínez). Estas son las
> prácticas que efectivamente sugeriría, ordenadas por diseño, desarrollo y
> metodología. Escribo desde mi experiencia liderando equipos con **Scrum** y
> como referente técnico; no busco una lista enciclopédica, sino lo que de verdad
> aplico y por qué.

Un principio que me guía liderando gente junior/middle: **las buenas prácticas se
enseñan haciéndolas visibles, no imponiéndolas por decreto.** El objetivo no es
solo entregar la app, es que el equipo salga mejor de lo que entró.

---

## Diseño

- **Arquitectura en capas con dependencias claras.** Igual que en el Ejercicio 1
  (`handler → service → repository`), que el dominio no dependa de detalles de
  infraestructura. Para juniors esto es oro: da un lugar obvio donde poner cada
  cosa y reduce el "¿dónde va este código?".
- **Contratos antes que implementación.** Definir primero el contrato del BFF y
  el de integración con el Omnichannel. Que front y back puedan avanzar en
  paralelo contra un contrato acordado (y mocks), no esperándose mutuamente.
- **Modelar el dominio de forma explícita.** Estados, roles y reglas como datos o
  tipos, no como `if` repartidos por todo el código (mismo criterio que usé para
  la máquina de estados de las tareas).
- **Consistencia sobre preferencia personal.** Un estilo y unas convenciones
  acordadas por el equipo pesan más que la opinión de cada uno. La consistencia
  es lo que hace que un junior pueda leer el código de un middle sin fricción.
- **Simplicidad primero (YAGNI).** No meter microservicios, capas ni
  abstracciones "por si acaso". Empezar simple y separar cuando el dolor real lo
  justifique.

## Desarrollo

- **Control de versiones con ramas cortas y PRs pequeños.** Nada de ramas que
  viven dos semanas. PRs chicos, revisables en 15–20 min, con descripción del
  *qué* y el *por qué*.
- **Code review como herramienta de enseñanza, no de control.** Reviso para que
  el código mejore *y* para que la persona aprenda: comentarios que explican el
  porqué, distinguiendo lo bloqueante de lo opcional (un simple `nit:` ayuda).
  Con juniors, a veces el review es una charla de 10 minutos, no 20 comentarios.
- **Pruebas desde el inicio, no al final.** Unitarias en la lógica de negocio y
  de integración en las fronteras (como los tests contra SQLite en memoria del
  Ejercicio 1). No busco cobertura por la cobertura; busco tests que den
  confianza para cambiar código sin miedo.
- **CI/CD desde el día uno.** Que cada PR corra build, lint, `vet`/formato y
  tests automáticamente. La máquina hace cumplir los estándares para que el
  review humano se dedique a lo que importa.
- **Definition of Done compartida.** "Terminado" = código + tests + review
  aprobado + integrado + funcionando en staging. Que no sea ambiguo.
- **Seguridad como práctica de rutina.** Nada de secretos en el repo
  (`.env` fuera de git), validación de entrada, dependencias actualizadas.
  Enseñarlo con el ejemplo, en cada PR, no como una charla aparte.
- **Documentación mínima pero viva.** Un `README` que permita levantar el
  proyecto con un comando y explique las decisiones. La mejor documentación es
  código legible y nombres claros.

## Metodología

- **Scrum con sprints cortos** (una a dos semanas). Es lo que uso y funciona bien
  con equipos junior/middle porque da ritmo y puntos de corrección frecuentes.
  Lo importante no es la ceremonia por la ceremonia, sino el **feedback
  temprano**.
- **Historias de usuario pequeñas y bien definidas.** Para juniors, una tarea
  ambigua es una trampa. Invierto tiempo en refinar el backlog para que cada
  ticket tenga criterios de aceptación claros.
- **Dailies enfocadas en desbloquear.** No un reporte de estado, sino detectar
  quién está trabado para ayudarlo hoy, no en la retro.
- **Retrospectivas que cambian algo.** Una retro que no produce una acción
  concreta es una queja colectiva. Salgo de cada retro con 1–2 mejoras accionables.
- **Pair programming y mentoría dirigida.** Emparejar un middle con un junior en
  tareas complejas. Es la forma más rápida de subir el nivel del equipo y de
  repartir el conocimiento (evitar el "bus factor" de uno).
- **Estimación colaborativa.** Estimar en equipo (planning poker o similar) para
  que el compromiso sea colectivo y para que las estimaciones no las cargue una
  sola persona.
- **Ambiente psicológicamente seguro.** Que preguntar no dé vergüenza y que
  romper algo en staging sea parte de aprender, no motivo de reto. Un equipo que
  tiene miedo de equivocarse esconde los problemas hasta que explotan.

---

## Lo que priorizaría si tuviera que elegir tres

Porque en la práctica no se puede imponer todo el primer día:

1. **PRs pequeños + code review formativo** — sube la calidad y enseña al mismo tiempo.
2. **CI con tests y lint automáticos** — hace cumplir los estándares sin desgaste humano.
3. **Sprints cortos con tickets bien definidos** — da ritmo y evita que los juniors se pierdan.

El resto se va incorporando a medida que el equipo madura.

---

## Nota sobre el uso de IA

Usé IA (Claude) para **redactar y ordenar** estas prácticas a partir de mi
experiencia liderando con Scrum y como referente técnico. El criterio —qué
priorizar con un equipo junior/middle, el enfoque del review como enseñanza, la
simplicidad primero— es mío y lo puedo defender y ejemplificar en la entrevista.
