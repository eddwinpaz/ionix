package service

import "errors"

// Errores de negocio que la capa HTTP traduce a códigos de estado.
var (
	ErrInvalidCredentials  = errors.New("credenciales inválidas")
	ErrEmailTaken          = errors.New("el email ya está registrado")
	ErrRoleNotAssignable   = errors.New("solo se pueden asignar los roles ejecutor o auditor")
	ErrAssigneeNotEjecutor = errors.New("la tarea solo puede asignarse a un usuario ejecutor")
	ErrTaskNotEditable     = errors.New("solo se puede modificar o eliminar una tarea en estado asignado")
	ErrInvalidTransition   = errors.New("transición de estado no permitida")
	ErrTaskOverdue         = errors.New("la tarea está vencida y no admite esta acción")
	ErrTaskNotOverdue      = errors.New("solo se pueden comentar tareas vencidas")
	ErrForbidden           = errors.New("no tiene permisos sobre este recurso")
	ErrNotFound            = errors.New("recurso no encontrado")
)
