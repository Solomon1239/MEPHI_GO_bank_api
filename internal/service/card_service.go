package service

import (
	"database/sql"
	"time"

	"github.com/sirupsen/logrus"

	"bankapi/internal/models"
	"bankapi/internal/repository"
	"bankapi/internal/security"
)

type CardService struct {
	store      *repository.Store
	pgpPass    string
	hmacSecret []byte
	log        *logrus.Logger
}

func NewCardService(store *repository.Store, pgpPass, hmacSecret string, log *logrus.Logger) *CardService {
	return &CardService{store: store, pgpPass: pgpPass, hmacSecret: []byte(hmacSecret), log: log}
}

// выпуск карты: номер по Луну, срок на 4 года вперёд, cvv случайный.
// в базу кладём номер и срок под PGP, cvv под bcrypt, плюс hmac от номера
func (s *CardService) Issue(userID, accountID int64) (*models.CardView, error) {
	acc, err := s.store.Accounts.GetByID(accountID)
	if err != nil {
		return nil, err
	}
	if acc.UserID != userID {
		return nil, ErrForbidden
	}

	number, err := security.GenerateCardNumber()
	if err != nil {
		return nil, err
	}
	cvv, err := security.GenerateCVV()
	if err != nil {
		return nil, err
	}
	expiry := time.Now().AddDate(4, 0, 0).Format("01/06") // MM/YY

	numberEnc, err := security.EncryptPGP(number, s.pgpPass)
	if err != nil {
		return nil, err
	}
	expiryEnc, err := security.EncryptPGP(expiry, s.pgpPass)
	if err != nil {
		return nil, err
	}
	cvvHash, err := security.HashCVV(cvv)
	if err != nil {
		return nil, err
	}

	card := models.Card{
		AccountID:       accountID,
		UserID:          userID,
		NumberEncrypted: numberEnc,
		ExpiryEncrypted: expiryEnc,
		CVVHash:         cvvHash,
		NumberHMAC:      security.ComputeHMAC(number, s.hmacSecret),
	}
	saved, err := s.store.Cards.Create(card)
	if err != nil {
		return nil, err
	}

	s.log.WithFields(logrus.Fields{"user_id": userID, "card_id": saved.ID}).Info("выпущена карта")

	// открытые значения и так на руках, расшифровывать только что сохранённое незачем
	return &models.CardView{
		ID:        saved.ID,
		AccountID: accountID,
		Number:    number,
		Expiry:    expiry,
		CreatedAt: saved.CreatedAt,
	}, nil
}

// отдаём карты расшифрованными. если hmac не сошёлся, значит данные меняли
// в обход приложения, такую карту пропускаем и пишем в лог
func (s *CardService) ListByUser(userID int64) ([]models.CardView, error) {
	cards, err := s.store.Cards.ListByUser(userID)
	if err != nil {
		return nil, err
	}

	views := make([]models.CardView, 0, len(cards))
	for _, c := range cards {
		number, err := security.DecryptPGP(c.NumberEncrypted, s.pgpPass)
		if err != nil {
			s.log.WithError(err).WithField("card_id", c.ID).Error("не расшифровать номер карты")
			continue
		}
		if !security.ValidateHMAC(number, c.NumberHMAC, s.hmacSecret) {
			s.log.WithField("card_id", c.ID).Warn("HMAC карты не сошёлся, данные могли поменять")
			continue
		}
		expiry, err := security.DecryptPGP(c.ExpiryEncrypted, s.pgpPass)
		if err != nil {
			s.log.WithError(err).WithField("card_id", c.ID).Error("не расшифровать срок карты")
			continue
		}
		views = append(views, models.CardView{
			ID:        c.ID,
			AccountID: c.AccountID,
			Number:    number,
			Expiry:    expiry,
			CreatedAt: c.CreatedAt,
		})
	}
	return views, nil
}

// оплата картой, то есть списание с привязанного к ней счёта
func (s *CardService) Pay(userID, cardID int64, amount float64) (*models.Account, error) {
	card, err := s.store.Cards.GetByID(cardID)
	if err != nil {
		return nil, err
	}
	if card.UserID != userID {
		return nil, ErrForbidden
	}

	err = s.store.WithTx(func(tx *sql.Tx) error {
		if err := s.store.Accounts.Debit(tx, card.AccountID, amount); err != nil {
			return err
		}
		return s.store.Transactions.Create(tx, models.Transaction{
			AccountID:   card.AccountID,
			Amount:      amount,
			Type:        models.TxCardPayment,
			Description: "Оплата картой",
		})
	})
	if err != nil {
		return nil, err
	}

	s.log.WithFields(logrus.Fields{"card_id": cardID, "amount": amount}).Info("оплата картой")
	return s.store.Accounts.GetByID(card.AccountID)
}
