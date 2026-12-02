package evidence

import "encoding/json"

type PresignUploadRequest struct {
	Category         string `json:"category" binding:"required,oneof=programme site_diary email photo voice_note report document drawing markup chronex other"`
	OriginalFilename string `json:"original_filename" binding:"required,min=1,max=255"`
	MimeType         string `json:"mime_type" binding:"required,min=1,max=120"`
	FileSizeBytes    int64  `json:"file_size_bytes" binding:"gte=0"`
}

type PresignUploadResponse struct {
	StorageKey       string `json:"storage_key"`
	UploadURL        string `json:"upload_url"`
	ExpiresInSeconds int    `json:"expires_in_seconds"`
}

type DownloadURLResponse struct {
	DownloadURL      string `json:"download_url"`
	ExpiresInSeconds int    `json:"expires_in_seconds"`
}

type CreateUploadRequest struct {
	UploaderLabel    *string `json:"uploader_label" binding:"omitempty,max=160"`
	Category         string  `json:"category" binding:"required,oneof=programme site_diary email photo voice_note report document drawing markup chronex other"`
	OriginalFilename string  `json:"original_filename" binding:"required,min=1,max=255"`
	MimeType         string  `json:"mime_type" binding:"required,min=1,max=120"`
	FileSizeBytes    int64   `json:"file_size_bytes" binding:"gte=0"`
	StorageKey       string  `json:"storage_key" binding:"required,min=1,max=500"`
	SHA256Checksum   string  `json:"sha256_checksum" binding:"required,len=64"`
	ReceivedAt       *string `json:"received_at" binding:"omitempty,datetime=2006-01-02T15:04:05Z07:00"`
}

type UpdateUploadStatusRequest struct {
	ProcessingStatus string  `json:"processing_status" binding:"required,oneof=queued processing processed needs_review current_programme failed"`
	ProcessingError  *string `json:"processing_error"`
}

type UploadFilter struct {
	Category *string
	Status   *string
}

type CreateEvidenceRequest struct {
	FileUploadID   *string         `json:"file_upload_id" binding:"omitempty,uuid"`
	Code           string          `json:"code" binding:"required,min=1,max=40"`
	Category       string          `json:"category" binding:"required,oneof=programme site_diary email photo voice_note report document drawing markup chronex other"`
	Title          string          `json:"title" binding:"required,min=2,max=240"`
	AuthorName     *string         `json:"author_name" binding:"omitempty,max=120"`
	AuthorRole     *string         `json:"author_role" binding:"omitempty,max=120"`
	OccurredAt     string          `json:"occurred_at" binding:"required,datetime=2006-01-02T15:04:05Z07:00"`
	Excerpt        *string         `json:"excerpt"`
	ExtractedText  string          `json:"extracted_text"`
	SourceMetadata json.RawMessage `json:"source_metadata"`
	Tags           []string        `json:"tags"`
}

type EvidenceFilter struct {
	Query    *string
	Category *string
	Tag      *string
}

type CreateTraceRequest struct {
	EvidenceItemID string  `json:"evidence_item_id" binding:"required,uuid"`
	ActivityCode   *string `json:"activity_code" binding:"omitempty,max=60"`
	EventID        *string `json:"event_id" binding:"omitempty,uuid"`
	RiskID         *string `json:"risk_id" binding:"omitempty,uuid"`
	ProposalID     *string `json:"proposal_id" binding:"omitempty,uuid"`
	PageNumber     *int    `json:"page_number" binding:"omitempty,gte=1"`
	QuotedText     string  `json:"quoted_text" binding:"required,min=1"`
	TargetField    string  `json:"target_field" binding:"required,min=1,max=160"`
	Explanation    *string `json:"explanation"`
	Confidence     string  `json:"confidence" binding:"omitempty,oneof=confirmed reported ai_interpreted uncertain missing"`
}

type TraceFilter struct {
	EvidenceItemID *string
	ActivityCode   *string
	EventID        *string
	RiskID         *string
	ProposalID     *string
}
