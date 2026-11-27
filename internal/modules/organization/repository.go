package organization

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

var ErrSlugConflict = errors.New("slug already exists")

type Repository struct {
	db *pgxpool.Pool
}

func NewRepository(db *pgxpool.Pool) *Repository {
	return &Repository{db: db}
}

func (r *Repository) Create(ctx context.Context, name, slug, kind string, packageTier, billingEmail *string) (*Organization, error) {
	var o Organization
	err := r.db.QueryRow(ctx, `
		INSERT INTO organizations (name, slug, kind, package_tier, billing_email)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING id, name, slug, kind, package_tier, billing_email, created_at, updated_at
	`, name, slug, kind, packageTier, billingEmail).Scan(
		&o.ID,
		&o.Name,
		&o.Slug,
		&o.Kind,
		&o.PackageTier,
		&o.BillingEmail,
		&o.CreatedAt,
		&o.UpdatedAt,
	)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return nil, ErrSlugConflict
		}
		return nil, err
	}
	return &o, nil
}

func (r *Repository) ListAll(ctx context.Context, limit, offset int) ([]Organization, int64, error) {
	var total int64
	if err := r.db.QueryRow(ctx, `SELECT count(*) FROM organizations`).Scan(&total); err != nil {
		return nil, 0, err
	}

	rows, err := r.db.Query(ctx, `
		SELECT id, name, slug, kind, package_tier, billing_email, created_at, updated_at
		FROM organizations
		ORDER BY created_at DESC
		LIMIT $1 OFFSET $2
	`, limit, offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	orgs, err := scanOrganizations(rows)
	if err != nil {
		return nil, 0, err
	}
	return orgs, total, nil
}

func (r *Repository) ListByUser(ctx context.Context, userID string, limit, offset int) ([]Organization, int64, error) {
	var total int64
	if err := r.db.QueryRow(ctx, `
		SELECT count(*)
		FROM organizations o
		JOIN organization_members om ON om.organization_id = o.id
		WHERE om.user_id = $1
	`, userID).Scan(&total); err != nil {
		return nil, 0, err
	}

	rows, err := r.db.Query(ctx, `
		SELECT o.id, o.name, o.slug, o.kind, o.package_tier, o.billing_email, o.created_at, o.updated_at
		FROM organizations o
		JOIN organization_members om ON om.organization_id = o.id
		WHERE om.user_id = $1
		ORDER BY o.created_at DESC
		LIMIT $2 OFFSET $3
	`, userID, limit, offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	orgs, err := scanOrganizations(rows)
	if err != nil {
		return nil, 0, err
	}
	return orgs, total, nil
}

func (r *Repository) FindByID(ctx context.Context, id string) (*Organization, error) {
	var o Organization
	err := r.db.QueryRow(ctx, `
		SELECT id, name, slug, kind, package_tier, billing_email, created_at, updated_at
		FROM organizations
		WHERE id = $1
	`, id).Scan(
		&o.ID,
		&o.Name,
		&o.Slug,
		&o.Kind,
		&o.PackageTier,
		&o.BillingEmail,
		&o.CreatedAt,
		&o.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return &o, nil
}

func (r *Repository) Update(ctx context.Context, id string, req UpdateRequest) (*Organization, error) {
	var o Organization
	err := r.db.QueryRow(ctx, `
		UPDATE organizations
		SET name = COALESCE($2, name),
		    package_tier = COALESCE($3, package_tier),
		    billing_email = COALESCE($4, billing_email)
		WHERE id = $1
		RETURNING id, name, slug, kind, package_tier, billing_email, created_at, updated_at
	`, id, req.Name, req.PackageTier, req.BillingEmail).Scan(
		&o.ID,
		&o.Name,
		&o.Slug,
		&o.Kind,
		&o.PackageTier,
		&o.BillingEmail,
		&o.CreatedAt,
		&o.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return &o, nil
}

func (r *Repository) Delete(ctx context.Context, id string) (bool, error) {
	tag, err := r.db.Exec(ctx, `DELETE FROM organizations WHERE id = $1`, id)
	if err != nil {
		return false, err
	}
	return tag.RowsAffected() > 0, nil
}

func (r *Repository) GetMembership(ctx context.Context, orgID, userID string) (isMember bool, isOwner bool, err error) {
	err = r.db.QueryRow(ctx, `
		SELECT is_org_owner
		FROM organization_members
		WHERE organization_id = $1 AND user_id = $2
	`, orgID, userID).Scan(&isOwner)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return false, false, nil
		}
		return false, false, err
	}
	return true, isOwner, nil
}

func (r *Repository) ListMembers(ctx context.Context, orgID string) ([]Member, error) {
	rows, err := r.db.Query(ctx, `
		SELECT u.id, u.email, u.full_name, u.job_title, u.is_sabre_staff, om.is_org_owner, om.joined_at
		FROM organization_members om
		JOIN users u ON u.id = om.user_id
		WHERE om.organization_id = $1
		ORDER BY om.joined_at ASC
	`, orgID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	members := make([]Member, 0)
	for rows.Next() {
		var m Member
		if err := rows.Scan(
			&m.UserID,
			&m.Email,
			&m.FullName,
			&m.JobTitle,
			&m.IsSabreStaff,
			&m.IsOrgOwner,
			&m.JoinedAt,
		); err != nil {
			return nil, err
		}
		members = append(members, m)
	}
	return members, rows.Err()
}

func scanOrganizations(rows pgx.Rows) ([]Organization, error) {
	orgs := make([]Organization, 0)
	for rows.Next() {
		var o Organization
		if err := rows.Scan(
			&o.ID,
			&o.Name,
			&o.Slug,
			&o.Kind,
			&o.PackageTier,
			&o.BillingEmail,
			&o.CreatedAt,
			&o.UpdatedAt,
		); err != nil {
			return nil, err
		}
		orgs = append(orgs, o)
	}
	return orgs, rows.Err()
}
