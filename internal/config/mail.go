package config

import "worldstore-api/pkg/mail"

// LoadEmailConfig initializes email settings.
func LoadEmailConfig() *mail.EmailService {
	emailConfig := mail.NewEmailConfig() // Uses ENV or config file
	return mail.NewEmailService(emailConfig)
}
