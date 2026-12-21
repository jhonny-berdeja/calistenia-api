package auth

import (
	"context"
	"errors"
	"fmt"

	"golang.org/x/crypto/bcrypt"

	"github.com/jhonny-berdeja/calistenia-api/internal/common/database/repository/auth/users"
	"github.com/jhonny-berdeja/calistenia-api/internal/modules/auth/dto"
)

var (
	ErrEmailTaken   = errors.New("email is already registered")
	ErrPhoneTaken   = errors.New("phone is already registered")
	ErrUserNotFound = errors.New("user not found")
)

// userRepository is declared on the consumer side so the service depends
// on an abstraction and not on the concrete users.Repository.
type userRepository interface {
	GetByID(ctx context.Context, id int64) (*users.User, error)
	Create(ctx context.Context, user users.User) (*users.User, error)
	ExistsByEmail(ctx context.Context, email string) (bool, error)
	ExistsByPhone(ctx context.Context, phone string) (bool, error)
}

type Service struct {
	repo userRepository
}

func NewService(repo userRepository) *Service {
	return &Service{repo: repo}
}

func (s *Service) Login() string {
	return "login: not implemented yet"
}

// GetUserByID returns the data of the user with the given id.
// It returns ErrUserNotFound when there is no such user.
func (s *Service) GetUserByID(ctx context.Context, id int64) (dto.UserResponse, error) {
	user, getErr := s.repo.GetByID(ctx, id)
	if errors.Is(getErr, users.ErrNotFound) {
		return dto.UserResponse{}, ErrUserNotFound
	}
	if getErr != nil {
		return dto.UserResponse{}, fmt.Errorf("get user by id: %w", getErr)
	}

	return ToUserResponse(*user), nil
}

// CreateUser registers a new user and returns the data to send back to the client.
// It returns ErrEmailTaken or ErrPhoneTaken when another user already has that email or phone.
func (s *Service) CreateUser(ctx context.Context, req dto.CreateUserRequest) (dto.UserResponse, error) {
	email := normalizeEmail(req.Email)
	phone := normalizePhone(req.Phone)

	emailExists, emailErr := s.repo.ExistsByEmail(ctx, email)
	if emailErr != nil {
		return dto.UserResponse{}, fmt.Errorf("create user: %w", emailErr)
	}
	if emailExists {
		return dto.UserResponse{}, ErrEmailTaken
	}

	phoneExists, phoneErr := s.repo.ExistsByPhone(ctx, phone)
	if phoneErr != nil {
		return dto.UserResponse{}, fmt.Errorf("create user: %w", phoneErr)
	}
	if phoneExists {
		return dto.UserResponse{}, ErrPhoneTaken
	}

	hash, hashErr := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if hashErr != nil {
		return dto.UserResponse{}, fmt.Errorf("create user: hash password: %w", hashErr)
	}

	user := ToUserEntity(req, string(hash))

	created, createErr := s.repo.Create(ctx, user)
	if createErr != nil {
		return dto.UserResponse{}, fmt.Errorf("create user: %w", createErr)
	}

	return ToUserResponse(*created), nil
}
