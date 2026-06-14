package service

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/sirupsen/logrus"

	"bankapi/internal/models"
	"bankapi/internal/repository"
)

// интервал берём из конфига (по ТЗ 12 часов), на тестах удобно поставить 1m
type Scheduler struct {
	store    *repository.Store
	email    *EmailService
	interval time.Duration
	log      *logrus.Logger
}

func NewScheduler(store *repository.Store, email *EmailService, interval time.Duration, log *logrus.Logger) *Scheduler {
	return &Scheduler{store: store, email: email, interval: interval, log: log}
}

// запускаем цикл в горутине, он останавливается при отмене контекста
func (s *Scheduler) Start(ctx context.Context) {
	s.log.WithField("interval", s.interval.String()).Info("шедулер запущен")
	go func() {
		s.processDue() // один прогон сразу на старте, не ждём первого тика
		ticker := time.NewTicker(s.interval)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				s.log.Info("шедулер остановлен")
				return
			case <-ticker.C:
				s.processDue()
			}
		}
	}()
}

func (s *Scheduler) processDue() {
	due, err := s.store.Credits.DuePayments()
	if err != nil {
		s.log.WithError(err).Error("шедулер: не получить список платежей")
		return
	}
	if len(due) == 0 {
		s.log.Debug("шедулер: платежей к списанию нет")
		return
	}
	s.log.WithField("count", len(due)).Info("шедулер: обрабатываю платежи")
	for _, d := range due {
		s.processPayment(d)
	}
}

// если денег хватает, списываем и закрываем платёж. если нет, начисляем штраф 10%
// и оставляем платёж открытым, чтобы в следующий прогон попробовать снова
func (s *Scheduler) processPayment(d repository.DuePayment) {
	paid := false
	penalty := 0.0

	err := s.store.WithTx(func(tx *sql.Tx) error {
		debitErr := s.store.Accounts.Debit(tx, d.AccountID, d.Amount)
		if debitErr == nil {
			if err := s.store.Transactions.Create(tx, models.Transaction{
				AccountID:   d.AccountID,
				Amount:      d.Amount,
				Type:        models.TxCreditPayment,
				Description: "Списание платежа по кредиту",
			}); err != nil {
				return err
			}
			if err := s.store.Credits.MarkPaid(tx, d.ScheduleID); err != nil {
				return err
			}
			paid = true
			return nil
		}
		if errors.Is(debitErr, repository.ErrInsufficientFunds) {
			penalty = round2(d.Amount * 0.10)
			return s.store.Credits.AddPenalty(tx, d.ScheduleID, penalty)
		}
		return debitErr
	})
	if err != nil {
		s.log.WithError(err).WithField("schedule_id", d.ScheduleID).Error("шедулер: ошибка платежа")
		return
	}

	if paid {
		s.log.WithField("schedule_id", d.ScheduleID).Info("шедулер: платёж списан")
		if mailErr := s.email.SendPaymentNotification(d.Email, d.Amount); mailErr != nil {
			s.log.WithError(mailErr).Warn("шедулер: письмо об оплате не ушло")
		}
		return
	}

	s.log.WithFields(logrus.Fields{"schedule_id": d.ScheduleID, "penalty": penalty}).
		Warn("шедулер: не хватило средств, начислен штраф")
	if mailErr := s.email.SendPenaltyNotice(d.Email, penalty); mailErr != nil {
		s.log.WithError(mailErr).Warn("шедулер: письмо о штрафе не ушло")
	}
}
