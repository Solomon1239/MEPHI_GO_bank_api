package service

import (
	"crypto/rand"
	"errors"
	"math"
	"math/big"
	"strings"
)

// ошибки бизнес-логики. про деньги и "не найдено" берём из repository, чтобы не дублировать
var (
	ErrForbidden          = errors.New("нет доступа к этому ресурсу")
	ErrInvalidCredentials = errors.New("неверный email или пароль")
	ErrUserExists         = errors.New("пользователь с таким email или username уже существует")
)

func round2(x float64) float64 {
	return math.Round(x*100) / 100
}

// генерим 20 цифр, первую делаем ненулевой, чтобы длина всегда была ровно 20
func generateAccountNumber() (string, error) {
	var sb strings.Builder
	first, err := rand.Int(rand.Reader, big.NewInt(9)) // 0..8
	if err != nil {
		return "", err
	}
	sb.WriteByte(byte('1' + first.Int64())) // 1..9

	for sb.Len() < 20 {
		n, err := rand.Int(rand.Reader, big.NewInt(10))
		if err != nil {
			return "", err
		}
		sb.WriteByte(byte('0' + n.Int64()))
	}
	return sb.String(), nil
}
