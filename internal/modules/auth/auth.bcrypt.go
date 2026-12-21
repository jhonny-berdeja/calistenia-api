package auth

import "golang.org/x/crypto/bcrypt"

// hashPassword returns the bcrypt hash that is stored instead of the password.
func hashPassword(password string) (string, error) {
	hash, hashErr := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if hashErr != nil {
		return "", hashErr
	}

	return string(hash), nil
}

// passwordMatches reports whether the password is the one that produced the hash.
func passwordMatches(hash, password string) bool {
	return bcrypt.CompareHashAndPassword([]byte(hash), []byte(password)) == nil
}

// dummyPasswordHash is the hash of a throwaway password. It is computed once at
// startup so burnPasswordCheck always costs the same as a real comparison.
var dummyPasswordHash, _ = hashPassword("dummy-password")

// burnPasswordCheck spends the time of a real comparison. Login calls it when
// the email does not exist, so the response time does not reveal which emails
// are registered.
func burnPasswordCheck(password string) {
	passwordMatches(dummyPasswordHash, password)
}
