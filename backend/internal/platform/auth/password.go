package auth

import (
	"fmt"

	"ogs/internal/platform/apperr"

	"golang.org/x/crypto/bcrypt"
)

const maxPasswordBytes = 72

var dummyHash, _ = bcrypt.GenerateFromPassword([]byte("ogs-dummy-password"), bcrypt.DefaultCost)

func HashPassword(password string) (string, error) {
	if len(password) > maxPasswordBytes {
		return "", apperr.Validation(map[string]string{"password": fmt.Sprintf("must be at most %d bytes", maxPasswordBytes)})
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return "", fmt.Errorf("hash password: %w", err)
	}
	return string(hash), nil
}

func CheckPassword(hash, password string) bool {
	if hash == "" {
		_ = bcrypt.CompareHashAndPassword(dummyHash, []byte(password))
		return false
	}
	return bcrypt.CompareHashAndPassword([]byte(hash), []byte(password)) == nil
}
