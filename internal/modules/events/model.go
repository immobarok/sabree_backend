package events

import "time"

type Event struct {
	ID                      string    `json:"id"`
	ProjectID               string    `json:"project_id"`
	Code                    string    `json:"code"`
	Title                   string    `json:"title"`
	Category                string    `json:"category"`
	Status                  string    `json:"status"`
	PlannerAssessmentStatus string    `json:"planner_assessment_status"`
	PrimaryActivityCode     *string   `json:"primary_activity_code,omitempty"`
	DaysAffected            *int      `json:"days_affected,omitempty"`
	Description             string    `json:"description"`
	PlannerAssessmentDetail *string   `json:"planner_assessment_detail,omitempty"`
	StartedOn               string    `json:"started_on"`
	ClosedOn                *string   `json:"closed_on,omitempty"`
	CreatedBy               *string   `json:"created_by,omitempty"`
	CreatedAt               time.Time `json:"created_at"`
	UpdatedAt               time.Time `json:"updated_at"`
}

type ChronologyEntry struct {
	ID             string    `json:"id"`
	EventID        string    `json:"event_id"`
	EvidenceItemID *string   `json:"evidence_item_id,omitempty"`
	OccurredAt     time.Time `json:"occurred_at"`
	SourceLabel    string    `json:"source_label"`
	Excerpt        string    `json:"excerpt"`
	CreatedAt      time.Time `json:"created_at"`
}

type ActivityLink struct {
	EventID      string  `json:"event_id"`
	ProjectID    string  `json:"project_id"`
	ActivityCode string  `json:"activity_code"`
	ImpactNote   *string `json:"impact_note,omitempty"`
}

type EventDetail struct {
	Event         *Event            `json:"event"`
	Chronology    []ChronologyEntry `json:"chronology"`
	ActivityLinks []ActivityLink    `json:"activity_links"`
}
