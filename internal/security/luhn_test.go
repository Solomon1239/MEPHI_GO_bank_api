package security

import "testing"

func TestLuhnValid(t *testing.T) {
	if !LuhnValid("79927398713") { // известный валидный пример
		t.Error("79927398713 должно проходить проверку Луна")
	}
	if LuhnValid("79927398714") {
		t.Error("79927398714 не должно проходить проверку Луна")
	}
}

func TestGenerateCardNumber(t *testing.T) {
	// Генератор всегда должен выдавать 16 цифр, проходящих Луна.
	for i := 0; i < 200; i++ {
		number, err := GenerateCardNumber()
		if err != nil {
			t.Fatalf("ошибка: %v", err)
		}
		if len(number) != 16 || !LuhnValid(number) {
			t.Fatalf("негодный номер: %s", number)
		}
	}
}

func TestGenerateCVV(t *testing.T) {
	cvv, err := GenerateCVV()
	if err != nil {
		t.Fatalf("ошибка: %v", err)
	}
	if len(cvv) != 3 {
		t.Fatalf("CVV должен быть из 3 цифр, получили %q", cvv)
	}
}
