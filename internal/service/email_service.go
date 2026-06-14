package service

import (
	"crypto/tls"
	"fmt"

	mail "github.com/go-mail/mail/v2"
	"github.com/sirupsen/logrus"
)

// при SMTP_ENABLED=false письма не уходят, а пишутся в лог. удобно для
// локального запуска и тестов, реальный почтовый сервер не нужен
type EmailService struct {
	enabled bool
	host    string
	port    int
	user    string
	pass    string
	from    string
	log     *logrus.Logger
}

func NewEmailService(enabled bool, host string, port int, user, pass, from string, log *logrus.Logger) *EmailService {
	return &EmailService{enabled: enabled, host: host, port: port, user: user, pass: pass, from: from, log: log}
}

func (s *EmailService) send(to, subject, htmlBody string) error {
	if !s.enabled {
		s.log.WithFields(logrus.Fields{"to": to, "subject": subject}).Info("SMTP выключен, письмо только в лог")
		return nil
	}

	m := mail.NewMessage()
	m.SetHeader("From", s.from)
	m.SetHeader("To", to)
	m.SetHeader("Subject", subject)
	m.SetBody("text/html", htmlBody)

	d := mail.NewDialer(s.host, s.port, s.user, s.pass)
	d.TLSConfig = &tls.Config{ServerName: s.host} // сертификат проверяем, не отключаем

	if err := d.DialAndSend(m); err != nil {
		s.log.WithError(err).WithField("to", to).Error("письмо не отправлено")
		return fmt.Errorf("ошибка отправки письма")
	}

	s.log.WithField("to", to).Info("письмо отправлено")
	return nil
}

func (s *EmailService) SendPaymentNotification(to string, amount float64) error {
	body := fmt.Sprintf(`<h2>Платёж по кредиту прошёл</h2>
		<p>Списано: <strong>%.2f ₽</strong>.</p>`, amount)
	return s.send(to, "Платёж по кредиту прошёл", body)
}

func (s *EmailService) SendPenaltyNotice(to string, amount float64) error {
	body := fmt.Sprintf(`<h2>Не удалось списать платёж</h2>
		<p>На счёте не хватило средств. Начислен штраф <strong>%.2f ₽</strong> (10%%).</p>
		<p>Пополните счёт, чтобы не копить штрафы.</p>`, amount)
	return s.send(to, "Просрочка платежа по кредиту", body)
}

func (s *EmailService) SendCreditIssued(to string, amount, monthly float64) error {
	body := fmt.Sprintf(`<h2>Кредит оформлен</h2>
		<p>Сумма: <strong>%.2f ₽</strong>, ежемесячный платёж: <strong>%.2f ₽</strong>.</p>`, amount, monthly)
	return s.send(to, "Кредит оформлен", body)
}
