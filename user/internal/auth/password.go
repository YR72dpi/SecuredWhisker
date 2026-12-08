// Package auth provides password hashing and JWT issuance/validation,
// mirroring Symfony's UserPasswordHasherInterface ("auto" -> bcrypt) and the
// LexikJWTAuthenticationBundle used by the PHP "user" service.
package auth

import "golang.org/x/crypto/bcrypt"

// HashPassword hashes a plaintext password with bcrypt, equivalent to
// Symfony's UserPasswordHasherInterface::hashPassword with the "auto"
// algorithm.
func HashPassword(plain string) (string, error) {
	hashed, err := bcrypt.GenerateFromPassword([]byte(plain), bcrypt.DefaultCost)
	if err != nil {
		return "", err
	}
	return string(hashed), nil
}

// CheckPassword reports whether the plaintext password matches the stored
// bcrypt hash, equivalent to UserPasswordHasherInterface::isPasswordValid.
func CheckPassword(hashed, plain string) bool {
	return bcrypt.CompareHashAndPassword([]byte(hashed), []byte(plain)) == nil
}
