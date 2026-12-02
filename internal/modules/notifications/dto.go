package notifications

import "encoding/json"

type CreateNotificationInput struct {
	UserID      string
	ProjectID   *string
	Kind        string
	Title       string
	Description string
	TargetHref  string
}

type RecordAuditInput struct {
	OrganizationID string
	ProjectID      *string
	ActorUserID    *string
	Action         string
	EntityType     string
	EntityID       string
	Metadata       json.RawMessage
	IPAddress      string
}

type AuditFilter struct {
	Action     *string
	EntityType *string
}
