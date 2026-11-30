package programme

import (
	"encoding/json"
	"time"
)

type Revision struct {
	ID                     string     `json:"id"`
	ProjectID              string     `json:"project_id"`
	PreviousRevisionID     *string    `json:"previous_revision_id,omitempty"`
	SourceFileUploadID     *string    `json:"source_file_upload_id,omitempty"`
	Code                   string     `json:"code"`
	RevisionNumber         int        `json:"revision_number"`
	Title                  string     `json:"title"`
	Status                 string     `json:"status"`
	IsCurrent              bool       `json:"is_current"`
	DataDate               string     `json:"data_date"`
	ContractCompletionDate string     `json:"contract_completion_date"`
	ForecastCompletionDate string     `json:"forecast_completion_date"`
	VarianceVsPrevDays     int        `json:"variance_vs_prev_days"`
	VarianceVsContractDays int        `json:"variance_vs_contract_days"`
	DrivingPathFloatDays   int        `json:"driving_path_float_days"`
	OverallProgressPct     float64    `json:"overall_progress_pct"`
	MilestonesTotal        int        `json:"milestones_total"`
	MilestonesCompleted    int        `json:"milestones_completed"`
	ActivitiesTotal        int        `json:"activities_total"`
	ActivitiesMovedCount   int        `json:"activities_moved_count"`
	ActivitiesMovedLater   int        `json:"activities_moved_later"`
	ActivitiesMovedEarlier int        `json:"activities_moved_earlier"`
	PlannerNarrative       *string    `json:"planner_narrative,omitempty"`
	IssuedBy               *string    `json:"issued_by,omitempty"`
	IssuedAt               *time.Time `json:"issued_at,omitempty"`
	CreatedAt              time.Time  `json:"created_at"`
}

type WBSGroup struct {
	ID          string  `json:"id"`
	RevisionID  string  `json:"revision_id"`
	ProjectID   string  `json:"project_id"`
	ParentID    *string `json:"parent_id,omitempty"`
	Code        string  `json:"code"`
	Name        string  `json:"name"`
	SortOrder   int     `json:"sort_order"`
	StartDate   *string `json:"start_date,omitempty"`
	FinishDate  *string `json:"finish_date,omitempty"`
	ProgressPct float64 `json:"progress_pct"`
}

type Activity struct {
	ID                    string          `json:"id"`
	RevisionID            string          `json:"revision_id"`
	ProjectID             string          `json:"project_id"`
	WBSGroupID            *string         `json:"wbs_group_id,omitempty"`
	ActivityCode          string          `json:"activity_code"`
	Name                  string          `json:"name"`
	SubLocation           *string         `json:"sub_location,omitempty"`
	IsMilestone           bool            `json:"is_milestone"`
	SortOrder             int             `json:"sort_order"`
	PlannedStart          string          `json:"planned_start"`
	PlannedFinish         string          `json:"planned_finish"`
	ActualStart           *string         `json:"actual_start,omitempty"`
	ActualFinish          *string         `json:"actual_finish,omitempty"`
	ForecastStart         string          `json:"forecast_start"`
	ForecastFinish        string          `json:"forecast_finish"`
	OriginalDurationDays  int             `json:"original_duration_days"`
	RemainingDurationDays int             `json:"remaining_duration_days"`
	TotalFloatDays        int             `json:"total_float_days"`
	FreeFloatDays         int             `json:"free_float_days"`
	ProgressPct           float64         `json:"progress_pct"`
	Status                string          `json:"status"`
	IsCritical            bool            `json:"is_critical"`
	IsDrivingPath         bool            `json:"is_driving_path"`
	DrivingPathStep       *int16          `json:"driving_path_step,omitempty"`
	SourceSummary         *string         `json:"source_summary,omitempty"`
	SuggestedAction       *string         `json:"suggested_action,omitempty"`
	PlannerNotes          json.RawMessage `json:"planner_notes"`
	EvidenceCount         int             `json:"evidence_count"`
}

type Relationship struct {
	ID                    string `json:"id"`
	RevisionID            string `json:"revision_id"`
	PredecessorActivityID string `json:"predecessor_activity_id"`
	SuccessorActivityID   string `json:"successor_activity_id"`
	LinkType              string `json:"link_type"`
	LagDays               int    `json:"lag_days"`
	IsDriving             bool   `json:"is_driving"`
}

type ActivityDelta struct {
	ID                 string  `json:"id"`
	ProjectID          string  `json:"project_id"`
	FromRevisionID     string  `json:"from_revision_id"`
	ToRevisionID       string  `json:"to_revision_id"`
	ActivityCode       string  `json:"activity_code"`
	ActivityName       string  `json:"activity_name"`
	IsMilestone        bool    `json:"is_milestone"`
	IsCritical         bool    `json:"is_critical"`
	PrevStart          *string `json:"prev_start,omitempty"`
	PrevFinish         *string `json:"prev_finish,omitempty"`
	CurrStart          *string `json:"curr_start,omitempty"`
	CurrFinish         *string `json:"curr_finish,omitempty"`
	StartVarianceDays  int     `json:"start_variance_days"`
	FinishVarianceDays int     `json:"finish_variance_days"`
	Direction          string  `json:"direction"`
	DriverCategory     *string `json:"driver_category,omitempty"`
	Reason             *string `json:"reason,omitempty"`
	LinkedEventID      *string `json:"linked_event_id,omitempty"`
	LinkedRiskID       *string `json:"linked_risk_id,omitempty"`
}

type ActivityHistoryPoint struct {
	RevisionID      string  `json:"revision_id"`
	RevisionCode    string  `json:"revision_code"`
	RevisionNumber  int     `json:"revision_number"`
	DataDate        string  `json:"data_date"`
	PlannedFinish   string  `json:"planned_finish"`
	ForecastFinish  string  `json:"forecast_finish"`
	ActualFinish    *string `json:"actual_finish,omitempty"`
	TotalFloatDays  int     `json:"total_float_days"`
	ProgressPct     float64 `json:"progress_pct"`
	Status          string  `json:"status"`
	IsCritical      bool    `json:"is_critical"`
	IsDrivingPath   bool    `json:"is_driving_path"`
}

type GanttResponse struct {
	Revision      *Revision      `json:"revision"`
	WBSGroups     []WBSGroup     `json:"wbs_groups"`
	Activities    []Activity     `json:"activities"`
	Relationships []Relationship `json:"relationships"`
}
