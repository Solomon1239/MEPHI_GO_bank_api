package router

import (
	"net/http"

	"github.com/gorilla/mux"
	"github.com/sirupsen/logrus"

	"bankapi/internal/handler"
	"bankapi/internal/middleware"
)

// публичные роуты вешаем на корень, защищённые на саброутер с проверкой токена.
// порядок важен: публичные объявлены раньше саброутера с префиксом /, поэтому
// совпадают первыми и токен не требуют
func New(h *handler.Handler, auth *middleware.Auth, log *logrus.Logger) *mux.Router {
	r := mux.NewRouter()
	r.Use(middleware.Logging(log))

	r.HandleFunc("/health", h.Health).Methods(http.MethodGet)
	r.HandleFunc("/register", h.Register).Methods(http.MethodPost)
	r.HandleFunc("/login", h.Login).Methods(http.MethodPost)

	api := r.PathPrefix("/").Subrouter()
	api.Use(auth.Middleware)

	api.HandleFunc("/accounts", h.CreateAccount).Methods(http.MethodPost)
	api.HandleFunc("/accounts", h.GetUserAccounts).Methods(http.MethodGet)
	api.HandleFunc("/accounts/{accountId}/deposit", h.Deposit).Methods(http.MethodPost)
	api.HandleFunc("/accounts/{accountId}/withdraw", h.Withdraw).Methods(http.MethodPost)
	api.HandleFunc("/accounts/{accountId}/predict", h.Predict).Methods(http.MethodGet)

	api.HandleFunc("/transfer", h.Transfer).Methods(http.MethodPost)

	api.HandleFunc("/cards", h.CreateCard).Methods(http.MethodPost)
	api.HandleFunc("/cards", h.GetCards).Methods(http.MethodGet)
	api.HandleFunc("/cards/{cardId}/pay", h.PayCard).Methods(http.MethodPost)

	api.HandleFunc("/credits", h.CreateCredit).Methods(http.MethodPost)
	api.HandleFunc("/credits", h.ListCredits).Methods(http.MethodGet)
	api.HandleFunc("/credits/{creditId}/schedule", h.CreditSchedule).Methods(http.MethodGet)

	api.HandleFunc("/analytics", h.Analytics).Methods(http.MethodGet)
	api.HandleFunc("/cbr/key-rate", h.CBRRate).Methods(http.MethodGet)

	return r
}
