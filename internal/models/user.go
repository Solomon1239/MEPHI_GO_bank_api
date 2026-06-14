package models

import (
	"errors"
	"regexp"
	"strings"
	"time"
)

type User struct {
	ID           int64     `json:"id"`
	Username     string    `json:"username"`
	Email        string    `json:"email"`
	PasswordHash string    `json:"-"` // хеш наружу не отдаём
	CreatedAt    time.Time `json:"created_at"`
}

type RegisterRequest struct {
	Username string `json:"username"`
	Email    string `json:"email"`
	Password string `json:"password"`
}

type LoginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type AuthResponse struct {
	Token string `json:"token"`
	User  User   `json:"user"`
}

// простая проверка email, без полного RFC. задача отсеять явные опечатки
var emailRegex = regexp.MustCompile(`^[a-zA-Z0-9._%+\-]+@[a-zA-Z0-9.\-]+\.[a-zA-Z]{2,}$`)

func (r RegisterRequest) Validate() error {
	if u := strings.TrimSpace(r.Username); len(u) < 3 || len(u) > 50 {
		return errors.New("username должен быть длиной от 3 до 50 символов")
	}
	if !emailRegex.MatchString(r.Email) {
		return errors.New("некорректный формат email")
	}
	if len(r.Password) < 6 {
		return errors.New("пароль должен содержать минимум 6 символов")
	}
	return nil
}

func (r LoginRequest) Validate() error {
	if !emailRegex.MatchString(r.Email) {
		return errors.New("некорректный формат email")
	}
	if r.Password == "" {
		return errors.New("пароль не может быть пустым")
	}
	return nil
}
