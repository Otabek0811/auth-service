package helper

import (
	"GolandProjects/auth-service/config"
	"bytes"
	"fmt"
	"html/template"
	"log"
	"net/smtp"
)

func SendEmail(cfg *config.Config, templateFile string, data map[string]string) error {
	tmpl, err := template.ParseFiles(templateFile)
	if err != nil {
		return fmt.Errorf("failed to parse template: %w", err)
	}

	var body bytes.Buffer
	if err := tmpl.Execute(&body, data); err != nil {
		return fmt.Errorf("failed to execute template: %w", err)
	}

	msg := []byte(fmt.Sprintf(
		"From: %s\r\nTo: %s\r\nSubject: %s\r\nMIME-version: 1.0;\r\nContent-Type: text/html; charset=\"UTF-8\";\r\n\r\n%s",
		cfg.EmailConfig.From,
		data["to"],
		data["subject"],
		body.String(),
	))

	auth := smtp.PlainAuth("", cfg.EmailConfig.Username, cfg.EmailConfig.Password, cfg.EmailConfig.SMTPHost)

	addr := fmt.Sprintf("%s:2525", cfg.EmailConfig.SMTPHost)
	if err := smtp.SendMail(addr, auth, cfg.EmailConfig.From, []string{data["to"]}, msg); err != nil {
		return fmt.Errorf("failed to send email: %w", err)
	}

	log.Println("✅ Email sent to:", data["to"])
	return nil
}
