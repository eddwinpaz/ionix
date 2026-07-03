package repository

import (
	"context"
	"errors"
	"time"

	"github.com/eddwinpaz/gestor-tareas/internal/models"
)

// ErrNotFound se devuelve cuando un registro no existe. Aísla a los servicios
// del error específico de GORM.
var ErrNotFound = errors.New("registro no encontrado")

// UserRepository define el acceso a datos de usuarios.
type UserRepository interface {
	Create(ctx context.Context, u *models.User) error
	GetByID(ctx context.Context, id uint) (*models.User, error)
	GetByEmail(ctx context.Context, email string) (*models.User, error)
	List(ctx context.Context) ([]models.User, error)
	Update(ctx context.Context, u *models.User) error
	Delete(ctx context.Context, id uint) error
}

// TaskRepository define el acceso a datos de tareas.
type TaskRepository interface {
	Create(ctx context.Context, t *models.Task) error
	GetByID(ctx context.Context, id uint) (*models.Task, error)
	List(ctx context.Context) ([]models.Task, error)
	ListByAssignee(ctx context.Context, assigneeID uint) ([]models.Task, error)
	Update(ctx context.Context, t *models.Task) error
	Delete(ctx context.Context, id uint) error
}

// CommentRepository define el acceso a datos de comentarios.
type CommentRepository interface {
	Create(ctx context.Context, c *models.Comment) error
}

// TokenRepository maneja la denylist de tokens revocados (logout).
type TokenRepository interface {
	Revoke(ctx context.Context, jti string, expiresAt time.Time) error
	IsRevoked(ctx context.Context, jti string) (bool, error)
}
