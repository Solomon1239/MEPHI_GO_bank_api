package repository

import (
	"database/sql"
	"errors"
	"time"

	"bankapi/internal/models"
)

type CreditRepo struct {
	db *sql.DB
}

// данные для шедулера: какой платёж, с какого счёта списывать и кому слать письмо.
// собираем одним join
type DuePayment struct {
	ScheduleID int64
	CreditID   int64
	AccountID  int64
	UserID     int64
	Email      string
	Amount     float64
	Penalty    float64
}

func (r *CreditRepo) Create(q Querier, c models.Credit) (int64, error) {
	const sqlText = `
		INSERT INTO credits (user_id, account_id, amount, interest_rate, term_months, monthly_payment)
		VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING id`
	var id int64
	err := q.QueryRow(sqlText,
		c.UserID, c.AccountID, c.Amount, c.InterestRate, c.TermMonths, c.MonthlyPayment,
	).Scan(&id)
	return id, err
}

func (r *CreditRepo) GetByID(id int64) (*models.Credit, error) {
	const q = `
		SELECT id, user_id, account_id, amount, interest_rate, term_months, monthly_payment, created_at
		FROM credits WHERE id = $1`
	c := &models.Credit{}
	err := r.db.QueryRow(q, id).Scan(
		&c.ID, &c.UserID, &c.AccountID, &c.Amount, &c.InterestRate, &c.TermMonths, &c.MonthlyPayment, &c.CreatedAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return c, nil
}

func (r *CreditRepo) ListByUser(userID int64) ([]models.Credit, error) {
	const q = `
		SELECT id, user_id, account_id, amount, interest_rate, term_months, monthly_payment, created_at
		FROM credits WHERE user_id = $1 ORDER BY id`
	rows, err := r.db.Query(q, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []models.Credit
	for rows.Next() {
		var c models.Credit
		if err := rows.Scan(&c.ID, &c.UserID, &c.AccountID, &c.Amount, &c.InterestRate, &c.TermMonths, &c.MonthlyPayment, &c.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

// вставляем весь график пачкой, в той же транзакции что и сам кредит
func (r *CreditRepo) CreateSchedule(q Querier, items []models.PaymentSchedule) error {
	const sqlText = `
		INSERT INTO payment_schedules (credit_id, payment_number, due_date, amount)
		VALUES ($1, $2, $3, $4)`
	for _, p := range items {
		if _, err := q.Exec(sqlText, p.CreditID, p.PaymentNumber, p.DueDate, p.Amount); err != nil {
			return err
		}
	}
	return nil
}

func (r *CreditRepo) GetSchedule(creditID int64) ([]models.PaymentSchedule, error) {
	const q = `
		SELECT id, credit_id, payment_number, due_date, amount, paid, paid_at, penalty
		FROM payment_schedules WHERE credit_id = $1 ORDER BY payment_number`
	rows, err := r.db.Query(q, creditID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []models.PaymentSchedule
	for rows.Next() {
		var p models.PaymentSchedule
		if err := rows.Scan(&p.ID, &p.CreditID, &p.PaymentNumber, &p.DueDate, &p.Amount, &p.Paid, &p.PaidAt, &p.Penalty); err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, rows.Err()
}

// список для шедулера: неоплаченные платежи, у которых уже наступил срок
func (r *CreditRepo) DuePayments() ([]DuePayment, error) {
	const q = `
		SELECT ps.id, ps.credit_id, c.account_id, c.user_id, u.email, ps.amount, ps.penalty
		FROM payment_schedules ps
		JOIN credits c ON c.id = ps.credit_id
		JOIN users u   ON u.id = c.user_id
		WHERE ps.paid = FALSE AND ps.due_date <= CURRENT_DATE
		ORDER BY ps.due_date`
	rows, err := r.db.Query(q)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []DuePayment
	for rows.Next() {
		var d DuePayment
		if err := rows.Scan(&d.ScheduleID, &d.CreditID, &d.AccountID, &d.UserID, &d.Email, &d.Amount, &d.Penalty); err != nil {
			return nil, err
		}
		out = append(out, d)
	}
	return out, rows.Err()
}

func (r *CreditRepo) MarkPaid(q Querier, scheduleID int64) error {
	_, err := q.Exec(`UPDATE payment_schedules SET paid = TRUE, paid_at = now() WHERE id = $1`, scheduleID)
	return err
}

// штраф добавляем и в penalty, и в amount, чтобы в следующий раз списывать уже с ним
func (r *CreditRepo) AddPenalty(q Querier, scheduleID int64, penalty float64) error {
	_, err := q.Exec(
		`UPDATE payment_schedules SET penalty = penalty + $1, amount = amount + $1 WHERE id = $2`,
		penalty, scheduleID,
	)
	return err
}

// считаем число активных кредитов, остаток к выплате и общий платёж в месяц
func (r *CreditRepo) CreditLoad(userID int64) (models.CreditLoad, error) {
	const q = `
		SELECT
			(SELECT COUNT(*) FROM credits c
			 WHERE c.user_id = $1
			   AND EXISTS (SELECT 1 FROM payment_schedules ps WHERE ps.credit_id = c.id AND ps.paid = FALSE)) AS active,
			COALESCE((SELECT SUM(ps.amount) FROM payment_schedules ps
			          JOIN credits c ON c.id = ps.credit_id
			          WHERE c.user_id = $1 AND ps.paid = FALSE), 0) AS debt,
			COALESCE((SELECT SUM(c.monthly_payment) FROM credits c
			          WHERE c.user_id = $1
			            AND EXISTS (SELECT 1 FROM payment_schedules ps WHERE ps.credit_id = c.id AND ps.paid = FALSE)), 0) AS monthly`

	var cl models.CreditLoad
	err := r.db.QueryRow(q, userID).Scan(&cl.ActiveCredits, &cl.TotalDebt, &cl.MonthlyPayments)
	return cl, err
}

// будущие неоплаченные платежи по счёту до даты until, нужно для прогноза
func (r *CreditRepo) UpcomingPaymentsByAccount(accountID int64, until time.Time) ([]models.PaymentSchedule, error) {
	const q = `
		SELECT ps.id, ps.credit_id, ps.payment_number, ps.due_date, ps.amount, ps.paid, ps.paid_at, ps.penalty
		FROM payment_schedules ps
		JOIN credits c ON c.id = ps.credit_id
		WHERE c.account_id = $1 AND ps.paid = FALSE AND ps.due_date <= $2
		ORDER BY ps.due_date`
	rows, err := r.db.Query(q, accountID, until)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []models.PaymentSchedule
	for rows.Next() {
		var p models.PaymentSchedule
		if err := rows.Scan(&p.ID, &p.CreditID, &p.PaymentNumber, &p.DueDate, &p.Amount, &p.Paid, &p.PaidAt, &p.Penalty); err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, rows.Err()
}
