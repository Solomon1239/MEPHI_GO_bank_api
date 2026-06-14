package handler

import (
	"net/http"

	"bankapi/internal/models"
)

// POST /credits
func (h *Handler) CreateCredit(w http.ResponseWriter, r *http.Request) {
	userID, ok := h.userID(w, r)
	if !ok {
		return
	}

	var req models.CreateCreditRequest
	if err := decodeJSON(r, &req); err != nil {
		h.writeError(w, http.StatusBadRequest, "некорректный JSON")
		return
	}
	if err := req.Validate(); err != nil {
		h.writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	credit, err := h.credits.Issue(userID, req)
	if err != nil {
		h.respondError(w, err)
		return
	}
	h.writeJSON(w, http.StatusCreated, credit)
}

// GET /credits
func (h *Handler) ListCredits(w http.ResponseWriter, r *http.Request) {
	userID, ok := h.userID(w, r)
	if !ok {
		return
	}
	credits, err := h.credits.List(userID)
	if err != nil {
		h.respondError(w, err)
		return
	}
	h.writeJSON(w, http.StatusOK, credits)
}

// GET /credits/{creditId}/schedule
func (h *Handler) CreditSchedule(w http.ResponseWriter, r *http.Request) {
	userID, ok := h.userID(w, r)
	if !ok {
		return
	}
	creditID, err := idVar(r, "creditId")
	if err != nil {
		h.writeError(w, http.StatusBadRequest, "некорректный идентификатор кредита")
		return
	}

	schedule, err := h.credits.Schedule(userID, creditID)
	if err != nil {
		h.respondError(w, err)
		return
	}
	h.writeJSON(w, http.StatusOK, schedule)
}
