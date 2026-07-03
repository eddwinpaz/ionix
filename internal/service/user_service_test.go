package service_test

import (
	"context"
	"errors"
	"testing"

	"github.com/eddwinpaz/gestor-tareas/internal/domain"
	"github.com/eddwinpaz/gestor-tareas/internal/repository"
	"github.com/eddwinpaz/gestor-tareas/internal/service"
	"github.com/eddwinpaz/gestor-tareas/internal/testutil"
)

func TestUserService_Create(t *testing.T) {
	db := testutil.NewDB(t)
	svc := service.NewUserService(repository.NewUserRepository(db))
	ctx := context.Background()

	tests := []struct {
		name    string
		input   service.CreateUserInput
		wantErr error
	}{
		{
			name:    "crea ejecutor",
			input:   service.CreateUserInput{Name: "Eje", Email: "eje@test.local", Role: domain.RoleEjecutor, Password: "password123"},
			wantErr: nil,
		},
		{
			name:    "crea auditor",
			input:   service.CreateUserInput{Name: "Aud", Email: "aud@test.local", Role: domain.RoleAuditor, Password: "password123"},
			wantErr: nil,
		},
		{
			name:    "rechaza crear administrador",
			input:   service.CreateUserInput{Name: "Adm", Email: "adm@test.local", Role: domain.RoleAdmin, Password: "password123"},
			wantErr: service.ErrRoleNotAssignable,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			user, err := svc.Create(ctx, tt.input)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("error = %v, se esperaba %v", err, tt.wantErr)
			}
			if tt.wantErr == nil {
				if !user.MustChangePassword {
					t.Error("un usuario nuevo debe nacer con contraseña temporal (must_change_password=true)")
				}
			}
		})
	}
}

func TestUserService_CreateDuplicateEmail(t *testing.T) {
	db := testutil.NewDB(t)
	svc := service.NewUserService(repository.NewUserRepository(db))
	ctx := context.Background()

	in := service.CreateUserInput{Name: "Eje", Email: "dup@test.local", Role: domain.RoleEjecutor, Password: "password123"}
	if _, err := svc.Create(ctx, in); err != nil {
		t.Fatalf("primer alta: %v", err)
	}
	if _, err := svc.Create(ctx, in); !errors.Is(err, service.ErrEmailTaken) {
		t.Errorf("con email duplicado se esperaba ErrEmailTaken, se obtuvo %v", err)
	}
}

func TestUserService_UpdateRejectsAdminPromotion(t *testing.T) {
	db := testutil.NewDB(t)
	svc := service.NewUserService(repository.NewUserRepository(db))
	ctx := context.Background()

	user, err := svc.Create(ctx, service.CreateUserInput{Name: "Eje", Email: "eje@test.local", Role: domain.RoleEjecutor, Password: "password123"})
	if err != nil {
		t.Fatalf("alta: %v", err)
	}

	if _, err := svc.Update(ctx, user.ID, service.UpdateUserInput{Name: "Eje", Role: domain.RoleAdmin}); !errors.Is(err, service.ErrRoleNotAssignable) {
		t.Errorf("promover a admin vía update debería fallar con ErrRoleNotAssignable, se obtuvo %v", err)
	}
}
