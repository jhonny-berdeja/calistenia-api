package auth

import (
	"errors"
	"fmt"
	"strconv"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

var ErrInvalidToken = errors.New("invalid token")

const tokenTTL = 24 * time.Hour

type Principal struct {
	UserID int64
	Roles  []string
}

type claims struct {
	Roles []string `json:"roles"`
	jwt.RegisteredClaims
}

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

func parseToken(secret []byte, tokenString string) (Principal, error) {
	parsed, parseErr := jwt.ParseWithClaims(
		tokenString,
		&claims{},
		func(*jwt.Token) (any, error) { return secret, nil },
		jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}),
		jwt.WithExpirationRequired(),
	)
	if parseErr != nil {
		return Principal{}, ErrInvalidToken
	}

	tokenClaims, ok := parsed.Claims.(*claims)
	if !ok {
		return Principal{}, ErrInvalidToken
	}

	userID, idErr := strconv.ParseInt(tokenClaims.Subject, 10, 64)
	if idErr != nil || userID <= 0 {
		return Principal{}, ErrInvalidToken
	}

	return Principal{UserID: userID, Roles: tokenClaims.Roles}, nil
}
