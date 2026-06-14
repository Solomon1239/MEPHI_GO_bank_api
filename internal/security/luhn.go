package security

import (
	"crypto/rand"
	"errors"
	"math/big"
	"strconv"
)

// проверка номера по алгоритму Луна: идём справа налево и удваиваем каждую вторую цифру
func LuhnValid(number string) bool {
	sum := 0
	double := false
	for i := len(number) - 1; i >= 0; i-- {
		if number[i] < '0' || number[i] > '9' {
			return false
		}
		d := int(number[i] - '0')
		if double {
			if d *= 2; d > 9 {
				d -= 9
			}
		}
		sum += d
		double = !double
	}
	return sum%10 == 0
}

// генерим 15 случайных цифр (первая 4, как у Visa) и подбираем контрольную.
// подбираем перебором, а не формулой, чтобы не путаться с чётностью разрядов
func GenerateCardNumber() (string, error) {
	digits := make([]byte, 16)
	digits[0] = '4'
	for i := 1; i < 15; i++ {
		n, err := rand.Int(rand.Reader, big.NewInt(10))
		if err != nil {
			return "", err
		}
		digits[i] = byte('0' + n.Int64())
	}
	partial := string(digits[:15])
	for c := 0; c < 10; c++ {
		if candidate := partial + strconv.Itoa(c); LuhnValid(candidate) {
			return candidate, nil
		}
	}
	return "", errors.New("не удалось подобрать контрольную цифру")
}

func GenerateCVV() (string, error) {
	n, err := rand.Int(rand.Reader, big.NewInt(1000))
	if err != nil {
		return "", err
	}
	return leftPad(strconv.FormatInt(n.Int64(), 10), 3), nil
}

func leftPad(s string, width int) string {
	for len(s) < width {
		s = "0" + s
	}
	return s
}
