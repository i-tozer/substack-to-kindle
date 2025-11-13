package sender

import (
	"fmt"
	"os"
	"strings"
	"strconv"
	"gopkg.in/gomail.v2"

	"substack-to-kindle/pkg/converter"
)

// EmailConfig contains email configuration
type EmailConfig struct {
	From     string
	To       string
	Password string
	SMTPHost string
	SMTPPort string
	SMTPUser string
}

// SendToKindle sends a converted file to a Kindle device via email
func SendToKindle(result *converter.ConversionResult, config EmailConfig) error {

	// Create new message
	m := gomail.NewMessage()

	// Set headers
	m.SetHeader("From", config.From)
	m.SetHeader("To", config.To)
	m.SetHeader("Subject", result.Title)
	m.SetBody("text/plain", "Sending substack article to your kindle.")
	m.Attach(result.FilePath)

	port, err := strconv.Atoi(config.SMTPPort)
	if err != nil {
		fmt.Printf("Invalid SMTP port: %v", err)
		return nil
	}

	// choose SMTP user: prefer smtpUser, fallback to fromEmail
	user := strings.TrimSpace(config.SMTPUser)
	if user == "" {
		user = strings.TrimSpace(config.From)
	}

	d := gomail.NewDialer(config.SMTPHost, port, user, config.Password)

	if err := d.DialAndSend(m); err != nil {
		fmt.Printf("Failed to send email: %v\n", err)
		return nil
	}

	return nil
}

// LoadEmailConfigFromEnv loads email configuration from environment variables
func LoadEmailConfigFromEnv() EmailConfig {
	return EmailConfig{
		From:     os.Getenv("EMAIL_FROM"),
		To:       os.Getenv("EMAIL_TO"),
		Password: os.Getenv("EMAIL_PASSWORD"),
		SMTPHost: os.Getenv("SMTP_HOST"),
		SMTPPort: os.Getenv("SMTP_PORT"),
		SMTPUser: os.Getenv("SMTP_USER"),
	}
}
