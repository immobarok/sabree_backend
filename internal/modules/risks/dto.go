package risks

type CreateRequest struct {
	Code                string  `json:"code" binding:"required,min=1,max=40"`
	Kind                string  `json:"kind" binding:"omitempty,oneof=risk opportunity"`
	Title               string  `json:"title" binding:"required,min=2,max=200"`
	Severity            string  `json:"severity" binding:"omitempty,oneof=high medium low"`
	Status              string  `json:"status" binding:"omitempty,oneof=open monitoring assessing closed"`
	PrimaryActivityCode *string `json:"primary_activity_code" binding:"omitempty,max=60"`
	OwnerRole           *string `json:"owner_role" binding:"omitempty,max=100"`
	OwnerUserID         *string `json:"owner_user_id" binding:"omitempty,uuid"`
	FloatContext        *string `json:"float_context"`
	TimeImpactDays      *int    `json:"time_impact_days"`
	Description         *string `json:"description"`
	Assessment          string  `json:"assessment" binding:"required,min=2"`
	PlannerStatus       *string `json:"planner_status"`
	RaisedOn            string  `json:"raised_on" binding:"required,datetime=2006-01-02"`
	ClosedOn            *string `json:"closed_on" binding:"omitempty,datetime=2006-01-02"`
}

type UpdateRequest struct {
	Kind                *string `json:"kind" binding:"omitempty,oneof=risk opportunity"`
	Title               *string `json:"title" binding:"omitempty,min=2,max=200"`
	Severity            *string `json:"severity" binding:"omitempty,oneof=high medium low"`
	Status              *string `json:"status" binding:"omitempty,oneof=open monitoring assessing closed"`
	PrimaryActivityCode *string `json:"primary_activity_code" binding:"omitempty,max=60"`
	OwnerRole           *string `json:"owner_role" binding:"omitempty,max=100"`
	OwnerUserID         *string `json:"owner_user_id" binding:"omitempty,uuid"`
	FloatContext        *string `json:"float_context"`
	TimeImpactDays      *int    `json:"time_impact_days"`
	Description         *string `json:"description"`
	Assessment          *string `json:"assessment" binding:"omitempty,min=2"`
	PlannerStatus       *string `json:"planner_status"`
	RaisedOn            *string `json:"raised_on" binding:"omitempty,datetime=2006-01-02"`
	ClosedOn            *string `json:"closed_on" binding:"omitempty,datetime=2006-01-02"`
}

type UpsertImpactRequest struct {
	ActivityCode      string  `json:"activity_code" binding:"required,min=1,max=60"`
	ActivityName      string  `json:"activity_name" binding:"required,min=1,max=240"`
	CurrentFinishDate *string `json:"current_finish_date" binding:"omitempty,datetime=2006-01-02"`
	IfDelayedDate     *string `json:"if_delayed_date" binding:"omitempty,datetime=2006-01-02"`
	VarianceDays      int     `json:"variance_days"`
}

type AddHistoryRequest struct {
	RecordedOn  string `json:"recorded_on" binding:"required,datetime=2006-01-02"`
	Description string `json:"description" binding:"required,min=2"`
	IsInitial   bool   `json:"is_initial"`
}

type ListFilter struct {
	Kind       *string
	Severity   *string
	Status     *string
	ActiveOnly bool
}
