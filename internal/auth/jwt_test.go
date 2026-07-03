package auth

import (
	"testing"
	"time"

	"github.com/eddwinpaz/gestor-tareas/internal/domain"
)

func TestTokenManager_GenerateAndParse(t *testing.T) {
	tm := NewTokenManager("secreto", time.Hour)
	now := time.Now().UTC()

	token, jti, err := tm.Generate(7, domain.RoleAdmin, now)
	if err != nil {
		t.Fatalf("Generate: %v", err)
	}

	claims, err := tm.Parse(token)
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	if claims.UserID != 7 || claims.Role != domain.RoleAdmin {
		t.Errorf("claims = %+v, se esperaba uid=7 role=admin", claims)
	}
	if claims.ID != jti {
		t.Errorf("jti = %q, se esperaba %q", claims.ID, jti)
	}
}

func TestTokenManager_ParseRejects(t *testing.T) {
	tm := NewTokenManager("secreto", time.Hour)
	now := time.Now().UTC()
	valid, _, _ := tm.Generate(1, domain.RoleEjecutor, now)

	expiredTM := NewTokenManager("secreto", -time.Hour)
	expired, _, _ := expiredTM.Generate(1, domain.RoleEjecutor, now)

	otherSecret := NewTokenManager("otro-secreto", time.Hour)

	tests := []struct {
		name  string
		token string
		tm    *TokenManager
	}{
		{"token corrupto", "esto.no.es.un.jwt", tm},
		{"token vacío", "", tm},
		{"token expirado", expired, tm},
		{"firmado con otro secreto", valid, otherSecret},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := tt.tm.Parse(tt.token); err != ErrInvalidToken {
				t.Errorf("se esperaba ErrInvalidToken, se obtuvo %v", err)
			}
		})
	}
}
