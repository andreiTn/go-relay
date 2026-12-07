package mailpit

import (
	"fmt"
	"net/smtp"
)

func Send(smtpAddr, from, to, subject, body string) error {
	msg := "From: " + from + "\r\n" +
		"To: " + to + "\r\n" +
		"Subject: " + subject + "\r\n" +
		"\r\n" +
		body + "\r\n"
	if err := smtp.SendMail(smtpAddr, nil, from, []string{to}, []byte(msg)); err != nil {
		return fmt.Errorf("mailpit send: %w", err)
	}
	return nil
}
