package sabreai

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"time"

	"sabree/internal/infrastructure/ai"
	"sabree/internal/middleware"
	"sabree/internal/shared/apperror"
	"sabree/pkg/utils"
)

const (
	classifySystemPrompt = `You are Luna, SABRE's construction document classifier. Return strict JSON with keys: {"category":"programme|site_diary|email|photo|voice_note|report|document|drawing|markup|chronex|other","tags":["..."],"summary":"...","confidence":"confirmed|reported|ai_interpreted|uncertain|missing"}. Never guess missing facts.`

	askSystemPrompt = `You are SABRE Construction Planning Intelligence. Answer plain-English programme questions using ONLY the provided programme revision, CPM float/driving-path data, and site evidence. Never guess or fabricate dates, activities, or facts. Flag missing or unclear information explicitly. Return strict JSON: {"answer":"...","chain_activities":[{"activity_code":"...","name":"...","forecast_finish":"...","total_float_days":0}],"citations":[{"evidence_code":"...","quote":"...","confidence":"confirmed|reported|ai_interpreted|uncertain|missing"}]}.`

	cutoffSystemPrompt = `You are Sol, SABRE's construction planning fact extractor. Extract planning facts ONLY from the supplied evidence and compare against the programme activities. Weak or unclear information MUST be flagged as uncertain or missing, NEVER guessed. Every proposal MUST link to a valid evidence_item_id from the input if available. Return strict JSON: {"proposals":[{"evidence_item_id":"uuid-or-null","activity_code":"...","activity_title":"...","category":"ready|review|missing","confidence":"confirmed|reported|ai_interpreted|uncertain|missing","subtitle":"...","proposed_from_label":"...","reason_for_variance":"...","quoted_text":"...","target_field":"...","fields":[{"field_name":"progress|actual_start|actual_finish|remaining_duration|forecast_finish","current_value":"...","proposed_value":"...","confidence":"confirmed|reported|ai_interpreted|uncertain|missing","is_changed":true}]}],"clarifications":[{"activity_code":"...","question":"...","reason":"..."}]}.`
)

type Service struct {
	repo *Repository
	ai   ai.Client
}

func NewService(repo *Repository, aiClient ai.Client) *Service {
	return &Service{repo: repo, ai: aiClient}
}

func (s *Service) Classify(ctx context.Context, projectID string, req ClassifyRequest, actor *middleware.AuthClaims) (*ClassifyResponse, error) {
	if s.ai == nil || !s.ai.IsConfigured() {
		return nil, apperror.New(http.StatusServiceUnavailable, "AI service is not configured")
	}

	userPrompt, _ := json.Marshal(map[string]string{
		"filename": strings.TrimSpace(req.Filename),
		"text":     strings.TrimSpace(req.Text),
	})

	res, err := s.ai.ChatJSON(ctx, ai.TierLuna, classifySystemPrompt, string(userPrompt))
	if err != nil {
		return nil, apperror.Internal(err)
	}

	_ = s.repo.LogUsage(ctx, projectID, actor.UserID, string(ai.TierLuna), res.Model, "classification", res.InputTokens, res.OutputTokens)

	var out ClassifyResponse
	if err := json.Unmarshal([]byte(res.Content), &out); err != nil {
		return nil, apperror.Internal(err)
	}
	out.Category = sanitizeCategory(out.Category)
	out.Confidence = sanitizeConfidence(out.Confidence)
	out.Model = res.Model
	if out.Tags == nil {
		out.Tags = []string{}
	}
	return &out, nil
}

func (s *Service) Ask(ctx context.Context, projectID string, req AskRequest, actor *middleware.AuthClaims) (*AskResponse, error) {
	if s.ai == nil || !s.ai.IsConfigured() {
		return nil, apperror.New(http.StatusServiceUnavailable, "AI service is not configured")
	}

	quota, err := s.repo.GetQuota(ctx, projectID)
	if err != nil {
		return nil, apperror.Internal(err)
	}
	if quota == nil {
		return nil, apperror.NotFound("project not found")
	}

	tier := ai.TierSol
	feature := "sabre_analysis"
	if req.DeepAnalysis {
		if !quota.DeepAnalysisEnabled {
			return nil, apperror.Forbidden("deep analysis (Astra) is locked by administrator for this project")
		}
		if quota.MonthlyDeepAnalysisLimit > 0 && quota.MonthlyDeepAnalysisUsed >= quota.MonthlyDeepAnalysisLimit {
			return nil, apperror.New(http.StatusTooManyRequests, "monthly deep analysis limit reached for this project")
		}
		tier = ai.TierAstra
		feature = "deep_analysis"
	} else {
		if quota.MonthlyAnalysisLimit > 0 && quota.MonthlyAnalysisUsed >= quota.MonthlyAnalysisLimit {
			return nil, apperror.New(http.StatusTooManyRequests, "monthly Sabre Analysis limit reached for this project")
		}
	}

	progCtx, err := s.repo.LoadProgrammeContext(ctx, projectID)
	if err != nil {
		return nil, apperror.Internal(err)
	}

	evItems, err := s.repo.SearchEvidence(ctx, projectID, strings.TrimSpace(req.Question), nil, 15)
	if err != nil {
		return nil, apperror.Internal(err)
	}
	if len(evItems) == 0 {
		evItems, err = s.repo.SearchEvidence(ctx, projectID, "", nil, 10)
		if err != nil {
			return nil, apperror.Internal(err)
		}
	}

	payload, _ := json.Marshal(map[string]any{
		"question":  strings.TrimSpace(req.Question),
		"programme": progCtx,
		"evidence":  evItems,
	})

	res, err := s.ai.ChatJSON(ctx, tier, askSystemPrompt, string(payload))
	if err != nil {
		if errors.Is(err, ai.ErrNotConfigured) {
			return nil, apperror.New(http.StatusServiceUnavailable, "AI service is not configured")
		}
		return nil, apperror.Internal(err)
	}

	_ = s.repo.LogUsage(ctx, projectID, actor.UserID, string(tier), res.Model, feature, res.InputTokens, res.OutputTokens)

	var parsed struct {
		Answer          string          `json:"answer"`
		ChainActivities json.RawMessage `json:"chain_activities"`
		Citations       json.RawMessage `json:"citations"`
	}
	if err := json.Unmarshal([]byte(res.Content), &parsed); err != nil {
		parsed.Answer = res.Content
		parsed.ChainActivities = []byte("[]")
		parsed.Citations = []byte("[]")
	}

	threadID, msgID, err := s.repo.SaveQAMessagePair(
		ctx,
		projectID,
		progCtx.RevisionID,
		actor.UserID,
		req.ThreadID,
		strings.TrimSpace(req.Question),
		parsed.Answer,
		parsed.ChainActivities,
		parsed.Citations,
		res.LatencyMS,
	)
	if err != nil {
		return nil, apperror.Internal(err)
	}
	if threadID == "" {
		return nil, apperror.NotFound("analysis thread not found")
	}

	return &AskResponse{
		ThreadID:        threadID,
		MessageID:       msgID,
		ModelTier:       string(tier),
		Model:           res.Model,
		Answer:          parsed.Answer,
		ChainActivities: parsed.ChainActivities,
		Citations:       parsed.Citations,
		LatencyMS:       res.LatencyMS,
	}, nil
}

func (s *Service) RunCutoff(ctx context.Context, projectID string, req RunCutoffRequest, actor *middleware.AuthClaims) (*CutoffPackResponse, error) {
	if s.ai == nil || !s.ai.IsConfigured() {
		return nil, apperror.New(http.StatusServiceUnavailable, "AI service is not configured")
	}

	var since *time.Time
	if req.Since != nil {
		parsed, err := time.Parse(time.RFC3339, *req.Since)
		if err != nil {
			return nil, apperror.BadRequest("invalid since timestamp")
		}
		since = &parsed
	}

	progCtx, err := s.repo.LoadProgrammeContext(ctx, projectID)
	if err != nil {
		return nil, apperror.Internal(err)
	}

	evItems, err := s.repo.SearchEvidence(ctx, projectID, "", since, 40)
	if err != nil {
		return nil, apperror.Internal(err)
	}
	if len(evItems) == 0 {
		return &CutoffPackResponse{
			RevisionID:     progCtx.RevisionID,
			Clarifications: []CutoffClarification{},
			Model:          s.ai.ModelForTier(ai.TierSol),
		}, nil
	}

	validEvidenceIDs := make(map[string]struct{}, len(evItems))
	for _, ev := range evItems {
		validEvidenceIDs[ev.ID] = struct{}{}
	}

	payload, _ := json.Marshal(map[string]any{
		"programme": progCtx,
		"evidence":  evItems,
	})

	res, err := s.ai.ChatJSON(ctx, ai.TierSol, cutoffSystemPrompt, string(payload))
	if err != nil {
		return nil, apperror.Internal(err)
	}

	_ = s.repo.LogUsage(ctx, projectID, actor.UserID, string(ai.TierSol), res.Model, "cutoff", res.InputTokens, res.OutputTokens)

	var aiPack struct {
		Proposals      []GeneratedProposal   `json:"proposals"`
		Clarifications []CutoffClarification `json:"clarifications"`
	}
	if err := json.Unmarshal([]byte(res.Content), &aiPack); err != nil {
		return nil, apperror.Internal(err)
	}

	cleaned := make([]GeneratedProposal, 0, len(aiPack.Proposals))
	for _, p := range aiPack.Proposals {
		if strings.TrimSpace(p.ActivityCode) == "" || strings.TrimSpace(p.ActivityTitle) == "" {
			continue
		}
		p.Category = sanitizeQueueCategory(p.Category)
		p.Confidence = sanitizeConfidence(p.Confidence)
		p.ProposedFromLabel = utils.DefaultString(p.ProposedFromLabel, "Sabre AI cut-off extraction")
		if p.EvidenceItemID != nil {
			if _, ok := validEvidenceIDs[*p.EvidenceItemID]; !ok {
				p.EvidenceItemID = nil
			}
		}
		for i := range p.Fields {
			p.Fields[i].Confidence = sanitizeConfidence(p.Fields[i].Confidence)
		}
		cleaned = append(cleaned, p)
	}

	proposalsCreated, tracesCreated, err := s.repo.SaveCutoffProposals(ctx, projectID, progCtx.RevisionID, cleaned)
	if err != nil {
		return nil, apperror.Internal(err)
	}

	if aiPack.Clarifications == nil {
		aiPack.Clarifications = []CutoffClarification{}
	}

	return &CutoffPackResponse{
		RevisionID:       progCtx.RevisionID,
		EvidenceScanned:  len(evItems),
		ProposalsCreated: proposalsCreated,
		TracesCreated:    tracesCreated,
		Clarifications:   aiPack.Clarifications,
		Model:            res.Model,
		LatencyMS:        res.LatencyMS,
	}, nil
}

func (s *Service) Transcribe(ctx context.Context, projectID string, req TranscribeRequest, actor *middleware.AuthClaims) (*TranscribeResponse, error) {
	if s.ai == nil || !s.ai.IsConfigured() {
		return nil, apperror.New(http.StatusServiceUnavailable, "AI service is not configured")
	}

	audioBytes, err := base64.StdEncoding.DecodeString(req.AudioBase64)
	if err != nil {
		return nil, apperror.BadRequest("invalid audio_base64 payload")
	}

	transcript, err := s.ai.Transcribe(ctx, strings.TrimSpace(req.Filename), audioBytes)
	if err != nil {
		return nil, apperror.Internal(err)
	}

	if req.EvidenceItemID != nil {
		if err := s.repo.UpdateEvidenceTranscript(ctx, projectID, *req.EvidenceItemID, transcript); err != nil {
			return nil, apperror.Internal(err)
		}
	}

	_ = s.repo.LogUsage(ctx, projectID, actor.UserID, string(ai.TierLuna), "transcribe", "transcription", 0, 0)

	return &TranscribeResponse{
		EvidenceItemID: req.EvidenceItemID,
		Transcript:     transcript,
	}, nil
}

func sanitizeCategory(v string) string {
	switch v {
	case "programme", "site_diary", "email", "photo", "voice_note", "report", "document", "drawing", "markup", "chronex", "other":
		return v
	default:
		return "other"
	}
}

func sanitizeQueueCategory(v string) string {
	switch v {
	case "ready", "review", "missing":
		return v
	default:
		return "review"
	}
}

func sanitizeConfidence(v string) string {
	switch v {
	case "confirmed", "reported", "ai_interpreted", "uncertain", "missing":
		return v
	default:
		return "uncertain"
	}
}
