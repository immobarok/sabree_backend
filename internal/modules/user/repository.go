package user

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

const userColumns = `
	id,
	email,
	full_name,
	job_title,
	phone,
	avatar_url,
	is_sabre_staff,
	last_sign_in_at,
	created_at,
	updated_at
`

type Repository struct {
	db *pgxpool.Pool
}

func NewRepository(db *pgxpool.Pool) *Repository {
	return &Repository{db: db}
}

func (r *Repository) FindByID(ctx context.Context, id string) (*Profile, error) {
	row := r.db.QueryRow(ctx, `
		SELECT `+userColumns+`
		FROM users
		WHERE id = $1
	`, id)

	p, err := scanProfile(row)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return p, nil
}

func (r *Repository) UpdateProfile(ctx context.Context, id string, req UpdateProfileRequest) (*Profile, error) {
	row := r.db.QueryRow(ctx, `
		UPDATE users
		SET full_name = COALESCE($2, full_name),
		    job_title = COALESCE($3, job_title),
		    phone = COALESCE($4, phone),
		    avatar_url = COALESCE($5, avatar_url)
		WHERE id = $1
		RETURNING `+userColumns,
		id, req.FullName, req.JobTitle, req.Phone, req.AvatarURL,
	)

	p, err := scanProfile(row)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return p, nil
}

func (r *Repository) GetPasswordHash(ctx context.Context, id string) (*string, error) {
	var hash *string
	err := r.db.QueryRow(ctx, `SELECT password_hash FROM users WHERE id = $1`, id).Scan(&hash)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return hash, nil
}

func (r *Repository) UpdatePasswordHash(ctx context.Context, id, hash string) error {
	_, err := r.db.Exec(ctx, `
		UPDATE users
		SET password_hash = $2, updated_at = now()
		WHERE id = $1
	`, id, hash)
	return err
}

func (r *Repository) List(ctx context.Context, search *string, limit, offset int) ([]Profile, int64, error) {
	var pattern *string
	if search != nil {
		s := "%" + *search + "%"
		pattern = &s
	}

	var total int64
	err := r.db.QueryRow(ctx, `
		SELECT count(*)
		FROM users
		WHERE ($1::text IS NULL OR full_name ILIKE $1 OR email::text ILIKE $1)
	`, pattern).Scan(&total)
	if err != nil {
		return nil, 0, err
	}

	rows, err := r.db.Query(ctx, `
		SELECT `+userColumns+`
		FROM users
		WHERE ($1::text IS NULL OR full_name ILIKE $1 OR email::text ILIKE $1)
		ORDER BY created_at DESC
		LIMIT $2 OFFSET $3
	`, pattern, limit, offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	items := make([]Profile, 0)
	for rows.Next() {
		p, err := scanProfile(rows)
		if err != nil {
			return nil, 0, err
		}
		items = append(items, *p)
	}
	return items, total, rows.Err()
}

type rowScanner interface {
	Scan(dest ...any) error
}

func scanProfile(row rowScanner) (*Profile, error) {
	var p Profile
	err := row.Scan(
		&p.ID,
		&p.Email,
		&p.FullName,
		&p.JobTitle,
		&p.Phone,
		&p.AvatarURL,
		&p.IsSabreStaff,
		&p.LastSignInAt,
		&p.CreatedAt,
		&p.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	return &p, nil
}
