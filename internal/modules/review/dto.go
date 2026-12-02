package review

type FieldInput struct {
	FieldName     string  `json:"field_name" binding:"required,min=1,max=80"`
	CurrentValue  *string `json:"current_value"`
	ProposedValue *string `json:"proposed_value"`
	Confidence    string  `json:"confidence" binding:"required,oneof=confirmed reported ai_interpreted uncertain missing"`
	IsChanged     bool    `json:"is_changed"`
	SortOrder     int16   `json:"sort_order"`
}

type CreateProposalRequest struct {
	TargetRevisionID  *string      `json:"target_revision_id" binding:"omitempty,uuid"`
	EvidenceItemID    *string      `json:"evidence_item_id" binding:"omitempty,uuid"`
	ActivityCode      string       `json:"activity_code" binding:"required,min=1,max=60"`
	ActivityTitle     string       `json:"activity_title" binding:"required,min=1,max=240"`
	Category          string       `json:"category" binding:"required,oneof=ready review missing"`
	Confidence        string       `json:"confidence" binding:"required,oneof=confirmed reported ai_interpreted uncertain missing"`
	Subtitle          *string      `json:"subtitle"`
	ProposedFromLabel string       `json:"proposed_from_label" binding:"required,min=1,max=200"`
	ReasonForVariance *string      `json:"reason_for_variance"`
	Fields            []FieldInput `json:"fields" binding:"omitempty,dive"`
}

type FieldAdjustment struct {
	FieldName     string  `json:"field_name" binding:"required,min=1,max=80"`
	ApprovedValue *string `json:"approved_value"`
}

type DecisionRequest struct {
	ApprovalState  string            `json:"approval_state" binding:"required,oneof=approved adjusted rejected deferred clarification_requested"`
	PlannerComment *string           `json:"planner_comment"`
	Adjustments    []FieldAdjustment `json:"adjustments" binding:"omitempty,dive"`
}

type ListFilter struct {
	Category      *string
	ApprovalState *string
}
