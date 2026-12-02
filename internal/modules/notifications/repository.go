package notifications

import (
	"context"
	"net/netip"

	"github.com/jackc/pgx/v5/pgxpool"
)

type Repository struct {
	db *pgxpool.Pool
}

func NewRepository(db *pgxpool.Pool) *Repository {
	return &Repository{db: db}
}

func (r *Repository) Create(ctx context.Context, in CreateNotificationInput) (*Notification, error) {
	var n Notification
	err := r.db.QueryRow(ctx, `
		INSERT INTO notifications (user_id, project_id, kind, title, description, target_href)
		VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING id, user_id, project_id, kind, title, description, target_href, read_at, created_at
	`, in.UserID, in.ProjectID, in.Kind, in.Title, in.Description, in.TargetHref).Scan(
		&n.ID,
		&n.UserID,
		&n.ProjectID,
		&n.Kind,
		&n.Title,
		&n.Description,
		&n.TargetHref,
		&n.ReadAt,
		&n.CreatedAt,
	)
	if err != nil {
		return nil, err
	}
	return &n, nil
}

func (r *Repository) ListByUser(ctx context.Context, userID string, unreadOnly bool, limit, offset int) ([]Notification, int64, error) {
	var total int64
	err := r.db.QueryRow(ctx, `
		SELECT count(*)
		FROM notifications
		WHERE user_id = $1
		  AND ($2::boolean = false OR read_at IS NULL)
	`, userID, unreadOnly).Scan(&total)
	if err != nil {
		return nil, 0, err
	}

	rows, err := r.db.Query(ctx, `
		SELECT id, user_id, project_id, kind, title, description, target_href, read_at, created_at
		FROM notifications
		WHERE user_id = $1
		  AND ($2::boolean = false OR read_at IS NULL)
		ORDER BY created_at DESC
		LIMIT $3 OFFSET $4
	`, userID, unreadOnly, limit, offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	items := make([]Notification, 0)
	for rows.Next() {
		var n Notification
		if err := rows.Scan(
			&n.ID,
			&n.UserID,
			&n.ProjectID,
			&n.Kind,
			&n.Title,
			&n.Description,
			&n.TargetHref,
			&n.ReadAt,
			&n.CreatedAt,
		); err != nil {
			return nil, 0, err
		}
		items = append(items, n)
	}
	return items, total, rows.Err()
}

func (r *Repository) UnreadCount(ctx context.Context, userID string) (int64, error) {
	var count int64
	err := r.db.QueryRow(ctx, `
		SELECT count(*)
		FROM notifications
		WHERE user_id = $1 AND read_at IS NULL
	`, userID).Scan(&count)
	return count, err
}

func (r *Repository) MarkRead(ctx context.Context, userID, notificationID string) (bool, error) {
	tag, err := r.db.Exec(ctx, `
		UPDATE notifications
		SET read_at = COALESCE(read_at, now())
		WHERE id = $1 AND user_id = $2
	`, notificationID, userID)
	if err != nil {
		return false, err
	}
	return tag.RowsAffected() > 0, nil
}

func (r *Repository) MarkAllRead(ctx context.Context, userID string) (int64, error) {
	tag, err := r.db.Exec(ctx, `
		UPDATE notifications
		SET read_at = now()
		WHERE user_id = $1 AND read_at IS NULL
	`, userID)
	if err != nil {
		return 0, err
	}
	return tag.RowsAffected(), nil
}

func (r *Repository) RecordAudit(ctx context.Context, in RecordAuditInput) error {
	meta := in.Metadata
	if len(meta) == 0 {
		meta = []byte("{}")
	}

	var ipAddr *netip.Addr
	if parsed, err := netip.ParseAddr(in.IPAddress); err == nil {
		ipAddr = &parsed
	}

	_, err := r.db.Exec(ctx, `
		INSERT INTO audit_logs (
			organization_id,
			project_id,
			actor_user_id,
			action,
			entity_type,
			entity_id,
			metadata,
			ip_address
		)
		VALUES ($1, $2, $3, $4, $5, $6, $7::jsonb, $8)
	`, in.OrganizationID, in.ProjectID, in.ActorUserID, in.Action, in.EntityType, in.EntityID, string(meta), ipAddr)
	return err
}

func (r *Repository) ListAuditLogs(ctx context.Context, projectID string, filter AuditFilter, limit, offset int) ([]AuditLog, int64, error) {
	var total int64
	err := r.db.QueryRow(ctx, `
		SELECT count(*)
		FROM audit_logs
		WHERE project_id = $1
		  AND ($2::text IS NULL OR action = $2)
		  AND ($3::text IS NULL OR entity_type = $3)
	`, projectID, filter.Action, filter.EntityType).Scan(&total)
	if err != nil {
		return nil, 0, err
	}

	rows, err := r.db.Query(ctx, `
		SELECT
			id,
			organization_id,
			project_id,
			actor_user_id,
			action,
			entity_type,
			entity_id,
			metadata,
			host(ip_address),
			created_at
		FROM audit_logs
		WHERE project_id = $1
		  AND ($2::text IS NULL OR action = $2)
		  AND ($3::text IS NULL OR entity_type = $3)
		ORDER BY created_at DESC
		LIMIT $4 OFFSET $5
	`, projectID, filter.Action, filter.EntityType, limit, offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	items := make([]AuditLog, 0)
	for rows.Next() {
		var a AuditLog
		if err := rows.Scan(
			&a.ID,
			&a.OrganizationID,
			&a.ProjectID,
			&a.ActorUserID,
			&a.Action,
			&a.EntityType,
			&a.EntityID,
			&a.Metadata,
			&a.IPAddress,
			&a.CreatedAt,
		); err != nil {
			return nil, 0, err
		}
		items = append(items, a)
	}
	return items, total, rows.Err()
}
