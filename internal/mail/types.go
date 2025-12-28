package mail

type Attachment struct {
	Filename    string
	ContentType string
	Data        []byte
}

type EmailRequest struct {
	To          []string
	CC          []string
	BCC         []string
	Subject     string

	TextBody    string
	HTMLBody    string

	Attachments []Attachment
	Headers     map[string]string // optional custom headers
}

type SendResult struct {
	Provider string
	Message  string
}
