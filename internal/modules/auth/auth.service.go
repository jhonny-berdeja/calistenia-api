package auth

import (
	"context"
	"errors"
	"fmt"
	"time"

	"golang.org/x/crypto/bcrypt"

	"github.com/jhonny-berdeja/calistenia-api/internal/common/database/repository/auth/roles"
	"github.com/jhonny-berdeja/calistenia-api/internal/common/database/repository/auth/users"
	"github.com/jhonny-berdeja/calistenia-api/internal/modules/auth/dto"
)

// Role names stored in auth.roles.
const (
	RoleStudent = "STUDENT"
	RoleTeacher = "TEACHER"
)

var (
	ErrEmailTaken   = errors.New("email is already registered")
	ErrPhoneTaken   = errors.New("phone is already registered")
	ErrUserNotFound = errors.New("user not found")

	// ErrInvalidCredentials is deliberately the same for an unknown email and
	// a wrong password, so the endpoint does not reveal which emails exist.
	ErrInvalidCredentials = errors.New("invalid credentials")
)

// userRepository is declared on the consumer side so the service depends
// on an abstraction and not on the concrete users.Repository.
type userRepository interface {
	GetByID(ctx context.Context, id int64) (*users.User, error)
	GetByEmail(ctx context.Context, email string) (*users.User, error)
	Create(ctx context.Context, user users.User) (*users.User, error)
	ExistsByEmail(ctx context.Context, email string) (bool, error)
	ExistsByPhone(ctx context.Context, phone string) (bool, error)
}

type roleRepository interface {
	GetByName(ctx context.Context, name string) (*roles.Role, error)
	GetNamesByUserID(ctx context.Context, userID int64) ([]string, error)
}

type userRoleRepository interface {
	Create(ctx context.Context, userID, roleID int64) error
}

type Service struct {
	repo         userRepository
	roleRepo     roleRepository
	userRoleRepo userRoleRepository
	jwtSecret    []byte
	// dummyHash lets Login spend the same bcrypt time when the email does not exist.
	dummyHash []byte
}

func NewService(repo userRepository, roleRepo roleRepository, userRoleRepo userRoleRepository, jwtSecret string) *Service {
	dummyHash, _ := bcrypt.GenerateFromPassword([]byte("dummy-password"), bcrypt.DefaultCost)

	return &Service{
		repo:         repo,
		roleRepo:     roleRepo,
		userRoleRepo: userRoleRepo,
		jwtSecret:    []byte(jwtSecret),
		dummyHash:    dummyHash,
	}
}

// Login checks the credentials and returns an access token with the user data.
// It returns ErrInvalidCredentials when the email is unknown or the password is wrong.
func (s *Service) Login(ctx context.Context, req dto.LoginRequest) (dto.LoginResponse, error) {
	user, getErr := s.repo.GetByEmail(ctx, normalizeEmail(req.Email))
	if errors.Is(getErr, users.ErrNotFound) {
		_ = bcrypt.CompareHashAndPassword(s.dummyHash, []byte(req.Password))
		return dto.LoginResponse{}, ErrInvalidCredentials
	}
	if getErr != nil {
		return dto.LoginResponse{}, fmt.Errorf("login: %w", getErr)
	}

	if compareErr := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(req.Password)); compareErr != nil {
		return dto.LoginResponse{}, ErrInvalidCredentials
	}

	roleNames, rolesErr := s.roleRepo.GetNamesByUserID(ctx, user.ID)
	if rolesErr != nil {
		return dto.LoginResponse{}, fmt.Errorf("login: %w", rolesErr)
	}

	token, tokenErr := issueToken(s.jwtSecret, user.ID, roleNames, time.Now())
	if tokenErr != nil {
		return dto.LoginResponse{}, fmt.Errorf("login: %w", tokenErr)
	}

	return dto.LoginResponse{Token: token, User: ToUserResponse(*user, roleNames)}, nil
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

	roleNames, rolesErr := s.roleRepo.GetNamesByUserID(ctx, user.ID)
	if rolesErr != nil {
		return dto.UserResponse{}, fmt.Errorf("get user by id: %w", rolesErr)
	}

	return ToUserResponse(*user, roleNames), nil
}

// CreateUser registers a new user and returns the data to send back to the client.
// The new user gets the STUDENT role by default.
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

	// Looked up before inserting anything, so a missing role fails without leaving a user behind.
	studentRole, roleErr := s.roleRepo.GetByName(ctx, RoleStudent)
	if roleErr != nil {
		return dto.UserResponse{}, fmt.Errorf("create user: %w", roleErr)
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

	if linkErr := s.userRoleRepo.Create(ctx, created.ID, studentRole.ID); linkErr != nil {
		return dto.UserResponse{}, fmt.Errorf("create user: assign role: %w", linkErr)
	}

	return ToUserResponse(*created, []string{studentRole.Name}), nil
}
