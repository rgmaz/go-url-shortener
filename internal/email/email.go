package email

import (
	"fmt"

	"github.com/rgmaz/go-url-shortener/internal/config"
	"gopkg.in/gomail.v2"
)

// SendVerificationEmail sends a verification email to a user
func SendVerificationEmail(destinationEmail string, cfg *config.Config, code int) error {
	// TODO: Send better email
	dialer := gomail.NewDialer(cfg.SMTPHost, cfg.SMTPPort, cfg.SMTPUsername, cfg.SMTPPassword)

	msg := gomail.NewMessage()
	msg.SetHeader("From", cfg.SMTPUsername)
	msg.SetHeader("To", destinationEmail)
	msg.SetHeader("Subject", "Go URL Shortener Verification Code")
	msg.SetBody("text/html", fmt.Sprintf("Your verification code is: %d", code))

	if err := dialer.DialAndSend(msg); err != nil {
		return fmt.Errorf("email: failed to send email: %w", err)
	}

	return nil
}
