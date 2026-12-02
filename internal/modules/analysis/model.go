package analysis

import (
	"encoding/json"
	"time"
)

type Thread struct {
	ID         string    `json:"id"`
	ProjectID  string    `json:"project_id"`
	RevisionID *string   `json:"revision_id,omitempty"`
	UserID     *string   `json:"user_id,omitempty"`
	Title      string    `json:"title"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}

type Message struct {
	ID              string          `json:"id"`
	ThreadID        string          `json:"thread_id"`
	Role            string          `json:"role"`
	Content         string          `json:"content"`
	ChainActivities json.RawMessage `json:"chain_activities"`
	Citations       json.RawMessage `json:"citations"`
	LatencyMS       *int            `json:"latency_ms,omitempty"`
	CreatedAt       time.Time       `json:"created_at"`
}

type ThreadDetail struct {
	Thread   *Thread   `json:"thread"`
	Messages []Message `json:"messages"`
}

type PlannerRequest struct {
	ID           string     `json:"id"`
	ProjectID    string     `json:"project_id"`
	RequestedBy  string     `json:"requested_by"`
	AssignedTo   *string    `json:"assigned_to,omitempty"`
	ScenarioID   *string    `json:"scenario_id,omitempty"`
	Topic        string     `json:"topic"`
	Message      string     `json:"message"`
	NeededByDate *string    `json:"needed_by_date,omitempty"`
	Status       string     `json:"status"`
	PlannerReply *string    `json:"planner_reply,omitempty"`
	RepliedAt    *time.Time `json:"replied_at,omitempty"`
	CreatedAt    time.Time  `json:"created_at"`
	UpdatedAt    time.Time  `json:"updated_at"`
}
