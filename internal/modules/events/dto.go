package events

type CreateRequest struct {
	Code                    string  `json:"code" binding:"required,min=1,max=40"`
	Title                   string  `json:"title" binding:"required,min=2,max=200"`
	Category                string  `json:"category" binding:"required,oneof=access design_information instruction third_party weather other"`
	Status                  string  `json:"status" binding:"omitempty,oneof=open closed"`
	PlannerAssessmentStatus string  `json:"planner_assessment_status" binding:"omitempty,oneof=pending complete"`
	PrimaryActivityCode     *string `json:"primary_activity_code" binding:"omitempty,max=60"`
	DaysAffected            *int    `json:"days_affected"`
	Description             string  `json:"description" binding:"required,min=2"`
	PlannerAssessmentDetail *string `json:"planner_assessment_detail"`
	StartedOn               string  `json:"started_on" binding:"required,datetime=2006-01-02"`
	ClosedOn                *string `json:"closed_on" binding:"omitempty,datetime=2006-01-02"`
}

type UpdateRequest struct {
	Title                   *string `json:"title" binding:"omitempty,min=2,max=200"`
	Category                *string `json:"category" binding:"omitempty,oneof=access design_information instruction third_party weather other"`
	Status                  *string `json:"status" binding:"omitempty,oneof=open closed"`
	PlannerAssessmentStatus *string `json:"planner_assessment_status" binding:"omitempty,oneof=pending complete"`
	PrimaryActivityCode     *string `json:"primary_activity_code" binding:"omitempty,max=60"`
	DaysAffected            *int    `json:"days_affected"`
	Description             *string `json:"description" binding:"omitempty,min=2"`
	PlannerAssessmentDetail *string `json:"planner_assessment_detail"`
	StartedOn               *string `json:"started_on" binding:"omitempty,datetime=2006-01-02"`
	ClosedOn                *string `json:"closed_on" binding:"omitempty,datetime=2006-01-02"`
}

type AddChronologyRequest struct {
	EvidenceItemID *string `json:"evidence_item_id" binding:"omitempty,uuid"`
	OccurredAt     string  `json:"occurred_at" binding:"required,datetime=2006-01-02T15:04:05Z07:00"`
	SourceLabel    string  `json:"source_label" binding:"required,min=1,max=160"`
	Excerpt        string  `json:"excerpt" binding:"required,min=1"`
}

type LinkActivityRequest struct {
	ActivityCode string  `json:"activity_code" binding:"required,min=1,max=60"`
	ImpactNote   *string `json:"impact_note"`
}

type ListFilter struct {
	Status   *string
	Category *string
}
