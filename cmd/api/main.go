package main

import (
	"log"

	"github.com/joho/godotenv"

	"github.com/ChinawatDc/017-go-api-send-email/internal/config"
	"github.com/ChinawatDc/017-go-api-send-email/internal/httpserver"
	"github.com/ChinawatDc/017-go-api-send-email/internal/mail"
	"github.com/ChinawatDc/017-go-api-send-email/internal/queue"
)

func main() {
	_ = godotenv.Load()

	cfg, err := config.Load()
	if err != nil {
		log.Fatal(err)
	}

	var mailerImpl mail.Mailer
	switch cfg.MailProvider {
	case "smtp":
		mailerImpl = mail.NewSMTPMailer(mail.SMTPOptions{
			Host:      cfg.SMTP.Host,
			Port:      cfg.SMTP.Port,
			User:      cfg.SMTP.User,
			Pass:      cfg.SMTP.Pass,
			FromName:  cfg.SMTP.FromName,
			FromEmail: cfg.SMTP.FromEmail,
			ForceTLS:  false,
		})
	case "mailgun":
		mailerImpl = mail.NewMailgunMailer(mail.MailgunOptions{
			Domain:    cfg.Mailgun.Domain,
			APIKey:    cfg.Mailgun.APIKey,
			FromName:  cfg.Mailgun.FromName,
			FromEmail: cfg.Mailgun.FromEmail,
			Region:    cfg.Mailgun.Region,
		})
	default:
		log.Fatalf("unknown provider: %s", cfg.MailProvider)
	}

	q := queue.NewInmemQueue(mailerImpl, 200)
	q.Start(2) // workers=2

	h := httpserver.NewHandlers(mailerImpl, q)
	r := httpserver.NewRouter(h)

	log.Printf("server running :%s (provider=%s)", cfg.AppPort, cfg.MailProvider)
	if err := r.Run(":" + cfg.AppPort); err != nil {
		log.Fatal(err)
	}
}
