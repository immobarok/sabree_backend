package scenarios

type InputItem struct {
	ActivityCode      string  `json:"activity_code" binding:"required,min=1,max=60"`
	DurationDeltaDays int     `json:"duration_delta_days"`
	StartShiftDays    int     `json:"start_shift_days"`
	Note              *string `json:"note"`
}

type ResultItem struct {
	ActivityCode       string  `json:"activity_code" binding:"required,min=1,max=60"`
	ActivityName       string  `json:"activity_name" binding:"required,min=1,max=240"`
	IsMilestone        bool    `json:"is_milestone"`
	ImpactStatus       string  `json:"impact_status" binding:"required,oneof=unaffected selected moved"`
	BaseStart          *string `json:"base_start" binding:"omitempty,datetime=2006-01-02"`
	BaseFinish         string  `json:"base_finish" binding:"required,datetime=2006-01-02"`
	ScenarioStart      *string `json:"scenario_start" binding:"omitempty,datetime=2006-01-02"`
	ScenarioFinish     string  `json:"scenario_finish" binding:"required,datetime=2006-01-02"`
	FinishVarianceDays int     `json:"finish_variance_days"`
}

type CreateScenarioRequest struct {
	BaseRevisionID            string       `json:"base_revision_id" binding:"required,uuid"`
	Name                      string       `json:"name" binding:"required,min=2,max=200"`
	InputSummary              string       `json:"input_summary" binding:"required,min=2"`
	BaseCompletionDate        string       `json:"base_completion_date" binding:"required,datetime=2006-01-02"`
	ScenarioCompletionDate    string       `json:"scenario_completion_date" binding:"required,datetime=2006-01-02"`
	CompletionVarianceDays    int          `json:"completion_variance_days"`
	FloatAbsorbedDays         int          `json:"float_absorbed_days"`
	ActivitiesAffectedCount   int          `json:"activities_affected_count"`
	MilestonesAffectedCount   int          `json:"milestones_affected_count"`
	ResultNarrative           *string      `json:"result_narrative"`
	IsPreset                  bool         `json:"is_preset"`
	IsSaved                   bool         `json:"is_saved"`
	SubmittedForPlannerReview bool         `json:"submitted_for_planner_review"`
	Inputs                    []InputItem  `json:"inputs" binding:"required,min=1,dive"`
	Results                   []ResultItem `json:"results" binding:"omitempty,dive"`
}

type UpdateScenarioRequest struct {
	Name                      *string `json:"name" binding:"omitempty,min=2,max=200"`
	ResultNarrative           *string `json:"result_narrative"`
	IsPreset                  *bool   `json:"is_preset"`
	IsSaved                   *bool   `json:"is_saved"`
	SubmittedForPlannerReview *bool   `json:"submitted_for_planner_review"`
}

type SimulateScenarioRequest struct {
	BaseRevisionID *string     `json:"base_revision_id" binding:"omitempty,uuid"`
	Name           string      `json:"name" binding:"omitempty,min=2,max=200"`
	InputSummary   string      `json:"input_summary"`
	Save           bool        `json:"save"`
	Inputs         []InputItem `json:"inputs" binding:"required,min=1,dive"`
}
