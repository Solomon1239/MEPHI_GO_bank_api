package security

import (
	"bytes"
	"errors"
	"io"
	"strings"

	"github.com/ProtonMail/go-crypto/openpgp"
	"github.com/ProtonMail/go-crypto/openpgp/armor"
)

// шифруем симметрично, по парольной фразе. для хранения номера и срока карты
// пара ключей не нужна, а на выходе обычный armored PGP-блок

func EncryptPGP(plaintext, passphrase string) (string, error) {
	buf := new(bytes.Buffer)

	armorWriter, err := armor.Encode(buf, "PGP MESSAGE", nil)
	if err != nil {
		return "", err
	}
	plainWriter, err := openpgp.SymmetricallyEncrypt(armorWriter, []byte(passphrase), nil, nil)
	if err != nil {
		return "", err
	}
	if _, err := plainWriter.Write([]byte(plaintext)); err != nil {
		return "", err
	}
	// закрываем строго в таком порядке: сначала шифрующий поток, потом armor
	if err := plainWriter.Close(); err != nil {
		return "", err
	}
	if err := armorWriter.Close(); err != nil {
		return "", err
	}
	return buf.String(), nil
}

func DecryptPGP(ciphertext, passphrase string) (string, error) {
	block, err := armor.Decode(strings.NewReader(ciphertext))
	if err != nil {
		return "", err
	}

	tried := false
	prompt := func(keys []openpgp.Key, symmetric bool) ([]byte, error) {
		// prompt может вызваться несколько раз. если фраза не подошла с первого
		// раза, отдаём ошибку, иначе будет бесконечный цикл
		if tried {
			return nil, errors.New("неверная парольная фраза PGP")
		}
		tried = true
		return []byte(passphrase), nil
	}

	md, err := openpgp.ReadMessage(block.Body, nil, prompt, nil)
	if err != nil {
		return "", err
	}
	data, err := io.ReadAll(md.UnverifiedBody)
	if err != nil {
		return "", err
	}
	return string(data), nil
}
