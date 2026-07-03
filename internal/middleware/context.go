package middleware

import (
	"time"

	"github.com/eddwinpaz/gestor-tareas/internal/domain"
	"github.com/gin-gonic/gin"
)

// UserIDFrom devuelve el ID del usuario autenticado.
func UserIDFrom(c *gin.Context) uint {
	if v, ok := c.Get(ctxUserID); ok {
		if id, ok := v.(uint); ok {
			return id
		}
	}
	return 0
}

// RoleFrom devuelve el rol del usuario autenticado.
func RoleFrom(c *gin.Context) domain.Role {
	if v, ok := c.Get(ctxRole); ok {
		if r, ok := v.(domain.Role); ok {
			return r
		}
	}
	return ""
}

// JTIFrom devuelve el identificador del token actual (para el logout).
func JTIFrom(c *gin.Context) string {
	if v, ok := c.Get(ctxJTI); ok {
		if s, ok := v.(string); ok {
			return s
		}
	}
	return ""
}

// ExpFrom devuelve la expiración del token actual.
func ExpFrom(c *gin.Context) time.Time {
	if v, ok := c.Get(ctxExp); ok {
		if t, ok := v.(time.Time); ok {
			return t
		}
	}
	return time.Time{}
}
