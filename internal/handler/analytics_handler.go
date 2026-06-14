package handler

import (
	"net/http"
	"strconv"
)

// GET /analytics
func (h *Handler) Analytics(w http.ResponseWriter, r *http.Request) {
	userID, ok := h.userID(w, r)
	if !ok {
		return
	}
	data, err := h.analytics.Overview(userID)
	if err != nil {
		h.respondError(w, err)
		return
	}
	h.writeJSON(w, http.StatusOK, data)
}

// GET /accounts/{accountId}/predict?days=N, по умолчанию 30 дней, максимум ограничивает сам сервис
func (h *Handler) Predict(w http.ResponseWriter, r *http.Request) {
	userID, ok := h.userID(w, r)
	if !ok {
		return
	}
	accountID, err := idVar(r, "accountId")
	if err != nil {
		h.writeError(w, http.StatusBadRequest, "некорректный идентификатор счёта")
		return
	}

	days := 30
	if q := r.URL.Query().Get("days"); q != "" {
		parsed, err := strconv.Atoi(q)
		if err != nil {
			h.writeError(w, http.StatusBadRequest, "параметр days должен быть числом")
			return
		}
		days = parsed
	}

	prediction, err := h.analytics.PredictBalance(userID, accountID, days)
	if err != nil {
		h.respondError(w, err)
		return
	}
	h.writeJSON(w, http.StatusOK, prediction)
}

// GET /cbr/key-rate, вспомогательный, чтобы видеть что интеграция работает
func (h *Handler) CBRRate(w http.ResponseWriter, r *http.Request) {
	rate, err := h.cbr.KeyRate()
	if err != nil {
		h.writeError(w, http.StatusBadGateway, "не удалось получить ставку ЦБ: "+err.Error())
		return
	}
	h.writeJSON(w, http.StatusOK, map[string]float64{"key_rate": rate})
}
