package mail

import (
	"bytes"
	"context"
	"crypto/tls"
	"encoding/base64"
	"fmt"
	"mime"
	"net"
	"net/smtp"
	"strings"
	"time"
)

type SMTPMailer struct {
	host      string
	port      int
	user      string
	pass      string
	fromName  string
	fromEmail string

	// ถ้าอยากใช้ SMTPS 465 -> ทำ dial TLS เอง
	forceTLS bool
}

type SMTPOptions struct {
	Host      string
	Port      int
	User      string
	Pass      string
	FromName  string
	FromEmail string
	ForceTLS  bool
}

func NewSMTPMailer(opt SMTPOptions) *SMTPMailer {
	return &SMTPMailer{
		host: opt.Host, port: opt.Port,
		user: opt.User, pass: opt.Pass,
		fromName: opt.FromName, fromEmail: opt.FromEmail,
		forceTLS: opt.ForceTLS,
	}
}

func (m *SMTPMailer) Send(ctx context.Context, req EmailRequest) (SendResult, error) {
	if len(req.To) == 0 {
		return SendResult{Provider: "smtp"}, fmt.Errorf("missing To")
	}
	if req.Subject == "" {
		return SendResult{Provider: "smtp"}, fmt.Errorf("missing Subject")
	}
	if req.TextBody == "" && req.HTMLBody == "" {
		return SendResult{Provider: "smtp"}, fmt.Errorf("missing body (text/html)")
	}

	msg, err := buildMIMEMessage(m.fromName, m.fromEmail, req)
	if err != nil {
		return SendResult{Provider: "smtp"}, err
	}

	addr := fmt.Sprintf("%s:%d", m.host, m.port)

	// timeout dial
	d := net.Dialer{Timeout: 10 * time.Second}
	conn, err := d.DialContext(ctx, "tcp", addr)
	if err != nil {
		return SendResult{Provider: "smtp"}, err
	}
	defer conn.Close()

	c, err := smtp.NewClient(conn, m.host)
	if err != nil {
		return SendResult{Provider: "smtp"}, err
	}
	defer c.Quit()

	// STARTTLS (ถ้า server รองรับ)
	if ok, _ := c.Extension("STARTTLS"); ok {
		tlsConfig := &tls.Config{ServerName: m.host}
		if err := c.StartTLS(tlsConfig); err != nil {
			return SendResult{Provider: "smtp"}, err
		}
	} else if m.forceTLS {
		return SendResult{Provider: "smtp"}, fmt.Errorf("server does not support STARTTLS")
	}

	// auth
	auth := smtp.PlainAuth("", m.user, m.pass, m.host)
	if ok, _ := c.Extension("AUTH"); ok {
		if err := c.Auth(auth); err != nil {
			return SendResult{Provider: "smtp"}, err
		}
	}

	// MAIL FROM
	if err := c.Mail(m.fromEmail); err != nil {
		return SendResult{Provider: "smtp"}, err
	}

	// RCPT TO
	allRcpt := append([]string{}, req.To...)
	allRcpt = append(allRcpt, req.CC...)
	allRcpt = append(allRcpt, req.BCC...)
	for _, r := range allRcpt {
		if err := c.Rcpt(r); err != nil {
			return SendResult{Provider: "smtp"}, err
		}
	}

	// DATA
	w, err := c.Data()
	if err != nil {
		return SendResult{Provider: "smtp"}, err
	}
	if _, err := w.Write(msg); err != nil {
		_ = w.Close()
		return SendResult{Provider: "smtp"}, err
	}
	if err := w.Close(); err != nil {
		return SendResult{Provider: "smtp"}, err
	}

	return SendResult{Provider: "smtp", Message: "sent"}, nil
}

func buildMIMEMessage(fromName, fromEmail string, req EmailRequest) ([]byte, error) {
	var buf bytes.Buffer

	encodedFromName := mime.QEncoding.Encode("utf-8", fromName)
	from := fmt.Sprintf("%s <%s>", encodedFromName, fromEmail)

	// headers
	buf.WriteString(fmt.Sprintf("From: %s\r\n", from))
	buf.WriteString(fmt.Sprintf("To: %s\r\n", strings.Join(req.To, ", ")))
	if len(req.CC) > 0 {
		buf.WriteString(fmt.Sprintf("Cc: %s\r\n", strings.Join(req.CC, ", ")))
	}
	buf.WriteString(fmt.Sprintf("Subject: %s\r\n", mime.QEncoding.Encode("utf-8", req.Subject)))
	buf.WriteString("MIME-Version: 1.0\r\n")

	for k, v := range req.Headers {
		if strings.TrimSpace(k) != "" && strings.TrimSpace(v) != "" {
			buf.WriteString(fmt.Sprintf("%s: %s\r\n", k, v))
		}
	}

	// body
	hasAttach := len(req.Attachments) > 0
	hasText := req.TextBody != ""
	hasHTML := req.HTMLBody != ""

	if !hasAttach && (hasText && !hasHTML) {
		buf.WriteString("Content-Type: text/plain; charset=utf-8\r\n")
		buf.WriteString("Content-Transfer-Encoding: 8bit\r\n\r\n")
		buf.WriteString(req.TextBody)
		return buf.Bytes(), nil
	}

	// multipart mixed
	mixedBoundary := "mixed_" + randBoundary()
	buf.WriteString(fmt.Sprintf("Content-Type: multipart/mixed; boundary=%s\r\n\r\n", mixedBoundary))

	// multipart alternative (text + html)
	altBoundary := "alt_" + randBoundary()
	buf.WriteString(fmt.Sprintf("--%s\r\n", mixedBoundary))
	buf.WriteString(fmt.Sprintf("Content-Type: multipart/alternative; boundary=%s\r\n\r\n", altBoundary))

	if hasText {
		buf.WriteString(fmt.Sprintf("--%s\r\n", altBoundary))
		buf.WriteString("Content-Type: text/plain; charset=utf-8\r\n")
		buf.WriteString("Content-Transfer-Encoding: 8bit\r\n\r\n")
		buf.WriteString(req.TextBody)
		buf.WriteString("\r\n")
	}

	if hasHTML {
		buf.WriteString(fmt.Sprintf("--%s\r\n", altBoundary))
		buf.WriteString("Content-Type: text/html; charset=utf-8\r\n")
		buf.WriteString("Content-Transfer-Encoding: 8bit\r\n\r\n")
		buf.WriteString(req.HTMLBody)
		buf.WriteString("\r\n")
	}

	buf.WriteString(fmt.Sprintf("--%s--\r\n", altBoundary))

	// attachments
	for _, a := range req.Attachments {
		if a.Filename == "" || len(a.Data) == 0 {
			continue
		}
		ct := a.ContentType
		if ct == "" {
			ct = "application/octet-stream"
		}

		buf.WriteString(fmt.Sprintf("--%s\r\n", mixedBoundary))
		buf.WriteString(fmt.Sprintf("Content-Type: %s; name=%q\r\n", ct, a.Filename))
		buf.WriteString("Content-Transfer-Encoding: base64\r\n")
		buf.WriteString(fmt.Sprintf("Content-Disposition: attachment; filename=%q\r\n\r\n", a.Filename))

		enc := base64.StdEncoding.EncodeToString(a.Data)
		// wrap base64 76 chars
		for i := 0; i < len(enc); i += 76 {
			end := i + 76
			if end > len(enc) {
				end = len(enc)
			}
			buf.WriteString(enc[i:end] + "\r\n")
		}
	}

	buf.WriteString(fmt.Sprintf("--%s--\r\n", mixedBoundary))
	return buf.Bytes(), nil
}

func randBoundary() string {
	// simple enough for boundary uniqueness
	return fmt.Sprintf("%d", time.Now().UnixNano())
}
