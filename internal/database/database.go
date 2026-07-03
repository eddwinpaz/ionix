package database

import (
	"errors"
	"fmt"
	"log"
	"time"

	"github.com/eddwinpaz/gestor-tareas/internal/auth"
	"github.com/eddwinpaz/gestor-tareas/internal/config"
	"github.com/eddwinpaz/gestor-tareas/internal/domain"
	"github.com/eddwinpaz/gestor-tareas/internal/models"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

// Connect abre la conexión a Postgres reintentando hasta que la base esté
// lista (útil cuando el contenedor de la DB aún está arrancando).
func Connect(dsn string) (*gorm.DB, error) {
	var db *gorm.DB
	var err error

	for i := 0; i < 10; i++ {
		db, err = gorm.Open(postgres.Open(dsn), &gorm.Config{})
		if err == nil {
			return db, nil
		}
		log.Printf("esperando a la base de datos... (intento %d)", i+1)
		time.Sleep(2 * time.Second)
	}
	return nil, fmt.Errorf("no se pudo conectar a la base de datos: %w", err)
}

// Migrate crea o actualiza el esquema a partir de los modelos.
func Migrate(db *gorm.DB) error {
	return db.AutoMigrate(&models.User{}, &models.Task{}, &models.Comment{}, &models.RevokedToken{})
}

// SeedAdmin crea el administrador inicial a partir de la configuración si aún
// no existe. Nace sin obligación de cambiar contraseña para poder usarlo de
// inmediato en las pruebas.
func SeedAdmin(db *gorm.DB, cfg config.Config) error {
	var existing models.User
	err := db.Where("email = ?", cfg.AdminEmail).First(&existing).Error
	if err == nil {
		return nil // ya existe
	}
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return err
	}

	hash, err := auth.HashPassword(cfg.AdminPassword)
	if err != nil {
		return err
	}

	admin := models.User{
		Name:               "Administrador",
		Email:              cfg.AdminEmail,
		PasswordHash:       hash,
		Role:               domain.RoleAdmin,
		MustChangePassword: false,
	}
	if err := db.Create(&admin).Error; err != nil {
		return err
	}
	log.Printf("administrador inicial creado: %s", cfg.AdminEmail)
	return nil
}
