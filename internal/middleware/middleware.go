package middleware

import (
	"net/http"
	"strings"

	"github.com/eddwinpaz/gestor-tareas/internal/auth"
	"github.com/eddwinpaz/gestor-tareas/internal/domain"
	"github.com/eddwinpaz/gestor-tareas/internal/repository"
	"github.com/gin-gonic/gin"
)

// Claves usadas para guardar la identidad en el contexto de Gin.
const (
	ctxUserID = "userID"
	ctxRole   = "role"
	ctxJTI    = "jti"
	ctxExp    = "exp"
)

// AuthRequired valida el JWT del header Authorization y comprueba que no haya
// sido revocado (logout). Deja la identidad del usuario en el contexto.
func AuthRequired(tm *auth.TokenManager, tokens repository.TokenRepository) gin.HandlerFunc {
	return func(c *gin.Context) {
		header := c.GetHeader("Authorization")
		token, ok := strings.CutPrefix(header, "Bearer ")
		if !ok || token == "" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "falta el token de autenticación"})
			return
		}

		claims, err := tm.Parse(token)
		if err != nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "token inválido o expirado"})
			return
		}

		revoked, err := tokens.IsRevoked(c.Request.Context(), claims.ID)
		if err != nil {
			c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"error": "error interno del servidor"})
			return
		}
		if revoked {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "la sesión fue cerrada"})
			return
		}

		c.Set(ctxUserID, claims.UserID)
		c.Set(ctxRole, claims.Role)
		c.Set(ctxJTI, claims.ID)
		c.Set(ctxExp, claims.ExpiresAt.Time)
		c.Next()
	}
}

// RequireRole permite el paso solo a los perfiles indicados.
func RequireRole(roles ...domain.Role) gin.HandlerFunc {
	allowed := make(map[domain.Role]bool, len(roles))
	for _, r := range roles {
		allowed[r] = true
	}
	return func(c *gin.Context) {
		role := RoleFrom(c)
		if !allowed[role] {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"error": "no tiene permisos para esta acción"})
			return
		}
		c.Next()
	}
}

// RequirePasswordChanged bloquea las rutas de negocio cuando el usuario aún
// tiene una contraseña temporal pendiente de cambiar.
func RequirePasswordChanged(users repository.UserRepository) gin.HandlerFunc {
	return func(c *gin.Context) {
		user, err := users.GetByID(c.Request.Context(), UserIDFrom(c))
		if err != nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "usuario no válido"})
			return
		}
		if user.MustChangePassword {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"error": "debe cambiar su contraseña temporal antes de continuar"})
			return
		}
		c.Next()
	}
}
