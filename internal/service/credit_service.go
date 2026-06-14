package service

import (
	"database/sql"
	"math"
	"time"

	"github.com/sirupsen/logrus"

	"bankapi/internal/models"
	"bankapi/internal/repository"
)

// запасная ставка на случай, если ЦБ недоступен, чтобы оформление не падало офлайн
const fallbackKeyRate = 16.0

type CreditService struct {
	store  *repository.Store
	cbr    *CBRClient
	email  *EmailService
	margin float64
	log    *logrus.Logger
}

func NewCreditService(store *repository.Store, cbr *CBRClient, email *EmailService, margin float64, log *logrus.Logger) *CreditService {
	return &CreditService{store: store, cbr: cbr, email: email, margin: margin, log: log}
}

// оформление кредита: считаем ставку (ЦБ плюс маржа) и аннуитет, потом в одной
// транзакции создаём кредит, зачисляем деньги на счёт и раскладываем график
func (s *CreditService) Issue(userID int64, req models.CreateCreditRequest) (*models.Credit, error) {
	acc, err := s.store.Accounts.GetByID(req.AccountID)
	if err != nil {
		return nil, err
	}
	if acc.UserID != userID {
		return nil, ErrForbidden
	}

	keyRate, err := s.cbr.KeyRate()
	if err != nil {
		s.log.WithError(err).Warn("ставка ЦБ недоступна, беру запасную")
		keyRate = fallbackKeyRate
	}
	annualRate := round2(keyRate + s.margin)
	monthly := annuityPayment(req.Amount, annualRate, req.TermMonths)

	credit := models.Credit{
		UserID:         userID,
		AccountID:      req.AccountID,
		Amount:         req.Amount,
		InterestRate:   annualRate,
		TermMonths:     req.TermMonths,
		MonthlyPayment: monthly,
	}

	err = s.store.WithTx(func(tx *sql.Tx) error {
		id, err := s.store.Credits.Create(tx, credit)
		if err != nil {
			return err
		}
		credit.ID = id

		if err := s.store.Accounts.Credit(tx, req.AccountID, req.Amount); err != nil {
			return err
		}
		if err := s.store.Transactions.Create(tx, models.Transaction{
			AccountID:   req.AccountID,
			Amount:      req.Amount,
			Type:        models.TxCreditIssue,
			Description: "Выдача кредита",
		}); err != nil {
			return err
		}

		return s.store.Credits.CreateSchedule(tx, buildSchedule(id, monthly, req.TermMonths, time.Now()))
	})
	if err != nil {
		return nil, err
	}

	// письмо не критично, ошибку только логируем, из-за smtp запрос не валим
	if user, uerr := s.store.Users.GetByID(userID); uerr == nil {
		if mailErr := s.email.SendCreditIssued(user.Email, req.Amount, monthly); mailErr != nil {
			s.log.WithError(mailErr).Warn("письмо об оформлении кредита не ушло")
		}
	}

	s.log.WithFields(logrus.Fields{"credit_id": credit.ID, "rate": annualRate, "monthly": monthly}).Info("оформлен кредит")
	return &credit, nil
}

func (s *CreditService) Schedule(userID, creditID int64) ([]models.PaymentSchedule, error) {
	credit, err := s.store.Credits.GetByID(creditID)
	if err != nil {
		return nil, err
	}
	if credit.UserID != userID {
		return nil, ErrForbidden
	}
	return s.store.Credits.GetSchedule(creditID)
}

func (s *CreditService) List(userID int64) ([]models.Credit, error) {
	return s.store.Credits.ListByUser(userID)
}

// аннуитетный платёж. r это месячная ставка (годовая / 12 / 100).
// нулевую ставку считаем отдельно, простым делением, чтобы не делить на ноль
func annuityPayment(principal, annualRatePct float64, months int) float64 {
	if months <= 0 {
		return 0
	}
	r := annualRatePct / 100 / 12
	if r == 0 {
		return round2(principal / float64(months))
	}
	pow := math.Pow(1+r, float64(months))
	return round2(principal * r * pow / (pow - 1))
}

func buildSchedule(creditID int64, monthly float64, months int, start time.Time) []models.PaymentSchedule {
	out := make([]models.PaymentSchedule, 0, months)
	for i := 1; i <= months; i++ {
		out = append(out, models.PaymentSchedule{
			CreditID:      creditID,
			PaymentNumber: i,
			DueDate:       start.AddDate(0, i, 0),
			Amount:        monthly,
		})
	}
	return out
}
