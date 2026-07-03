package config

import (
	"log"
	"os"
	"time"

	"github.com/joho/godotenv"
)

// minSecretLen es el largo mínimo aceptable para el secreto de firma de los JWT.
const minSecretLen = 32

// Config agrupa toda la configuración de la aplicación leída desde el entorno.
type Config struct {
	Port          string
	DatabaseURL   string
	JWTSecret     string
	TokenTTL      time.Duration
	AdminEmail    string
	AdminPassword string
}

// Load lee la configuración desde variables de entorno. Si existe un archivo
// .env lo carga primero (útil en local); en Docker las variables llegan directo.
func Load() Config {
	_ = godotenv.Load()

	return Config{
		Port:          getenv("PORT", "8080"),
		DatabaseURL:   getenv("DATABASE_URL", "host=localhost user=postgres password=postgres dbname=tareas port=5432 sslmode=disable"),
		JWTSecret:     mustSecret(),
		TokenTTL:      getDuration("TOKEN_TTL", time.Hour),
		AdminEmail:    getenv("ADMIN_EMAIL", "admin@tareas.local"),
		AdminPassword: getenv("ADMIN_PASSWORD", "Admin123!"),
	}
}

// mustSecret exige que JWT_SECRET esté definido y tenga la longitud mínima.
// Se prefiere fallar al arrancar antes que operar con un secreto débil.
func mustSecret() string {
	secret := os.Getenv("JWT_SECRET")
	if len(secret) < minSecretLen {
		log.Fatalf("JWT_SECRET es obligatorio y debe tener al menos %d caracteres", minSecretLen)
	}
	return secret
}

func getenv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func getDuration(key string, fallback time.Duration) time.Duration {
	if v := os.Getenv(key); v != "" {
		if d, err := time.ParseDuration(v); err == nil {
			return d
		}
	}
	return fallback
}
