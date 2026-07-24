package mail

import (
	"fmt"
	"net/smtp"
	"os"
)

func SendMail(Recipient []string, otp int, content string) error {
	auth := smtp.PlainAuth(
		"",
		os.Getenv("EMAIL"),
		os.Getenv("EMAILPASS"),
		"smtp.gmail.com",
	)
	msg := fmt.Sprintf("Subject: Email Verification\r\n\r\n%v : %d", content, otp)
	err := smtp.SendMail(
		"smtp.gmail.com:587",
		auth,
		os.Getenv("EMAIL"),
		Recipient,
		[]byte(msg),
	)
	if err != nil {
		return err
	}
	return nil
}
