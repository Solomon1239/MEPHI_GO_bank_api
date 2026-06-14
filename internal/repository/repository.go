package repository

import (
	"database/sql"
	"errors"
)

// общий интерфейс для *sql.DB и *sql.Tx. методы репозиториев принимают его,
// чтобы одни и те же запросы работали и сами по себе, и внутри транзакции
type Querier interface {
	Exec(query string, args ...any) (sql.Result, error)
	Query(query string, args ...any) (*sql.Rows, error)
	QueryRow(query string, args ...any) *sql.Row
}

// типовые ошибки слоя данных, по ним сервисы выбирают http-статус
var (
	ErrNotFound          = errors.New("запись не найдена")
	ErrInsufficientFunds = errors.New("недостаточно средств на счёте")
	ErrDuplicate         = errors.New("запись с такими данными уже существует")
)

type Store struct {
	DB           *sql.DB
	Users        *UserRepo
	Accounts     *AccountRepo
	Cards        *CardRepo
	Transactions *TransactionRepo
	Credits      *CreditRepo
}

func New(db *sql.DB) *Store {
	return &Store{
		DB:           db,
		Users:        &UserRepo{db: db},
		Accounts:     &AccountRepo{db: db},
		Cards:        &CardRepo{db: db},
		Transactions: &TransactionRepo{db: db},
		Credits:      &CreditRepo{db: db},
	}
}

// общая обёртка для атомарных операций (перевод, выдача кредита).
// если внутри случилась паника, откатываемся и пробрасываем её дальше
func (s *Store) WithTx(fn func(tx *sql.Tx) error) error {
	tx, err := s.DB.Begin()
	if err != nil {
		return err
	}
	defer func() {
		if p := recover(); p != nil {
			_ = tx.Rollback()
			panic(p)
		}
	}()
	if err := fn(tx); err != nil {
		_ = tx.Rollback()
		return err
	}
	return tx.Commit()
}
