package repository

import (
	"database/sql"
	"errors"

	"github.com/lib/pq"

	"bankapi/internal/models"
)

type UserRepo struct {
	db *sql.DB
}

func (r *UserRepo) Create(username, email, passwordHash string) (*models.User, error) {
	const q = `
		INSERT INTO users (username, email, password_hash)
		VALUES ($1, $2, $3)
		RETURNING id, created_at`

	u := &models.User{Username: username, Email: email, PasswordHash: passwordHash}
	err := r.db.QueryRow(q, username, email, passwordHash).Scan(&u.ID, &u.CreatedAt)
	if err != nil {
		// 23505 это unique_violation. ловим случай, когда гонку не поймала
		// предварительная проверка, и отдаём ErrDuplicate
		var pqErr *pq.Error
		if errors.As(err, &pqErr) && pqErr.Code == "23505" {
			return nil, ErrDuplicate
		}
		return nil, err
	}
	return u, nil
}

// проверяем заранее, чтобы вернуть понятную ошибку до вставки.
// уникальный индекс в базе остаётся последней страховкой
func (r *UserRepo) ExistsByEmailOrUsername(email, username string) (bool, error) {
	const q = `SELECT EXISTS(SELECT 1 FROM users WHERE email = $1 OR username = $2)`
	var exists bool
	if err := r.db.QueryRow(q, email, username).Scan(&exists); err != nil {
		return false, err
	}
	return exists, nil
}

func (r *UserRepo) GetByEmail(email string) (*models.User, error) {
	const q = `SELECT id, username, email, password_hash, created_at FROM users WHERE email = $1`
	u := &models.User{}
	err := r.db.QueryRow(q, email).Scan(&u.ID, &u.Username, &u.Email, &u.PasswordHash, &u.CreatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return u, nil
}

func (r *UserRepo) GetByID(id int64) (*models.User, error) {
	const q = `SELECT id, username, email, password_hash, created_at FROM users WHERE id = $1`
	u := &models.User{}
	err := r.db.QueryRow(q, id).Scan(&u.ID, &u.Username, &u.Email, &u.PasswordHash, &u.CreatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return u, nil
}
