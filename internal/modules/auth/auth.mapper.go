package auth

import (
	"strings"

	"github.com/jhonny-berdeja/calistenia-api/internal/common/database/repository/auth/users"
	"github.com/jhonny-berdeja/calistenia-api/internal/modules/auth/dto"
)

// ToUserResponse converts a stored user into the data returned to the client.
// The password is left out on purpose.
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

// ToUserEntity converts the create-user request into the entity that is inserted in the database.
// The password must already be hashed. ID and dates are left empty: the database generates them.
func ToUserEntity(req dto.CreateUserRequest, passwordHash string) users.User {
	return users.User{
		Name:     strings.TrimSpace(req.Name),
		LastName: strings.TrimSpace(req.LastName),
		Email:    normalizeEmail(req.Email),
		Phone:    normalizePhone(req.Phone),
		Password: passwordHash,
	}
}

// normalizeEmail makes emails comparable: Ana@Mail.com and ana@mail.com are the same address.
func normalizeEmail(email string) string {
	return strings.ToLower(strings.TrimSpace(email))
}

func normalizePhone(phone string) string {
	return strings.TrimSpace(phone)
}
