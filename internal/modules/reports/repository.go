package reports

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

const reportColumns = `
	id,
	project_id,
	revision_id,
	file_upload_id,
	code,
	title,
	report_type,
	format,
	period_label,
	to_char(period_start, 'YYYY-MM-DD'),
	to_char(period_end, 'YYYY-MM-DD'),
	what_changed,
	missing_information,
	summary_snapshot,
	issued_by,
	issued_at,
	created_at
`

type Repository struct {
	db *pgxpool.Pool
}

func NewRepository(db *pgxpool.Pool) *Repository {
	return &Repository{db: db}
}

func (r *Repository) Create(ctx context.Context, projectID, issuedBy string, req CreateReportRequest, issuedAt time.Time) (*ReportDetail, error) {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)

	snapshot := req.SummarySnapshot
	if len(snapshot) == 0 {
		snapshot = []byte("{}")
	}

	row := tx.QueryRow(ctx, `
		INSERT INTO project_reports (
			project_id,
			revision_id,
			file_upload_id,
			code,
			title,
			report_type,
			format,
			period_label,
			period_start,
			period_end,
			what_changed,
			missing_information,
			summary_snapshot,
			issued_by,
			issued_at
		)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9::date, $10::date, $11, $12, $13::jsonb, $14, $15)
		RETURNING `+reportColumns,
		projectID,
		req.RevisionID,
		req.FileUploadID,
		req.Code,
		req.Title,
		req.ReportType,
		req.Format,
		req.PeriodLabel,
		req.PeriodStart,
		req.PeriodEnd,
		req.WhatChanged,
		req.MissingInformation,
		string(snapshot),
		issuedBy,
		issuedAt,
	)

	rep, err := scanReport(row)
	if err != nil {
		return nil, mapPgError(err)
	}

	lookahead := make([]LookaheadRow, 0, len(req.LookaheadRows))
	for _, lr := range req.LookaheadRows {
		var out LookaheadRow
		err := tx.QueryRow(ctx, `
			INSERT INTO report_lookahead_rows (report_id, activity_code, activity_name, start_date, finish_date, sort_order)
			VALUES ($1, $2, $3, $4::date, $5::date, $6)
			RETURNING id, report_id, activity_code, activity_name, to_char(start_date, 'YYYY-MM-DD'), to_char(finish_date, 'YYYY-MM-DD'), sort_order
		`, rep.ID, lr.ActivityCode, lr.ActivityName, lr.StartDate, lr.FinishDate, lr.SortOrder).Scan(
			&out.ID,
			&out.ReportID,
			&out.ActivityCode,
			&out.ActivityName,
			&out.StartDate,
			&out.FinishDate,
			&out.SortOrder,
		)
		if err != nil {
			return nil, mapPgError(err)
		}
		lookahead = append(lookahead, out)
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}

	return &ReportDetail{
		Report:        rep,
		LookaheadRows: lookahead,
	}, nil
}

func (r *Repository) List(ctx context.Context, projectID string, filter ListFilter, limit, offset int) ([]Report, int64, error) {
	var total int64
	err := r.db.QueryRow(ctx, `
		SELECT count(*)
		FROM project_reports
		WHERE project_id = $1
		  AND ($2::report_type IS NULL OR report_type = $2)
		  AND ($3::report_format IS NULL OR format = $3)
		  AND ($4::uuid IS NULL OR revision_id = $4)
	`, projectID, filter.ReportType, filter.Format, filter.RevisionID).Scan(&total)
	if err != nil {
		return nil, 0, err
	}

	rows, err := r.db.Query(ctx, `
		SELECT `+reportColumns+`
		FROM project_reports
		WHERE project_id = $1
		  AND ($2::report_type IS NULL OR report_type = $2)
		  AND ($3::report_format IS NULL OR format = $3)
		  AND ($4::uuid IS NULL OR revision_id = $4)
		ORDER BY issued_at DESC, created_at DESC
		LIMIT $5 OFFSET $6
	`, projectID, filter.ReportType, filter.Format, filter.RevisionID, limit, offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	items := make([]Report, 0)
	for rows.Next() {
		rep, err := scanReport(rows)
		if err != nil {
			return nil, 0, err
		}
		items = append(items, *rep)
	}
	return items, total, rows.Err()
}

func (r *Repository) FindByID(ctx context.Context, projectID, reportID string) (*Report, error) {
	row := r.db.QueryRow(ctx, `
		SELECT `+reportColumns+`
		FROM project_reports
		WHERE project_id = $1 AND id = $2
	`, projectID, reportID)

	rep, err := scanReport(row)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return rep, nil
}

func (r *Repository) ListLookaheadRows(ctx context.Context, reportID string) ([]LookaheadRow, error) {
	rows, err := r.db.Query(ctx, `
		SELECT id, report_id, activity_code, activity_name, to_char(start_date, 'YYYY-MM-DD'), to_char(finish_date, 'YYYY-MM-DD'), sort_order
		FROM report_lookahead_rows
		WHERE report_id = $1
		ORDER BY sort_order ASC, start_date ASC
	`, reportID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := make([]LookaheadRow, 0)
	for rows.Next() {
		var lr LookaheadRow
		if err := rows.Scan(
			&lr.ID,
			&lr.ReportID,
			&lr.ActivityCode,
			&lr.ActivityName,
			&lr.StartDate,
			&lr.FinishDate,
			&lr.SortOrder,
		); err != nil {
			return nil, err
		}
		items = append(items, lr)
	}
	return items, rows.Err()
}

func (r *Repository) Update(ctx context.Context, projectID, reportID string, req UpdateReportRequest) (*ReportDetail, error) {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)

	var snapshotParam *string
	if len(req.SummarySnapshot) > 0 {
		s := string(req.SummarySnapshot)
		snapshotParam = &s
	}

	row := tx.QueryRow(ctx, `
		UPDATE project_reports
		SET file_upload_id = COALESCE($3, file_upload_id),
		    title = COALESCE($4, title),
		    period_label = COALESCE($5, period_label),
		    period_start = COALESCE($6::date, period_start),
		    period_end = COALESCE($7::date, period_end),
		    what_changed = COALESCE($8, what_changed),
		    missing_information = COALESCE($9, missing_information),
		    summary_snapshot = COALESCE($10::jsonb, summary_snapshot)
		WHERE project_id = $1 AND id = $2
		RETURNING `+reportColumns,
		projectID,
		reportID,
		req.FileUploadID,
		req.Title,
		req.PeriodLabel,
		req.PeriodStart,
		req.PeriodEnd,
		req.WhatChanged,
		req.MissingInformation,
		snapshotParam,
	)

	rep, err := scanReport(row)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, mapPgError(err)
	}

	var lookahead []LookaheadRow
	if req.LookaheadRows != nil {
		if _, err := tx.Exec(ctx, `DELETE FROM report_lookahead_rows WHERE report_id = $1`, reportID); err != nil {
			return nil, err
		}
		lookahead = make([]LookaheadRow, 0, len(req.LookaheadRows))
		for _, lr := range req.LookaheadRows {
			var out LookaheadRow
			err := tx.QueryRow(ctx, `
				INSERT INTO report_lookahead_rows (report_id, activity_code, activity_name, start_date, finish_date, sort_order)
				VALUES ($1, $2, $3, $4::date, $5::date, $6)
				RETURNING id, report_id, activity_code, activity_name, to_char(start_date, 'YYYY-MM-DD'), to_char(finish_date, 'YYYY-MM-DD'), sort_order
			`, reportID, lr.ActivityCode, lr.ActivityName, lr.StartDate, lr.FinishDate, lr.SortOrder).Scan(
				&out.ID,
				&out.ReportID,
				&out.ActivityCode,
				&out.ActivityName,
				&out.StartDate,
				&out.FinishDate,
				&out.SortOrder,
			)
			if err != nil {
				return nil, mapPgError(err)
			}
			lookahead = append(lookahead, out)
		}
	} else {
		rows, err := tx.Query(ctx, `
			SELECT id, report_id, activity_code, activity_name, to_char(start_date, 'YYYY-MM-DD'), to_char(finish_date, 'YYYY-MM-DD'), sort_order
			FROM report_lookahead_rows
			WHERE report_id = $1
			ORDER BY sort_order ASC, start_date ASC
		`, reportID)
		if err != nil {
			return nil, err
		}
		lookahead = make([]LookaheadRow, 0)
		for rows.Next() {
			var lr LookaheadRow
			if err := rows.Scan(
				&lr.ID,
				&lr.ReportID,
				&lr.ActivityCode,
				&lr.ActivityName,
				&lr.StartDate,
				&lr.FinishDate,
				&lr.SortOrder,
			); err != nil {
				rows.Close()
				return nil, err
			}
			lookahead = append(lookahead, lr)
		}
		rows.Close()
		if err := rows.Err(); err != nil {
			return nil, err
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}

	return &ReportDetail{
		Report:        rep,
		LookaheadRows: lookahead,
	}, nil
}

func (r *Repository) Delete(ctx context.Context, projectID, reportID string) (bool, error) {
	tag, err := r.db.Exec(ctx, `
		DELETE FROM project_reports
		WHERE project_id = $1 AND id = $2
	`, projectID, reportID)
	if err != nil {
		return false, err
	}
	return tag.RowsAffected() > 0, nil
}

type rowScanner interface {
	Scan(dest ...any) error
}

func scanReport(row rowScanner) (*Report, error) {
	var r Report
	err := row.Scan(
		&r.ID,
		&r.ProjectID,
		&r.RevisionID,
		&r.FileUploadID,
		&r.Code,
		&r.Title,
		&r.ReportType,
		&r.Format,
		&r.PeriodLabel,
		&r.PeriodStart,
		&r.PeriodEnd,
		&r.WhatChanged,
		&r.MissingInformation,
		&r.SummarySnapshot,
		&r.IssuedBy,
		&r.IssuedAt,
		&r.CreatedAt,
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
