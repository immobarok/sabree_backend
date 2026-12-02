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

type DashboardRevision struct {
	ID                     string  `json:"id"`
	Code                   string  `json:"code"`
	RevisionNumber         int     `json:"revision_number"`
	DataDate               string  `json:"data_date"`
	ContractCompletionDate string  `json:"contract_completion_date"`
	ForecastCompletionDate string  `json:"forecast_completion_date"`
	VarianceVsPrevDays     int     `json:"variance_vs_prev_days"`
	VarianceVsContractDays int     `json:"variance_vs_contract_days"`
	DrivingPathFloatDays   int     `json:"driving_path_float_days"`
	OverallProgressPct     float64 `json:"overall_progress_pct"`
	MilestonesTotal        int     `json:"milestones_total"`
	MilestonesCompleted    int     `json:"milestones_completed"`
	ActivitiesTotal        int     `json:"activities_total"`
	ActivitiesMovedCount   int     `json:"activities_moved_count"`
}

type DashboardDrivingStep struct {
	ActivityCode    string  `json:"activity_code"`
	Name            string  `json:"name"`
	SubLocation     *string `json:"sub_location,omitempty"`
	ForecastFinish  string  `json:"forecast_finish"`
	TotalFloatDays  int     `json:"total_float_days"`
	DrivingPathStep *int16  `json:"driving_path_step,omitempty"`
}

type DashboardCounts struct {
	OpenEvents              int64 `json:"open_events"`
	OpenRisks               int64 `json:"open_risks"`
	HighSeverityRisks       int64 `json:"high_severity_risks"`
	PendingProposalsReady   int64 `json:"pending_proposals_ready"`
	PendingProposalsReview  int64 `json:"pending_proposals_review"`
	PendingProposalsMissing int64 `json:"pending_proposals_missing"`
	OpenPlannerRequests     int64 `json:"open_planner_requests"`
	UnreadNotifications     int64 `json:"unread_notifications"`
}

type DashboardSummary struct {
	Project         *Project               `json:"project"`
	CurrentRevision *DashboardRevision     `json:"current_revision,omitempty"`
	DrivingPath     []DashboardDrivingStep `json:"driving_path"`
	Counts          DashboardCounts        `json:"counts"`
	AIUsage         *AIUsageSummary        `json:"ai_usage"`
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
