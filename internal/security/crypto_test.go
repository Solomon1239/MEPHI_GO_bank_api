package security

import "testing"

func TestPGPRoundTrip(t *testing.T) {
	pass := "test-passphrase"
	plain := "4532015112830366"

	enc, err := EncryptPGP(plain, pass)
	if err != nil {
		t.Fatalf("шифрование: %v", err)
	}
	if enc == plain {
		t.Fatal("шифртекст совпал с открытым текстом")
	}

	dec, err := DecryptPGP(enc, pass)
	if err != nil {
		t.Fatalf("расшифровка: %v", err)
	}
	if dec != plain {
		t.Fatalf("получили %q, ждали %q", dec, plain)
	}

	if _, err := DecryptPGP(enc, "wrong-passphrase"); err == nil {
		t.Error("неверная фраза не должна расшифровывать")
	}
}

func TestHMAC(t *testing.T) {
	secret := []byte("super-secret")

	sig := ComputeHMAC("4532015112830366", secret)
	if !ValidateHMAC("4532015112830366", sig, secret) {
		t.Error("HMAC должен совпасть для тех же данных")
	}
	if ValidateHMAC("4532015112830367", sig, secret) {
		t.Error("HMAC не должен совпасть для других данных")
	}
}

func TestPasswordHashing(t *testing.T) {
	hash, err := HashPassword("qwerty123")
	if err != nil {
		t.Fatalf("хеширование: %v", err)
	}
	if err := CheckPassword(hash, "qwerty123"); err != nil {
		t.Error("правильный пароль не прошёл проверку")
	}
	if err := CheckPassword(hash, "wrong"); err == nil {
		t.Error("неправильный пароль не должен проходить")
	}
}
