package repository

import (
	"database/sql"
	"errors"

	"bankapi/internal/models"
)

type CardRepo struct {
	db *sql.DB
}

func (r *CardRepo) Create(c models.Card) (*models.Card, error) {
	const q = `
		INSERT INTO cards (account_id, user_id, number_encrypted, expiry_encrypted, cvv_hash, number_hmac)
		VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING id, created_at`
	err := r.db.QueryRow(q,
		c.AccountID, c.UserID, c.NumberEncrypted, c.ExpiryEncrypted, c.CVVHash, c.NumberHMAC,
	).Scan(&c.ID, &c.CreatedAt)
	if err != nil {
		return nil, err
	}
	return &c, nil
}

func (r *CardRepo) GetByID(id int64) (*models.Card, error) {
	const q = `
		SELECT id, account_id, user_id, number_encrypted, expiry_encrypted, cvv_hash, number_hmac, created_at
		FROM cards WHERE id = $1`
	c := &models.Card{}
	err := r.db.QueryRow(q, id).Scan(
		&c.ID, &c.AccountID, &c.UserID, &c.NumberEncrypted, &c.ExpiryEncrypted, &c.CVVHash, &c.NumberHMAC, &c.CreatedAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return c, nil
}

func (r *CardRepo) ListByUser(userID int64) ([]models.Card, error) {
	const q = `
		SELECT id, account_id, user_id, number_encrypted, expiry_encrypted, cvv_hash, number_hmac, created_at
		FROM cards WHERE user_id = $1 ORDER BY id`
	return r.scanList(q, userID)
}

func (r *CardRepo) ListByAccount(accountID int64) ([]models.Card, error) {
	const q = `
		SELECT id, account_id, user_id, number_encrypted, expiry_encrypted, cvv_hash, number_hmac, created_at
		FROM cards WHERE account_id = $1 ORDER BY id`
	return r.scanList(q, accountID)
}

func (r *CardRepo) scanList(query string, arg int64) ([]models.Card, error) {
	rows, err := r.db.Query(query, arg)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []models.Card
	for rows.Next() {
		var c models.Card
		if err := rows.Scan(
			&c.ID, &c.AccountID, &c.UserID, &c.NumberEncrypted, &c.ExpiryEncrypted, &c.CVVHash, &c.NumberHMAC, &c.CreatedAt,
		); err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}
