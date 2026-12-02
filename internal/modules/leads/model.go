package leads

import (
	"encoding/json"
	"time"
)

type Lead struct {
	ID          string          `json:"id"`
	Name        string          `json:"name"`
	WorkEmail   string          `json:"work_email"`
	Company     string          `json:"company"`
	Phone       *string         `json:"phone,omitempty"`
	NeedMost    string          `json:"need_most"`
	Notes       *string         `json:"notes,omitempty"`
	UTMMetadata json.RawMessage `json:"utm_metadata"`
	Status      string          `json:"status"`
	CreatedAt   time.Time       `json:"created_at"`
}
