package service

import (
	"context"
	"errors"

	"github.com/eddwinpaz/gestor-tareas/internal/auth"
	"github.com/eddwinpaz/gestor-tareas/internal/domain"
	"github.com/eddwinpaz/gestor-tareas/internal/models"
	"github.com/eddwinpaz/gestor-tareas/internal/repository"
)

// UserService implementa el CRUD de usuarios que administra el perfil admin.
type UserService struct {
	users repository.UserRepository
}

func NewUserService(users repository.UserRepository) *UserService {
	return &UserService{users: users}
}

// CreateUserInput son los datos para dar de alta un usuario.
type CreateUserInput struct {
	Name     string
	Email    string
	Role     domain.Role
	Password string // contraseña temporal
}

// UpdateUserInput son los datos editables de un usuario.
type UpdateUserInput struct {
	Name string
	Role domain.Role
}

// Create da de alta un usuario con contraseña temporal. El admin solo puede
// crear ejecutores o auditores, nunca otro administrador.
func (s *UserService) Create(ctx context.Context, in CreateUserInput) (*models.User, error) {
	if !domain.AssignableByAdmin(in.Role) {
		return nil, ErrRoleNotAssignable
	}

	if _, err := s.users.GetByEmail(ctx, in.Email); err == nil {
		return nil, ErrEmailTaken
	} else if !errors.Is(err, repository.ErrNotFound) {
		return nil, err
	}

	hash, err := auth.HashPassword(in.Password)
	if err != nil {
		return nil, err
	}

	user := &models.User{
		Name:               in.Name,
		Email:              in.Email,
		PasswordHash:       hash,
		Role:               in.Role,
		MustChangePassword: true, // debe cambiarla en el primer login
	}
	if err := s.users.Create(ctx, user); err != nil {
		return nil, err
	}
	return user, nil
}

func (s *UserService) List(ctx context.Context) ([]models.User, error) {
	return s.users.List(ctx)
}

func (s *UserService) Get(ctx context.Context, id uint) (*models.User, error) {
	user, err := s.users.GetByID(ctx, id)
	if err != nil {
		return nil, mapNotFound(err)
	}
	return user, nil
}

// Update modifica nombre y rol. Igual que en Create, no permite dejar a un
// usuario como administrador.
func (s *UserService) Update(ctx context.Context, id uint, in UpdateUserInput) (*models.User, error) {
	if !domain.AssignableByAdmin(in.Role) {
		return nil, ErrRoleNotAssignable
	}

	user, err := s.users.GetByID(ctx, id)
	if err != nil {
		return nil, mapNotFound(err)
	}

	user.Name = in.Name
	user.Role = in.Role
	if err := s.users.Update(ctx, user); err != nil {
		return nil, err
	}
	return user, nil
}

func (s *UserService) Delete(ctx context.Context, id uint) error {
	if _, err := s.users.GetByID(ctx, id); err != nil {
		return mapNotFound(err)
	}
	return s.users.Delete(ctx, id)
}

func mapNotFound(err error) error {
	if errors.Is(err, repository.ErrNotFound) {
		return ErrNotFound
	}
	return err
}
