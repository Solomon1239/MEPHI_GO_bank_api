package handler

import (
	"net/http"

	"bankapi/internal/models"
)

// POST /accounts
func (h *Handler) CreateAccount(w http.ResponseWriter, r *http.Request) {
	userID, ok := h.userID(w, r)
	if !ok {
		return
	}
	acc, err := h.accounts.Create(userID)
	if err != nil {
		h.respondError(w, err)
		return
	}
	h.writeJSON(w, http.StatusCreated, acc)
}

// GET /accounts
func (h *Handler) GetUserAccounts(w http.ResponseWriter, r *http.Request) {
	userID, ok := h.userID(w, r)
	if !ok {
		return
	}
	accounts, err := h.accounts.List(userID)
	if err != nil {
		h.respondError(w, err)
		return
	}
	h.writeJSON(w, http.StatusOK, accounts)
}

// POST /accounts/{accountId}/deposit
func (h *Handler) Deposit(w http.ResponseWriter, r *http.Request) {
	userID, ok := h.userID(w, r)
	if !ok {
		return
	}
	accountID, err := idVar(r, "accountId")
	if err != nil {
		h.writeError(w, http.StatusBadRequest, "некорректный идентификатор счёта")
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

	acc, err := h.accounts.Deposit(userID, accountID, req.Amount)
	if err != nil {
		h.respondError(w, err)
		return
	}
	h.writeJSON(w, http.StatusOK, acc)
}

// POST /accounts/{accountId}/withdraw
func (h *Handler) Withdraw(w http.ResponseWriter, r *http.Request) {
	userID, ok := h.userID(w, r)
	if !ok {
		return
	}
	accountID, err := idVar(r, "accountId")
	if err != nil {
		h.writeError(w, http.StatusBadRequest, "некорректный идентификатор счёта")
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

	acc, err := h.accounts.Withdraw(userID, accountID, req.Amount)
	if err != nil {
		h.respondError(w, err)
		return
	}
	h.writeJSON(w, http.StatusOK, acc)
}

// POST /transfer
func (h *Handler) Transfer(w http.ResponseWriter, r *http.Request) {
	userID, ok := h.userID(w, r)
	if !ok {
		return
	}

	var req models.TransferRequest
	if err := decodeJSON(r, &req); err != nil {
		h.writeError(w, http.StatusBadRequest, "некорректный JSON")
		return
	}
	if err := req.Validate(); err != nil {
		h.writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	if err := h.accounts.Transfer(userID, req); err != nil {
		h.respondError(w, err)
		return
	}
	h.writeJSON(w, http.StatusOK, map[string]string{"status": "перевод выполнен"})
}
