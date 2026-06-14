package handler

import (
	"net/http"

	"bankapi/internal/models"
)

// POST /cards
func (h *Handler) CreateCard(w http.ResponseWriter, r *http.Request) {
	userID, ok := h.userID(w, r)
	if !ok {
		return
	}

	var req models.CreateCardRequest
	if err := decodeJSON(r, &req); err != nil {
		h.writeError(w, http.StatusBadRequest, "некорректный JSON")
		return
	}
	if req.AccountID == 0 {
		h.writeError(w, http.StatusBadRequest, "нужно указать account_id")
		return
	}

	card, err := h.cards.Issue(userID, req.AccountID)
	if err != nil {
		h.respondError(w, err)
		return
	}
	h.writeJSON(w, http.StatusCreated, card)
}

// GET /cards
func (h *Handler) GetCards(w http.ResponseWriter, r *http.Request) {
	userID, ok := h.userID(w, r)
	if !ok {
		return
	}
	cards, err := h.cards.ListByUser(userID)
	if err != nil {
		h.respondError(w, err)
		return
	}
	h.writeJSON(w, http.StatusOK, cards)
}

// POST /cards/{cardId}/pay
func (h *Handler) PayCard(w http.ResponseWriter, r *http.Request) {
	userID, ok := h.userID(w, r)
	if !ok {
		return
	}
	cardID, err := idVar(r, "cardId")
	if err != nil {
		h.writeError(w, http.StatusBadRequest, "некорректный идентификатор карты")
		return
	}

	var req models.AmountRequest
	if err := decodeJSON(r, &req); err != nil {
		h.writeError(w, http.StatusBadRequest, "некорректный JSON")
		return
	}
	if err := req.Validate(); err != nil {
		h.writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	acc, err := h.cards.Pay(userID, cardID, req.Amount)
	if err != nil {
		h.respondError(w, err)
		return
	}
	h.writeJSON(w, http.StatusOK, acc)
}
