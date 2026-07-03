// Package testutil ofrece utilidades compartidas por las pruebas. Solo lo
// importan archivos de test, por lo que no forma parte del binario final.
package testutil

import (
	"testing"

	"github.com/eddwinpaz/gestor-tareas/internal/models"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// NewDB abre una base SQLite en memoria migrada, aislada por test. Se limita a
// una sola conexión para que la base en memoria persista durante la prueba.
func NewDB(t *testing.T) *gorm.DB {
	t.Helper()

	db, err := gorm.Open(sqlite.Open("file::memory:"), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Silent),
	})
	if err != nil {
		t.Fatalf("no se pudo abrir la base de pruebas: %v", err)
	}

	sqlDB, err := db.DB()
	if err != nil {
		t.Fatalf("no se pudo obtener la conexión: %v", err)
	}
	sqlDB.SetMaxOpenConns(1)

	if err := db.AutoMigrate(&models.User{}, &models.Task{}, &models.Comment{}, &models.RevokedToken{}); err != nil {
		t.Fatalf("no se pudo migrar la base de pruebas: %v", err)
	}
	return db
}
