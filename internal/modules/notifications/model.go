package notifications

import (
	"encoding/json"
	"time"
)

type Notification struct {
	ID          string     `json:"id"`
	UserID      string     `json:"user_id"`
	ProjectID   *string    `json:"project_id,omitempty"`
	Kind        string     `json:"kind"`
	Title       string     `json:"title"`
	Description string     `json:"description"`
	TargetHref  string     `json:"target_href"`
	ReadAt      *time.Time `json:"read_at,omitempty"`
	CreatedAt   time.Time  `json:"created_at"`
}

type AuditLog struct {
	ID             string          `json:"id"`
	OrganizationID string          `json:"organization_id"`
	ProjectID      *string         `json:"project_id,omitempty"`
	ActorUserID    *string         `json:"actor_user_id,omitempty"`
	Action         string          `json:"action"`
	EntityType     string          `json:"entity_type"`
	EntityID       string          `json:"entity_id"`
	Metadata       json.RawMessage `json:"metadata"`
	IPAddress      *string         `json:"ip_address,omitempty"`
	CreatedAt      time.Time       `json:"created_at"`
}
