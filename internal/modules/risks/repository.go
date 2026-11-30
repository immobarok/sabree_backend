package risks

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"sabree/pkg/utils"
)

var (
	ErrConflict   = errors.New("record already exists")
	ErrForeignKey = errors.New("referenced record not found")
)

const riskColumns = `
	id,
	project_id,
	code,
	kind,
	title,
	severity,
	status,
	primary_activity_code,
	owner_role,
	owner_user_id,
	float_context,
	time_impact_days,
	description,
	assessment,
	planner_status,
	to_char(raised_on, 'YYYY-MM-DD'),
	to_char(closed_on, 'YYYY-MM-DD'),
	created_at,
	updated_at
`

type Repository struct {
	db *pgxpool.Pool
}

func NewRepository(db *pgxpool.Pool) *Repository {
	return &Repository{db: db}
}

func (r *Repository) Create(ctx context.Context, projectID, createdBy string, req CreateRequest) (*Risk, error) {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)

	row := tx.QueryRow(ctx, `
		INSERT INTO risks_and_opportunities (
			project_id,
			code,
			kind,
			title,
			severity,
			status,
			primary_activity_code,
			owner_role,
			owner_user_id,
			float_context,
			time_impact_days,
			description,
			assessment,
			planner_status,
			raised_on,
			closed_on
		)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15::date, $16::date)
		RETURNING `+riskColumns,
		projectID,
		req.Code,
		req.Kind,
		req.Title,
		req.Severity,
		req.Status,
		req.PrimaryActivityCode,
		req.OwnerRole,
		req.OwnerUserID,
		req.FloatContext,
		req.TimeImpactDays,
		req.Description,
		req.Assessment,
		req.PlannerStatus,
		req.RaisedOn,
		req.ClosedOn,
	)

	risk, err := scanRisk(row)
	if err != nil {
		return nil, mapPgError(err)
	}

	if _, err := tx.Exec(ctx, `
		INSERT INTO risk_history (risk_id, recorded_on, description, is_initial, created_by)
		VALUES ($1, $2::date, $3, true, $4)
	`, risk.ID, req.RaisedOn, req.Assessment, createdBy); err != nil {
		return nil, err
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	return risk, nil
}

func (r *Repository) List(ctx context.Context, projectID string, filter ListFilter, limit, offset int) ([]Risk, int64, error) {
	var total int64
	err := r.db.QueryRow(ctx, `
		SELECT count(*)
		FROM risks_and_opportunities
		WHERE project_id = $1
		  AND ($2::risk_or_opportunity IS NULL OR kind = $2)
		  AND ($3::severity_level IS NULL OR severity = $3)
		  AND ($4::risk_status IS NULL OR status = $4)
		  AND ($5::boolean = false OR status <> 'closed')
	`, projectID, filter.Kind, filter.Severity, filter.Status, filter.ActiveOnly).Scan(&total)
	if err != nil {
		return nil, 0, err
	}

	rows, err := r.db.Query(ctx, `
		SELECT `+riskColumns+`
		FROM risks_and_opportunities
		WHERE project_id = $1
		  AND ($2::risk_or_opportunity IS NULL OR kind = $2)
		  AND ($3::severity_level IS NULL OR severity = $3)
		  AND ($4::risk_status IS NULL OR status = $4)
		  AND ($5::boolean = false OR status <> 'closed')
		ORDER BY severity ASC, raised_on DESC, created_at DESC
		LIMIT $6 OFFSET $7
	`, projectID, filter.Kind, filter.Severity, filter.Status, filter.ActiveOnly, limit, offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	items := make([]Risk, 0)
	for rows.Next() {
		item, err := scanRisk(rows)
		if err != nil {
			return nil, 0, err
		}
		items = append(items, *item)
	}
	return items, total, rows.Err()
}

func (r *Repository) FindByID(ctx context.Context, projectID, riskID string) (*Risk, error) {
	row := r.db.QueryRow(ctx, `
		SELECT `+riskColumns+`
		FROM risks_and_opportunities
		WHERE project_id = $1 AND id = $2
	`, projectID, riskID)

	item, err := scanRisk(row)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return item, nil
}

func (r *Repository) Update(ctx context.Context, projectID, riskID string, req UpdateRequest) (*Risk, error) {
	row := r.db.QueryRow(ctx, `
		UPDATE risks_and_opportunities
		SET kind = COALESCE($3, kind),
		    title = COALESCE($4, title),
		    severity = COALESCE($5, severity),
		    status = COALESCE($6, status),
		    primary_activity_code = COALESCE($7, primary_activity_code),
		    owner_role = COALESCE($8, owner_role),
		    owner_user_id = COALESCE($9, owner_user_id),
		    float_context = COALESCE($10, float_context),
		    time_impact_days = COALESCE($11, time_impact_days),
		    description = COALESCE($12, description),
		    assessment = COALESCE($13, assessment),
		    planner_status = COALESCE($14, planner_status),
		    raised_on = COALESCE($15::date, raised_on),
		    closed_on = COALESCE($16::date, closed_on)
		WHERE project_id = $1 AND id = $2
		RETURNING `+riskColumns,
		projectID,
		riskID,
		req.Kind,
		req.Title,
		req.Severity,
		req.Status,
		req.PrimaryActivityCode,
		req.OwnerRole,
		req.OwnerUserID,
		req.FloatContext,
		req.TimeImpactDays,
		req.Description,
		req.Assessment,
		req.PlannerStatus,
		req.RaisedOn,
		req.ClosedOn,
	)

	item, err := scanRisk(row)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, mapPgError(err)
	}
	return item, nil
}

func (r *Repository) Delete(ctx context.Context, projectID, riskID string) (bool, error) {
	tag, err := r.db.Exec(ctx, `
		DELETE FROM risks_and_opportunities
		WHERE project_id = $1 AND id = $2
	`, projectID, riskID)
	if err != nil {
		return false, err
	}
	return tag.RowsAffected() > 0, nil
}

func (r *Repository) UpsertImpact(ctx context.Context, riskID string, req UpsertImpactRequest) (*ActivityImpact, error) {
	var imp ActivityImpact
	err := r.db.QueryRow(ctx, `
		INSERT INTO risk_activity_impacts (
			risk_id,
			activity_code,
			activity_name,
			current_finish_date,
			if_delayed_date,
			variance_days
		)
		VALUES ($1, $2, $3, $4::date, $5::date, $6)
		ON CONFLICT (risk_id, activity_code) DO UPDATE
		SET activity_name = EXCLUDED.activity_name,
		    current_finish_date = EXCLUDED.current_finish_date,
		    if_delayed_date = EXCLUDED.if_delayed_date,
		    variance_days = EXCLUDED.variance_days
		RETURNING
			id,
			risk_id,
			activity_code,
			activity_name,
			to_char(current_finish_date, 'YYYY-MM-DD'),
			to_char(if_delayed_date, 'YYYY-MM-DD'),
			variance_days
	`, riskID, req.ActivityCode, req.ActivityName, req.CurrentFinishDate, req.IfDelayedDate, req.VarianceDays).Scan(
		&imp.ID,
		&imp.RiskID,
		&imp.ActivityCode,
		&imp.ActivityName,
		&imp.CurrentFinishDate,
		&imp.IfDelayedDate,
		&imp.VarianceDays,
	)
	if err != nil {
		return nil, mapPgError(err)
	}
	return &imp, nil
}

func (r *Repository) ListImpacts(ctx context.Context, riskID string) ([]ActivityImpact, error) {
	rows, err := r.db.Query(ctx, `
		SELECT
			id,
			risk_id,
			activity_code,
			activity_name,
			to_char(current_finish_date, 'YYYY-MM-DD'),
			to_char(if_delayed_date, 'YYYY-MM-DD'),
			variance_days
		FROM risk_activity_impacts
		WHERE risk_id = $1
		ORDER BY abs(variance_days) DESC, activity_code ASC
	`, riskID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := make([]ActivityImpact, 0)
	for rows.Next() {
		var imp ActivityImpact
		if err := rows.Scan(
			&imp.ID,
			&imp.RiskID,
			&imp.ActivityCode,
			&imp.ActivityName,
			&imp.CurrentFinishDate,
			&imp.IfDelayedDate,
			&imp.VarianceDays,
		); err != nil {
			return nil, err
		}
		items = append(items, imp)
	}
	return items, rows.Err()
}

func (r *Repository) DeleteImpact(ctx context.Context, riskID, activityCode string) (bool, error) {
	tag, err := r.db.Exec(ctx, `
		DELETE FROM risk_activity_impacts
		WHERE risk_id = $1 AND activity_code = $2
	`, riskID, activityCode)
	if err != nil {
		return false, err
	}
	return tag.RowsAffected() > 0, nil
}

func (r *Repository) AddHistory(ctx context.Context, riskID, createdBy string, req AddHistoryRequest) (*HistoryEntry, error) {
	var h HistoryEntry
	err := r.db.QueryRow(ctx, `
		INSERT INTO risk_history (risk_id, recorded_on, description, is_initial, created_by)
		VALUES ($1, $2::date, $3, $4, $5)
		RETURNING id, risk_id, to_char(recorded_on, 'YYYY-MM-DD'), description, is_initial, created_by, created_at
	`, riskID, req.RecordedOn, req.Description, req.IsInitial, createdBy).Scan(
		&h.ID,
		&h.RiskID,
		&h.RecordedOn,
		&h.Description,
		&h.IsInitial,
		&h.CreatedBy,
		&h.CreatedAt,
	)
	if err != nil {
		return nil, mapPgError(err)
	}
	return &h, nil
}

func (r *Repository) ListHistory(ctx context.Context, riskID string) ([]HistoryEntry, error) {
	rows, err := r.db.Query(ctx, `
		SELECT id, risk_id, to_char(recorded_on, 'YYYY-MM-DD'), description, is_initial, created_by, created_at
		FROM risk_history
		WHERE risk_id = $1
		ORDER BY recorded_on DESC, created_at DESC
	`, riskID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := make([]HistoryEntry, 0)
	for rows.Next() {
		var h HistoryEntry
		if err := rows.Scan(
			&h.ID,
			&h.RiskID,
			&h.RecordedOn,
			&h.Description,
			&h.IsInitial,
			&h.CreatedBy,
			&h.CreatedAt,
		); err != nil {
			return nil, err
		}
		items = append(items, h)
	}
	return items, rows.Err()
}

type rowScanner interface {
	Scan(dest ...any) error
}

func scanRisk(row rowScanner) (*Risk, error) {
	var r Risk
	err := row.Scan(
		&r.ID,
		&r.ProjectID,
		&r.Code,
		&r.Kind,
		&r.Title,
		&r.Severity,
		&r.Status,
		&r.PrimaryActivityCode,
		&r.OwnerRole,
		&r.OwnerUserID,
		&r.FloatContext,
		&r.TimeImpactDays,
		&r.Description,
		&r.Assessment,
		&r.PlannerStatus,
		&r.RaisedOn,
		&r.ClosedOn,
		&r.CreatedAt,
		&r.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	return &r, nil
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
