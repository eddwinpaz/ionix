package service_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/eddwinpaz/gestor-tareas/internal/auth"
	"github.com/eddwinpaz/gestor-tareas/internal/domain"
	"github.com/eddwinpaz/gestor-tareas/internal/models"
	"github.com/eddwinpaz/gestor-tareas/internal/repository"
	"github.com/eddwinpaz/gestor-tareas/internal/service"
	"github.com/eddwinpaz/gestor-tareas/internal/testutil"
	"gorm.io/gorm"
)

func seedUser(t *testing.T, db *gorm.DB, email, password string, mustChange bool) *models.User {
	t.Helper()
	hash, err := auth.HashPassword(password)
	if err != nil {
		t.Fatalf("hash: %v", err)
	}
	user := &models.User{Name: "Test", Email: email, PasswordHash: hash, Role: domain.RoleEjecutor, MustChangePassword: mustChange}
	if err := db.Create(user).Error; err != nil {
		t.Fatalf("seed usuario: %v", err)
	}
	return user
}

func newAuthService(db *gorm.DB) (*service.AuthService, repository.TokenRepository) {
	tokens := repository.NewTokenRepository(db)
	tm := auth.NewTokenManager("secreto-de-prueba", time.Hour)
	return service.NewAuthService(repository.NewUserRepository(db), tokens, tm), tokens
}

func TestAuthService_Login(t *testing.T) {
	db := testutil.NewDB(t)
	seedUser(t, db, "user@test.local", "password123", false)
	svc, _ := newAuthService(db)
	ctx := context.Background()

	tests := []struct {
		name     string
		email    string
		password string
		wantErr  error
	}{
		{"credenciales correctas", "user@test.local", "password123", nil},
		{"contraseña incorrecta", "user@test.local", "otra", service.ErrInvalidCredentials},
		{"email inexistente", "nadie@test.local", "password123", service.ErrInvalidCredentials},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			token, user, err := svc.Login(ctx, tt.email, tt.password)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("error = %v, se esperaba %v", err, tt.wantErr)
			}
			if tt.wantErr == nil && (token == "" || user == nil) {
				t.Error("se esperaba un token y un usuario")
			}
		})
	}
}

func TestAuthService_ChangePassword(t *testing.T) {
	db := testutil.NewDB(t)
	user := seedUser(t, db, "user@test.local", "vieja123", true)
	svc, _ := newAuthService(db)
	ctx := context.Background()

	if err := svc.ChangePassword(ctx, user.ID, "incorrecta", "nueva1234"); !errors.Is(err, service.ErrInvalidCredentials) {
		t.Fatalf("con contraseña actual incorrecta se esperaba ErrInvalidCredentials, se obtuvo %v", err)
	}

	if err := svc.ChangePassword(ctx, user.ID, "vieja123", "nueva1234"); err != nil {
		t.Fatalf("ChangePassword: %v", err)
	}

	// La nueva contraseña funciona y se limpió la marca temporal.
	_, updated, err := svc.Login(ctx, "user@test.local", "nueva1234")
	if err != nil {
		t.Fatalf("login con la nueva contraseña: %v", err)
	}
	if updated.MustChangePassword {
		t.Error("must_change_password debería quedar en false tras el cambio")
	}
}

func TestAuthService_Logout(t *testing.T) {
	db := testutil.NewDB(t)
	svc, tokens := newAuthService(db)
	ctx := context.Background()

	if err := svc.Logout(ctx, "jti-123", time.Now().UTC().Add(time.Hour)); err != nil {
		t.Fatalf("Logout: %v", err)
	}
	revoked, err := tokens.IsRevoked(ctx, "jti-123")
	if err != nil {
		t.Fatalf("IsRevoked: %v", err)
	}
	if !revoked {
		t.Error("tras el logout el token debería estar revocado")
	}
}
