package handler

import (
	"net/http"

	"github.com/eddwinpaz/gestor-tareas/internal/domain"
	"github.com/eddwinpaz/gestor-tareas/internal/middleware"
	"github.com/eddwinpaz/gestor-tareas/internal/models"
	"github.com/eddwinpaz/gestor-tareas/internal/service"
	"github.com/gin-gonic/gin"
)

// TaskHandler expone las operaciones sobre tareas para los tres perfiles.
type TaskHandler struct {
	tasks *service.TaskService
}

func NewTaskHandler(tasks *service.TaskService) *TaskHandler {
	return &TaskHandler{tasks: tasks}
}

// Create da de alta una tarea (admin).
func (h *TaskHandler) Create(c *gin.Context) {
	var req createTaskRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		badRequest(c, "datos de tarea inválidos: título, fecha de vencimiento y ejecutor son obligatorios")
		return
	}

	task, err := h.tasks.Create(c.Request.Context(), service.CreateTaskInput{
		Title:       req.Title,
		Description: req.Description,
		DueDate:     req.DueDate,
		AssigneeID:  req.AssigneeID,
		CreatedByID: middleware.UserIDFrom(c),
	})
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusCreated, toTaskResponse(task))
}

// List devuelve las tareas: el ejecutor ve solo las suyas; admin y auditor,
// todas.
func (h *TaskHandler) List(c *gin.Context) {
	ctx := c.Request.Context()

	if middleware.RoleFrom(c) == domain.RoleEjecutor {
		tasks, err := h.tasks.ListByAssignee(ctx, middleware.UserIDFrom(c))
		if err != nil {
			respondError(c, err)
			return
		}
		c.JSON(http.StatusOK, toTaskListResponse(tasks))
		return
	}

	tasks, err := h.tasks.List(ctx)
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, toTaskListResponse(tasks))
}

// Get devuelve el detalle de una tarea; el ejecutor solo puede ver las suyas.
func (h *TaskHandler) Get(c *gin.Context) {
	id, ok := idParam(c, "id")
	if !ok {
		badRequest(c, "id inválido")
		return
	}
	ctx := c.Request.Context()

	var task *models.Task
	var err error
	if middleware.RoleFrom(c) == domain.RoleEjecutor {
		task, err = h.tasks.GetOwned(ctx, id, middleware.UserIDFrom(c))
	} else {
		task, err = h.tasks.Get(ctx, id)
	}
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, toTaskResponse(task))
}

// Update modifica una tarea (admin, solo si está en estado asignado).
func (h *TaskHandler) Update(c *gin.Context) {
	id, ok := idParam(c, "id")
	if !ok {
		badRequest(c, "id inválido")
		return
	}

	var req updateTaskRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		badRequest(c, "datos de tarea inválidos")
		return
	}

	task, err := h.tasks.Update(c.Request.Context(), id, service.UpdateTaskInput{
		Title:       req.Title,
		Description: req.Description,
		DueDate:     req.DueDate,
		AssigneeID:  req.AssigneeID,
	})
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, toTaskResponse(task))
}

// Delete elimina una tarea (admin, solo si está en estado asignado).
func (h *TaskHandler) Delete(c *gin.Context) {
	id, ok := idParam(c, "id")
	if !ok {
		badRequest(c, "id inválido")
		return
	}
	if err := h.tasks.Delete(c.Request.Context(), id); err != nil {
		respondError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

// UpdateStatus cambia el estado de una tarea propia (ejecutor).
func (h *TaskHandler) UpdateStatus(c *gin.Context) {
	id, ok := idParam(c, "id")
	if !ok {
		badRequest(c, "id inválido")
		return
	}

	var req updateStatusRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		badRequest(c, "el estado es obligatorio")
		return
	}
	if !domain.ValidStatus(req.Status) {
		badRequest(c, "estado desconocido")
		return
	}

	task, err := h.tasks.UpdateStatus(c.Request.Context(), id, middleware.UserIDFrom(c), req.Status)
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, toTaskResponse(task))
}

// AddComment agrega un comentario sobre una tarea propia y vencida (ejecutor).
func (h *TaskHandler) AddComment(c *gin.Context) {
	id, ok := idParam(c, "id")
	if !ok {
		badRequest(c, "id inválido")
		return
	}

	var req commentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		badRequest(c, "el comentario no puede estar vacío")
		return
	}

	comment, err := h.tasks.AddComment(c.Request.Context(), id, middleware.UserIDFrom(c), req.Body)
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusCreated, toCommentResponse(*comment))
}
