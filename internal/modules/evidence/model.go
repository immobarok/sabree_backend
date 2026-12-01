package evidence

import (
	"encoding/json"
	"time"
)

type FileUpload struct {
	ID               string     `json:"id"`
	ProjectID        string     `json:"project_id"`
	UploadedBy       *string    `json:"uploaded_by,omitempty"`
	UploaderLabel    *string    `json:"uploader_label,omitempty"`
	Category         string     `json:"category"`
	OriginalFilename string     `json:"original_filename"`
	MimeType         string     `json:"mime_type"`
	FileSizeBytes    int64      `json:"file_size_bytes"`
	StorageKey       string     `json:"storage_key"`
	SHA256Checksum   string     `json:"sha256_checksum"`
	ProcessingStatus string     `json:"processing_status"`
	ProcessingError  *string    `json:"processing_error,omitempty"`
	ReceivedAt       time.Time  `json:"received_at"`
	ProcessedAt      *time.Time `json:"processed_at,omitempty"`
	CreatedAt        time.Time  `json:"created_at"`
}

type EvidenceItem struct {
	ID             string          `json:"id"`
	ProjectID      string          `json:"project_id"`
	FileUploadID   *string         `json:"file_upload_id,omitempty"`
	Code           string          `json:"code"`
	Category       string          `json:"category"`
	Title          string          `json:"title"`
	AuthorName     *string         `json:"author_name,omitempty"`
	AuthorRole     *string         `json:"author_role,omitempty"`
	OccurredAt     time.Time       `json:"occurred_at"`
	Excerpt        *string         `json:"excerpt,omitempty"`
	ExtractedText  string          `json:"extracted_text"`
	SourceMetadata json.RawMessage `json:"source_metadata"`
	Tags           []string        `json:"tags"`
	CreatedAt      time.Time       `json:"created_at"`
}

type EvidenceTrace struct {
	ID             string    `json:"id"`
	ProjectID      string    `json:"project_id"`
	EvidenceItemID string    `json:"evidence_item_id"`
	ActivityCode   *string   `json:"activity_code,omitempty"`
	EventID        *string   `json:"event_id,omitempty"`
	RiskID         *string   `json:"risk_id,omitempty"`
	ProposalID     *string   `json:"proposal_id,omitempty"`
	PageNumber     *int      `json:"page_number,omitempty"`
	QuotedText     string    `json:"quoted_text"`
	TargetField    string    `json:"target_field"`
	Explanation    *string   `json:"explanation,omitempty"`
	Confidence     string    `json:"confidence"`
	CreatedAt      time.Time `json:"created_at"`
}

type EvidenceDetail struct {
	Item   *EvidenceItem   `json:"item"`
	Traces []EvidenceTrace `json:"traces"`
}
