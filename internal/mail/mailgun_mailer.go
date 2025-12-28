package mail

import (
	"bytes"
	"context"
	"encoding/base64"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/url"
	"strings"
	"time"
)

type MailgunMailer struct {
	domain    string
	apiKey    string
	fromName  string
	fromEmail string
	baseURL   string // https://api.mailgun.net/v3 หรือ eu endpoint

	client *http.Client
}

type MailgunOptions struct {
	Domain    string
	APIKey    string
	FromName  string
	FromEmail string
	Region    string // us | eu
}

func NewMailgunMailer(opt MailgunOptions) *MailgunMailer {
	base := "https://api.mailgun.net/v3"
	if strings.ToLower(opt.Region) == "eu" {
		base = "https://api.eu.mailgun.net/v3"
	}
	return &MailgunMailer{
		domain: opt.Domain,
		apiKey: opt.APIKey,
		fromName: opt.FromName,
		fromEmail: opt.FromEmail,
		baseURL: base,
		client: &http.Client{Timeout: 15 * time.Second},
	}
}

func (m *MailgunMailer) Send(ctx context.Context, req EmailRequest) (SendResult, error) {
	if len(req.To) == 0 {
		return SendResult{Provider: "mailgun"}, fmt.Errorf("missing To")
	}
	if req.Subject == "" {
		return SendResult{Provider: "mailgun"}, fmt.Errorf("missing Subject")
	}
	if req.TextBody == "" && req.HTMLBody == "" {
		return SendResult{Provider: "mailgun"}, fmt.Errorf("missing body (text/html)")
	}

	endpoint := fmt.Sprintf("%s/%s/messages", m.baseURL, m.domain)

	var body bytes.Buffer
	writer := multipart.NewWriter(&body)

	_ = writer.WriteField("from", fmt.Sprintf("%s <%s>", m.fromName, m.fromEmail))
	_ = writer.WriteField("to", strings.Join(req.To, ","))
	if len(req.CC) > 0 {
		_ = writer.WriteField("cc", strings.Join(req.CC, ","))
	}
	if len(req.BCC) > 0 {
		_ = writer.WriteField("bcc", strings.Join(req.BCC, ","))
	}
	_ = writer.WriteField("subject", req.Subject)

	if req.TextBody != "" {
		_ = writer.WriteField("text", req.TextBody)
	}
	if req.HTMLBody != "" {
		_ = writer.WriteField("html", req.HTMLBody)
	}

	// custom headers
	for k, v := range req.Headers {
		k = strings.TrimSpace(k)
		v = strings.TrimSpace(v)
		if k == "" || v == "" {
			continue
		}
		// Mailgun custom header format: h:X-MyHeader
		_ = writer.WriteField("h:"+k, v)
	}

	// attachments
	for _, a := range req.Attachments {
		if a.Filename == "" || len(a.Data) == 0 {
			continue
		}
		part, err := writer.CreateFormFile("attachment", a.Filename)
		if err != nil {
			_ = writer.Close()
			return SendResult{Provider: "mailgun"}, err
		}
		_, _ = part.Write(a.Data)
	}

	if err := writer.Close(); err != nil {
		return SendResult{Provider: "mailgun"}, err
	}

	httpReq, err := http.NewRequestWithContext(ctx, "POST", endpoint, &body)
	if err != nil {
		return SendResult{Provider: "mailgun"}, err
	}
	httpReq.Header.Set("Content-Type", writer.FormDataContentType())

	// Basic auth: user "api", pass = apiKey
	auth := "api:" + m.apiKey
	httpReq.Header.Set("Authorization", "Basic "+base64.StdEncoding.EncodeToString([]byte(auth)))

	resp, err := m.client.Do(httpReq)
	if err != nil {
		return SendResult{Provider: "mailgun"}, err
	}
	defer resp.Body.Close()

	b, _ := io.ReadAll(resp.Body)
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		// Mailgun มักคืน json error
		return SendResult{Provider: "mailgun"}, fmt.Errorf("mailgun error: %s", strings.TrimSpace(string(b)))
	}

	// response มี message/id (json) แต่เราคืน raw ไว้
	return SendResult{Provider: "mailgun", Message: strings.TrimSpace(string(b))}, nil
}

// helper (เผื่ออยากใช้ x-www-form-urlencoded แบบไม่มี attachment)
func formEncode(v map[string]string) string {
	form := url.Values{}
	for k, val := range v {
		form.Set(k, val)
	}
	return form.Encode()
}
