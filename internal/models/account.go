package models

import (
	"errors"
	"time"
)

type Account struct {
	ID        int64     `json:"id"`
	UserID    int64     `json:"user_id"`
	Number    string    `json:"number"`
	Balance   float64   `json:"balance"`
	Currency  string    `json:"currency"`
	CreatedAt time.Time `json:"created_at"`
}

// одно тело на все операции, где нужна только сумма: пополнение, списание, оплата
type AmountRequest struct {
	Amount float64 `json:"amount"`
}

func (r AmountRequest) Validate() error {
	if r.Amount <= 0 {
		return errors.New("сумма должна быть больше нуля")
	}
	if r.Amount > 1_000_000_000 {
		return errors.New("слишком большая сумма для одной операции")
	}
	return nil
}
