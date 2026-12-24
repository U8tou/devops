package crypto

import "golang.org/x/crypto/bcrypt"

const bcryptCost = bcrypt.DefaultCost

func IsBcryptHash(hash string) bool {
	return len(hash) >= 2 && hash[:2] == "$2"
}

func HashPassword(password string) (string, error) {
	bytes, err := bcrypt.GenerateFromPassword([]byte(password), bcryptCost)
	if err != nil {
		return "", err
	}
	return string(bytes), nil
}

func CheckPasswordHash(password, hash string) bool {
	if !IsBcryptHash(hash) {
		return false
	}
	err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(password))
	return err == nil
}

func CheckPasswordHashLegacy(password, hash string) bool {
	if CheckPasswordHash(password, hash) {
		return true
	}
	return !IsBcryptHash(hash) && password == hash
}
