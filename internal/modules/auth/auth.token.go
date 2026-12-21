package auth

import (
	"fmt"
	"strconv"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

// tokenTTL is how long an access token stays valid.
const tokenTTL = 24 * time.Hour

// claims is the payload of the access token: the subject is the user id.
type claims struct {
	Roles []string `json:"roles"`
	jwt.RegisteredClaims
}

// issueToken signs an HS256 JWT for the user, valid for tokenTTL.
func issueToken(secret []byte, userID int64, roleNames []string, now time.Time) (string, error) {
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims{
		Roles: roleNames,
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   strconv.FormatInt(userID, 10),
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(tokenTTL)),
		},
	})

	signed, signErr := token.SignedString(secret)
	if signErr != nil {
		return "", fmt.Errorf("sign token: %w", signErr)
	}

	return signed, nil
}
