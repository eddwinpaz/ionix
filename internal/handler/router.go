package handler

import (
	"net/http"

	"github.com/eddwinpaz/gestor-tareas/internal/auth"
	"github.com/eddwinpaz/gestor-tareas/internal/domain"
	"github.com/eddwinpaz/gestor-tareas/internal/middleware"
	"github.com/eddwinpaz/gestor-tareas/internal/repository"
	"github.com/gin-gonic/gin"
)

// Deps agrupa las dependencias necesarias para montar las rutas.
type Deps struct {
	Auth   *AuthHandler
	User   *UserHandler
	Task   *TaskHandler
	Tokens repository.TokenRepository
	Users  repository.UserRepository
	TM     *auth.TokenManager
}

// NewRouter construye el router de Gin con todas las rutas y middlewares.
func NewRouter(d Deps) *gin.Engine {
	r := gin.Default()

	r.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})

	api := r.Group("/api/v1")

	// Login es público.
	api.POST("/auth/login", d.Auth.Login)

	// Rutas que requieren estar autenticado pero no haber cambiado la
	// contraseña temporal (logout y cambio de contraseña).
	authed := api.Group("")
	authed.Use(middleware.AuthRequired(d.TM, d.Tokens))
	authed.POST("/auth/logout", d.Auth.Logout)
	authed.POST("/auth/change-password", d.Auth.ChangePassword)

	// Rutas de negocio: exigen sesión y contraseña definitiva.
	secured := api.Group("")
	secured.Use(middleware.AuthRequired(d.TM, d.Tokens), middleware.RequirePasswordChanged(d.Users))

	registerUserRoutes(secured, d.User)
	registerTaskRoutes(secured, d.Task)

	return r
}

func registerUserRoutes(rg *gin.RouterGroup, h *UserHandler) {
	users := rg.Group("/users")
	users.Use(middleware.RequireRole(domain.RoleAdmin))
	users.POST("", h.Create)
	users.GET("", h.List)
	users.GET("/:id", h.Get)
	users.PUT("/:id", h.Update)
	users.DELETE("/:id", h.Delete)
}

func registerTaskRoutes(rg *gin.RouterGroup, h *TaskHandler) {
	tasks := rg.Group("/tasks")

	// Lectura: los tres perfiles (el handler filtra por propiedad del ejecutor).
	tasks.GET("", middleware.RequireRole(domain.RoleAdmin, domain.RoleAuditor, domain.RoleEjecutor), h.List)
	tasks.GET("/:id", middleware.RequireRole(domain.RoleAdmin, domain.RoleAuditor, domain.RoleEjecutor), h.Get)

	// Gestión de tareas: solo admin.
	tasks.POST("", middleware.RequireRole(domain.RoleAdmin), h.Create)
	tasks.PUT("/:id", middleware.RequireRole(domain.RoleAdmin), h.Update)
	tasks.DELETE("/:id", middleware.RequireRole(domain.RoleAdmin), h.Delete)

	// Acciones del ejecutor sobre sus tareas.
	tasks.PATCH("/:id/status", middleware.RequireRole(domain.RoleEjecutor), h.UpdateStatus)
	tasks.POST("/:id/comments", middleware.RequireRole(domain.RoleEjecutor), h.AddComment)
}
