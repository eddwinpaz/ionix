package handler

import (
	"time"

	"github.com/eddwinpaz/gestor-tareas/internal/domain"
	"github.com/eddwinpaz/gestor-tareas/internal/models"
)

// --- Auth ---

type loginRequest struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required"`
}

type loginResponse struct {
	Token              string      `json:"token"`
	Role               domain.Role `json:"role"`
	MustChangePassword bool        `json:"must_change_password"`
}

type changePasswordRequest struct {
	CurrentPassword string `json:"current_password" binding:"required"`
	NewPassword     string `json:"new_password" binding:"required,min=8"`
}

// --- Usuarios ---

type createUserRequest struct {
	Name     string      `json:"name" binding:"required"`
	Email    string      `json:"email" binding:"required,email"`
	Role     domain.Role `json:"role" binding:"required,oneof=ejecutor auditor"`
	Password string      `json:"password" binding:"required,min=8"`
}

type updateUserRequest struct {
	Name string      `json:"name" binding:"required"`
	Role domain.Role `json:"role" binding:"required,oneof=ejecutor auditor"`
}

type userResponse struct {
	ID                 uint        `json:"id"`
	Name               string      `json:"name"`
	Email              string      `json:"email"`
	Role               domain.Role `json:"role"`
	MustChangePassword bool        `json:"must_change_password"`
}

func toUserResponse(u *models.User) userResponse {
	return userResponse{
		ID:                 u.ID,
		Name:               u.Name,
		Email:              u.Email,
		Role:               u.Role,
		MustChangePassword: u.MustChangePassword,
	}
}

// --- Tareas ---

type createTaskRequest struct {
	Title       string    `json:"title" binding:"required"`
	Description string    `json:"description"`
	DueDate     time.Time `json:"due_date" binding:"required"`
	AssigneeID  uint      `json:"assignee_id" binding:"required"`
}

type updateTaskRequest struct {
	Title       string    `json:"title" binding:"required"`
	Description string    `json:"description"`
	DueDate     time.Time `json:"due_date" binding:"required"`
	AssigneeID  uint      `json:"assignee_id" binding:"required"`
}

type updateStatusRequest struct {
	Status domain.TaskStatus `json:"status" binding:"required"`
}

type commentRequest struct {
	Body string `json:"body" binding:"required"`
}

type commentResponse struct {
	ID        uint      `json:"id"`
	AuthorID  uint      `json:"author_id"`
	Body      string    `json:"body"`
	CreatedAt time.Time `json:"created_at"`
}

type taskResponse struct {
	ID          uint              `json:"id"`
	Title       string            `json:"title"`
	Description string            `json:"description"`
	DueDate     time.Time         `json:"due_date"`
	Status      domain.TaskStatus `json:"status"`
	StatusLabel string            `json:"status_label"`
	AssigneeID  uint              `json:"assignee_id"`
	CreatedByID uint              `json:"created_by_id"`
	Comments    []commentResponse `json:"comments,omitempty"`
}

func toCommentResponse(c models.Comment) commentResponse {
	return commentResponse{ID: c.ID, AuthorID: c.AuthorID, Body: c.Body, CreatedAt: c.CreatedAt}
}

func toTaskResponse(t *models.Task) taskResponse {
	comments := make([]commentResponse, 0, len(t.Comments))
	for _, c := range t.Comments {
		comments = append(comments, toCommentResponse(c))
	}
	return taskResponse{
		ID:          t.ID,
		Title:       t.Title,
		Description: t.Description,
		DueDate:     t.DueDate,
		Status:      t.Status,
		StatusLabel: t.Status.Label(),
		AssigneeID:  t.AssigneeID,
		CreatedByID: t.CreatedByID,
		Comments:    comments,
	}
}

func toTaskListResponse(tasks []models.Task) []taskResponse {
	out := make([]taskResponse, 0, len(tasks))
	for i := range tasks {
		out = append(out, toTaskResponse(&tasks[i]))
	}
	return out
}
