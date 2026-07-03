package handler

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/eddwinpaz/gestor-tareas/internal/service"
	"github.com/gin-gonic/gin"
)

// idParam lee un parámetro de ruta numérico (por ejemplo :id).
func idParam(c *gin.Context, name string) (uint, bool) {
	v, err := strconv.ParseUint(c.Param(name), 10, 64)
	if err != nil {
		return 0, false
	}
	return uint(v), true
}

// statusFor traduce un error de negocio al código HTTP correspondiente.
func statusFor(err error) int {
	switch {
	case errors.Is(err, service.ErrInvalidCredentials):
		return http.StatusUnauthorized
	case errors.Is(err, service.ErrForbidden):
		return http.StatusForbidden
	case errors.Is(err, service.ErrNotFound):
		return http.StatusNotFound
	case errors.Is(err, service.ErrEmailTaken):
		return http.StatusConflict
	case errors.Is(err, service.ErrTaskNotEditable),
		errors.Is(err, service.ErrInvalidTransition),
		errors.Is(err, service.ErrTaskOverdue),
		errors.Is(err, service.ErrTaskNotOverdue):
		return http.StatusConflict
	case errors.Is(err, service.ErrRoleNotAssignable),
		errors.Is(err, service.ErrAssigneeNotEjecutor):
		return http.StatusBadRequest
	default:
		return http.StatusInternalServerError
	}
}

// respondError escribe un error como JSON con el código adecuado.
func respondError(c *gin.Context, err error) {
	status := statusFor(err)
	msg := err.Error()
	if status == http.StatusInternalServerError {
		msg = "error interno del servidor"
	}
	c.JSON(status, gin.H{"error": msg})
}

// badRequest responde un 400 con un mensaje (validación de entrada).
func badRequest(c *gin.Context, msg string) {
	c.JSON(http.StatusBadRequest, gin.H{"error": msg})
}
