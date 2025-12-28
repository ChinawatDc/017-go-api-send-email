package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

type Config struct {
	AppPort string

	MailProvider string // smtp | mailgun

	SMTP SMTPConfig
	Mailgun MailgunConfig
}

type SMTPConfig struct {
	Host      string
	Port      int
	User      string
	Pass      string
	FromName  string
	FromEmail string
}

type MailgunConfig struct {
	Domain    string
	APIKey    string
	FromName  string
	FromEmail string
	Region    string // us | eu
}

func Load() (Config, error) {
	cfg := Config{
		AppPort:      getenv("APP_PORT", "8080"),
		MailProvider: strings.ToLower(getenv("MAIL_PROVIDER", "smtp")),
	}

	// SMTP
	cfg.SMTP.Host = getenv("SMTP_HOST", "")
	cfg.SMTP.Port = mustInt(getenv("SMTP_PORT", "587"))
	cfg.SMTP.User = getenv("SMTP_USER", "")
	cfg.SMTP.Pass = getenv("SMTP_PASS", "")
	cfg.SMTP.FromName = getenv("SMTP_FROM_NAME", "No-Reply")
	cfg.SMTP.FromEmail = getenv("SMTP_FROM_EMAIL", cfg.SMTP.User)

	// Mailgun
	cfg.Mailgun.Domain = getenv("MAILGUN_DOMAIN", "")
	cfg.Mailgun.APIKey = getenv("MAILGUN_API_KEY", "")
	cfg.Mailgun.FromName = getenv("MAILGUN_FROM_NAME", "No-Reply")
	cfg.Mailgun.FromEmail = getenv("MAILGUN_FROM_EMAIL", "")
	cfg.Mailgun.Region = strings.ToLower(getenv("MAILGUN_REGION", "us"))

	// basic validate
	if cfg.MailProvider != "smtp" && cfg.MailProvider != "mailgun" {
		return cfg, fmt.Errorf("MAIL_PROVIDER must be smtp or mailgun")
	}

	if cfg.MailProvider == "smtp" {
		if cfg.SMTP.Host == "" || cfg.SMTP.User == "" || cfg.SMTP.Pass == "" || cfg.SMTP.FromEmail == "" {
			return cfg, fmt.Errorf("SMTP config missing (SMTP_HOST/SMTP_USER/SMTP_PASS/SMTP_FROM_EMAIL)")
		}
	}

	if cfg.MailProvider == "mailgun" {
		if cfg.Mailgun.Domain == "" || cfg.Mailgun.APIKey == "" || cfg.Mailgun.FromEmail == "" {
			return cfg, fmt.Errorf("Mailgun config missing (MAILGUN_DOMAIN/MAILGUN_API_KEY/MAILGUN_FROM_EMAIL)")
		}
		if cfg.Mailgun.Region != "us" && cfg.Mailgun.Region != "eu" {
			return cfg, fmt.Errorf("MAILGUN_REGION must be us or eu")
		}
	}

	return cfg, nil
}

func getenv(k, def string) string {
	v := strings.TrimSpace(os.Getenv(k))
	if v == "" {
		return def
	}
	return v
}

func mustInt(s string) int {
	i, _ := strconv.Atoi(strings.TrimSpace(s))
	return i
}
