package parser

import "context"

type ParsedWBS struct {
	Code        string  `json:"code"`
	ParentCode  *string `json:"parent_code,omitempty"`
	Name        string  `json:"name"`
	SortOrder   int     `json:"sort_order"`
	StartDate   *string `json:"start_date,omitempty"`
	FinishDate  *string `json:"finish_date,omitempty"`
	ProgressPct float64 `json:"progress_pct"`
}

type ParsedActivity struct {
	WBSCode               *string `json:"wbs_code,omitempty"`
	ActivityCode          string  `json:"activity_code"`
	Name                  string  `json:"name"`
	IsMilestone           bool    `json:"is_milestone"`
	SortOrder             int     `json:"sort_order"`
	PlannedStart          string  `json:"planned_start"`
	PlannedFinish         string  `json:"planned_finish"`
	ActualStart           *string `json:"actual_start,omitempty"`
	ActualFinish          *string `json:"actual_finish,omitempty"`
	ForecastStart         string  `json:"forecast_start"`
	ForecastFinish        string  `json:"forecast_finish"`
	OriginalDurationDays  int     `json:"original_duration_days"`
	RemainingDurationDays int     `json:"remaining_duration_days"`
	TotalFloatDays        int     `json:"total_float_days"`
	FreeFloatDays         int     `json:"free_float_days"`
	ProgressPct           float64 `json:"progress_pct"`
	Status                string  `json:"status"`
	IsCritical            bool    `json:"is_critical"`
}

type ParsedRelationship struct {
	PredecessorCode string `json:"predecessor_code"`
	SuccessorCode   string `json:"successor_code"`
	LinkType        string `json:"link_type"`
	LagDays         int    `json:"lag_days"`
}

type ParsedProgramme struct {
	DataDate       string               `json:"data_date"`
	ContractFinish string               `json:"contract_completion_date"`
	ForecastFinish string               `json:"forecast_completion_date"`
	WBSGroups      []ParsedWBS          `json:"wbs_groups"`
	Activities     []ParsedActivity     `json:"activities"`
	Relationships  []ParsedRelationship `json:"relationships"`
}

type ProgrammeParser interface {
	Parse(ctx context.Context, filename string, data []byte) (*ParsedProgramme, error)
}
