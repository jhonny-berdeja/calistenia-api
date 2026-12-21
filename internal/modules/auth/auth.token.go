package auth

import (
	"errors"
	"fmt"
	"strconv"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

// ErrInvalidToken covers every reason a token is rejected (malformed, wrong
// signature, wrong algorithm, expired) so none of them is revealed.
var ErrInvalidToken = errors.New("invalid token")

// tokenTTL is how long an access token stays valid.
const tokenTTL = 24 * time.Hour

// Principal is the authenticated caller, taken from a verified access token.
type Principal struct {
	UserID int64
	Roles  []string
}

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

// parseToken verifies the signature (HS256 only) and the expiration of an access
// token and returns the caller it identifies. Any problem gives ErrInvalidToken.
// The roles come from the token, so a role change applies once the user logs in again.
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
