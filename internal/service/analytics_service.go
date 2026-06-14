package service

import (
	"time"

	"github.com/sirupsen/logrus"

	"bankapi/internal/models"
	"bankapi/internal/repository"
)

type AnalyticsService struct {
	store *repository.Store
	log   *logrus.Logger
}

func NewAnalyticsService(store *repository.Store, log *logrus.Logger) *AnalyticsService {
	return &AnalyticsService{store: store, log: log}
}

// сводка за последние полгода плюс текущая кредитная нагрузка
func (s *AnalyticsService) Overview(userID int64) (*models.Analytics, error) {
	since := time.Now().AddDate(0, -6, 0)

	months, err := s.store.Transactions.MonthlyStats(userID, since)
	if err != nil {
		return nil, err
	}

	var totalIncome, totalExpense float64
	for _, m := range months {
		totalIncome += m.Income
		totalExpense += m.Expense
	}

	load, err := s.store.Credits.CreditLoad(userID)
	if err != nil {
		return nil, err
	}

	return &models.Analytics{
		TotalIncome:  round2(totalIncome),
		TotalExpense: round2(totalExpense),
		ByMonth:      months,
		CreditLoad:   load,
	}, nil
}

// вычитаем из текущего остатка все платежи по кредитам, попавшие в окно.
// потолок 365 дней из ТЗ
func (s *AnalyticsService) PredictBalance(userID, accountID int64, days int) (*models.BalancePrediction, error) {
	if days < 1 {
		days = 1
	}
	if days > 365 {
		days = 365
	}

	acc, err := s.store.Accounts.GetByID(accountID)
	if err != nil {
		return nil, err
	}
	if acc.UserID != userID {
		return nil, ErrForbidden
	}

	until := time.Now().AddDate(0, 0, days)
	payments, err := s.store.Credits.UpcomingPaymentsByAccount(accountID, until)
	if err != nil {
		return nil, err
	}

	balance := acc.Balance
	timeline := make([]models.PredictionDay, 0, len(payments))
	for _, p := range payments {
		balance = round2(balance - p.Amount)
		timeline = append(timeline, models.PredictionDay{
			Date:    p.DueDate.Format("2006-01-02"),
			Change:  round2(-p.Amount),
			Balance: balance,
		})
	}

	return &models.BalancePrediction{
		AccountID:        accountID,
		CurrentBalance:   acc.Balance,
		Days:             days,
		PredictedBalance: balance,
		Timeline:         timeline,
	}, nil
}
