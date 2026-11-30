package events

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"sabree/pkg/utils"
)

var (
	ErrConflict   = errors.New("record already exists")
	ErrForeignKey = errors.New("referenced record not found")
)

const eventColumns = `
	id,
	project_id,
	code,
	title,
	category,
	status,
	planner_assessment_status,
	primary_activity_code,
	days_affected,
	description,
	planner_assessment_detail,
	to_char(started_on, 'YYYY-MM-DD'),
	to_char(closed_on, 'YYYY-MM-DD'),
	created_by,
	created_at,
	updated_at
`

type Repository struct {
	db *pgxpool.Pool
}

func NewRepository(db *pgxpool.Pool) *Repository {
	return &Repository{db: db}
}

func (r *Repository) Create(ctx context.Context, projectID, createdBy string, req CreateRequest) (*Event, error) {
	row := r.db.QueryRow(ctx, `
		INSERT INTO project_events (
			project_id,
			code,
			title,
			category,
			status,
			planner_assessment_status,
			primary_activity_code,
			days_affected,
			description,
			planner_assessment_detail,
			started_on,
			closed_on,
			created_by
		)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11::date, $12::date, $13)
		RETURNING `+eventColumns,
		projectID,
		req.Code,
		req.Title,
		req.Category,
		req.Status,
		req.PlannerAssessmentStatus,
		req.PrimaryActivityCode,
		req.DaysAffected,
		req.Description,
		req.PlannerAssessmentDetail,
		req.StartedOn,
		req.ClosedOn,
		createdBy,
	)

	ev, err := scanEvent(row)
	if err != nil {
		return nil, mapPgError(err)
	}
	return ev, nil
}

func (r *Repository) List(ctx context.Context, projectID string, filter ListFilter, limit, offset int) ([]Event, int64, error) {
	var total int64
	err := r.db.QueryRow(ctx, `
		SELECT count(*)
		FROM project_events
		WHERE project_id = $1
		  AND ($2::event_status IS NULL OR status = $2)
		  AND ($3::event_category IS NULL OR category = $3)
	`, projectID, filter.Status, filter.Category).Scan(&total)
	if err != nil {
		return nil, 0, err
	}

	rows, err := r.db.Query(ctx, `
		SELECT `+eventColumns+`
		FROM project_events
		WHERE project_id = $1
		  AND ($2::event_status IS NULL OR status = $2)
		  AND ($3::event_category IS NULL OR category = $3)
		ORDER BY started_on DESC, created_at DESC
		LIMIT $4 OFFSET $5
	`, projectID, filter.Status, filter.Category, limit, offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	items := make([]Event, 0)
	for rows.Next() {
		ev, err := scanEvent(rows)
		if err != nil {
			return nil, 0, err
		}
		items = append(items, *ev)
	}
	return items, total, rows.Err()
}

func (r *Repository) FindByID(ctx context.Context, projectID, eventID string) (*Event, error) {
	row := r.db.QueryRow(ctx, `
		SELECT `+eventColumns+`
		FROM project_events
		WHERE project_id = $1 AND id = $2
	`, projectID, eventID)

	ev, err := scanEvent(row)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return ev, nil
}

func (r *Repository) Update(ctx context.Context, projectID, eventID string, req UpdateRequest) (*Event, error) {
	row := r.db.QueryRow(ctx, `
		UPDATE project_events
		SET title = COALESCE($3, title),
		    category = COALESCE($4, category),
		    status = COALESCE($5, status),
		    planner_assessment_status = COALESCE($6, planner_assessment_status),
		    primary_activity_code = COALESCE($7, primary_activity_code),
		    days_affected = COALESCE($8, days_affected),
		    description = COALESCE($9, description),
		    planner_assessment_detail = COALESCE($10, planner_assessment_detail),
		    started_on = COALESCE($11::date, started_on),
		    closed_on = COALESCE($12::date, closed_on)
		WHERE project_id = $1 AND id = $2
		RETURNING `+eventColumns,
		projectID,
		eventID,
		req.Title,
		req.Category,
		req.Status,
		req.PlannerAssessmentStatus,
		req.PrimaryActivityCode,
		req.DaysAffected,
		req.Description,
		req.PlannerAssessmentDetail,
		req.StartedOn,
		req.ClosedOn,
	)

	ev, err := scanEvent(row)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, mapPgError(err)
	}
	return ev, nil
}

func (r *Repository) Delete(ctx context.Context, projectID, eventID string) (bool, error) {
	tag, err := r.db.Exec(ctx, `
		DELETE FROM project_events
		WHERE project_id = $1 AND id = $2
	`, projectID, eventID)
	if err != nil {
		return false, err
	}
	return tag.RowsAffected() > 0, nil
}

func (r *Repository) AddChronology(ctx context.Context, eventID string, evidenceItemID *string, occurredAt time.Time, sourceLabel, excerpt string) (*ChronologyEntry, error) {
	var c ChronologyEntry
	err := r.db.QueryRow(ctx, `
		INSERT INTO event_chronology (event_id, evidence_item_id, occurred_at, source_label, excerpt)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING id, event_id, evidence_item_id, occurred_at, source_label, excerpt, created_at
	`, eventID, evidenceItemID, occurredAt, sourceLabel, excerpt).Scan(
		&c.ID,
		&c.EventID,
		&c.EvidenceItemID,
		&c.OccurredAt,
		&c.SourceLabel,
		&c.Excerpt,
		&c.CreatedAt,
	)
	if err != nil {
		return nil, mapPgError(err)
	}
	return &c, nil
}

func (r *Repository) ListChronology(ctx context.Context, eventID string) ([]ChronologyEntry, error) {
	rows, err := r.db.Query(ctx, `
		SELECT id, event_id, evidence_item_id, occurred_at, source_label, excerpt, created_at
		FROM event_chronology
		WHERE event_id = $1
		ORDER BY occurred_at ASC, created_at ASC
	`, eventID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := make([]ChronologyEntry, 0)
	for rows.Next() {
		var c ChronologyEntry
		if err := rows.Scan(
			&c.ID,
			&c.EventID,
			&c.EvidenceItemID,
			&c.OccurredAt,
			&c.SourceLabel,
			&c.Excerpt,
			&c.CreatedAt,
		); err != nil {
			return nil, err
		}
		items = append(items, c)
	}
	return items, rows.Err()
}

func (r *Repository) UpsertActivityLink(ctx context.Context, eventID, projectID, activityCode string, impactNote *string) (*ActivityLink, error) {
	var l ActivityLink
	err := r.db.QueryRow(ctx, `
		INSERT INTO event_activity_links (event_id, project_id, activity_code, impact_note)
		VALUES ($1, $2, $3, $4)
		ON CONFLICT (event_id, activity_code) DO UPDATE
		SET impact_note = EXCLUDED.impact_note
		RETURNING event_id, project_id, activity_code, impact_note
	`, eventID, projectID, activityCode, impactNote).Scan(
		&l.EventID,
		&l.ProjectID,
		&l.ActivityCode,
		&l.ImpactNote,
	)
	if err != nil {
		return nil, mapPgError(err)
	}
	return &l, nil
}

func (r *Repository) ListActivityLinks(ctx context.Context, eventID string) ([]ActivityLink, error) {
	rows, err := r.db.Query(ctx, `
		SELECT event_id, project_id, activity_code, impact_note
		FROM event_activity_links
		WHERE event_id = $1
		ORDER BY activity_code ASC
	`, eventID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := make([]ActivityLink, 0)
	for rows.Next() {
		var l ActivityLink
		if err := rows.Scan(&l.EventID, &l.ProjectID, &l.ActivityCode, &l.ImpactNote); err != nil {
			return nil, err
		}
		items = append(items, l)
	}
	return items, rows.Err()
}

func (r *Repository) DeleteActivityLink(ctx context.Context, eventID, activityCode string) (bool, error) {
	tag, err := r.db.Exec(ctx, `
		DELETE FROM event_activity_links
		WHERE event_id = $1 AND activity_code = $2
	`, eventID, activityCode)
	if err != nil {
		return false, err
	}
	return tag.RowsAffected() > 0, nil
}

type rowScanner interface {
	Scan(dest ...any) error
}

func scanEvent(row rowScanner) (*Event, error) {
	var e Event
	err := row.Scan(
		&e.ID,
		&e.ProjectID,
		&e.Code,
		&e.Title,
		&e.Category,
		&e.Status,
		&e.PlannerAssessmentStatus,
		&e.PrimaryActivityCode,
		&e.DaysAffected,
		&e.Description,
		&e.PlannerAssessmentDetail,
		&e.StartedOn,
		&e.ClosedOn,
		&e.CreatedBy,
		&e.CreatedAt,
		&e.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	return &e, nil
}

func mapPgError(err error) error {
	switch {
	case utils.IsUniqueViolation(err):
		return ErrConflict
	case utils.IsForeignKeyViolation(err):
		return ErrForeignKey
	default:
		return err
	}
}
