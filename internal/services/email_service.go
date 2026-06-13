package services

import (
	"crypto/tls"
	"fmt"

	"github.com/go-mail/mail/v2"
	"github.com/sirupsen/logrus"
)

type EmailService struct {
	smtpHost     string
	smtpPort     int
	smtpUser     string
	smtpPassword string
}

func NewEmailService(host string, port int, user, password string) *EmailService {
	return &EmailService{
		smtpHost:     host,
		smtpPort:     port,
		smtpUser:     user,
		smtpPassword: password,
	}
}

func (s *EmailService) createMessage(to, subject, body string) *mail.Message {
	m := mail.NewMessage()
	m.SetHeader("From", s.smtpUser)
	m.SetHeader("To", to)
	m.SetHeader("Subject", subject)
	m.SetBody("text/html", body)
	return m
}

func (s *EmailService) createDialer() *mail.Dialer {
	d := mail.NewDialer(s.smtpHost, s.smtpPort, s.smtpUser, s.smtpPassword)
	d.TLSConfig = &tls.Config{
		ServerName:         s.smtpHost,
		InsecureSkipVerify: false,
	}
	return d
}

func (s *EmailService) SendPaymentNotification(email string, amount float64) error {
	body := fmt.Sprintf(`
		<h1>Спасибо за оплату!</h1>
		<p>Сумма: <strong>%.2f RUB</strong></p>
		<small>Это автоматическое уведомление</small>
	`, amount)

	m := s.createMessage(email, "Платеж успешно проведен", body)
	d := s.createDialer()

	if err := d.DialAndSend(m); err != nil {
		logrus.Errorf("SMTP error: %v", err)
		return fmt.Errorf("email sending failed")
	}

	logrus.Infof("Email sent to %s", email)
	return nil
}
