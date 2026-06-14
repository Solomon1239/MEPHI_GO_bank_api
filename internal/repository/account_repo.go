package repository

import (
	"database/sql"
	"errors"

	"bankapi/internal/models"
)

type AccountRepo struct {
	db *sql.DB
}

func (r *AccountRepo) Create(userID int64, number string) (*models.Account, error) {
	const q = `
		INSERT INTO accounts (user_id, number, balance, currency)
		VALUES ($1, $2, 0, 'RUB')
		RETURNING id, balance, currency, created_at`

	a := &models.Account{UserID: userID, Number: number}
	err := r.db.QueryRow(q, userID, number).Scan(&a.ID, &a.Balance, &a.Currency, &a.CreatedAt)
	if err != nil {
		return nil, err
	}
	return a, nil
}

func (r *AccountRepo) GetByID(id int64) (*models.Account, error) {
	const q = `SELECT id, user_id, number, balance, currency, created_at FROM accounts WHERE id = $1`
	a := &models.Account{}
	err := r.db.QueryRow(q, id).Scan(&a.ID, &a.UserID, &a.Number, &a.Balance, &a.Currency, &a.CreatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return a, nil
}

func (r *AccountRepo) ListByUser(userID int64) ([]models.Account, error) {
	const q = `
		SELECT id, user_id, number, balance, currency, created_at
		FROM accounts WHERE user_id = $1 ORDER BY id`
	rows, err := r.db.Query(q, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []models.Account
	for rows.Next() {
		var a models.Account
		if err := rows.Scan(&a.ID, &a.UserID, &a.Number, &a.Balance, &a.Currency, &a.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, a)
	}
	return out, rows.Err()
}

// Credit и Debit принимают Querier, поэтому работают и отдельно, и как шаг
// перевода или выдачи кредита внутри транзакции
func (r *AccountRepo) Credit(q Querier, id int64, amount float64) error {
	res, err := q.Exec(`UPDATE accounts SET balance = balance + $1 WHERE id = $2`, amount, id)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return ErrNotFound
	}
	return nil
}

// списываем только если хватает: условие balance >= amount прямо в UPDATE.
// выходит атомарно, без гонок и без ухода в минус. обновилось 0 строк, значит денег мало
func (r *AccountRepo) Debit(q Querier, id int64, amount float64) error {
	res, err := q.Exec(
		`UPDATE accounts SET balance = balance - $1 WHERE id = $2 AND balance >= $1`,
		amount, id,
	)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return ErrInsufficientFunds
	}
	return nil
}
