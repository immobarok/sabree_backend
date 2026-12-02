package leads

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

const leadColumns = `
	id,
	name,
	work_email,
	company,
	phone,
	need_most,
	notes,
	utm_metadata,
	status,
	created_at
`

type Repository struct {
	db *pgxpool.Pool
}

func NewRepository(db *pgxpool.Pool) *Repository {
	return &Repository{db: db}
}

func (r *Repository) Create(ctx context.Context, req CreateLeadRequest) (*Lead, error) {
	utm := req.UTMMetadata
	if len(utm) == 0 {
		utm = []byte("{}")
	}

	var l Lead
	err := r.db.QueryRow(ctx, `
		INSERT INTO consultation_leads (name, work_email, company, phone, need_most, notes, utm_metadata)
		VALUES ($1, $2, $3, $4, $5, $6, $7::jsonb)
		RETURNING `+leadColumns,
		req.Name, req.WorkEmail, req.Company, req.Phone, req.NeedMost, req.Notes, string(utm),
	).Scan(
		&l.ID,
		&l.Name,
		&l.WorkEmail,
		&l.Company,
		&l.Phone,
		&l.NeedMost,
		&l.Notes,
		&l.UTMMetadata,
		&l.Status,
		&l.CreatedAt,
	)
	if err != nil {
		return nil, err
	}
	return &l, nil
}

func (r *Repository) List(ctx context.Context, status *string, limit, offset int) ([]Lead, int64, error) {
	var total int64
	err := r.db.QueryRow(ctx, `
		SELECT count(*)
		FROM consultation_leads
		WHERE ($1::text IS NULL OR status = $1)
	`, status).Scan(&total)
	if err != nil {
		return nil, 0, err
	}

	rows, err := r.db.Query(ctx, `
		SELECT `+leadColumns+`
		FROM consultation_leads
		WHERE ($1::text IS NULL OR status = $1)
		ORDER BY created_at DESC
		LIMIT $2 OFFSET $3
	`, status, limit, offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	items := make([]Lead, 0)
	for rows.Next() {
		var l Lead
		if err := rows.Scan(
			&l.ID,
			&l.Name,
			&l.WorkEmail,
			&l.Company,
			&l.Phone,
			&l.NeedMost,
			&l.Notes,
			&l.UTMMetadata,
			&l.Status,
			&l.CreatedAt,
		); err != nil {
			return nil, 0, err
		}
		items = append(items, l)
	}
	return items, total, rows.Err()
}

func (r *Repository) Update(ctx context.Context, id string, req UpdateLeadRequest) (*Lead, error) {
	var l Lead
	err := r.db.QueryRow(ctx, `
		UPDATE consultation_leads
		SET status = COALESCE($2, status),
		    notes = COALESCE($3, notes)
		WHERE id = $1
		RETURNING `+leadColumns,
		id, req.Status, req.Notes,
	).Scan(
		&l.ID,
		&l.Name,
		&l.WorkEmail,
		&l.Company,
		&l.Phone,
		&l.NeedMost,
		&l.Notes,
		&l.UTMMetadata,
		&l.Status,
		&l.CreatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return &l, nil
}
