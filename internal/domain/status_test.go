package domain

import "testing"

func TestCanTransition(t *testing.T) {
	tests := []struct {
		name string
		from TaskStatus
		to   TaskStatus
		want bool
	}{
		{"asignado inicia", StatusAsignado, StatusIniciado, true},
		{"asignado no salta a finalizado", StatusAsignado, StatusFinalizadoExito, false},
		{"iniciado finaliza con éxito", StatusIniciado, StatusFinalizadoExito, true},
		{"iniciado finaliza con error", StatusIniciado, StatusFinalizadoError, true},
		{"iniciado pasa a en espera", StatusIniciado, StatusEnEspera, true},
		{"en espera vuelve a iniciado", StatusEnEspera, StatusIniciado, true},
		{"en espera no finaliza directo", StatusEnEspera, StatusFinalizadoExito, false},
		{"finalizado éxito es terminal", StatusFinalizadoExito, StatusIniciado, false},
		{"finalizado error es terminal", StatusFinalizadoError, StatusIniciado, false},
		{"no se permite quedarse igual", StatusIniciado, StatusIniciado, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := CanTransition(tt.from, tt.to); got != tt.want {
				t.Errorf("CanTransition(%s, %s) = %v, se esperaba %v", tt.from, tt.to, got, tt.want)
			}
		})
	}
}

func TestValidStatus(t *testing.T) {
	tests := []struct {
		status TaskStatus
		want   bool
	}{
		{StatusAsignado, true},
		{StatusIniciado, true},
		{StatusEnEspera, true},
		{StatusFinalizadoExito, true},
		{StatusFinalizadoError, true},
		{"inexistente", false},
		{"", false},
	}

	for _, tt := range tests {
		t.Run(string(tt.status), func(t *testing.T) {
			if got := ValidStatus(tt.status); got != tt.want {
				t.Errorf("ValidStatus(%s) = %v, se esperaba %v", tt.status, got, tt.want)
			}
		})
	}
}

func TestStatusLabel(t *testing.T) {
	if got := StatusFinalizadoExito.Label(); got != "Finalizado Éxito" {
		t.Errorf("Label() = %q, se esperaba %q", got, "Finalizado Éxito")
	}
}
