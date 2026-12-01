package reports

import (
	"encoding/json"
	"time"
)

type Report struct {
	ID                 string          `json:"id"`
	ProjectID          string          `json:"project_id"`
	RevisionID         *string         `json:"revision_id,omitempty"`
	FileUploadID       *string         `json:"file_upload_id,omitempty"`
	Code               string          `json:"code"`
	Title              string          `json:"title"`
	ReportType         string          `json:"report_type"`
	Format             string          `json:"format"`
	PeriodLabel        string          `json:"period_label"`
	PeriodStart        *string         `json:"period_start,omitempty"`
	PeriodEnd          *string         `json:"period_end,omitempty"`
	WhatChanged        *string         `json:"what_changed,omitempty"`
	MissingInformation *string         `json:"missing_information,omitempty"`
	SummarySnapshot    json.RawMessage `json:"summary_snapshot"`
	IssuedBy           *string         `json:"issued_by,omitempty"`
	IssuedAt           time.Time       `json:"issued_at"`
	CreatedAt          time.Time       `json:"created_at"`
}

type LookaheadRow struct {
	ID           string `json:"id"`
	ReportID     string `json:"report_id"`
	ActivityCode string `json:"activity_code"`
	ActivityName string `json:"activity_name"`
	StartDate    string `json:"start_date"`
	FinishDate   string `json:"finish_date"`
	SortOrder    int16  `json:"sort_order"`
}

type ReportDetail struct {
	Report        *Report        `json:"report"`
	LookaheadRows []LookaheadRow `json:"lookahead_rows"`
}
