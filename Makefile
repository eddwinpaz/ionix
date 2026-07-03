.PHONY: up down logs run test fmt vet

# Levanta API + base de datos con Docker
up:
	docker compose up --build

# Detiene y elimina los contenedores
down:
	docker compose down

# Muestra los logs de la API
logs:
	docker compose logs -f api

# Corre la API en local (requiere Postgres accesible según DATABASE_URL)
run:
	go run ./cmd/api

# Ejecuta las pruebas
test:
	go test ./...

fmt:
	gofmt -w ./cmd ./internal

vet:
	go vet ./...
