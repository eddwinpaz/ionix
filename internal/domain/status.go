package domain

// TaskStatus es el estado de una tarea. Se persisten códigos canónicos (sin
// acentos ni espacios) para mantener la base de datos limpia; la etiqueta
// legible se resuelve en la capa de presentación con Label().
type TaskStatus string

const (
	StatusAsignado        TaskStatus = "asignado"
	StatusIniciado        TaskStatus = "iniciado"
	StatusEnEspera        TaskStatus = "en_espera"
	StatusFinalizadoExito TaskStatus = "finalizado_exito"
	StatusFinalizadoError TaskStatus = "finalizado_error"
)

// transitions define el flujo de estados del enunciado:
//
//	asignado -> iniciado -> {finalizado_exito, finalizado_error, en_espera}
//	en_espera -> iniciado
//
// Modelar las transiciones como datos permite agregar estados sin tocar la
// lógica de validación (principio abierto/cerrado).
var transitions = map[TaskStatus][]TaskStatus{
	StatusAsignado:        {StatusIniciado},
	StatusIniciado:        {StatusFinalizadoExito, StatusFinalizadoError, StatusEnEspera},
	StatusEnEspera:        {StatusIniciado},
	StatusFinalizadoExito: {},
	StatusFinalizadoError: {},
}

var labels = map[TaskStatus]string{
	StatusAsignado:        "Asignado",
	StatusIniciado:        "Iniciado",
	StatusEnEspera:        "En espera",
	StatusFinalizadoExito: "Finalizado Éxito",
	StatusFinalizadoError: "Finalizado Error",
}

// ValidStatus indica si el valor es un estado conocido.
func ValidStatus(s TaskStatus) bool {
	_, ok := transitions[s]
	return ok
}

// CanTransition indica si se permite pasar de un estado a otro.
func CanTransition(from, to TaskStatus) bool {
	for _, next := range transitions[from] {
		if next == to {
			return true
		}
	}
	return false
}

// Label devuelve la etiqueta legible del estado (para respuestas de la API).
func (s TaskStatus) Label() string {
	if l, ok := labels[s]; ok {
		return l
	}
	return string(s)
}
