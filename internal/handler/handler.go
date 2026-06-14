package handler

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"

	"github.com/gorilla/mux"
	"github.com/sirupsen/logrus"

	"bankapi/internal/middleware"
	"bankapi/internal/repository"
	"bankapi/internal/service"
)

// хендлеры тонкие: разобрать запрос, позвать сервис, отдать JSON. вся логика в сервисах
type Handler struct {
	auth      *service.AuthService
	accounts  *service.AccountService
	cards     *service.CardService
	credits   *service.CreditService
	analytics *service.AnalyticsService
	cbr       *service.CBRClient
	log       *logrus.Logger
}

func New(
	auth *service.AuthService,
	accounts *service.AccountService,
	cards *service.CardService,
	credits *service.CreditService,
	analytics *service.AnalyticsService,
	cbr *service.CBRClient,
	log *logrus.Logger,
) *Handler {
	return &Handler{
		auth:      auth,
		accounts:  accounts,
		cards:     cards,
		credits:   credits,
		analytics: analytics,
		cbr:       cbr,
		log:       log,
	}
}

func (h *Handler) Health(w http.ResponseWriter, r *http.Request) {
	h.writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (h *Handler) writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	if payload == nil {
		return
	}
	if err := json.NewEncoder(w).Encode(payload); err != nil {
		h.log.WithError(err).Error("не закодировать ответ в JSON")
	}
}

func (h *Handler) writeError(w http.ResponseWriter, status int, msg string) {
	h.writeJSON(w, status, map[string]string{"error": msg})
}

// переводим доменную ошибку в http-статус. детали 500 прячем в лог,
// остальные ошибки у нас понятные, отдаём текст как есть
func (h *Handler) respondError(w http.ResponseWriter, err error) {
	status := errorStatus(err)
	if status == http.StatusInternalServerError {
		h.log.WithError(err).Error("внутренняя ошибка")
		h.writeError(w, status, "внутренняя ошибка сервера")
		return
	}
	h.writeError(w, status, err.Error())
}

func errorStatus(err error) int {
	switch {
	case errors.Is(err, service.ErrForbidden):
		return http.StatusForbidden
	case errors.Is(err, service.ErrInvalidCredentials):
		return http.StatusUnauthorized
	case errors.Is(err, service.ErrUserExists):
		return http.StatusConflict
	case errors.Is(err, repository.ErrNotFound):
		return http.StatusNotFound
	case errors.Is(err, repository.ErrInsufficientFunds):
		return http.StatusUnprocessableEntity
	default:
		return http.StatusInternalServerError
	}
}

// на защищённых маршрутах userID есть всегда, но на всякий случай проверяем
func (h *Handler) userID(w http.ResponseWriter, r *http.Request) (int64, bool) {
	id, ok := middleware.UserID(r.Context())
	if !ok {
		h.writeError(w, http.StatusUnauthorized, "не удалось определить пользователя")
		return 0, false
	}
	return id, true
}

func decodeJSON(r *http.Request, dst any) error {
	return json.NewDecoder(r.Body).Decode(dst)
}

func idVar(r *http.Request, name string) (int64, error) {
	return strconv.ParseInt(mux.Vars(r)[name], 10, 64)
}
