package service

import (
	"crypto/tls"
	"fmt"

	"github.com/go-mail/mail/v2"
)

const (
	smtpHost = "smtp.gmail.com"
	smtpPort = 587

	smtpUser = "your_email@gmail.com"
	smtpPass = "your_app_password"
)

func SendEmail(to string, subject string, body string) error {

	m := mail.NewMessage()

	m.SetHeader("From", smtpUser)
	m.SetHeader("To", to)
	m.SetHeader("Subject", subject)

	m.SetBody("text/html", body)

	d := mail.NewDialer(
		smtpHost,
		smtpPort,
		smtpUser,
		smtpPass,
	)

	d.TLSConfig = &tls.Config{
		InsecureSkipVerify: false,
	}

	err := d.DialAndSend(m)

	if err != nil {
		return fmt.Errorf("email sending failed")
	}

	return nil
}