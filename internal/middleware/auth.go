package middleware

import (
	"context"
	"net/http"
	"strings"

	"github.com/sirupsen/logrus"

	"bankapi/internal/security"
)

// свой тип ключа контекста, чтобы не пересечься с чужим строковым ключом
type contextKey string

const userIDKey contextKey = "userID"

type Auth struct {
	secret string
	log    *logrus.Logger
}

func NewAuth(secret string, log *logrus.Logger) *Auth {
	return &Auth{secret: secret, log: log}
}

// пропускаем только с валидным токеном, userID кладём в контекст для хендлеров
func (a *Auth) Middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		authHeader := r.Header.Get("Authorization")
		if authHeader == "" {
			a.unauthorized(w, "требуется заголовок Authorization")
			return
		}
		if !strings.HasPrefix(authHeader, "Bearer ") {
			a.unauthorized(w, "ожидается формат: Authorization: Bearer <token>")
			return
		}

		userID, err := security.ParseJWT(strings.TrimPrefix(authHeader, "Bearer "), a.secret)
		if err != nil {
			a.unauthorized(w, "невалидный или просроченный токен")
			return
		}

		ctx := context.WithValue(r.Context(), userIDKey, userID)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

func (a *Auth) unauthorized(w http.ResponseWriter, msg string) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(http.StatusUnauthorized)
	_, _ = w.Write([]byte(`{"error":"` + msg + `"}`))
}

func UserID(ctx context.Context) (int64, bool) {
	id, ok := ctx.Value(userIDKey).(int64)
	return id, ok
}
