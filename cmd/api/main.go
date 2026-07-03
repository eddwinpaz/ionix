package main

import (
	"log"

	"github.com/eddwinpaz/gestor-tareas/internal/auth"
	"github.com/eddwinpaz/gestor-tareas/internal/config"
	"github.com/eddwinpaz/gestor-tareas/internal/database"
	"github.com/eddwinpaz/gestor-tareas/internal/handler"
	"github.com/eddwinpaz/gestor-tareas/internal/repository"
	"github.com/eddwinpaz/gestor-tareas/internal/service"
)

func main() {
	cfg := config.Load()

	db, err := database.Connect(cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("error de base de datos: %v", err)
	}
	if err := database.Migrate(db); err != nil {
		log.Fatalf("error al migrar: %v", err)
	}
	if err := database.SeedAdmin(db, cfg); err != nil {
		log.Fatalf("error al crear el admin inicial: %v", err)
	}

	// Repositorios
	userRepo := repository.NewUserRepository(db)
	taskRepo := repository.NewTaskRepository(db)
	commentRepo := repository.NewCommentRepository(db)
	tokenRepo := repository.NewTokenRepository(db)

	// Infraestructura de auth
	tm := auth.NewTokenManager(cfg.JWTSecret, cfg.TokenTTL)

	// Servicios
	authSvc := service.NewAuthService(userRepo, tokenRepo, tm)
	userSvc := service.NewUserService(userRepo)
	taskSvc := service.NewTaskService(taskRepo, userRepo, commentRepo)

	// Router
	router := handler.NewRouter(handler.Deps{
		Auth:   handler.NewAuthHandler(authSvc),
		User:   handler.NewUserHandler(userSvc),
		Task:   handler.NewTaskHandler(taskSvc),
		Tokens: tokenRepo,
		Users:  userRepo,
		TM:     tm,
	})

	log.Printf("API escuchando en el puerto %s", cfg.Port)
	if err := router.Run(":" + cfg.Port); err != nil {
		log.Fatalf("error al iniciar el servidor: %v", err)
	}
}
