package risks

import "time"

type Risk struct {
	ID                  string    `json:"id"`
	ProjectID           string    `json:"project_id"`
	Code                string    `json:"code"`
	Kind                string    `json:"kind"`
	Title               string    `json:"title"`
	Severity            string    `json:"severity"`
	Status              string    `json:"status"`
	PrimaryActivityCode *string   `json:"primary_activity_code,omitempty"`
	OwnerRole           *string   `json:"owner_role,omitempty"`
	OwnerUserID         *string   `json:"owner_user_id,omitempty"`
	FloatContext        *string   `json:"float_context,omitempty"`
	TimeImpactDays      *int      `json:"time_impact_days,omitempty"`
	Description         *string   `json:"description,omitempty"`
	Assessment          string    `json:"assessment"`
	PlannerStatus       *string   `json:"planner_status,omitempty"`
	RaisedOn            string    `json:"raised_on"`
	ClosedOn            *string   `json:"closed_on,omitempty"`
	CreatedAt           time.Time `json:"created_at"`
	UpdatedAt           time.Time `json:"updated_at"`
}

type ActivityImpact struct {
	ID                string  `json:"id"`
	RiskID            string  `json:"risk_id"`
	ActivityCode      string  `json:"activity_code"`
	ActivityName      string  `json:"activity_name"`
	CurrentFinishDate *string `json:"current_finish_date,omitempty"`
	IfDelayedDate     *string `json:"if_delayed_date,omitempty"`
	VarianceDays      int     `json:"variance_days"`
}

type HistoryEntry struct {
	ID          string    `json:"id"`
	RiskID      string    `json:"risk_id"`
	RecordedOn  string    `json:"recorded_on"`
	Description string    `json:"description"`
	IsInitial   bool      `json:"is_initial"`
	CreatedBy   *string   `json:"created_by,omitempty"`
	CreatedAt   time.Time `json:"created_at"`
}

type RiskDetail struct {
	Risk    *Risk            `json:"risk"`
	Impacts []ActivityImpact `json:"impacts"`
	History []HistoryEntry   `json:"history"`
}
