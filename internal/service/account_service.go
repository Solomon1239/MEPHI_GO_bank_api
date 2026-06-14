package service

import (
	"database/sql"

	"github.com/sirupsen/logrus"

	"bankapi/internal/models"
	"bankapi/internal/repository"
)

type AccountService struct {
	store *repository.Store
	log   *logrus.Logger
}

func NewAccountService(store *repository.Store, log *logrus.Logger) *AccountService {
	return &AccountService{store: store, log: log}
}

// достаём счёт и сразу проверяем, что он принадлежит этому юзеру. вызываем
// перед каждой операцией, это и есть проверка прав на чужие счета
func (s *AccountService) ownedAccount(userID, accountID int64) (*models.Account, error) {
	acc, err := s.store.Accounts.GetByID(accountID)
	if err != nil {
		return nil, err
	}
	if acc.UserID != userID {
		return nil, ErrForbidden
	}
	return acc, nil
}

func (s *AccountService) Create(userID int64) (*models.Account, error) {
	number, err := generateAccountNumber()
	if err != nil {
		return nil, err
	}
	acc, err := s.store.Accounts.Create(userID, number)
	if err != nil {
		return nil, err
	}
	s.log.WithFields(logrus.Fields{"user_id": userID, "account_id": acc.ID}).Info("создан счёт")
	return acc, nil
}

func (s *AccountService) List(userID int64) ([]models.Account, error) {
	return s.store.Accounts.ListByUser(userID)
}

func (s *AccountService) Get(userID, accountID int64) (*models.Account, error) {
	return s.ownedAccount(userID, accountID)
}

func (s *AccountService) Deposit(userID, accountID int64, amount float64) (*models.Account, error) {
	if _, err := s.ownedAccount(userID, accountID); err != nil {
		return nil, err
	}

	err := s.store.WithTx(func(tx *sql.Tx) error {
		if err := s.store.Accounts.Credit(tx, accountID, amount); err != nil {
			return err
		}
		return s.store.Transactions.Create(tx, models.Transaction{
			AccountID:   accountID,
			Amount:      amount,
			Type:        models.TxDeposit,
			Description: "Пополнение счёта",
		})
	})
	if err != nil {
		return nil, err
	}

	s.log.WithFields(logrus.Fields{"account_id": accountID, "amount": amount}).Info("счёт пополнен")
	return s.store.Accounts.GetByID(accountID)
}

func (s *AccountService) Withdraw(userID, accountID int64, amount float64) (*models.Account, error) {
	if _, err := s.ownedAccount(userID, accountID); err != nil {
		return nil, err
	}

	// если денег не хватит, Debit вернёт ErrInsufficientFunds и транзакция откатится
	err := s.store.WithTx(func(tx *sql.Tx) error {
		if err := s.store.Accounts.Debit(tx, accountID, amount); err != nil {
			return err
		}
		return s.store.Transactions.Create(tx, models.Transaction{
			AccountID:   accountID,
			Amount:      amount,
			Type:        models.TxWithdraw,
			Description: "Списание со счёта",
		})
	})
	if err != nil {
		return nil, err
	}

	s.log.WithFields(logrus.Fields{"account_id": accountID, "amount": amount}).Info("списание со счёта")
	return s.store.Accounts.GetByID(accountID)
}

// счёт-источник должен быть наш, а получатель может быть чужим, это же перевод
func (s *AccountService) Transfer(userID int64, req models.TransferRequest) error {
	from, err := s.ownedAccount(userID, req.FromAccountID)
	if err != nil {
		return err
	}
	to, err := s.store.Accounts.GetByID(req.ToAccountID)
	if err != nil {
		return err
	}

	err = s.store.WithTx(func(tx *sql.Tx) error {
		if err := s.store.Accounts.Debit(tx, from.ID, req.Amount); err != nil {
			return err
		}
		if err := s.store.Accounts.Credit(tx, to.ID, req.Amount); err != nil {
			return err
		}
		if err := s.store.Transactions.Create(tx, models.Transaction{
			AccountID:   from.ID,
			Amount:      req.Amount,
			Type:        models.TxTransferOut,
			Description: "Перевод на счёт " + to.Number,
		}); err != nil {
			return err
		}
		return s.store.Transactions.Create(tx, models.Transaction{
			AccountID:   to.ID,
			Amount:      req.Amount,
			Type:        models.TxTransferIn,
			Description: "Перевод со счёта " + from.Number,
		})
	})
	if err != nil {
		return err
	}

	s.log.WithFields(logrus.Fields{"from": from.ID, "to": to.ID, "amount": req.Amount}).Info("перевод выполнен")
	return nil
}
