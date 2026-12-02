package projects

import "time"

type Project struct {
	ID                     string     `json:"id"`
	OrganizationID         string     `json:"organization_id"`
	Code                   string     `json:"code"`
	Name                   string     `json:"name"`
	Slug                   string     `json:"slug"`
	PackageTier            string     `json:"package_tier"`
	PlanningSoftware       string     `json:"planning_software"`
	Timezone               string     `json:"timezone"`
	WorkingWeek            string     `json:"working_week"`
	ReportingCutoffDay     int16      `json:"reporting_cutoff_day"`
	LanguageCode           string     `json:"language_code"`
	ContractStartDate      *string    `json:"contract_start_date,omitempty"`
	ContractCompletionDate string     `json:"contract_completion_date"`
	LeadPlannerUserID        *string    `json:"lead_planner_user_id,omitempty"`
	CurrentRevisionID        *string    `json:"current_revision_id,omitempty"`
	InboundEmail             *string    `json:"inbound_email,omitempty"`
	MonthlyAnalysisLimit     int        `json:"monthly_analysis_limit"`
	MonthlyDeepAnalysisLimit int        `json:"monthly_deep_analysis_limit"`
	DeepAnalysisEnabled      bool       `json:"deep_analysis_enabled"`
	ArchivedAt               *time.Time `json:"archived_at,omitempty"`
	CreatedAt                time.Time  `json:"created_at"`
	UpdatedAt                time.Time  `json:"updated_at"`
}

type AIUsageSummary struct {
	ProjectID                string `json:"project_id"`
	DeepAnalysisEnabled      bool   `json:"deep_analysis_enabled"`
	MonthlyAnalysisLimit     int    `json:"monthly_analysis_limit"`
	MonthlyAnalysisUsed      int    `json:"monthly_analysis_used"`
	MonthlyDeepAnalysisLimit int    `json:"monthly_deep_analysis_limit"`
	MonthlyDeepAnalysisUsed  int    `json:"monthly_deep_analysis_used"`
}

type Member struct {
	ProjectID    string     `json:"project_id"`
	UserID       string     `json:"user_id"`
	Email        string     `json:"email"`
	FullName     string     `json:"full_name"`
	JobTitle     *string    `json:"job_title,omitempty"`
	ProjectRole  *string    `json:"project_role,omitempty"`
	AccessRole   string     `json:"access_role"`
	Status       string     `json:"status"`
	InvitedBy    *string    `json:"invited_by,omitempty"`
	InvitedAt    time.Time  `json:"invited_at"`
	AcceptedAt   *time.Time `json:"accepted_at,omitempty"`
	IsSabreStaff bool       `json:"is_sabre_staff"`
}

type NotificationPrefs struct {
	ProjectID         string    `json:"project_id"`
	UserID            string    `json:"user_id"`
	WeeklyReport      bool      `json:"weekly_report"`
	ProgrammeRevision bool      `json:"programme_revision"`
	EventChange       bool      `json:"event_change"`
	RiskLevel         bool      `json:"risk_level"`
	MissingInfo       bool      `json:"missing_info"`
	UpdatedAt         time.Time `json:"updated_at"`
}
