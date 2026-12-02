package sabreai

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type ProjectQuota struct {
	DeepAnalysisEnabled      bool
	MonthlyAnalysisLimit     int
	MonthlyAnalysisUsed      int
	MonthlyDeepAnalysisLimit int
	MonthlyDeepAnalysisUsed  int
}

type ProgrammeContext struct {
	RevisionID     *string           `json:"revision_id,omitempty"`
	RevisionCode   string            `json:"revision_code"`
	DataDate       string            `json:"data_date"`
	ContractFinish string            `json:"contract_completion_date"`
	ForecastFinish string            `json:"forecast_completion_date"`
	VarianceDays   int               `json:"variance_vs_contract_days"`
	Activities     []ActivitySnippet `json:"activities"`
}

type ActivitySnippet struct {
	Code           string  `json:"activity_code"`
	Name           string  `json:"name"`
	ForecastStart  string  `json:"forecast_start"`
	ForecastFinish string  `json:"forecast_finish"`
	TotalFloatDays int     `json:"total_float_days"`
	ProgressPct    float64 `json:"progress_pct"`
	Status         string  `json:"status"`
	IsCritical     bool    `json:"is_critical"`
	IsDrivingPath  bool    `json:"is_driving_path"`
}

type EvidenceSnippet struct {
	ID            string `json:"evidence_item_id"`
	Code          string `json:"code"`
	Category      string `json:"category"`
	Title         string `json:"title"`
	OccurredAt    string `json:"occurred_at"`
	ExtractedText string `json:"extracted_text"`
}

type GeneratedField struct {
	FieldName     string  `json:"field_name"`
	CurrentValue  *string `json:"current_value"`
	ProposedValue *string `json:"proposed_value"`
	Confidence    string  `json:"confidence"`
	IsChanged     bool    `json:"is_changed"`
}

type GeneratedProposal struct {
	EvidenceItemID    *string          `json:"evidence_item_id"`
	ActivityCode      string           `json:"activity_code"`
	ActivityTitle     string           `json:"activity_title"`
	Category          string           `json:"category"`
	Confidence        string           `json:"confidence"`
	Subtitle          *string          `json:"subtitle"`
	ProposedFromLabel string           `json:"proposed_from_label"`
	ReasonForVariance *string          `json:"reason_for_variance"`
	QuotedText        string           `json:"quoted_text"`
	TargetField       string           `json:"target_field"`
	Fields            []GeneratedField `json:"fields"`
}

type Repository struct {
	db *pgxpool.Pool
}

func NewRepository(db *pgxpool.Pool) *Repository {
	return &Repository{db: db}
}

func (r *Repository) GetQuota(ctx context.Context, projectID string) (*ProjectQuota, error) {
	var q ProjectQuota
	err := r.db.QueryRow(ctx, `
		SELECT
			p.deep_analysis_enabled,
			p.monthly_analysis_limit,
			COALESCE((
				SELECT count(*)
				FROM ai_usage_logs l
				WHERE l.project_id = p.id
				  AND l.feature = 'sabre_analysis'
				  AND l.created_at >= date_trunc('month', now())
			), 0),
			p.monthly_deep_analysis_limit,
			COALESCE((
				SELECT count(*)
				FROM ai_usage_logs l
				WHERE l.project_id = p.id
				  AND l.feature = 'deep_analysis'
				  AND l.created_at >= date_trunc('month', now())
			), 0)
		FROM projects p
		WHERE p.id = $1
	`, projectID).Scan(
		&q.DeepAnalysisEnabled,
		&q.MonthlyAnalysisLimit,
		&q.MonthlyAnalysisUsed,
		&q.MonthlyDeepAnalysisLimit,
		&q.MonthlyDeepAnalysisUsed,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return &q, nil
}

func (r *Repository) LogUsage(ctx context.Context, projectID, userID, tier, modelName, feature string, inTokens, outTokens int) error {
	_, err := r.db.Exec(ctx, `
		INSERT INTO ai_usage_logs (project_id, user_id, model_tier, model_name, feature, input_tokens, output_tokens)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
	`, projectID, userID, tier, modelName, feature, inTokens, outTokens)
	return err
}

func (r *Repository) LoadProgrammeContext(ctx context.Context, projectID string) (*ProgrammeContext, error) {
	var pc ProgrammeContext
	var revID string
	err := r.db.QueryRow(ctx, `
		SELECT
			id,
			code,
			to_char(data_date, 'YYYY-MM-DD'),
			to_char(contract_completion_date, 'YYYY-MM-DD'),
			to_char(forecast_completion_date, 'YYYY-MM-DD'),
			variance_vs_contract_days
		FROM programme_revisions
		WHERE project_id = $1
		ORDER BY is_current DESC, revision_number DESC
		LIMIT 1
	`, projectID).Scan(&revID, &pc.RevisionCode, &pc.DataDate, &pc.ContractFinish, &pc.ForecastFinish, &pc.VarianceDays)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return &ProgrammeContext{Activities: []ActivitySnippet{}}, nil
		}
		return nil, err
	}
	pc.RevisionID = &revID

	rows, err := r.db.Query(ctx, `
		SELECT
			activity_code,
			name,
			to_char(forecast_start, 'YYYY-MM-DD'),
			to_char(forecast_finish, 'YYYY-MM-DD'),
			total_float_days,
			progress_pct,
			status,
			is_critical,
			is_driving_path
		FROM programme_activities
		WHERE revision_id = $1
		ORDER BY is_driving_path DESC, is_critical DESC, total_float_days ASC, sort_order ASC
		LIMIT 120
	`, revID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	pc.Activities = make([]ActivitySnippet, 0)
	for rows.Next() {
		var a ActivitySnippet
		if err := rows.Scan(
			&a.Code,
			&a.Name,
			&a.ForecastStart,
			&a.ForecastFinish,
			&a.TotalFloatDays,
			&a.ProgressPct,
			&a.Status,
			&a.IsCritical,
			&a.IsDrivingPath,
		); err != nil {
			return nil, err
		}
		pc.Activities = append(pc.Activities, a)
	}
	return &pc, rows.Err()
}

func (r *Repository) SearchEvidence(ctx context.Context, projectID, query string, since *time.Time, limit int) ([]EvidenceSnippet, error) {
	var qParam *string
	if query != "" {
		qParam = &query
	}

	rows, err := r.db.Query(ctx, `
		SELECT id, code, category, title, to_char(occurred_at, 'YYYY-MM-DD"T"HH24:MI:SS"Z"'), left(extracted_text, 1500)
		FROM evidence_items
		WHERE project_id = $1
		  AND ($2::timestamptz IS NULL OR occurred_at >= $2)
		  AND ($3::text IS NULL OR search_vector @@ websearch_to_tsquery('english', $3))
		ORDER BY occurred_at DESC
		LIMIT $4
	`, projectID, since, qParam, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := make([]EvidenceSnippet, 0)
	for rows.Next() {
		var e EvidenceSnippet
		if err := rows.Scan(&e.ID, &e.Code, &e.Category, &e.Title, &e.OccurredAt, &e.ExtractedText); err != nil {
			return nil, err
		}
		items = append(items, e)
	}
	return items, rows.Err()
}

func (r *Repository) SaveQAMessagePair(
	ctx context.Context,
	projectID string,
	revisionID *string,
	userID string,
	threadID *string,
	question string,
	answer string,
	chainActivities json.RawMessage,
	citations json.RawMessage,
	latencyMS int,
) (string, string, error) {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return "", "", err
	}
	defer tx.Rollback(ctx)

	var tid string
	if threadID != nil {
		err = tx.QueryRow(ctx, `
			SELECT id FROM analysis_threads WHERE project_id = $1 AND id = $2
		`, projectID, *threadID).Scan(&tid)
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return "", "", nil
			}
			return "", "", err
		}
	} else {
		title := question
		if len(title) > 120 {
			title = title[:120]
		}
		err = tx.QueryRow(ctx, `
			INSERT INTO analysis_threads (project_id, revision_id, user_id, title)
			VALUES ($1, $2, $3, $4)
			RETURNING id
		`, projectID, revisionID, userID, title).Scan(&tid)
		if err != nil {
			return "", "", err
		}
	}

	if _, err := tx.Exec(ctx, `
		INSERT INTO analysis_messages (thread_id, role, content)
		VALUES ($1, 'user', $2)
	`, tid, question); err != nil {
		return "", "", err
	}

	if len(chainActivities) == 0 {
		chainActivities = []byte("[]")
	}
	if len(citations) == 0 {
		citations = []byte("[]")
	}

	var msgID string
	err = tx.QueryRow(ctx, `
		INSERT INTO analysis_messages (thread_id, role, content, chain_activities, citations, latency_ms)
		VALUES ($1, 'assistant', $2, $3::jsonb, $4::jsonb, $5)
		RETURNING id
	`, tid, answer, string(chainActivities), string(citations), latencyMS).Scan(&msgID)
	if err != nil {
		return "", "", err
	}

	if _, err := tx.Exec(ctx, `UPDATE analysis_threads SET updated_at = now() WHERE id = $1`, tid); err != nil {
		return "", "", err
	}

	if err := tx.Commit(ctx); err != nil {
		return "", "", err
	}
	return tid, msgID, nil
}

func (r *Repository) SaveCutoffProposals(ctx context.Context, projectID string, revisionID *string, proposals []GeneratedProposal) (int, int, error) {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return 0, 0, err
	}
	defer tx.Rollback(ctx)

	proposalsCreated := 0
	tracesCreated := 0

	for _, p := range proposals {
		var propID string
		err := tx.QueryRow(ctx, `
			INSERT INTO review_proposals (
				project_id,
				target_revision_id,
				evidence_item_id,
				activity_code,
				activity_title,
				category,
				confidence,
				subtitle,
				proposed_from_label,
				reason_for_variance
			)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
			RETURNING id
		`,
			projectID,
			revisionID,
			p.EvidenceItemID,
			p.ActivityCode,
			p.ActivityTitle,
			p.Category,
			p.Confidence,
			p.Subtitle,
			p.ProposedFromLabel,
			p.ReasonForVariance,
		).Scan(&propID)
		if err != nil {
			return 0, 0, err
		}
		proposalsCreated++

		for idx, f := range p.Fields {
			if _, err := tx.Exec(ctx, `
				INSERT INTO review_proposal_fields (
					proposal_id,
					field_name,
					current_value,
					proposed_value,
					confidence,
					is_changed,
					sort_order
				)
				VALUES ($1, $2, $3, $4, $5, $6, $7)
				ON CONFLICT (proposal_id, field_name) DO NOTHING
			`, propID, f.FieldName, f.CurrentValue, f.ProposedValue, f.Confidence, f.IsChanged, int16(idx)); err != nil {
				return 0, 0, err
			}
		}

		if p.EvidenceItemID != nil && p.QuotedText != "" {
			targetField := p.TargetField
			if targetField == "" {
				targetField = "programme_update"
			}
			if _, err := tx.Exec(ctx, `
				INSERT INTO evidence_traces (
					project_id,
					evidence_item_id,
					activity_code,
					proposal_id,
					quoted_text,
					target_field,
					explanation,
					confidence
				)
				VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
			`, projectID, *p.EvidenceItemID, p.ActivityCode, propID, p.QuotedText, targetField, p.ReasonForVariance, p.Confidence); err != nil {
				return 0, 0, err
			}
			tracesCreated++
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return 0, 0, err
	}
	return proposalsCreated, tracesCreated, nil
}

func (r *Repository) UpdateEvidenceTranscript(ctx context.Context, projectID, evidenceID, transcript string) error {
	excerpt := transcript
	if len(excerpt) > 280 {
		excerpt = excerpt[:280]
	}
	_, err := r.db.Exec(ctx, `
		UPDATE evidence_items
		SET extracted_text = $3,
		    excerpt = COALESCE(NULLIF(excerpt, ''), $4)
		WHERE project_id = $1 AND id = $2
	`, projectID, evidenceID, transcript, excerpt)
	return err
}
