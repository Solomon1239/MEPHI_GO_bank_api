package models

import (
	"errors"
	"time"
)

const (
	TxDeposit       = "deposit"
	TxWithdraw      = "withdraw"
	TxTransferIn    = "transfer_in"
	TxTransferOut   = "transfer_out"
	TxCardPayment   = "card_payment"
	TxCreditIssue   = "credit_issue"
	TxCreditPayment = "credit_payment"
	TxPenalty       = "penalty"
)

type Transaction struct {
	ID          int64     `json:"id"`
	AccountID   int64     `json:"account_id"`
	Amount      float64   `json:"amount"`
	Type        string    `json:"type"`
	Description string    `json:"description"`
	CreatedAt   time.Time `json:"created_at"`
}

type TransferRequest struct {
	FromAccountID int64   `json:"from_account_id"`
	ToAccountID   int64   `json:"to_account_id"`
	Amount        float64 `json:"amount"`
}

func (r TransferRequest) Validate() error {
	if r.FromAccountID == 0 || r.ToAccountID == 0 {
		return errors.New("нужно указать оба счёта: from_account_id и to_account_id")
	}
	if r.FromAccountID == r.ToAccountID {
		return errors.New("нельзя переводить на тот же счёт")
	}
	if r.Amount <= 0 {
		return errors.New("сумма перевода должна быть больше нуля")
	}
	return nil
}
