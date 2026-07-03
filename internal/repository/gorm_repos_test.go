package repository_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/eddwinpaz/gestor-tareas/internal/domain"
	"github.com/eddwinpaz/gestor-tareas/internal/models"
	"github.com/eddwinpaz/gestor-tareas/internal/repository"
	"github.com/eddwinpaz/gestor-tareas/internal/testutil"
)

func TestUserRepository_CRUD(t *testing.T) {
	db := testutil.NewDB(t)
	repo := repository.NewUserRepository(db)
	ctx := context.Background()

	user := &models.User{Name: "Ana", Email: "ana@test.local", PasswordHash: "x", Role: domain.RoleEjecutor}
	if err := repo.Create(ctx, user); err != nil {
		t.Fatalf("Create: %v", err)
	}
	if user.ID == 0 {
		t.Fatal("se esperaba un ID asignado")
	}

	got, err := repo.GetByEmail(ctx, "ana@test.local")
	if err != nil {
		t.Fatalf("GetByEmail: %v", err)
	}
	if got.Name != "Ana" {
		t.Errorf("Name = %q, se esperaba Ana", got.Name)
	}

	got.Name = "Ana María"
	if err := repo.Update(ctx, got); err != nil {
		t.Fatalf("Update: %v", err)
	}
	reloaded, _ := repo.GetByID(ctx, got.ID)
	if reloaded.Name != "Ana María" {
		t.Errorf("Update no persistió el nombre")
	}

	if err := repo.Delete(ctx, got.ID); err != nil {
		t.Fatalf("Delete: %v", err)
	}
	if _, err := repo.GetByID(ctx, got.ID); !errors.Is(err, repository.ErrNotFound) {
		t.Errorf("tras borrar se esperaba ErrNotFound, se obtuvo %v", err)
	}
}

func TestUserRepository_GetByEmailNotFound(t *testing.T) {
	repo := repository.NewUserRepository(testutil.NewDB(t))
	if _, err := repo.GetByEmail(context.Background(), "nadie@test.local"); !errors.Is(err, repository.ErrNotFound) {
		t.Errorf("se esperaba ErrNotFound, se obtuvo %v", err)
	}
}

func TestTaskRepository_ListByAssignee(t *testing.T) {
	db := testutil.NewDB(t)
	repo := repository.NewTaskRepository(db)
	ctx := context.Background()
	due := time.Now().UTC().Add(24 * time.Hour)

	tasks := []*models.Task{
		{Title: "T1", DueDate: due, Status: domain.StatusAsignado, AssigneeID: 1, CreatedByID: 99},
		{Title: "T2", DueDate: due, Status: domain.StatusAsignado, AssigneeID: 2, CreatedByID: 99},
		{Title: "T3", DueDate: due, Status: domain.StatusAsignado, AssigneeID: 1, CreatedByID: 99},
	}
	for _, task := range tasks {
		if err := repo.Create(ctx, task); err != nil {
			t.Fatalf("Create: %v", err)
		}
	}

	own, err := repo.ListByAssignee(ctx, 1)
	if err != nil {
		t.Fatalf("ListByAssignee: %v", err)
	}
	if len(own) != 2 {
		t.Errorf("se esperaban 2 tareas del ejecutor 1, se obtuvieron %d", len(own))
	}
}

func TestTaskRepository_PreloadComments(t *testing.T) {
	db := testutil.NewDB(t)
	tasks := repository.NewTaskRepository(db)
	comments := repository.NewCommentRepository(db)
	ctx := context.Background()

	task := &models.Task{Title: "T", DueDate: time.Now().UTC(), Status: domain.StatusAsignado, AssigneeID: 1, CreatedByID: 99}
	if err := tasks.Create(ctx, task); err != nil {
		t.Fatalf("Create tarea: %v", err)
	}
	if err := comments.Create(ctx, &models.Comment{TaskID: task.ID, AuthorID: 1, Body: "hola"}); err != nil {
		t.Fatalf("Create comentario: %v", err)
	}

	got, err := tasks.GetByID(ctx, task.ID)
	if err != nil {
		t.Fatalf("GetByID: %v", err)
	}
	if len(got.Comments) != 1 || got.Comments[0].Body != "hola" {
		t.Errorf("se esperaba 1 comentario precargado, se obtuvo %+v", got.Comments)
	}
}

func TestTokenRepository_RevokeAndCheck(t *testing.T) {
	repo := repository.NewTokenRepository(testutil.NewDB(t))
	ctx := context.Background()

	revoked, err := repo.IsRevoked(ctx, "abc")
	if err != nil {
		t.Fatalf("IsRevoked: %v", err)
	}
	if revoked {
		t.Error("un token nuevo no debería estar revocado")
	}

	if err := repo.Revoke(ctx, "abc", time.Now().UTC().Add(time.Hour)); err != nil {
		t.Fatalf("Revoke: %v", err)
	}
	revoked, _ = repo.IsRevoked(ctx, "abc")
	if !revoked {
		t.Error("tras revocar, el token debería figurar como revocado")
	}
}
