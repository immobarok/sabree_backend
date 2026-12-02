package programme

import "encoding/json"

type CreateRevisionRequest struct {
	PreviousRevisionID     *string `json:"previous_revision_id" binding:"omitempty,uuid"`
	SourceFileUploadID     *string `json:"source_file_upload_id" binding:"omitempty,uuid"`
	Code                   string  `json:"code" binding:"required,min=1,max=40"`
	RevisionNumber         int     `json:"revision_number" binding:"gte=0"`
	Title                  string  `json:"title" binding:"required,min=2,max=180"`
	DataDate               string  `json:"data_date" binding:"required,datetime=2006-01-02"`
	ContractCompletionDate string  `json:"contract_completion_date" binding:"required,datetime=2006-01-02"`
	ForecastCompletionDate string  `json:"forecast_completion_date" binding:"required,datetime=2006-01-02"`
	VarianceVsPrevDays     int     `json:"variance_vs_prev_days"`
	VarianceVsContractDays int     `json:"variance_vs_contract_days"`
	DrivingPathFloatDays   int     `json:"driving_path_float_days"`
	OverallProgressPct     float64 `json:"overall_progress_pct" binding:"gte=0,lte=100"`
	PlannerNarrative       *string `json:"planner_narrative"`
}

type IssueRevisionRequest struct {
	PlannerNarrative *string `json:"planner_narrative"`
}

type WBSInput struct {
	ParentID    *string `json:"parent_id" binding:"omitempty,uuid"`
	Code        string  `json:"code" binding:"required,min=1,max=80"`
	Name        string  `json:"name" binding:"required,min=1,max=180"`
	SortOrder   int     `json:"sort_order"`
	StartDate   *string `json:"start_date" binding:"omitempty,datetime=2006-01-02"`
	FinishDate  *string `json:"finish_date" binding:"omitempty,datetime=2006-01-02"`
	ProgressPct float64 `json:"progress_pct" binding:"gte=0,lte=100"`
}

type BulkCreateWBSRequest struct {
	Groups []WBSInput `json:"groups" binding:"required,min=1,dive"`
}

type ActivityInput struct {
	WBSGroupID            *string         `json:"wbs_group_id" binding:"omitempty,uuid"`
	ActivityCode          string          `json:"activity_code" binding:"required,min=1,max=60"`
	Name                  string          `json:"name" binding:"required,min=1,max=240"`
	SubLocation           *string         `json:"sub_location"`
	IsMilestone           bool            `json:"is_milestone"`
	SortOrder             int             `json:"sort_order"`
	PlannedStart          string          `json:"planned_start" binding:"required,datetime=2006-01-02"`
	PlannedFinish         string          `json:"planned_finish" binding:"required,datetime=2006-01-02"`
	ActualStart           *string         `json:"actual_start" binding:"omitempty,datetime=2006-01-02"`
	ActualFinish          *string         `json:"actual_finish" binding:"omitempty,datetime=2006-01-02"`
	ForecastStart         string          `json:"forecast_start" binding:"required,datetime=2006-01-02"`
	ForecastFinish        string          `json:"forecast_finish" binding:"required,datetime=2006-01-02"`
	OriginalDurationDays  int             `json:"original_duration_days" binding:"gte=0"`
	RemainingDurationDays int             `json:"remaining_duration_days" binding:"gte=0"`
	TotalFloatDays        int             `json:"total_float_days"`
	FreeFloatDays         int             `json:"free_float_days"`
	ProgressPct           float64         `json:"progress_pct" binding:"gte=0,lte=100"`
	Status                string          `json:"status" binding:"omitempty,oneof=planned on_track critical completed no_info"`
	IsCritical            bool            `json:"is_critical"`
	IsDrivingPath         bool            `json:"is_driving_path"`
	DrivingPathStep       *int16          `json:"driving_path_step"`
	SourceSummary         *string         `json:"source_summary"`
	SuggestedAction       *string         `json:"suggested_action"`
	PlannerNotes          json.RawMessage `json:"planner_notes"`
}

type BulkCreateActivitiesRequest struct {
	Activities []ActivityInput `json:"activities" binding:"required,min=1,dive"`
}

type RelationshipInput struct {
	PredecessorActivityID string `json:"predecessor_activity_id" binding:"required,uuid"`
	SuccessorActivityID   string `json:"successor_activity_id" binding:"required,uuid"`
	LinkType              string `json:"link_type" binding:"omitempty,oneof=FS SS FF SF"`
	LagDays               int    `json:"lag_days"`
	IsDriving             bool   `json:"is_driving"`
}

type BulkCreateRelationshipsRequest struct {
	Relationships []RelationshipInput `json:"relationships" binding:"required,min=1,dive"`
}

type GanttFilter struct {
	Search   string
	Status   *string
	Critical *bool
	MaxFloat *int
}

type ImportRevisionMeta struct {
	Code               string
	RevisionNumber     int
	Title              string
	PreviousRevisionID *string
	AutoIssue          bool
}

type ImportRevisionResponse struct {
	Revision           *Revision `json:"revision"`
	WBSCount           int       `json:"wbs_count"`
	ActivitiesCount    int       `json:"activities_count"`
	RelationshipsCount int       `json:"relationships_count"`
}
