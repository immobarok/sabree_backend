package reports

import "encoding/json"

type LookaheadRowInput struct {
	ActivityCode string `json:"activity_code" binding:"required,min=1,max=60"`
	ActivityName string `json:"activity_name" binding:"required,min=1,max=240"`
	StartDate    string `json:"start_date" binding:"required,datetime=2006-01-02"`
	FinishDate   string `json:"finish_date" binding:"required,datetime=2006-01-02"`
	SortOrder    int16  `json:"sort_order"`
}

type CreateReportRequest struct {
	RevisionID         *string             `json:"revision_id" binding:"omitempty,uuid"`
	FileUploadID       *string             `json:"file_upload_id" binding:"omitempty,uuid"`
	Code               string              `json:"code" binding:"required,min=1,max=40"`
	Title              string              `json:"title" binding:"required,min=2,max=200"`
	ReportType         string              `json:"report_type" binding:"required,oneof=weekly update register narrative"`
	Format             string              `json:"format" binding:"omitempty,oneof=pdf xlsx"`
	PeriodLabel        string              `json:"period_label" binding:"required,min=2,max=160"`
	PeriodStart        *string             `json:"period_start" binding:"omitempty,datetime=2006-01-02"`
	PeriodEnd          *string             `json:"period_end" binding:"omitempty,datetime=2006-01-02"`
	WhatChanged        *string             `json:"what_changed"`
	MissingInformation *string             `json:"missing_information"`
	SummarySnapshot    json.RawMessage     `json:"summary_snapshot"`
	IssuedAt           *string             `json:"issued_at" binding:"omitempty,datetime=2006-01-02T15:04:05Z07:00"`
	LookaheadRows      []LookaheadRowInput `json:"lookahead_rows" binding:"omitempty,dive"`
}

type UpdateReportRequest struct {
	FileUploadID       *string             `json:"file_upload_id" binding:"omitempty,uuid"`
	Title              *string             `json:"title" binding:"omitempty,min=2,max=200"`
	PeriodLabel        *string             `json:"period_label" binding:"omitempty,min=2,max=160"`
	PeriodStart        *string             `json:"period_start" binding:"omitempty,datetime=2006-01-02"`
	PeriodEnd          *string             `json:"period_end" binding:"omitempty,datetime=2006-01-02"`
	WhatChanged        *string             `json:"what_changed"`
	MissingInformation *string             `json:"missing_information"`
	SummarySnapshot    json.RawMessage     `json:"summary_snapshot"`
	LookaheadRows      []LookaheadRowInput `json:"lookahead_rows" binding:"omitempty,dive"`
}

type ListFilter struct {
	ReportType *string
	Format     *string
	RevisionID *string
}
