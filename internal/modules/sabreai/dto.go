package sabreai

import "encoding/json"

type ClassifyRequest struct {
	Filename string `json:"filename" binding:"required,min=1,max=255"`
	Text     string `json:"text" binding:"required,min=1"`
}

type ClassifyResponse struct {
	Category   string   `json:"category"`
	Tags       []string `json:"tags"`
	Summary    string   `json:"summary"`
	Confidence string   `json:"confidence"`
	Model      string   `json:"model"`
}

type AskRequest struct {
	ThreadID     *string `json:"thread_id" binding:"omitempty,uuid"`
	Question     string  `json:"question" binding:"required,min=2"`
	DeepAnalysis bool    `json:"deep_analysis"`
}

type AskResponse struct {
	ThreadID        string          `json:"thread_id"`
	MessageID       string          `json:"message_id"`
	ModelTier       string          `json:"model_tier"`
	Model           string          `json:"model"`
	Answer          string          `json:"answer"`
	ChainActivities json.RawMessage `json:"chain_activities"`
	Citations       json.RawMessage `json:"citations"`
	LatencyMS       int             `json:"latency_ms"`
}

type RunCutoffRequest struct {
	Since *string `json:"since" binding:"omitempty,datetime=2006-01-02T15:04:05Z07:00"`
}

type CutoffClarification struct {
	ActivityCode string `json:"activity_code"`
	Question     string `json:"question"`
	Reason       string `json:"reason"`
}

type CutoffPackResponse struct {
	RevisionID       *string               `json:"revision_id,omitempty"`
	EvidenceScanned  int                   `json:"evidence_scanned"`
	ProposalsCreated int                   `json:"proposals_created"`
	EventsCreated    int                   `json:"events_created"`
	RisksCreated     int                   `json:"risks_created"`
	TracesCreated    int                   `json:"traces_created"`
	Clarifications   []CutoffClarification `json:"clarifications"`
	Model            string                `json:"model"`
	LatencyMS        int                   `json:"latency_ms"`
}

type TranscribeRequest struct {
	EvidenceItemID *string `json:"evidence_item_id" binding:"omitempty,uuid"`
	Filename       string  `json:"filename" binding:"required,min=1,max=255"`
	AudioBase64    string  `json:"audio_base64" binding:"required"`
}

type TranscribeResponse struct {
	EvidenceItemID *string `json:"evidence_item_id,omitempty"`
	Transcript     string  `json:"transcript"`
}
