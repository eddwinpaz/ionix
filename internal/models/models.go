package models

import (
	"time"

	"github.com/eddwinpaz/gestor-tareas/internal/domain"
	"gorm.io/gorm"
)

// User es un usuario del sistema con uno de los tres perfiles.
type User struct {
	ID                 uint           `gorm:"primaryKey" json:"id"`
	Name               string         `gorm:"not null" json:"name"`
	Email              string         `gorm:"uniqueIndex;not null" json:"email"`
	PasswordHash       string         `gorm:"not null" json:"-"`
	Role               domain.Role    `gorm:"not null" json:"role"`
	MustChangePassword bool           `gorm:"not null;default:false" json:"must_change_password"`
	CreatedAt          time.Time      `json:"created_at"`
	UpdatedAt          time.Time      `json:"updated_at"`
	DeletedAt          gorm.DeletedAt `gorm:"index" json:"-"`
}

// Task es una tarea asignada a un usuario ejecutor.
type Task struct {
	ID          uint              `gorm:"primaryKey" json:"id"`
	Title       string            `gorm:"not null" json:"title"`
	Description string            `json:"description"`
	DueDate     time.Time         `gorm:"not null" json:"due_date"`
	Status      domain.TaskStatus `gorm:"not null" json:"status"`
	AssigneeID  uint              `gorm:"not null;index" json:"assignee_id"`
	CreatedByID uint              `gorm:"not null" json:"created_by_id"`
	Comments    []Comment         `json:"comments,omitempty"`
	CreatedAt   time.Time         `json:"created_at"`
	UpdatedAt   time.Time         `json:"updated_at"`
	DeletedAt   gorm.DeletedAt    `gorm:"index" json:"-"`
}

// IsOverdue indica si la tarea ya venció respecto a la hora recibida (en UTC).
func (t Task) IsOverdue(now time.Time) bool {
	return t.DueDate.Before(now)
}

// Comment es un comentario que un ejecutor deja sobre una tarea vencida.
type Comment struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	TaskID    uint      `gorm:"not null;index" json:"task_id"`
	AuthorID  uint      `gorm:"not null" json:"author_id"`
	Body      string    `gorm:"not null" json:"body"`
	CreatedAt time.Time `json:"created_at"`
}

// RevokedToken guarda los identificadores (jti) de tokens invalidados por
// logout, hasta su expiración. Es la denylist que permite cerrar sesión
// aunque el JWT sea stateless.
type RevokedToken struct {
	JTI       string    `gorm:"primaryKey" json:"jti"`
	ExpiresAt time.Time `gorm:"index" json:"expires_at"`
	CreatedAt time.Time `json:"created_at"`
}
