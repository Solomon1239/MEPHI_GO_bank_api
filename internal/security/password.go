package security

import "golang.org/x/crypto/bcrypt"

// пароль и cvv хешируем одинаково через bcrypt, обратно их не достать

func HashPassword(password string) (string, error) {
	h, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	return string(h), err
}

func CheckPassword(hash, password string) error {
	return bcrypt.CompareHashAndPassword([]byte(hash), []byte(password))
}

func HashCVV(cvv string) (string, error) {
	h, err := bcrypt.GenerateFromPassword([]byte(cvv), bcrypt.DefaultCost)
	return string(h), err
}

func CheckCVV(hash, cvv string) error {
	return bcrypt.CompareHashAndPassword([]byte(hash), []byte(cvv))
}
