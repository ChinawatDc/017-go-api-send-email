package httpserver

import (
	"encoding/base64"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"

	"github.com/ChinawatDc/017-go-api-send-email/internal/mail"
	"github.com/ChinawatDc/017-go-api-send-email/internal/queue"
)

type Handlers struct {
	Mailer mail.Mailer
	Queue  *queue.InmemQueue
}

func NewHandlers(m mail.Mailer, q *queue.InmemQueue) *Handlers {
	return &Handlers{Mailer: m, Queue: q}
}

func (h *Handlers) Health(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"ok": true})
}

// ===== DTO =====

type attachmentDTO struct {
	Filename    string `json:"filename"`
	ContentType string `json:"contentType"`
	Base64      string `json:"base64"` // data base64
}

type sendEmailDTO struct {
	To      []string `json:"to"`
	CC      []string `json:"cc"`
	BCC     []string `json:"bcc"`
	Subject string   `json:"subject"`

	Text string `json:"text"`
	HTML string `json:"html"`

	Attachments []attachmentDTO `json:"attachments"`
}

// ===== handlers =====

func (h *Handlers) SendEmailSync(c *gin.Context) {
	var dto sendEmailDTO
	if err := c.ShouldBindJSON(&dto); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"ok": false, "error": err.Error()})
		return
	}

	req, err := mapDTO(dto)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"ok": false, "error": err.Error()})
		return
	}

	res, err := h.Mailer.Send(c.Request.Context(), req)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"ok": false, "error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"ok": true, "provider": res.Provider, "message": res.Message})
}

func (h *Handlers) EnqueueEmail(c *gin.Context) {
	var dto sendEmailDTO
	if err := c.ShouldBindJSON(&dto); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"ok": false, "error": err.Error()})
		return
	}

	req, err := mapDTO(dto)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"ok": false, "error": err.Error()})
		return
	}

	h.Queue.Enqueue(req)
	c.JSON(http.StatusOK, gin.H{"ok": true, "queued": true})
}

func mapDTO(dto sendEmailDTO) (mail.EmailRequest, error) {
	req := mail.EmailRequest{
		To:       cleanEmails(dto.To),
		CC:       cleanEmails(dto.CC),
		BCC:      cleanEmails(dto.BCC),
		Subject:  strings.TrimSpace(dto.Subject),
		TextBody: dto.Text,
		HTMLBody: dto.HTML,
	}

	for _, a := range dto.Attachments {
		if strings.TrimSpace(a.Filename) == "" || strings.TrimSpace(a.Base64) == "" {
			continue
		}
		data, err := base64.StdEncoding.DecodeString(a.Base64)
		if err != nil {
			return mail.EmailRequest{}, err
		}
		req.Attachments = append(req.Attachments, mail.Attachment{
			Filename:    a.Filename,
			ContentType: a.ContentType,
			Data:        data,
		})
	}
	return req, nil
}

func cleanEmails(xs []string) []string {
	out := make([]string, 0, len(xs))
	for _, x := range xs {
		x = strings.TrimSpace(x)
		if x != "" {
			out = append(out, x)
		}
	}
	return out
}
