package programme

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"sabree/internal/infrastructure/parser"
	"sabree/pkg/utils"
)

var (
	ErrConflict   = errors.New("record already exists")
	ErrForeignKey = errors.New("referenced record not found")
	ErrCheck      = errors.New("constraint check failed")
)

const revisionColumns = `
	id,
	project_id,
	previous_revision_id,
	source_file_upload_id,
	code,
	revision_number,
	title,
	status,
	is_current,
	to_char(data_date, 'YYYY-MM-DD'),
	to_char(contract_completion_date, 'YYYY-MM-DD'),
	to_char(forecast_completion_date, 'YYYY-MM-DD'),
	variance_vs_prev_days,
	variance_vs_contract_days,
	driving_path_float_days,
	overall_progress_pct,
	milestones_total,
	milestones_completed,
	activities_total,
	activities_moved_count,
	activities_moved_later,
	activities_moved_earlier,
	planner_narrative,
	issued_by,
	issued_at,
	created_at
`

const activityColumns = `
	id,
	revision_id,
	project_id,
	wbs_group_id,
	activity_code,
	name,
	sub_location,
	is_milestone,
	sort_order,
	to_char(planned_start, 'YYYY-MM-DD'),
	to_char(planned_finish, 'YYYY-MM-DD'),
	to_char(actual_start, 'YYYY-MM-DD'),
	to_char(actual_finish, 'YYYY-MM-DD'),
	to_char(forecast_start, 'YYYY-MM-DD'),
	to_char(forecast_finish, 'YYYY-MM-DD'),
	original_duration_days,
	remaining_duration_days,
	total_float_days,
	free_float_days,
	progress_pct,
	status,
	is_critical,
	is_driving_path,
	driving_path_step,
	source_summary,
	suggested_action,
	planner_notes,
	evidence_count
`

type Repository struct {
	db *pgxpool.Pool
}

func NewRepository(db *pgxpool.Pool) *Repository {
	return &Repository{db: db}
}

func (r *Repository) CreateRevision(ctx context.Context, projectID string, req CreateRevisionRequest) (*Revision, error) {
	row := r.db.QueryRow(ctx, `
		INSERT INTO programme_revisions (
			project_id,
			previous_revision_id,
			source_file_upload_id,
			code,
			revision_number,
			title,
			data_date,
			contract_completion_date,
			forecast_completion_date,
			variance_vs_prev_days,
			variance_vs_contract_days,
			driving_path_float_days,
			overall_progress_pct,
			planner_narrative
		)
		VALUES ($1, $2, $3, $4, $5, $6, $7::date, $8::date, $9::date, $10, $11, $12, $13, $14)
		RETURNING `+revisionColumns,
		projectID,
		req.PreviousRevisionID,
		req.SourceFileUploadID,
		req.Code,
		req.RevisionNumber,
		req.Title,
		req.DataDate,
		req.ContractCompletionDate,
		req.ForecastCompletionDate,
		req.VarianceVsPrevDays,
		req.VarianceVsContractDays,
		req.DrivingPathFloatDays,
		req.OverallProgressPct,
		req.PlannerNarrative,
	)

	rev, err := scanRevision(row)
	if err != nil {
		return nil, mapPgError(err)
	}
	return rev, nil
}

func (r *Repository) ListRevisions(ctx context.Context, projectID string, status *string, limit, offset int) ([]Revision, int64, error) {
	var total int64
	err := r.db.QueryRow(ctx, `
		SELECT count(*)
		FROM programme_revisions
		WHERE project_id = $1
		  AND ($2::revision_status IS NULL OR status = $2)
	`, projectID, status).Scan(&total)
	if err != nil {
		return nil, 0, err
	}

	rows, err := r.db.Query(ctx, `
		SELECT `+revisionColumns+`
		FROM programme_revisions
		WHERE project_id = $1
		  AND ($2::revision_status IS NULL OR status = $2)
		ORDER BY revision_number DESC
		LIMIT $3 OFFSET $4
	`, projectID, status, limit, offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	items := make([]Revision, 0)
	for rows.Next() {
		rev, err := scanRevision(rows)
		if err != nil {
			return nil, 0, err
		}
		items = append(items, *rev)
	}
	return items, total, rows.Err()
}

func (r *Repository) FindRevisionByID(ctx context.Context, projectID, revisionID string) (*Revision, error) {
	row := r.db.QueryRow(ctx, `
		SELECT `+revisionColumns+`
		FROM programme_revisions
		WHERE project_id = $1 AND id = $2
	`, projectID, revisionID)

	rev, err := scanRevision(row)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return rev, nil
}

func (r *Repository) FindCurrentRevision(ctx context.Context, projectID string) (*Revision, error) {
	row := r.db.QueryRow(ctx, `
		SELECT `+revisionColumns+`
		FROM programme_revisions
		WHERE project_id = $1 AND is_current = true
		LIMIT 1
	`, projectID)

	rev, err := scanRevision(row)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return rev, nil
}

func (r *Repository) IssueRevision(ctx context.Context, projectID, revisionID, issuedBy string, narrative *string) (*Revision, error) {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)

	var prevRevID *string
	err = tx.QueryRow(ctx, `
		SELECT previous_revision_id
		FROM programme_revisions
		WHERE project_id = $1 AND id = $2
		FOR UPDATE
	`, projectID, revisionID).Scan(&prevRevID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}

	if _, err := tx.Exec(ctx, `
		UPDATE programme_revisions
		SET is_current = false,
		    status = CASE WHEN status = 'issued' THEN 'superseded' ELSE status END
		WHERE project_id = $1 AND is_current = true AND id <> $2
	`, projectID, revisionID); err != nil {
		return nil, err
	}

	if prevRevID != nil {
		if _, err := tx.Exec(ctx, `
			INSERT INTO revision_activity_deltas (
				project_id,
				from_revision_id,
				to_revision_id,
				activity_code,
				activity_name,
				is_milestone,
				is_critical,
				prev_start,
				prev_finish,
				curr_start,
				curr_finish,
				start_variance_days,
				finish_variance_days,
				direction
			)
			SELECT
				$1,
				$2,
				$3,
				curr.activity_code,
				curr.name,
				curr.is_milestone,
				curr.is_critical,
				prev.forecast_start,
				prev.forecast_finish,
				curr.forecast_start,
				curr.forecast_finish,
				COALESCE((curr.forecast_start - prev.forecast_start), 0),
				COALESCE((curr.forecast_finish - prev.forecast_finish), 0),
				CASE
					WHEN prev.forecast_finish IS NULL OR curr.forecast_finish = prev.forecast_finish THEN 'unchanged'::movement_direction
					WHEN curr.forecast_finish > prev.forecast_finish THEN 'later'::movement_direction
					ELSE 'earlier'::movement_direction
				END
			FROM programme_activities curr
			LEFT JOIN programme_activities prev
			  ON prev.revision_id = $2 AND prev.activity_code = curr.activity_code
			WHERE curr.revision_id = $3
			ON CONFLICT (from_revision_id, to_revision_id, activity_code) DO UPDATE
			SET activity_name = EXCLUDED.activity_name,
			    is_milestone = EXCLUDED.is_milestone,
			    is_critical = EXCLUDED.is_critical,
			    prev_start = EXCLUDED.prev_start,
			    prev_finish = EXCLUDED.prev_finish,
			    curr_start = EXCLUDED.curr_start,
			    curr_finish = EXCLUDED.curr_finish,
			    start_variance_days = EXCLUDED.start_variance_days,
			    finish_variance_days = EXCLUDED.finish_variance_days,
			    direction = EXCLUDED.direction
		`, projectID, *prevRevID, revisionID); err != nil {
			return nil, err
		}
	}

	var movedCount, movedLater, movedEarlier int
	if prevRevID != nil {
		if err := tx.QueryRow(ctx, `
			SELECT
				count(*) FILTER (WHERE direction <> 'unchanged'),
				count(*) FILTER (WHERE direction = 'later'),
				count(*) FILTER (WHERE direction = 'earlier')
			FROM revision_activity_deltas
			WHERE from_revision_id = $1 AND to_revision_id = $2
		`, *prevRevID, revisionID).Scan(&movedCount, &movedLater, &movedEarlier); err != nil {
			return nil, err
		}
	}

	row := tx.QueryRow(ctx, `
		UPDATE programme_revisions
		SET status = 'issued',
		    is_current = true,
		    issued_by = $3,
		    issued_at = now(),
		    planner_narrative = COALESCE($4, planner_narrative),
		    activities_moved_count = $5,
		    activities_moved_later = $6,
		    activities_moved_earlier = $7
		WHERE project_id = $1 AND id = $2
		RETURNING `+revisionColumns,
		projectID, revisionID, issuedBy, narrative, movedCount, movedLater, movedEarlier,
	)

	rev, err := scanRevision(row)
	if err != nil {
		return nil, mapPgError(err)
	}

	if _, err := tx.Exec(ctx, `
		UPDATE projects
		SET current_revision_id = $2
		WHERE id = $1
	`, projectID, revisionID); err != nil {
		return nil, err
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}

	return rev, nil
}

func (r *Repository) BulkUpsertWBS(ctx context.Context, projectID, revisionID string, groups []WBSInput) ([]WBSGroup, error) {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)

	result := make([]WBSGroup, 0, len(groups))
	for _, g := range groups {
		var w WBSGroup
		err := tx.QueryRow(ctx, `
			INSERT INTO wbs_groups (revision_id, project_id, parent_id, code, name, sort_order, start_date, finish_date, progress_pct)
			VALUES ($1, $2, $3, $4, $5, $6, $7::date, $8::date, $9)
			ON CONFLICT (revision_id, code) DO UPDATE
			SET parent_id = EXCLUDED.parent_id,
			    name = EXCLUDED.name,
			    sort_order = EXCLUDED.sort_order,
			    start_date = EXCLUDED.start_date,
			    finish_date = EXCLUDED.finish_date,
			    progress_pct = EXCLUDED.progress_pct
			RETURNING
				id,
				revision_id,
				project_id,
				parent_id,
				code,
				name,
				sort_order,
				to_char(start_date, 'YYYY-MM-DD'),
				to_char(finish_date, 'YYYY-MM-DD'),
				progress_pct
		`, revisionID, projectID, g.ParentID, g.Code, g.Name, g.SortOrder, g.StartDate, g.FinishDate, g.ProgressPct).Scan(
			&w.ID,
			&w.RevisionID,
			&w.ProjectID,
			&w.ParentID,
			&w.Code,
			&w.Name,
			&w.SortOrder,
			&w.StartDate,
			&w.FinishDate,
			&w.ProgressPct,
		)
		if err != nil {
			return nil, mapPgError(err)
		}
		result = append(result, w)
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	return result, nil
}

func (r *Repository) BulkUpsertActivities(ctx context.Context, projectID, revisionID string, inputs []ActivityInput) ([]Activity, error) {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)

	result := make([]Activity, 0, len(inputs))
	for _, a := range inputs {
		status := a.Status
		if status == "" {
			status = "planned"
		}
		notes := a.PlannerNotes
		if len(notes) == 0 {
			notes = []byte("[]")
		}

		row := tx.QueryRow(ctx, `
			INSERT INTO programme_activities (
				revision_id,
				project_id,
				wbs_group_id,
				activity_code,
				name,
				sub_location,
				is_milestone,
				sort_order,
				planned_start,
				planned_finish,
				actual_start,
				actual_finish,
				forecast_start,
				forecast_finish,
				original_duration_days,
				remaining_duration_days,
				total_float_days,
				free_float_days,
				progress_pct,
				status,
				is_critical,
				is_driving_path,
				driving_path_step,
				source_summary,
				suggested_action,
				planner_notes
			)
			VALUES (
				$1, $2, $3, $4, $5, $6, $7, $8,
				$9::date, $10::date, $11::date, $12::date, $13::date, $14::date,
				$15, $16, $17, $18, $19, $20, $21, $22, $23, $24, $25, $26::jsonb
			)
			ON CONFLICT (revision_id, activity_code) DO UPDATE
			SET wbs_group_id = EXCLUDED.wbs_group_id,
			    name = EXCLUDED.name,
			    sub_location = EXCLUDED.sub_location,
			    is_milestone = EXCLUDED.is_milestone,
			    sort_order = EXCLUDED.sort_order,
			    planned_start = EXCLUDED.planned_start,
			    planned_finish = EXCLUDED.planned_finish,
			    actual_start = EXCLUDED.actual_start,
			    actual_finish = EXCLUDED.actual_finish,
			    forecast_start = EXCLUDED.forecast_start,
			    forecast_finish = EXCLUDED.forecast_finish,
			    original_duration_days = EXCLUDED.original_duration_days,
			    remaining_duration_days = EXCLUDED.remaining_duration_days,
			    total_float_days = EXCLUDED.total_float_days,
			    free_float_days = EXCLUDED.free_float_days,
			    progress_pct = EXCLUDED.progress_pct,
			    status = EXCLUDED.status,
			    is_critical = EXCLUDED.is_critical,
			    is_driving_path = EXCLUDED.is_driving_path,
			    driving_path_step = EXCLUDED.driving_path_step,
			    source_summary = EXCLUDED.source_summary,
			    suggested_action = EXCLUDED.suggested_action,
			    planner_notes = EXCLUDED.planner_notes
			RETURNING `+activityColumns,
			revisionID,
			projectID,
			a.WBSGroupID,
			a.ActivityCode,
			a.Name,
			a.SubLocation,
			a.IsMilestone,
			a.SortOrder,
			a.PlannedStart,
			a.PlannedFinish,
			a.ActualStart,
			a.ActualFinish,
			a.ForecastStart,
			a.ForecastFinish,
			a.OriginalDurationDays,
			a.RemainingDurationDays,
			a.TotalFloatDays,
			a.FreeFloatDays,
			a.ProgressPct,
			status,
			a.IsCritical,
			a.IsDrivingPath,
			a.DrivingPathStep,
			a.SourceSummary,
			a.SuggestedAction,
			string(notes),
		)

		act, err := scanActivity(row)
		if err != nil {
			return nil, mapPgError(err)
		}
		result = append(result, *act)
	}

	if _, err := tx.Exec(ctx, `
		UPDATE programme_revisions
		SET activities_total = (SELECT count(*) FROM programme_activities WHERE revision_id = $1),
		    milestones_total = (SELECT count(*) FROM programme_activities WHERE revision_id = $1 AND is_milestone = true),
		    milestones_completed = (SELECT count(*) FROM programme_activities WHERE revision_id = $1 AND is_milestone = true AND status = 'completed')
		WHERE id = $1
	`, revisionID); err != nil {
		return nil, err
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	return result, nil
}

func (r *Repository) BulkUpsertRelationships(ctx context.Context, revisionID string, inputs []RelationshipInput) ([]Relationship, error) {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)

	result := make([]Relationship, 0, len(inputs))
	for _, rel := range inputs {
		linkType := rel.LinkType
		if linkType == "" {
			linkType = "FS"
		}

		var out Relationship
		err := tx.QueryRow(ctx, `
			INSERT INTO activity_relationships (
				revision_id,
				predecessor_activity_id,
				successor_activity_id,
				link_type,
				lag_days,
				is_driving
			)
			VALUES ($1, $2, $3, $4, $5, $6)
			ON CONFLICT (revision_id, predecessor_activity_id, successor_activity_id, link_type) DO UPDATE
			SET lag_days = EXCLUDED.lag_days,
			    is_driving = EXCLUDED.is_driving
			RETURNING id, revision_id, predecessor_activity_id, successor_activity_id, link_type, lag_days, is_driving
		`, revisionID, rel.PredecessorActivityID, rel.SuccessorActivityID, linkType, rel.LagDays, rel.IsDriving).Scan(
			&out.ID,
			&out.RevisionID,
			&out.PredecessorActivityID,
			&out.SuccessorActivityID,
			&out.LinkType,
			&out.LagDays,
			&out.IsDriving,
		)
		if err != nil {
			return nil, mapPgError(err)
		}
		result = append(result, out)
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	return result, nil
}

func (r *Repository) ListWBSByRevision(ctx context.Context, revisionID string) ([]WBSGroup, error) {
	rows, err := r.db.Query(ctx, `
		SELECT
			id,
			revision_id,
			project_id,
			parent_id,
			code,
			name,
			sort_order,
			to_char(start_date, 'YYYY-MM-DD'),
			to_char(finish_date, 'YYYY-MM-DD'),
			progress_pct
		FROM wbs_groups
		WHERE revision_id = $1
		ORDER BY sort_order ASC, code ASC
	`, revisionID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := make([]WBSGroup, 0)
	for rows.Next() {
		var w WBSGroup
		if err := rows.Scan(
			&w.ID,
			&w.RevisionID,
			&w.ProjectID,
			&w.ParentID,
			&w.Code,
			&w.Name,
			&w.SortOrder,
			&w.StartDate,
			&w.FinishDate,
			&w.ProgressPct,
		); err != nil {
			return nil, err
		}
		items = append(items, w)
	}
	return items, rows.Err()
}

func (r *Repository) ListActivitiesByRevision(ctx context.Context, revisionID string, filter GanttFilter) ([]Activity, error) {
	var searchPattern *string
	if filter.Search != "" {
		p := "%" + filter.Search + "%"
		searchPattern = &p
	}

	rows, err := r.db.Query(ctx, `
		SELECT `+activityColumns+`
		FROM programme_activities
		WHERE revision_id = $1
		  AND ($2::text IS NULL OR name ILIKE $2 OR activity_code ILIKE $2)
		  AND ($3::activity_status IS NULL OR status = $3)
		  AND ($4::boolean IS NULL OR is_critical = $4)
		  AND ($5::integer IS NULL OR (actual_finish IS NULL AND total_float_days <= $5))
		ORDER BY wbs_group_id NULLS FIRST, sort_order ASC, activity_code ASC
	`, revisionID, searchPattern, filter.Status, filter.Critical, filter.MaxFloat)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := make([]Activity, 0)
	for rows.Next() {
		act, err := scanActivity(rows)
		if err != nil {
			return nil, err
		}
		items = append(items, *act)
	}
	return items, rows.Err()
}

func (r *Repository) ListRelationshipsByRevision(ctx context.Context, revisionID string) ([]Relationship, error) {
	rows, err := r.db.Query(ctx, `
		SELECT id, revision_id, predecessor_activity_id, successor_activity_id, link_type, lag_days, is_driving
		FROM activity_relationships
		WHERE revision_id = $1
	`, revisionID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := make([]Relationship, 0)
	for rows.Next() {
		var rel Relationship
		if err := rows.Scan(
			&rel.ID,
			&rel.RevisionID,
			&rel.PredecessorActivityID,
			&rel.SuccessorActivityID,
			&rel.LinkType,
			&rel.LagDays,
			&rel.IsDriving,
		); err != nil {
			return nil, err
		}
		items = append(items, rel)
	}
	return items, rows.Err()
}

func (r *Repository) ListDrivingPath(ctx context.Context, revisionID string) ([]Activity, error) {
	rows, err := r.db.Query(ctx, `
		SELECT `+activityColumns+`
		FROM programme_activities
		WHERE revision_id = $1 AND is_driving_path = true
		ORDER BY driving_path_step ASC NULLS LAST, sort_order ASC
	`, revisionID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := make([]Activity, 0)
	for rows.Next() {
		act, err := scanActivity(rows)
		if err != nil {
			return nil, err
		}
		items = append(items, *act)
	}
	return items, rows.Err()
}

func (r *Repository) ListMovementDeltas(ctx context.Context, projectID, fromRevID, toRevID string, onlyMoved bool) ([]ActivityDelta, error) {
	rows, err := r.db.Query(ctx, `
		SELECT
			id,
			project_id,
			from_revision_id,
			to_revision_id,
			activity_code,
			activity_name,
			is_milestone,
			is_critical,
			to_char(prev_start, 'YYYY-MM-DD'),
			to_char(prev_finish, 'YYYY-MM-DD'),
			to_char(curr_start, 'YYYY-MM-DD'),
			to_char(curr_finish, 'YYYY-MM-DD'),
			start_variance_days,
			finish_variance_days,
			direction,
			driver_category,
			reason,
			linked_event_id,
			linked_risk_id
		FROM revision_activity_deltas
		WHERE project_id = $1
		  AND from_revision_id = $2
		  AND to_revision_id = $3
		  AND ($4::boolean = false OR direction <> 'unchanged')
		ORDER BY abs(finish_variance_days) DESC, activity_code ASC
	`, projectID, fromRevID, toRevID, onlyMoved)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := make([]ActivityDelta, 0)
	for rows.Next() {
		var d ActivityDelta
		if err := rows.Scan(
			&d.ID,
			&d.ProjectID,
			&d.FromRevisionID,
			&d.ToRevisionID,
			&d.ActivityCode,
			&d.ActivityName,
			&d.IsMilestone,
			&d.IsCritical,
			&d.PrevStart,
			&d.PrevFinish,
			&d.CurrStart,
			&d.CurrFinish,
			&d.StartVarianceDays,
			&d.FinishVarianceDays,
			&d.Direction,
			&d.DriverCategory,
			&d.Reason,
			&d.LinkedEventID,
			&d.LinkedRiskID,
		); err != nil {
			return nil, err
		}
		items = append(items, d)
	}
	return items, rows.Err()
}

func (r *Repository) ListActivityHistory(ctx context.Context, projectID, activityCode string) ([]ActivityHistoryPoint, error) {
	rows, err := r.db.Query(ctx, `
		SELECT
			pr.id,
			pr.code,
			pr.revision_number,
			to_char(pr.data_date, 'YYYY-MM-DD'),
			to_char(pa.planned_finish, 'YYYY-MM-DD'),
			to_char(pa.forecast_finish, 'YYYY-MM-DD'),
			to_char(pa.actual_finish, 'YYYY-MM-DD'),
			pa.total_float_days,
			pa.progress_pct,
			pa.status,
			pa.is_critical,
			pa.is_driving_path
		FROM programme_activities pa
		JOIN programme_revisions pr ON pr.id = pa.revision_id
		WHERE pa.project_id = $1 AND pa.activity_code = $2
		ORDER BY pr.revision_number DESC
	`, projectID, activityCode)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := make([]ActivityHistoryPoint, 0)
	for rows.Next() {
		var p ActivityHistoryPoint
		if err := rows.Scan(
			&p.RevisionID,
			&p.RevisionCode,
			&p.RevisionNumber,
			&p.DataDate,
			&p.PlannedFinish,
			&p.ForecastFinish,
			&p.ActualFinish,
			&p.TotalFloatDays,
			&p.ProgressPct,
			&p.Status,
			&p.IsCritical,
			&p.IsDrivingPath,
		); err != nil {
			return nil, err
		}
		items = append(items, p)
	}
	return items, rows.Err()
}

func (r *Repository) ImportParsedRevision(ctx context.Context, projectID string, meta ImportRevisionMeta, parsed *parser.ParsedProgramme) (*ImportRevisionResponse, error) {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)

	var totalPct float64
	milestonesTotal := 0
	milestonesCompleted := 0
	for _, a := range parsed.Activities {
		totalPct += a.ProgressPct
		if a.IsMilestone {
			milestonesTotal++
			if a.Status == "completed" {
				milestonesCompleted++
			}
		}
	}
	overallPct := 0.0
	if len(parsed.Activities) > 0 {
		overallPct = totalPct / float64(len(parsed.Activities))
	}

	row := tx.QueryRow(ctx, `
		INSERT INTO programme_revisions (
			project_id,
			previous_revision_id,
			code,
			revision_number,
			title,
			data_date,
			contract_completion_date,
			forecast_completion_date,
			overall_progress_pct,
			milestones_total,
			milestones_completed,
			activities_total
		)
		VALUES ($1, $2, $3, $4, $5, $6::date, $7::date, $8::date, $9, $10, $11, $12)
		RETURNING `+revisionColumns,
		projectID,
		meta.PreviousRevisionID,
		meta.Code,
		meta.RevisionNumber,
		meta.Title,
		parsed.DataDate,
		parsed.ContractFinish,
		parsed.ForecastFinish,
		overallPct,
		milestonesTotal,
		milestonesCompleted,
		len(parsed.Activities),
	)

	rev, err := scanRevision(row)
	if err != nil {
		return nil, mapPgError(err)
	}

	wbsIDByCode := make(map[string]string, len(parsed.WBSGroups))
	for _, w := range parsed.WBSGroups {
		var parentID *string
		if w.ParentCode != nil {
			if pid, ok := wbsIDByCode[*w.ParentCode]; ok {
				pCopy := pid
				parentID = &pCopy
			}
		}
		var wbsID string
		err := tx.QueryRow(ctx, `
			INSERT INTO wbs_groups (revision_id, project_id, parent_id, code, name, sort_order, start_date, finish_date, progress_pct)
			VALUES ($1, $2, $3, $4, $5, $6, $7::date, $8::date, $9)
			ON CONFLICT (revision_id, code) DO UPDATE
			SET name = EXCLUDED.name, sort_order = EXCLUDED.sort_order
			RETURNING id
		`, rev.ID, projectID, parentID, w.Code, w.Name, w.SortOrder, w.StartDate, w.FinishDate, w.ProgressPct).Scan(&wbsID)
		if err != nil {
			return nil, mapPgError(err)
		}
		wbsIDByCode[w.Code] = wbsID
	}

	actIDByCode := make(map[string]string, len(parsed.Activities))
	for _, a := range parsed.Activities {
		var wbsID *string
		if a.WBSCode != nil {
			if wid, ok := wbsIDByCode[*a.WBSCode]; ok {
				wCopy := wid
				wbsID = &wCopy
			}
		}
		status := a.Status
		if status == "" {
			status = "planned"
		}
		var actID string
		err := tx.QueryRow(ctx, `
			INSERT INTO programme_activities (
				revision_id,
				project_id,
				wbs_group_id,
				activity_code,
				name,
				is_milestone,
				sort_order,
				planned_start,
				planned_finish,
				actual_start,
				actual_finish,
				forecast_start,
				forecast_finish,
				original_duration_days,
				remaining_duration_days,
				total_float_days,
				free_float_days,
				progress_pct,
				status,
				is_critical
			)
			VALUES (
				$1, $2, $3, $4, $5, $6, $7,
				$8::date, $9::date, $10::date, $11::date, $12::date, $13::date,
				$14, $15, $16, $17, $18, $19, $20
			)
			ON CONFLICT (revision_id, activity_code) DO UPDATE
			SET name = EXCLUDED.name, forecast_finish = EXCLUDED.forecast_finish
			RETURNING id
		`,
			rev.ID,
			projectID,
			wbsID,
			a.ActivityCode,
			a.Name,
			a.IsMilestone,
			a.SortOrder,
			a.PlannedStart,
			a.PlannedFinish,
			a.ActualStart,
			a.ActualFinish,
			a.ForecastStart,
			a.ForecastFinish,
			a.OriginalDurationDays,
			a.RemainingDurationDays,
			a.TotalFloatDays,
			a.FreeFloatDays,
			a.ProgressPct,
			status,
			a.IsCritical,
		).Scan(&actID)
		if err != nil {
			return nil, mapPgError(err)
		}
		actIDByCode[a.ActivityCode] = actID
	}

	relCount := 0
	for _, rel := range parsed.Relationships {
		predID, okP := actIDByCode[rel.PredecessorCode]
		succID, okS := actIDByCode[rel.SuccessorCode]
		if !okP || !okS || predID == succID {
			continue
		}
		linkType := rel.LinkType
		if linkType == "" {
			linkType = "FS"
		}
		if _, err := tx.Exec(ctx, `
			INSERT INTO activity_relationships (revision_id, predecessor_activity_id, successor_activity_id, link_type, lag_days)
			VALUES ($1, $2, $3, $4, $5)
			ON CONFLICT (revision_id, predecessor_activity_id, successor_activity_id, link_type) DO NOTHING
		`, rev.ID, predID, succID, linkType, rel.LagDays); err != nil {
			return nil, mapPgError(err)
		}
		relCount++
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}

	return &ImportRevisionResponse{
		Revision:           rev,
		WBSCount:           len(wbsIDByCode),
		ActivitiesCount:    len(actIDByCode),
		RelationshipsCount: relCount,
	}, nil
}

type rowScanner interface {
	Scan(dest ...any) error
}

func scanRevision(row rowScanner) (*Revision, error) {
	var rev Revision
	err := row.Scan(
		&rev.ID,
		&rev.ProjectID,
		&rev.PreviousRevisionID,
		&rev.SourceFileUploadID,
		&rev.Code,
		&rev.RevisionNumber,
		&rev.Title,
		&rev.Status,
		&rev.IsCurrent,
		&rev.DataDate,
		&rev.ContractCompletionDate,
		&rev.ForecastCompletionDate,
		&rev.VarianceVsPrevDays,
		&rev.VarianceVsContractDays,
		&rev.DrivingPathFloatDays,
		&rev.OverallProgressPct,
		&rev.MilestonesTotal,
		&rev.MilestonesCompleted,
		&rev.ActivitiesTotal,
		&rev.ActivitiesMovedCount,
		&rev.ActivitiesMovedLater,
		&rev.ActivitiesMovedEarlier,
		&rev.PlannerNarrative,
		&rev.IssuedBy,
		&rev.IssuedAt,
		&rev.CreatedAt,
	)
	if err != nil {
		return nil, err
	}
	return &rev, nil
}

func scanActivity(row rowScanner) (*Activity, error) {
	var a Activity
	err := row.Scan(
		&a.ID,
		&a.RevisionID,
		&a.ProjectID,
		&a.WBSGroupID,
		&a.ActivityCode,
		&a.Name,
		&a.SubLocation,
		&a.IsMilestone,
		&a.SortOrder,
		&a.PlannedStart,
		&a.PlannedFinish,
		&a.ActualStart,
		&a.ActualFinish,
		&a.ForecastStart,
		&a.ForecastFinish,
		&a.OriginalDurationDays,
		&a.RemainingDurationDays,
		&a.TotalFloatDays,
		&a.FreeFloatDays,
		&a.ProgressPct,
		&a.Status,
		&a.IsCritical,
		&a.IsDrivingPath,
		&a.DrivingPathStep,
		&a.SourceSummary,
		&a.SuggestedAction,
		&a.PlannerNotes,
		&a.EvidenceCount,
	)
	if err != nil {
		return nil, err
	}
	return &a, nil
}

func mapPgError(err error) error {
	switch {
	case utils.IsUniqueViolation(err):
		return ErrConflict
	case utils.IsForeignKeyViolation(err):
		return ErrForeignKey
	case utils.IsCheckViolation(err):
		return ErrCheck
	default:
		return err
	}
}
