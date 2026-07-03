package service

import (
	"context"
	"errors"
	"time"

	"github.com/eddwinpaz/gestor-tareas/internal/auth"
	"github.com/eddwinpaz/gestor-tareas/internal/models"
	"github.com/eddwinpaz/gestor-tareas/internal/repository"
)

// AuthService concentra login, logout y cambio de contraseña.
type AuthService struct {
	users  repository.UserRepository
	tokens repository.TokenRepository
	tm     *auth.TokenManager
	now    func() time.Time
}

func NewAuthService(users repository.UserRepository, tokens repository.TokenRepository, tm *auth.TokenManager) *AuthService {
	return &AuthService{
		users:  users,
		tokens: tokens,
		tm:     tm,
		now:    func() time.Time { return time.Now().UTC() },
	}
}

// Login valida las credenciales y devuelve un token junto con el usuario.
func (s *AuthService) Login(ctx context.Context, email, password string) (string, *models.User, error) {
	user, err := s.users.GetByEmail(ctx, email)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			// Comparación descartable para no revelar por tiempo si el email existe.
			auth.DummyCompare(password)
			return "", nil, ErrInvalidCredentials
		}
		return "", nil, err
	}

	if !auth.CheckPassword(user.PasswordHash, password) {
		return "", nil, ErrInvalidCredentials
	}

	token, _, err := s.tm.Generate(user.ID, user.Role, s.now())
	if err != nil {
		return "", nil, err
	}
	return token, user, nil
}

// Logout revoca el token agregándolo a la denylist hasta su expiración.
func (s *AuthService) Logout(ctx context.Context, jti string, expiresAt time.Time) error {
	return s.tokens.Revoke(ctx, jti, expiresAt)
}

// ChangePassword cambia la contraseña de un usuario tras validar la actual.
// Al cambiarla se limpia la marca de contraseña temporal.
func (s *AuthService) ChangePassword(ctx context.Context, userID uint, current, next string) error {
	user, err := s.users.GetByID(ctx, userID)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return ErrNotFound
		}
		return err
	}

	if !auth.CheckPassword(user.PasswordHash, current) {
		return ErrInvalidCredentials
	}

	hash, err := auth.HashPassword(next)
	if err != nil {
		return err
	}

	user.PasswordHash = hash
	user.MustChangePassword = false
	return s.users.Update(ctx, user)
}
