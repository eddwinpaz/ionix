package service_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/eddwinpaz/gestor-tareas/internal/domain"
	"github.com/eddwinpaz/gestor-tareas/internal/models"
	"github.com/eddwinpaz/gestor-tareas/internal/repository"
	"github.com/eddwinpaz/gestor-tareas/internal/service"
	"github.com/eddwinpaz/gestor-tareas/internal/testutil"
	"gorm.io/gorm"
)

func newTaskService(db *gorm.DB) *service.TaskService {
	return service.NewTaskService(
		repository.NewTaskRepository(db),
		repository.NewUserRepository(db),
		repository.NewCommentRepository(db),
	)
}

func seedRole(t *testing.T, db *gorm.DB, email string, role domain.Role) *models.User {
	t.Helper()
	user := &models.User{Name: "U", Email: email, PasswordHash: "x", Role: role}
	if err := db.Create(user).Error; err != nil {
		t.Fatalf("seed %s: %v", role, err)
	}
	return user
}

func future() time.Time { return time.Now().UTC().Add(24 * time.Hour) }
func past() time.Time   { return time.Now().UTC().Add(-1 * time.Hour) }

func TestTaskService_CreateValidatesAssignee(t *testing.T) {
	db := testutil.NewDB(t)
	svc := newTaskService(db)
	ctx := context.Background()

	ejecutor := seedRole(t, db, "eje@test.local", domain.RoleEjecutor)
	auditor := seedRole(t, db, "aud@test.local", domain.RoleAuditor)

	tests := []struct {
		name       string
		assigneeID uint
		wantErr    error
	}{
		{"asigna a ejecutor", ejecutor.ID, nil},
		{"rechaza asignar a auditor", auditor.ID, service.ErrAssigneeNotEjecutor},
		{"rechaza asignar a inexistente", 9999, service.ErrAssigneeNotEjecutor},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := svc.Create(ctx, service.CreateTaskInput{
				Title: "T", DueDate: future(), AssigneeID: tt.assigneeID, CreatedByID: 1,
			})
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("error = %v, se esperaba %v", err, tt.wantErr)
			}
		})
	}
}

func TestTaskService_UpdateAndDeleteOnlyWhenAsignado(t *testing.T) {
	db := testutil.NewDB(t)
	svc := newTaskService(db)
	ctx := context.Background()
	eje := seedRole(t, db, "eje@test.local", domain.RoleEjecutor)

	task, err := svc.Create(ctx, service.CreateTaskInput{Title: "T", DueDate: future(), AssigneeID: eje.ID, CreatedByID: 1})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}

	// En estado asignado se puede editar.
	if _, err := svc.Update(ctx, task.ID, service.UpdateTaskInput{Title: "T2", DueDate: future(), AssigneeID: eje.ID}); err != nil {
		t.Fatalf("Update en asignado debería funcionar: %v", err)
	}

	// El ejecutor la inicia -> ya no es editable ni eliminable.
	if _, err := svc.UpdateStatus(ctx, task.ID, eje.ID, domain.StatusIniciado); err != nil {
		t.Fatalf("UpdateStatus: %v", err)
	}
	if _, err := svc.Update(ctx, task.ID, service.UpdateTaskInput{Title: "T3", DueDate: future(), AssigneeID: eje.ID}); !errors.Is(err, service.ErrTaskNotEditable) {
		t.Errorf("Update fuera de asignado debería fallar, se obtuvo %v", err)
	}
	if err := svc.Delete(ctx, task.ID); !errors.Is(err, service.ErrTaskNotEditable) {
		t.Errorf("Delete fuera de asignado debería fallar, se obtuvo %v", err)
	}
}

func TestTaskService_StatusFlow(t *testing.T) {
	db := testutil.NewDB(t)
	svc := newTaskService(db)
	ctx := context.Background()
	eje := seedRole(t, db, "eje@test.local", domain.RoleEjecutor)

	task, err := svc.Create(ctx, service.CreateTaskInput{Title: "T", DueDate: future(), AssigneeID: eje.ID, CreatedByID: 1})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}

	// Recorre el flujo válido completo.
	flow := []domain.TaskStatus{
		domain.StatusIniciado,
		domain.StatusEnEspera,
		domain.StatusIniciado,
		domain.StatusFinalizadoExito,
	}
	for _, next := range flow {
		if _, err := svc.UpdateStatus(ctx, task.ID, eje.ID, next); err != nil {
			t.Fatalf("transición a %s falló: %v", next, err)
		}
	}

	// Desde un estado terminal ya no se puede avanzar.
	if _, err := svc.UpdateStatus(ctx, task.ID, eje.ID, domain.StatusIniciado); !errors.Is(err, service.ErrInvalidTransition) {
		t.Errorf("transición desde estado terminal debería fallar, se obtuvo %v", err)
	}
}

func TestTaskService_StatusRules(t *testing.T) {
	db := testutil.NewDB(t)
	svc := newTaskService(db)
	ctx := context.Background()
	eje := seedRole(t, db, "eje@test.local", domain.RoleEjecutor)
	otro := seedRole(t, db, "otro@test.local", domain.RoleEjecutor)

	// Tarea vencida: no admite cambio de estado.
	vencida, _ := svc.Create(ctx, service.CreateTaskInput{Title: "V", DueDate: past(), AssigneeID: eje.ID, CreatedByID: 1})
	if _, err := svc.UpdateStatus(ctx, vencida.ID, eje.ID, domain.StatusIniciado); !errors.Is(err, service.ErrTaskOverdue) {
		t.Errorf("tarea vencida debería bloquear el cambio de estado, se obtuvo %v", err)
	}

	// Tarea de otro ejecutor: no se puede tocar (ownership).
	ajena, _ := svc.Create(ctx, service.CreateTaskInput{Title: "A", DueDate: future(), AssigneeID: eje.ID, CreatedByID: 1})
	if _, err := svc.UpdateStatus(ctx, ajena.ID, otro.ID, domain.StatusIniciado); !errors.Is(err, service.ErrForbidden) {
		t.Errorf("cambiar el estado de una tarea ajena debería fallar, se obtuvo %v", err)
	}

	// Transición inválida.
	valida, _ := svc.Create(ctx, service.CreateTaskInput{Title: "OK", DueDate: future(), AssigneeID: eje.ID, CreatedByID: 1})
	if _, err := svc.UpdateStatus(ctx, valida.ID, eje.ID, domain.StatusFinalizadoExito); !errors.Is(err, service.ErrInvalidTransition) {
		t.Errorf("saltar de asignado a finalizado debería fallar, se obtuvo %v", err)
	}
}

func TestTaskService_AddComment(t *testing.T) {
	db := testutil.NewDB(t)
	svc := newTaskService(db)
	ctx := context.Background()
	eje := seedRole(t, db, "eje@test.local", domain.RoleEjecutor)
	otro := seedRole(t, db, "otro@test.local", domain.RoleEjecutor)

	// Solo se comenta una tarea vencida.
	vigente, _ := svc.Create(ctx, service.CreateTaskInput{Title: "V", DueDate: future(), AssigneeID: eje.ID, CreatedByID: 1})
	if _, err := svc.AddComment(ctx, vigente.ID, eje.ID, "hola"); !errors.Is(err, service.ErrTaskNotOverdue) {
		t.Errorf("comentar una tarea no vencida debería fallar, se obtuvo %v", err)
	}

	vencida, _ := svc.Create(ctx, service.CreateTaskInput{Title: "V2", DueDate: past(), AssigneeID: eje.ID, CreatedByID: 1})
	if _, err := svc.AddComment(ctx, vencida.ID, eje.ID, "comentario"); err != nil {
		t.Fatalf("comentar una tarea vencida propia debería funcionar: %v", err)
	}

	// Ownership también aplica a los comentarios.
	if _, err := svc.AddComment(ctx, vencida.ID, otro.ID, "intruso"); !errors.Is(err, service.ErrForbidden) {
		t.Errorf("comentar una tarea ajena debería fallar, se obtuvo %v", err)
	}
}
