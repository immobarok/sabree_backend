package inbound

import "time"

type AttachmentInput struct {
	Filename      string `json:"filename" binding:"required,min=1,max=255"`
	ContentType   string `json:"content_type" binding:"required,min=1,max=120"`
	ContentBase64 string `json:"content_base64" binding:"required"`
}

type InboundEmailRequest struct {
	To          string            `json:"to" binding:"required,email"`
	FromName    string            `json:"from_name"`
	FromEmail   string            `json:"from_email" binding:"required,email"`
	Subject     string            `json:"subject" binding:"required"`
	TextBody    string            `json:"text_body"`
	HTMLBody    string            `json:"html_body"`
	ReceivedAt  *string           `json:"received_at" binding:"omitempty,datetime=2006-01-02T15:04:05Z07:00"`
	Attachments []AttachmentInput `json:"attachments" binding:"omitempty,dive"`
}

type IngestedAttachment struct {
	UploadID   string `json:"upload_id"`
	Filename   string `json:"filename"`
	MimeType   string `json:"mime_type"`
	SizeBytes  int64  `json:"size_bytes"`
	StorageKey string `json:"storage_key"`
}

type InboundEmailResponse struct {
	ProjectID      string               `json:"project_id"`
	EvidenceItemID string               `json:"evidence_item_id"`
	EvidenceCode   string               `json:"evidence_code"`
	ReceivedAt     time.Time            `json:"received_at"`
	Attachments    []IngestedAttachment `json:"attachments"`
}
