package models

import (
	"errors"
	"time"
)

// interest_rate это итоговая годовая ставка (ЦБ плюс маржа банка). monthly_payment
// считаем один раз при оформлении и храним, чтобы шедулер не пересчитывал каждый раз
type Credit struct {
	ID             int64     `json:"id"`
	UserID         int64     `json:"user_id"`
	AccountID      int64     `json:"account_id"`
	Amount         float64   `json:"amount"`
	InterestRate   float64   `json:"interest_rate"`
	TermMonths     int       `json:"term_months"`
	MonthlyPayment float64   `json:"monthly_payment"`
	CreatedAt      time.Time `json:"created_at"`
}

// PaidAt это указатель, потому что у неоплаченных платежей даты ещё нет (NULL)
type PaymentSchedule struct {
	ID            int64      `json:"id"`
	CreditID      int64      `json:"credit_id"`
	PaymentNumber int        `json:"payment_number"`
	DueDate       time.Time  `json:"due_date"`
	Amount        float64    `json:"amount"`
	Paid          bool       `json:"paid"`
	PaidAt        *time.Time `json:"paid_at,omitempty"`
	Penalty       float64    `json:"penalty"`
}

// ставку клиент не задаёт, её считает банк по данным ЦБ
type CreateCreditRequest struct {
	AccountID  int64   `json:"account_id"`
	Amount     float64 `json:"amount"`
	TermMonths int     `json:"term_months"`
}

func (r CreateCreditRequest) Validate() error {
	if r.AccountID == 0 {
		return errors.New("нужно указать account_id для зачисления кредита")
	}
	if r.Amount <= 0 {
		return errors.New("сумма кредита должна быть больше нуля")
	}
	if r.TermMonths < 1 || r.TermMonths > 360 {
		return errors.New("срок кредита должен быть от 1 до 360 месяцев")
	}
	return nil
}
