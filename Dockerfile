# --- Etapa de compilación ---
FROM golang:1.25-alpine AS builder

WORKDIR /app

# Descarga de dependencias en una capa aparte para aprovechar la caché.
COPY go.mod go.sum ./
RUN go mod download

COPY . .

# Binario estático (sin CGO) para poder usar una imagen final mínima.
RUN CGO_ENABLED=0 GOOS=linux go build -o /gestor-tareas ./cmd/api

# --- Etapa final ---
FROM alpine:3.20

# Certificados para conexiones TLS y un usuario sin privilegios.
RUN apk add --no-cache ca-certificates && adduser -D -u 1000 app
USER app

COPY --from=builder /gestor-tareas /gestor-tareas

EXPOSE 8080
ENTRYPOINT ["/gestor-tareas"]
