package scenarios

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"sabree/internal/domain/cpm"
	"sabree/pkg/utils"
)

var (
	ErrConflict   = errors.New("record already exists")
	ErrForeignKey = errors.New("referenced record not found")
)

const scenarioColumns = `
	id,
	project_id,
	base_revision_id,
	created_by,
	name,
	input_summary,
	to_char(base_completion_date, 'YYYY-MM-DD'),
	to_char(scenario_completion_date, 'YYYY-MM-DD'),
	completion_variance_days,
	float_absorbed_days,
	activities_affected_count,
	milestones_affected_count,
	result_narrative,
	is_preset,
	is_saved,
	submitted_for_planner_review,
	created_at,
	updated_at
`

type Repository struct {
	db *pgxpool.Pool
}

func NewRepository(db *pgxpool.Pool) *Repository {
	return &Repository{db: db}
}

func (r *Repository) Create(ctx context.Context, projectID, createdBy string, req CreateScenarioRequest) (*ScenarioDetail, error) {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)

	row := tx.QueryRow(ctx, `
		INSERT INTO cpm_scenarios (
			project_id,
			base_revision_id,
			created_by,
			name,
			input_summary,
			base_completion_date,
			scenario_completion_date,
			completion_variance_days,
			float_absorbed_days,
			activities_affected_count,
			milestones_affected_count,
			result_narrative,
			is_preset,
			is_saved,
			submitted_for_planner_review
		)
		VALUES ($1, $2, $3, $4, $5, $6::date, $7::date, $8, $9, $10, $11, $12, $13, $14, $15)
		RETURNING `+scenarioColumns,
		projectID,
		req.BaseRevisionID,
		createdBy,
		req.Name,
		req.InputSummary,
		req.BaseCompletionDate,
		req.ScenarioCompletionDate,
		req.CompletionVarianceDays,
		req.FloatAbsorbedDays,
		req.ActivitiesAffectedCount,
		req.MilestonesAffectedCount,
		req.ResultNarrative,
		req.IsPreset,
		req.IsSaved,
		req.SubmittedForPlannerReview,
	)

	sc, err := scanScenario(row)
	if err != nil {
		return nil, mapPgError(err)
	}

	inputs := make([]ScenarioInput, 0, len(req.Inputs))
	for _, in := range req.Inputs {
		var si ScenarioInput
		err := tx.QueryRow(ctx, `
			INSERT INTO cpm_scenario_inputs (scenario_id, activity_code, duration_delta_days, start_shift_days, note)
			VALUES ($1, $2, $3, $4, $5)
			RETURNING id, scenario_id, activity_code, duration_delta_days, start_shift_days, note
		`, sc.ID, in.ActivityCode, in.DurationDeltaDays, in.StartShiftDays, in.Note).Scan(
			&si.ID,
			&si.ScenarioID,
			&si.ActivityCode,
			&si.DurationDeltaDays,
			&si.StartShiftDays,
			&si.Note,
		)
		if err != nil {
			return nil, mapPgError(err)
		}
		inputs = append(inputs, si)
	}

	results := make([]ScenarioResult, 0, len(req.Results))
	for _, res := range req.Results {
		var sr ScenarioResult
		err := tx.QueryRow(ctx, `
			INSERT INTO cpm_scenario_results (
				scenario_id,
				activity_code,
				activity_name,
				is_milestone,
				impact_status,
				base_start,
				base_finish,
				scenario_start,
				scenario_finish,
				finish_variance_days
			)
			VALUES ($1, $2, $3, $4, $5, $6::date, $7::date, $8::date, $9::date, $10)
			ON CONFLICT (scenario_id, activity_code) DO UPDATE
			SET activity_name = EXCLUDED.activity_name,
			    is_milestone = EXCLUDED.is_milestone,
			    impact_status = EXCLUDED.impact_status,
			    base_start = EXCLUDED.base_start,
			    base_finish = EXCLUDED.base_finish,
			    scenario_start = EXCLUDED.scenario_start,
			    scenario_finish = EXCLUDED.scenario_finish,
			    finish_variance_days = EXCLUDED.finish_variance_days
			RETURNING
				id,
				scenario_id,
				activity_code,
				activity_name,
				is_milestone,
				impact_status,
				to_char(base_start, 'YYYY-MM-DD'),
				to_char(base_finish, 'YYYY-MM-DD'),
				to_char(scenario_start, 'YYYY-MM-DD'),
				to_char(scenario_finish, 'YYYY-MM-DD'),
				finish_variance_days
		`,
			sc.ID,
			res.ActivityCode,
			res.ActivityName,
			res.IsMilestone,
			res.ImpactStatus,
			res.BaseStart,
			res.BaseFinish,
			res.ScenarioStart,
			res.ScenarioFinish,
			res.FinishVarianceDays,
		).Scan(
			&sr.ID,
			&sr.ScenarioID,
			&sr.ActivityCode,
			&sr.ActivityName,
			&sr.IsMilestone,
			&sr.ImpactStatus,
			&sr.BaseStart,
			&sr.BaseFinish,
			&sr.ScenarioStart,
			&sr.ScenarioFinish,
			&sr.FinishVarianceDays,
		)
		if err != nil {
			return nil, mapPgError(err)
		}
		results = append(results, sr)
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}

	return &ScenarioDetail{
		Scenario: sc,
		Inputs:   inputs,
		Results:  results,
	}, nil
}

func (r *Repository) List(ctx context.Context, projectID string, savedOnly bool, limit, offset int) ([]Scenario, int64, error) {
	var total int64
	err := r.db.QueryRow(ctx, `
		SELECT count(*)
		FROM cpm_scenarios
		WHERE project_id = $1
		  AND ($2::boolean = false OR is_saved = true OR is_preset = true)
	`, projectID, savedOnly).Scan(&total)
	if err != nil {
		return nil, 0, err
	}

	rows, err := r.db.Query(ctx, `
		SELECT `+scenarioColumns+`
		FROM cpm_scenarios
		WHERE project_id = $1
		  AND ($2::boolean = false OR is_saved = true OR is_preset = true)
		ORDER BY is_preset DESC, created_at DESC
		LIMIT $3 OFFSET $4
	`, projectID, savedOnly, limit, offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	items := make([]Scenario, 0)
	for rows.Next() {
		sc, err := scanScenario(rows)
		if err != nil {
			return nil, 0, err
		}
		items = append(items, *sc)
	}
	return items, total, rows.Err()
}

func (r *Repository) FindByID(ctx context.Context, projectID, scenarioID string) (*Scenario, error) {
	row := r.db.QueryRow(ctx, `
		SELECT `+scenarioColumns+`
		FROM cpm_scenarios
		WHERE project_id = $1 AND id = $2
	`, projectID, scenarioID)

	sc, err := scanScenario(row)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return sc, nil
}

func (r *Repository) ListInputs(ctx context.Context, scenarioID string) ([]ScenarioInput, error) {
	rows, err := r.db.Query(ctx, `
		SELECT id, scenario_id, activity_code, duration_delta_days, start_shift_days, note
		FROM cpm_scenario_inputs
		WHERE scenario_id = $1
		ORDER BY activity_code ASC
	`, scenarioID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := make([]ScenarioInput, 0)
	for rows.Next() {
		var si ScenarioInput
		if err := rows.Scan(
			&si.ID,
			&si.ScenarioID,
			&si.ActivityCode,
			&si.DurationDeltaDays,
			&si.StartShiftDays,
			&si.Note,
		); err != nil {
			return nil, err
		}
		items = append(items, si)
	}
	return items, rows.Err()
}

func (r *Repository) ListResults(ctx context.Context, scenarioID string, onlyMoved bool) ([]ScenarioResult, error) {
	rows, err := r.db.Query(ctx, `
		SELECT
			id,
			scenario_id,
			activity_code,
			activity_name,
			is_milestone,
			impact_status,
			to_char(base_start, 'YYYY-MM-DD'),
			to_char(base_finish, 'YYYY-MM-DD'),
			to_char(scenario_start, 'YYYY-MM-DD'),
			to_char(scenario_finish, 'YYYY-MM-DD'),
			finish_variance_days
		FROM cpm_scenario_results
		WHERE scenario_id = $1
		  AND ($2::boolean = false OR impact_status <> 'unaffected')
		ORDER BY finish_variance_days DESC, activity_code ASC
	`, scenarioID, onlyMoved)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := make([]ScenarioResult, 0)
	for rows.Next() {
		var sr ScenarioResult
		if err := rows.Scan(
			&sr.ID,
			&sr.ScenarioID,
			&sr.ActivityCode,
			&sr.ActivityName,
			&sr.IsMilestone,
			&sr.ImpactStatus,
			&sr.BaseStart,
			&sr.BaseFinish,
			&sr.ScenarioStart,
			&sr.ScenarioFinish,
			&sr.FinishVarianceDays,
		); err != nil {
			return nil, err
		}
		items = append(items, sr)
	}
	return items, rows.Err()
}

func (r *Repository) Update(ctx context.Context, projectID, scenarioID string, req UpdateScenarioRequest) (*Scenario, error) {
	row := r.db.QueryRow(ctx, `
		UPDATE cpm_scenarios
		SET name = COALESCE($3, name),
		    result_narrative = COALESCE($4, result_narrative),
		    is_preset = COALESCE($5, is_preset),
		    is_saved = COALESCE($6, is_saved),
		    submitted_for_planner_review = COALESCE($7, submitted_for_planner_review)
		WHERE project_id = $1 AND id = $2
		RETURNING `+scenarioColumns,
		projectID,
		scenarioID,
		req.Name,
		req.ResultNarrative,
		req.IsPreset,
		req.IsSaved,
		req.SubmittedForPlannerReview,
	)

	sc, err := scanScenario(row)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return sc, nil
}

func (r *Repository) Delete(ctx context.Context, projectID, scenarioID string) (bool, error) {
	tag, err := r.db.Exec(ctx, `
		DELETE FROM cpm_scenarios
		WHERE project_id = $1 AND id = $2
	`, projectID, scenarioID)
	if err != nil {
		return false, err
	}
	return tag.RowsAffected() > 0, nil
}

func (r *Repository) LoadRevisionGraph(ctx context.Context, projectID string, baseRevisionID *string) (string, []cpm.Node, []cpm.Link, error) {
	var revisionID string
	if baseRevisionID != nil {
		err := r.db.QueryRow(ctx, `
			SELECT id
			FROM programme_revisions
			WHERE project_id = $1 AND id = $2
		`, projectID, *baseRevisionID).Scan(&revisionID)
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return "", nil, nil, nil
			}
			return "", nil, nil, err
		}
	} else {
		err := r.db.QueryRow(ctx, `
			SELECT id
			FROM programme_revisions
			WHERE project_id = $1
			ORDER BY is_current DESC, revision_number DESC
			LIMIT 1
		`, projectID).Scan(&revisionID)
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return "", nil, nil, nil
			}
			return "", nil, nil, err
		}
	}

	actRows, err := r.db.Query(ctx, `
		SELECT id, activity_code, name, is_milestone, forecast_start, forecast_finish, original_duration_days
		FROM programme_activities
		WHERE revision_id = $1
		ORDER BY sort_order ASC, activity_code ASC
	`, revisionID)
	if err != nil {
		return "", nil, nil, err
	}
	defer actRows.Close()

	nodes := make([]cpm.Node, 0)
	for actRows.Next() {
		var n cpm.Node
		var start, finish time.Time
		if err := actRows.Scan(&n.ID, &n.Code, &n.Name, &n.IsMilestone, &start, &finish, &n.DurationDays); err != nil {
			return "", nil, nil, err
		}
		n.BaseStart = start
		n.BaseFinish = finish
		nodes = append(nodes, n)
	}
	if err := actRows.Err(); err != nil {
		return "", nil, nil, err
	}

	relRows, err := r.db.Query(ctx, `
		SELECT predecessor_activity_id, successor_activity_id, link_type, lag_days
		FROM activity_relationships
		WHERE revision_id = $1
	`, revisionID)
	if err != nil {
		return "", nil, nil, err
	}
	defer relRows.Close()

	links := make([]cpm.Link, 0)
	for relRows.Next() {
		var l cpm.Link
		if err := relRows.Scan(&l.PredecessorID, &l.SuccessorID, &l.Type, &l.LagDays); err != nil {
			return "", nil, nil, err
		}
		links = append(links, l)
	}
	if err := relRows.Err(); err != nil {
		return "", nil, nil, err
	}

	return revisionID, nodes, links, nil
}

type rowScanner interface {
	Scan(dest ...any) error
}

func scanScenario(row rowScanner) (*Scenario, error) {
	var s Scenario
	err := row.Scan(
		&s.ID,
		&s.ProjectID,
		&s.BaseRevisionID,
		&s.CreatedBy,
		&s.Name,
		&s.InputSummary,
		&s.BaseCompletionDate,
		&s.ScenarioCompletionDate,
		&s.CompletionVarianceDays,
		&s.FloatAbsorbedDays,
		&s.ActivitiesAffectedCount,
		&s.MilestonesAffectedCount,
		&s.ResultNarrative,
		&s.IsPreset,
		&s.IsSaved,
		&s.SubmittedForPlannerReview,
		&s.CreatedAt,
		&s.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	return &s, nil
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
