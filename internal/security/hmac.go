package security

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
)

func ComputeHMAC(data string, secret []byte) string {
	h := hmac.New(sha256.New, secret)
	h.Write([]byte(data))
	return hex.EncodeToString(h.Sum(nil))
}

// сравниваем через hmac.Equal, оно работает за постоянное время (защита от timing-атак)
func ValidateHMAC(data, expected string, secret []byte) bool {
	return hmac.Equal([]byte(ComputeHMAC(data, secret)), []byte(expected))
}
