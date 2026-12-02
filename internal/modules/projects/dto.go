package projects

type CreateRequest struct {
	OrganizationID         string  `json:"organization_id" binding:"required,uuid"`
	Code                   string  `json:"code" binding:"required,min=2,max=40"`
	Name                   string  `json:"name" binding:"required,min=2,max=160"`
	Slug                   string  `json:"slug" binding:"omitempty,min=2,max=100"`
	PackageTier            string  `json:"package_tier" binding:"omitempty,oneof=planning_assist remote_planner_monthly remote_planner_weekly remote_portfolio_planning"`
	PlanningSoftware       string  `json:"planning_software" binding:"omitempty,oneof=asta_powerproject microsoft_project primavera_p6"`
	Timezone               string  `json:"timezone" binding:"omitempty,max=64"`
	WorkingWeek            string  `json:"working_week" binding:"omitempty,max=40"`
	ReportingCutoffDay     *int16  `json:"reporting_cutoff_day" binding:"omitempty,gte=1,lte=7"`
	LanguageCode           string  `json:"language_code" binding:"omitempty,max=16"`
	ContractStartDate      *string `json:"contract_start_date" binding:"omitempty,datetime=2006-01-02"`
	ContractCompletionDate   string  `json:"contract_completion_date" binding:"required,datetime=2006-01-02"`
	LeadPlannerUserID        *string `json:"lead_planner_user_id" binding:"omitempty,uuid"`
	InboundEmail             *string `json:"inbound_email" binding:"omitempty,email"`
	MonthlyAnalysisLimit     *int    `json:"monthly_analysis_limit" binding:"omitempty,gte=0"`
	MonthlyDeepAnalysisLimit *int    `json:"monthly_deep_analysis_limit" binding:"omitempty,gte=0"`
	DeepAnalysisEnabled      *bool   `json:"deep_analysis_enabled"`
}

type UpdateRequest struct {
	Code                     *string `json:"code" binding:"omitempty,min=2,max=40"`
	Name                     *string `json:"name" binding:"omitempty,min=2,max=160"`
	PackageTier              *string `json:"package_tier" binding:"omitempty,oneof=planning_assist remote_planner_monthly remote_planner_weekly remote_portfolio_planning"`
	PlanningSoftware         *string `json:"planning_software" binding:"omitempty,oneof=asta_powerproject microsoft_project primavera_p6"`
	Timezone                 *string `json:"timezone" binding:"omitempty,max=64"`
	WorkingWeek              *string `json:"working_week" binding:"omitempty,max=40"`
	ReportingCutoffDay       *int16  `json:"reporting_cutoff_day" binding:"omitempty,gte=1,lte=7"`
	LanguageCode             *string `json:"language_code" binding:"omitempty,max=16"`
	ContractStartDate        *string `json:"contract_start_date" binding:"omitempty,datetime=2006-01-02"`
	ContractCompletionDate   *string `json:"contract_completion_date" binding:"omitempty,datetime=2006-01-02"`
	LeadPlannerUserID        *string `json:"lead_planner_user_id" binding:"omitempty,uuid"`
	InboundEmail             *string `json:"inbound_email" binding:"omitempty,email"`
	MonthlyAnalysisLimit     *int    `json:"monthly_analysis_limit" binding:"omitempty,gte=0"`
	MonthlyDeepAnalysisLimit *int    `json:"monthly_deep_analysis_limit" binding:"omitempty,gte=0"`
	DeepAnalysisEnabled      *bool   `json:"deep_analysis_enabled"`
	Archived                 *bool   `json:"archived"`
}

type UpdateMemberRequest struct {
	ProjectRole *string `json:"project_role" binding:"omitempty,max=80"`
	AccessRole  *string `json:"access_role" binding:"omitempty,oneof=client_admin can_ask_and_review read_only uploads_only senior_planner"`
	Status      *string `json:"status" binding:"omitempty,oneof=invited active revoked"`
}

type UpdateNotificationPrefsRequest struct {
	WeeklyReport      *bool `json:"weekly_report"`
	ProgrammeRevision *bool `json:"programme_revision"`
	EventChange       *bool `json:"event_change"`
	RiskLevel         *bool `json:"risk_level"`
	MissingInfo       *bool `json:"missing_info"`
}