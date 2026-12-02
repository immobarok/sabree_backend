package analysis

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"sabree/pkg/utils"
)

var ErrForeignKey = errors.New("referenced record not found")

const plannerRequestColumns = `
	id,
	project_id,
	requested_by,
	assigned_to,
	scenario_id,
	topic,
	message,
	to_char(needed_by_date, 'YYYY-MM-DD'),
	status,
	planner_reply,
	replied_at,
	created_at,
	updated_at
`

type Repository struct {
	db *pgxpool.Pool
}

func NewRepository(db *pgxpool.Pool) *Repository {
	return &Repository{db: db}
}

func (r *Repository) CreateThread(ctx context.Context, projectID, userID string, req CreateThreadRequest) (*ThreadDetail, error) {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)

	var t Thread
	err = tx.QueryRow(ctx, `
		INSERT INTO analysis_threads (project_id, revision_id, user_id, title)
		VALUES ($1, $2, $3, $4)
		RETURNING id, project_id, revision_id, user_id, title, created_at, updated_at
	`, projectID, req.RevisionID, userID, req.Title).Scan(
		&t.ID,
		&t.ProjectID,
		&t.RevisionID,
		&t.UserID,
		&t.Title,
		&t.CreatedAt,
		&t.UpdatedAt,
	)
	if err != nil {
		return nil, mapPgError(err)
	}

	messages := make([]Message, 0, 1)
	if req.InitialMessage != nil && *req.InitialMessage != "" {
		var m Message
		err = tx.QueryRow(ctx, `
			INSERT INTO analysis_messages (thread_id, role, content)
			VALUES ($1, 'user', $2)
			RETURNING id, thread_id, role, content, chain_activities, citations, latency_ms, created_at
		`, t.ID, *req.InitialMessage).Scan(
			&m.ID,
			&m.ThreadID,
			&m.Role,
			&m.Content,
			&m.ChainActivities,
			&m.Citations,
			&m.LatencyMS,
			&m.CreatedAt,
		)
		if err != nil {
			return nil, mapPgError(err)
		}
		messages = append(messages, m)
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}

	return &ThreadDetail{
		Thread:   &t,
		Messages: messages,
	}, nil
}

func (r *Repository) ListThreads(ctx context.Context, projectID string, userID *string, limit, offset int) ([]Thread, int64, error) {
	var total int64
	err := r.db.QueryRow(ctx, `
		SELECT count(*)
		FROM analysis_threads
		WHERE project_id = $1
		  AND ($2::uuid IS NULL OR user_id = $2)
	`, projectID, userID).Scan(&total)
	if err != nil {
		return nil, 0, err
	}

	rows, err := r.db.Query(ctx, `
		SELECT id, project_id, revision_id, user_id, title, created_at, updated_at
		FROM analysis_threads
		WHERE project_id = $1
		  AND ($2::uuid IS NULL OR user_id = $2)
		ORDER BY updated_at DESC
		LIMIT $3 OFFSET $4
	`, projectID, userID, limit, offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	items := make([]Thread, 0)
	for rows.Next() {
		var t Thread
		if err := rows.Scan(
			&t.ID,
			&t.ProjectID,
			&t.RevisionID,
			&t.UserID,
			&t.Title,
			&t.CreatedAt,
			&t.UpdatedAt,
		); err != nil {
			return nil, 0, err
		}
		items = append(items, t)
	}
	return items, total, rows.Err()
}

func (r *Repository) FindThreadByID(ctx context.Context, projectID, threadID string) (*Thread, error) {
	var t Thread
	err := r.db.QueryRow(ctx, `
		SELECT id, project_id, revision_id, user_id, title, created_at, updated_at
		FROM analysis_threads
		WHERE project_id = $1 AND id = $2
	`, projectID, threadID).Scan(
		&t.ID,
		&t.ProjectID,
		&t.RevisionID,
		&t.UserID,
		&t.Title,
		&t.CreatedAt,
		&t.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return &t, nil
}

func (r *Repository) ListMessages(ctx context.Context, threadID string) ([]Message, error) {
	rows, err := r.db.Query(ctx, `
		SELECT id, thread_id, role, content, chain_activities, citations, latency_ms, created_at
		FROM analysis_messages
		WHERE thread_id = $1
		ORDER BY created_at ASC
	`, threadID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := make([]Message, 0)
	for rows.Next() {
		var m Message
		if err := rows.Scan(
			&m.ID,
			&m.ThreadID,
			&m.Role,
			&m.Content,
			&m.ChainActivities,
			&m.Citations,
			&m.LatencyMS,
			&m.CreatedAt,
		); err != nil {
			return nil, err
		}
		items = append(items, m)
	}
	return items, rows.Err()
}

func (r *Repository) AddMessage(ctx context.Context, threadID string, req CreateMessageRequest) (*Message, error) {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)

	chain := req.ChainActivities
	if len(chain) == 0 {
		chain = []byte("[]")
	}
	citations := req.Citations
	if len(citations) == 0 {
		citations = []byte("[]")
	}

	var m Message
	err = tx.QueryRow(ctx, `
		INSERT INTO analysis_messages (thread_id, role, content, chain_activities, citations, latency_ms)
		VALUES ($1, $2, $3, $4::jsonb, $5::jsonb, $6)
		RETURNING id, thread_id, role, content, chain_activities, citations, latency_ms, created_at
	`, threadID, req.Role, req.Content, string(chain), string(citations), req.LatencyMS).Scan(
		&m.ID,
		&m.ThreadID,
		&m.Role,
		&m.Content,
		&m.ChainActivities,
		&m.Citations,
		&m.LatencyMS,
		&m.CreatedAt,
	)
	if err != nil {
		return nil, mapPgError(err)
	}

	if _, err := tx.Exec(ctx, `UPDATE analysis_threads SET updated_at = now() WHERE id = $1`, threadID); err != nil {
		return nil, err
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	return &m, nil
}

func (r *Repository) DeleteThread(ctx context.Context, projectID, threadID string) (bool, error) {
	tag, err := r.db.Exec(ctx, `
		DELETE FROM analysis_threads
		WHERE project_id = $1 AND id = $2
	`, projectID, threadID)
	if err != nil {
		return false, err
	}
	return tag.RowsAffected() > 0, nil
}

func (r *Repository) CreatePlannerRequest(ctx context.Context, projectID, requestedBy string, req CreatePlannerRequestDTO) (*PlannerRequest, error) {
	row := r.db.QueryRow(ctx, `
		INSERT INTO planner_requests (project_id, requested_by, scenario_id, topic, message, needed_by_date)
		VALUES ($1, $2, $3, $4, $5, $6::date)
		RETURNING `+plannerRequestColumns,
		projectID, requestedBy, req.ScenarioID, req.Topic, req.Message, req.NeededByDate,
	)

	pr, err := scanPlannerRequest(row)
	if err != nil {
		return nil, mapPgError(err)
	}
	return pr, nil
}

func (r *Repository) ListPlannerRequests(ctx context.Context, projectID string, status *string, limit, offset int) ([]PlannerRequest, int64, error) {
	var total int64
	err := r.db.QueryRow(ctx, `
		SELECT count(*)
		FROM planner_requests
		WHERE project_id = $1
		  AND ($2::text IS NULL OR status = $2)
	`, projectID, status).Scan(&total)
	if err != nil {
		return nil, 0, err
	}

	rows, err := r.db.Query(ctx, `
		SELECT `+plannerRequestColumns+`
		FROM planner_requests
		WHERE project_id = $1
		  AND ($2::text IS NULL OR status = $2)
		ORDER BY needed_by_date ASC NULLS LAST, created_at DESC
		LIMIT $3 OFFSET $4
	`, projectID, status, limit, offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	items := make([]PlannerRequest, 0)
	for rows.Next() {
		pr, err := scanPlannerRequest(rows)
		if err != nil {
			return nil, 0, err
		}
		items = append(items, *pr)
	}
	return items, total, rows.Err()
}

func (r *Repository) FindPlannerRequestByID(ctx context.Context, projectID, requestID string) (*PlannerRequest, error) {
	row := r.db.QueryRow(ctx, `
		SELECT `+plannerRequestColumns+`
		FROM planner_requests
		WHERE project_id = $1 AND id = $2
	`, projectID, requestID)

	pr, err := scanPlannerRequest(row)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return pr, nil
}

func (r *Repository) UpdatePlannerRequest(ctx context.Context, projectID, requestID string, req UpdatePlannerRequestDTO) (*PlannerRequest, error) {
	row := r.db.QueryRow(ctx, `
		UPDATE planner_requests
		SET assigned_to = COALESCE($3, assigned_to),
		    status = CASE
		      WHEN $4::text IS NOT NULL THEN $4
		      WHEN $5::text IS NOT NULL THEN 'replied'
		      ELSE status
		    END,
		    planner_reply = COALESCE($5, planner_reply),
		    replied_at = CASE
		      WHEN $5::text IS NOT NULL THEN now()
		      ELSE replied_at
		    END,
		    needed_by_date = COALESCE($6::date, needed_by_date)
		WHERE project_id = $1 AND id = $2
		RETURNING `+plannerRequestColumns,
		projectID, requestID, req.AssignedTo, req.Status, req.PlannerReply, req.NeededByDate,
	)

	pr, err := scanPlannerRequest(row)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, mapPgError(err)
	}
	return pr, nil
}

func (r *Repository) DeletePlannerRequest(ctx context.Context, projectID, requestID string) (bool, error) {
	tag, err := r.db.Exec(ctx, `
		DELETE FROM planner_requests
		WHERE project_id = $1 AND id = $2
	`, projectID, requestID)
	if err != nil {
		return false, err
	}
	return tag.RowsAffected() > 0, nil
}

type rowScanner interface {
	Scan(dest ...any) error
}

func scanPlannerRequest(row rowScanner) (*PlannerRequest, error) {
	var pr PlannerRequest
	err := row.Scan(
		&pr.ID,
		&pr.ProjectID,
		&pr.RequestedBy,
		&pr.AssignedTo,
		&pr.ScenarioID,
		&pr.Topic,
		&pr.Message,
		&pr.NeededByDate,
		&pr.Status,
		&pr.PlannerReply,
		&pr.RepliedAt,
		&pr.CreatedAt,
		&pr.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	return &pr, nil
}

func mapPgError(err error) error {
	if utils.IsForeignKeyViolation(err) {
		return ErrForeignKey
	}
	return err
}
