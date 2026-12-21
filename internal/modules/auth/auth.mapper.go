package auth

import (
	"strings"

	"github.com/jhonny-berdeja/calistenia-api/internal/common/database/repository/auth/users"
	"github.com/jhonny-berdeja/calistenia-api/internal/modules/auth/dto"
)

func ToUserResponse(user users.User, roles []string) dto.UserResponse {
	return dto.UserResponse{
		ID:       user.ID,
		Name:     user.Name,
		LastName: user.LastName,
		Email:    user.Email,
		Phone:    user.Phone,
		Roles:    roles,
	}
}

func ToUserEntity(req dto.CreateUserRequest, passwordHash string) users.User {
	return users.User{
		Name:     strings.TrimSpace(req.Name),
		LastName: strings.TrimSpace(req.LastName),
		Email:    normalizeEmail(req.Email),
		Phone:    normalizePhone(req.Phone),
		Password: passwordHash,
	}
}

func normalizeEmail(email string) string {
	return strings.ToLower(strings.TrimSpace(email))
}

func normalizePhone(phone string) string {
	return strings.TrimSpace(phone)
}
