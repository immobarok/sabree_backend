package analysis

import "encoding/json"

type CreateThreadRequest struct {
	RevisionID     *string `json:"revision_id" binding:"omitempty,uuid"`
	Title          string  `json:"title" binding:"required,min=2,max=200"`
	InitialMessage *string `json:"initial_message" binding:"omitempty,min=1"`
}

type CreateMessageRequest struct {
	Role            string          `json:"role" binding:"omitempty,oneof=user assistant"`
	Content         string          `json:"content" binding:"required,min=1"`
	ChainActivities json.RawMessage `json:"chain_activities"`
	Citations       json.RawMessage `json:"citations"`
	LatencyMS       *int            `json:"latency_ms" binding:"omitempty,gte=0"`
}

type CreatePlannerRequestDTO struct {
	ScenarioID   *string `json:"scenario_id" binding:"omitempty,uuid"`
	Topic        string  `json:"topic" binding:"required,min=2,max=200"`
	Message      string  `json:"message" binding:"required,min=2"`
	NeededByDate *string `json:"needed_by_date" binding:"omitempty,datetime=2006-01-02"`
}

type UpdatePlannerRequestDTO struct {
	AssignedTo   *string `json:"assigned_to" binding:"omitempty,uuid"`
	Status       *string `json:"status" binding:"omitempty,oneof=open in_review replied closed"`
	PlannerReply *string `json:"planner_reply" binding:"omitempty,min=1"`
	NeededByDate *string `json:"needed_by_date" binding:"omitempty,datetime=2006-01-02"`
}
