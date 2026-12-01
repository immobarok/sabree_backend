package scenarios

import "time"

type Scenario struct {
	ID                        string    `json:"id"`
	ProjectID                 string    `json:"project_id"`
	BaseRevisionID            string    `json:"base_revision_id"`
	CreatedBy                 *string   `json:"created_by,omitempty"`
	Name                      string    `json:"name"`
	InputSummary              string    `json:"input_summary"`
	BaseCompletionDate        string    `json:"base_completion_date"`
	ScenarioCompletionDate    string    `json:"scenario_completion_date"`
	CompletionVarianceDays    int       `json:"completion_variance_days"`
	FloatAbsorbedDays         int       `json:"float_absorbed_days"`
	ActivitiesAffectedCount   int       `json:"activities_affected_count"`
	MilestonesAffectedCount   int       `json:"milestones_affected_count"`
	ResultNarrative           *string   `json:"result_narrative,omitempty"`
	IsPreset                  bool      `json:"is_preset"`
	IsSaved                   bool      `json:"is_saved"`
	SubmittedForPlannerReview bool      `json:"submitted_for_planner_review"`
	CreatedAt                 time.Time `json:"created_at"`
	UpdatedAt                 time.Time `json:"updated_at"`
}

type ScenarioInput struct {
	ID                string  `json:"id"`
	ScenarioID        string  `json:"scenario_id"`
	ActivityCode      string  `json:"activity_code"`
	DurationDeltaDays int     `json:"duration_delta_days"`
	StartShiftDays    int     `json:"start_shift_days"`
	Note              *string `json:"note,omitempty"`
}

type ScenarioResult struct {
	ID                 string  `json:"id"`
	ScenarioID         string  `json:"scenario_id"`
	ActivityCode       string  `json:"activity_code"`
	ActivityName       string  `json:"activity_name"`
	IsMilestone        bool    `json:"is_milestone"`
	ImpactStatus       string  `json:"impact_status"`
	BaseStart          *string `json:"base_start,omitempty"`
	BaseFinish         string  `json:"base_finish"`
	ScenarioStart      *string `json:"scenario_start,omitempty"`
	ScenarioFinish     string  `json:"scenario_finish"`
	FinishVarianceDays int     `json:"finish_variance_days"`
}

type ScenarioDetail struct {
	Scenario *Scenario        `json:"scenario"`
	Inputs   []ScenarioInput  `json:"inputs"`
	Results  []ScenarioResult `json:"results"`
}
