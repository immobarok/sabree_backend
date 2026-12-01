package review

import "time"

type Proposal struct {
	ID                string     `json:"id"`
	ProjectID         string     `json:"project_id"`
	TargetRevisionID  *string    `json:"target_revision_id,omitempty"`
	EvidenceItemID    *string    `json:"evidence_item_id,omitempty"`
	ActivityCode      string     `json:"activity_code"`
	ActivityTitle     string     `json:"activity_title"`
	Category          string     `json:"category"`
	Confidence        string     `json:"confidence"`
	ApprovalState     string     `json:"approval_state"`
	Subtitle          *string    `json:"subtitle,omitempty"`
	ProposedFromLabel string     `json:"proposed_from_label"`
	ReasonForVariance *string    `json:"reason_for_variance,omitempty"`
	PlannerComment    *string    `json:"planner_comment,omitempty"`
	ReviewedBy        *string    `json:"reviewed_by,omitempty"`
	ReviewedAt        *time.Time `json:"reviewed_at,omitempty"`
	CreatedAt         time.Time  `json:"created_at"`
	UpdatedAt         time.Time  `json:"updated_at"`
}

type ProposalField struct {
	ID            string  `json:"id"`
	ProposalID    string  `json:"proposal_id"`
	FieldName     string  `json:"field_name"`
	CurrentValue  *string `json:"current_value,omitempty"`
	ProposedValue *string `json:"proposed_value,omitempty"`
	ApprovedValue *string `json:"approved_value,omitempty"`
	Confidence    string  `json:"confidence"`
	IsChanged     bool    `json:"is_changed"`
	SortOrder     int16   `json:"sort_order"`
}

type ProposalDetail struct {
	Proposal *Proposal       `json:"proposal"`
	Fields   []ProposalField `json:"fields"`
}

type QueueSummary struct {
	Ready        int64 `json:"ready"`
	Review       int64 `json:"review"`
	Missing      int64 `json:"missing"`
	TotalPending int64 `json:"total_pending"`
}
