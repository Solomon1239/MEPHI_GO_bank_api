package models

type MonthlyStat struct {
	Month   string  `json:"month"` // YYYY-MM
	Income  float64 `json:"income"`
	Expense float64 `json:"expense"`
}

type CreditLoad struct {
	ActiveCredits   int     `json:"active_credits"`
	TotalDebt       float64 `json:"total_debt"`       // остаток к выплате с учётом штрафов
	MonthlyPayments float64 `json:"monthly_payments"` // суммарный ежемесячный платёж
}

type Analytics struct {
	TotalIncome  float64       `json:"total_income"`
	TotalExpense float64       `json:"total_expense"`
	ByMonth      []MonthlyStat `json:"by_month"`
	CreditLoad   CreditLoad    `json:"credit_load"`
}

type PredictionDay struct {
	Date    string  `json:"date"`
	Change  float64 `json:"change"`
	Balance float64 `json:"balance"`
}

type BalancePrediction struct {
	AccountID        int64           `json:"account_id"`
	CurrentBalance   float64         `json:"current_balance"`
	Days             int             `json:"days"`
	PredictedBalance float64         `json:"predicted_balance"`
	Timeline         []PredictionDay `json:"timeline"`
}
