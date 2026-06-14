package service

import (
	"math"
	"testing"
	"time"
)

func TestAnnuityPayment(t *testing.T) {
	// 100 000 на 12 месяцев под 12%, правильный платёж около 8884.88
	got := annuityPayment(100000, 12, 12)
	if math.Abs(got-8884.88) > 0.5 {
		t.Fatalf("платёж %.2f, ждали около 8884.88", got)
	}
	// при нулевой ставке это просто деление суммы на срок
	if got := annuityPayment(12000, 0, 12); math.Abs(got-1000) > 0.001 {
		t.Fatalf("при нулевой ставке ждали 1000, получили %.2f", got)
	}
}

func TestBuildScheduleLength(t *testing.T) {
	schedule := buildSchedule(1, 1000, 6, time.Now())
	if len(schedule) != 6 {
		t.Fatalf("в графике %d платежей, ждали 6", len(schedule))
	}
	for i, p := range schedule {
		if p.PaymentNumber != i+1 {
			t.Fatalf("платёж #%d имеет номер %d", i+1, p.PaymentNumber)
		}
	}
}
