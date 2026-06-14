package repository

import (
	"database/sql"
	"time"

	"bankapi/internal/models"
)

type TransactionRepo struct {
	db *sql.DB
}

// принимаем Querier, чтобы запись в историю попадала в ту же транзакцию,
// что и движение денег, иначе баланс и история могут разойтись
func (r *TransactionRepo) Create(q Querier, t models.Transaction) error {
	const sqlText = `
		INSERT INTO transactions (account_id, amount, type, description)
		VALUES ($1, $2, $3, $4)`
	_, err := q.Exec(sqlText, t.AccountID, t.Amount, t.Type, t.Description)
	return err
}

func (r *TransactionRepo) ListByAccount(accountID int64, limit int) ([]models.Transaction, error) {
	const q = `
		SELECT id, account_id, amount, type, description, created_at
		FROM transactions WHERE account_id = $1
		ORDER BY created_at DESC LIMIT $2`
	rows, err := r.db.Query(q, accountID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []models.Transaction
	for rows.Next() {
		var t models.Transaction
		if err := rows.Scan(&t.ID, &t.AccountID, &t.Amount, &t.Type, &t.Description, &t.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, t)
	}
	return out, rows.Err()
}

// считаем доходы и расходы по месяцам прямо в базе.
// доход это или расход определяем по типу операции
func (r *TransactionRepo) MonthlyStats(userID int64, since time.Time) ([]models.MonthlyStat, error) {
	const q = `
		SELECT to_char(t.created_at, 'YYYY-MM') AS m,
		       COALESCE(SUM(CASE WHEN t.type IN ('deposit','transfer_in','credit_issue')
		                         THEN t.amount ELSE 0 END), 0) AS income,
		       COALESCE(SUM(CASE WHEN t.type IN ('withdraw','transfer_out','card_payment','credit_payment','penalty')
		                         THEN t.amount ELSE 0 END), 0) AS expense
		FROM transactions t
		JOIN accounts a ON a.id = t.account_id
		WHERE a.user_id = $1 AND t.created_at >= $2
		GROUP BY m ORDER BY m`

	rows, err := r.db.Query(q, userID, since)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []models.MonthlyStat
	for rows.Next() {
		var s models.MonthlyStat
		if err := rows.Scan(&s.Month, &s.Income, &s.Expense); err != nil {
			return nil, err
		}
		out = append(out, s)
	}
	return out, rows.Err()
}
