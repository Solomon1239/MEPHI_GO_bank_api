package models

import "time"

// как карта лежит в базе. чувствительные поля зашифрованы или захешированы,
// поэтому целиком наружу её не отдаём
type Card struct {
	ID              int64     `json:"id"`
	AccountID       int64     `json:"account_id"`
	UserID          int64     `json:"user_id"`
	NumberEncrypted string    `json:"-"`
	ExpiryEncrypted string    `json:"-"`
	CVVHash         string    `json:"-"`
	NumberHMAC      string    `json:"-"`
	CreatedAt       time.Time `json:"created_at"`
}

// то, что показываем владельцу: расшифрованные поля. cvv тут нет, его не достать
type CardView struct {
	ID        int64     `json:"id"`
	AccountID int64     `json:"account_id"`
	Number    string    `json:"number"`
	Expiry    string    `json:"expiry"`
	CreatedAt time.Time `json:"created_at"`
}

type CreateCardRequest struct {
	AccountID int64 `json:"account_id"`
}
