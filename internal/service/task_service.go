package service

import (
	"context"
	"time"

	"github.com/eddwinpaz/gestor-tareas/internal/domain"
	"github.com/eddwinpaz/gestor-tareas/internal/models"
	"github.com/eddwinpaz/gestor-tareas/internal/repository"
)

// TaskService concentra las reglas de negocio de las tareas.
type TaskService struct {
	tasks    repository.TaskRepository
	users    repository.UserRepository
	comments repository.CommentRepository
	now      func() time.Time
}

func NewTaskService(tasks repository.TaskRepository, users repository.UserRepository, comments repository.CommentRepository) *TaskService {
	return &TaskService{
		tasks:    tasks,
		users:    users,
		comments: comments,
		now:      func() time.Time { return time.Now().UTC() },
	}
}

type CreateTaskInput struct {
	Title       string
	Description string
	DueDate     time.Time
	AssigneeID  uint
	CreatedByID uint
}

type UpdateTaskInput struct {
	Title       string
	Description string
	DueDate     time.Time
	AssigneeID  uint
}

// Create crea una tarea en estado "asignado" validando que el destinatario
// exista y tenga perfil ejecutor.
func (s *TaskService) Create(ctx context.Context, in CreateTaskInput) (*models.Task, error) {
	if err := s.ensureEjecutor(ctx, in.AssigneeID); err != nil {
		return nil, err
	}

	task := &models.Task{
		Title:       in.Title,
		Description: in.Description,
		DueDate:     in.DueDate.UTC(),
		Status:      domain.StatusAsignado,
		AssigneeID:  in.AssigneeID,
		CreatedByID: in.CreatedByID,
	}
	if err := s.tasks.Create(ctx, task); err != nil {
		return nil, err
	}
	return task, nil
}

// Update modifica una tarea. Solo se permite mientras esté en "asignado".
func (s *TaskService) Update(ctx context.Context, id uint, in UpdateTaskInput) (*models.Task, error) {
	task, err := s.tasks.GetByID(ctx, id)
	if err != nil {
		return nil, mapNotFound(err)
	}
	if task.Status != domain.StatusAsignado {
		return nil, ErrTaskNotEditable
	}
	if err := s.ensureEjecutor(ctx, in.AssigneeID); err != nil {
		return nil, err
	}

	task.Title = in.Title
	task.Description = in.Description
	task.DueDate = in.DueDate.UTC()
	task.AssigneeID = in.AssigneeID
	if err := s.tasks.Update(ctx, task); err != nil {
		return nil, err
	}
	return task, nil
}

// Delete elimina una tarea. Solo se permite mientras esté en "asignado".
func (s *TaskService) Delete(ctx context.Context, id uint) error {
	task, err := s.tasks.GetByID(ctx, id)
	if err != nil {
		return mapNotFound(err)
	}
	if task.Status != domain.StatusAsignado {
		return ErrTaskNotEditable
	}
	return s.tasks.Delete(ctx, id)
}

// List devuelve todas las tareas (admin y auditor).
func (s *TaskService) List(ctx context.Context) ([]models.Task, error) {
	return s.tasks.List(ctx)
}

// ListByAssignee devuelve las tareas de un ejecutor.
func (s *TaskService) ListByAssignee(ctx context.Context, assigneeID uint) ([]models.Task, error) {
	return s.tasks.ListByAssignee(ctx, assigneeID)
}

// Get devuelve el detalle de una tarea (admin y auditor).
func (s *TaskService) Get(ctx context.Context, id uint) (*models.Task, error) {
	task, err := s.tasks.GetByID(ctx, id)
	if err != nil {
		return nil, mapNotFound(err)
	}
	return task, nil
}

// GetOwned devuelve el detalle de una tarea asegurando que pertenezca al
// ejecutor que la solicita.
func (s *TaskService) GetOwned(ctx context.Context, id, ejecutorID uint) (*models.Task, error) {
	task, err := s.tasks.GetByID(ctx, id)
	if err != nil {
		return nil, mapNotFound(err)
	}
	if task.AssigneeID != ejecutorID {
		return nil, ErrForbidden
	}
	return task, nil
}

// UpdateStatus cambia el estado de una tarea propia del ejecutor siguiendo la
// máquina de estados. Si la tarea está vencida no se permite el cambio.
func (s *TaskService) UpdateStatus(ctx context.Context, id, ejecutorID uint, next domain.TaskStatus) (*models.Task, error) {
	task, err := s.tasks.GetByID(ctx, id)
	if err != nil {
		return nil, mapNotFound(err)
	}
	if task.AssigneeID != ejecutorID {
		return nil, ErrForbidden
	}
	if task.IsOverdue(s.now()) {
		return nil, ErrTaskOverdue
	}
	if !domain.CanTransition(task.Status, next) {
		return nil, ErrInvalidTransition
	}

	task.Status = next
	if err := s.tasks.Update(ctx, task); err != nil {
		return nil, err
	}
	return task, nil
}

// AddComment agrega un comentario del ejecutor sobre una tarea propia. El
// enunciado limita esta acción a tareas vencidas.
func (s *TaskService) AddComment(ctx context.Context, id, ejecutorID uint, body string) (*models.Comment, error) {
	task, err := s.tasks.GetByID(ctx, id)
	if err != nil {
		return nil, mapNotFound(err)
	}
	if task.AssigneeID != ejecutorID {
		return nil, ErrForbidden
	}
	if !task.IsOverdue(s.now()) {
		return nil, ErrTaskNotOverdue
	}

	comment := &models.Comment{
		TaskID:   task.ID,
		AuthorID: ejecutorID,
		Body:     body,
	}
	if err := s.comments.Create(ctx, comment); err != nil {
		return nil, err
	}
	return comment, nil
}

// ensureEjecutor valida que el usuario exista y tenga perfil ejecutor.
func (s *TaskService) ensureEjecutor(ctx context.Context, userID uint) error {
	user, err := s.users.GetByID(ctx, userID)
	if err != nil {
		return ErrAssigneeNotEjecutor
	}
	if user.Role != domain.RoleEjecutor {
		return ErrAssigneeNotEjecutor
	}
	return nil
}
