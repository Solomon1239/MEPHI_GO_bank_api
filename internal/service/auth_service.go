package service

import (
	"errors"

	"github.com/sirupsen/logrus"

	"bankapi/internal/models"
	"bankapi/internal/repository"
	"bankapi/internal/security"
)

type AuthService struct {
	store     *repository.Store
	jwtSecret string
	log       *logrus.Logger
}

func NewAuthService(store *repository.Store, jwtSecret string, log *logrus.Logger) *AuthService {
	return &AuthService{store: store, jwtSecret: jwtSecret, log: log}
}

func (s *AuthService) Register(req models.RegisterRequest) (*models.AuthResponse, error) {
	exists, err := s.store.Users.ExistsByEmailOrUsername(req.Email, req.Username)
	if err != nil {
		return nil, err
	}
	if exists {
		return nil, ErrUserExists
	}

	hash, err := security.HashPassword(req.Password)
	if err != nil {
		return nil, err
	}

	user, err := s.store.Users.Create(req.Username, req.Email, hash)
	if err != nil {
		// на случай если уникальность нарушили между проверкой и вставкой
		if errors.Is(err, repository.ErrDuplicate) {
			return nil, ErrUserExists
		}
		return nil, err
	}

	token, err := security.GenerateJWT(user.ID, s.jwtSecret)
	if err != nil {
		return nil, err
	}

	s.log.WithField("user_id", user.ID).Info("зарегистрирован пользователь")
	return &models.AuthResponse{Token: token, User: *user}, nil
}

// не уточняем что именно не так (нет юзера или неверный пароль), это подсказка для перебора
func (s *AuthService) Login(req models.LoginRequest) (*models.AuthResponse, error) {
	user, err := s.store.Users.GetByEmail(req.Email)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, ErrInvalidCredentials
		}
		return nil, err
	}

	if err := security.CheckPassword(user.PasswordHash, req.Password); err != nil {
		return nil, ErrInvalidCredentials
	}

	token, err := security.GenerateJWT(user.ID, s.jwtSecret)
	if err != nil {
		return nil, err
	}

	s.log.WithField("user_id", user.ID).Info("вход в систему")
	return &models.AuthResponse{Token: token, User: *user}, nil
}
