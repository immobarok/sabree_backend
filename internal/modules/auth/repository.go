package auth

import (
	"context"
	"errors"
	"net/netip"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Repository struct {
	db *pgxpool.Pool
}

func NewRepository(db *pgxpool.Pool) *Repository {
	return &Repository{db: db}
}

func (r *Repository) FindUserByEmail(ctx context.Context, email string) (*User, error) {
	var u User
	err := r.db.QueryRow(ctx, `
		SELECT id, email, password_hash, full_name, job_title, avatar_url, is_sabre_staff, last_sign_in_at
		FROM users
		WHERE email = $1
	`, email).Scan(
		&u.ID,
		&u.Email,
		&u.PasswordHash,
		&u.FullName,
		&u.JobTitle,
		&u.AvatarURL,
		&u.IsSabreStaff,
		&u.LastSignInAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return &u, nil
}

func (r *Repository) CreateSession(ctx context.Context, userID string, tokenHash []byte, ip *netip.Addr, userAgent string, expiresAt time.Time) error {
	_, err := r.db.Exec(ctx, `
		INSERT INTO sessions (user_id, token_hash, ip_address, user_agent, expires_at)
		VALUES ($1, $2, $3, $4, $5)
	`, userID, tokenHash, ip, userAgent, expiresAt)
	return err
}

func (r *Repository) UpdateLastSignIn(ctx context.Context, userID string) error {
	_, err := r.db.Exec(ctx, `
		UPDATE users SET last_sign_in_at = now() WHERE id = $1
	`, userID)
	return err
}

func (r *Repository) FindActiveUserByTokenHash(ctx context.Context, tokenHash []byte) (*User, error) {
	var u User
	err := r.db.QueryRow(ctx, `
		SELECT u.id, u.email, u.password_hash, u.full_name, u.job_title, u.avatar_url, u.is_sabre_staff, u.last_sign_in_at
		FROM sessions s
		JOIN users u ON u.id = s.user_id
		WHERE s.token_hash = $1
		  AND s.revoked_at IS NULL
		  AND s.expires_at > now()
	`, tokenHash).Scan(
		&u.ID,
		&u.Email,
		&u.PasswordHash,
		&u.FullName,
		&u.JobTitle,
		&u.AvatarURL,
		&u.IsSabreStaff,
		&u.LastSignInAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return &u, nil
}

func (r *Repository) RevokeSession(ctx context.Context, tokenHash []byte) error {
	_, err := r.db.Exec(ctx, `
		UPDATE sessions
		SET revoked_at = now()
		WHERE token_hash = $1 AND revoked_at IS NULL
	`, tokenHash)
	return err
}

func (r *Repository) CreateInvite(
	ctx context.Context,
	req InviteRequest,
	invitedBy string,
	tokenHash []byte,
	expiresAt time.Time,
) (string, error) {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return "", err
	}
	defer tx.Rollback(ctx)

	var userID string
	err = tx.QueryRow(ctx, `
		INSERT INTO users (email, full_name, job_title)
		VALUES ($1, $2, $3)
		ON CONFLICT (email) DO UPDATE
		SET full_name = EXCLUDED.full_name,
		    job_title = COALESCE(EXCLUDED.job_title, users.job_title),
		    updated_at = now()
		RETURNING id
	`, req.Email, req.FullName, req.JobTitle).Scan(&userID)
	if err != nil {
		return "", err
	}

	if req.OrganizationID != nil {
		_, err = tx.Exec(ctx, `
			INSERT INTO organization_members (organization_id, user_id)
			VALUES ($1, $2)
			ON CONFLICT (organization_id, user_id) DO NOTHING
		`, *req.OrganizationID, userID)
		if err != nil {
			return "", err
		}
	}

	if req.ProjectID != nil {
		accessRole := req.AccessRole
		if accessRole == "" {
			accessRole = "read_only"
		}
		_, err = tx.Exec(ctx, `
			INSERT INTO project_members (project_id, user_id, project_role, access_role, status, invited_by, invited_at)
			VALUES ($1, $2, $3, $4, 'invited', $5, now())
			ON CONFLICT (project_id, user_id) DO UPDATE
			SET project_role = COALESCE(EXCLUDED.project_role, project_members.project_role),
			    access_role = EXCLUDED.access_role,
			    invited_by = EXCLUDED.invited_by,
			    invited_at = now()
		`, *req.ProjectID, userID, req.ProjectRole, accessRole, invitedBy)
		if err != nil {
			return "", err
		}
	}

	_, err = tx.Exec(ctx, `
		INSERT INTO password_reset_tokens (user_id, token_hash, expires_at)
		VALUES ($1, $2, $3)
	`, userID, tokenHash, expiresAt)
	if err != nil {
		return "", err
	}

	if err := tx.Commit(ctx); err != nil {
		return "", err
	}

	return userID, nil
}

func (r *Repository) AcceptInvite(ctx context.Context, tokenHash []byte, passwordHash string) (bool, error) {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return false, err
	}
	defer tx.Rollback(ctx)

	var tokenID, userID string
	err = tx.QueryRow(ctx, `
		SELECT id, user_id
		FROM password_reset_tokens
		WHERE token_hash = $1
		  AND used_at IS NULL
		  AND expires_at > now()
		FOR UPDATE
	`, tokenHash).Scan(&tokenID, &userID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return false, nil
		}
		return false, err
	}

	if _, err := tx.Exec(ctx, `
		UPDATE users
		SET password_hash = $1, updated_at = now()
		WHERE id = $2
	`, passwordHash, userID); err != nil {
		return false, err
	}

	if _, err := tx.Exec(ctx, `
		UPDATE password_reset_tokens
		SET used_at = now()
		WHERE id = $1
	`, tokenID); err != nil {
		return false, err
	}

	if _, err := tx.Exec(ctx, `
		UPDATE project_members
		SET status = 'active', accepted_at = now()
		WHERE user_id = $1 AND status = 'invited'
	`, userID); err != nil {
		return false, err
	}

	if err := tx.Commit(ctx); err != nil {
		return false, err
	}

	return true, nil
}

func (r *Repository) CreatePasswordResetToken(ctx context.Context, userID string, tokenHash []byte, expiresAt time.Time) error {
	_, err := r.db.Exec(ctx, `
		INSERT INTO password_reset_tokens (user_id, token_hash, expires_at)
		VALUES ($1, $2, $3)
	`, userID, tokenHash, expiresAt)
	return err
}

func (r *Repository) ResetPassword(ctx context.Context, tokenHash []byte, passwordHash string) (bool, error) {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return false, err
	}
	defer tx.Rollback(ctx)

	var tokenID, userID string
	err = tx.QueryRow(ctx, `
		SELECT id, user_id
		FROM password_reset_tokens
		WHERE token_hash = $1
		  AND used_at IS NULL
		  AND expires_at > now()
		FOR UPDATE
	`, tokenHash).Scan(&tokenID, &userID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return false, nil
		}
		return false, err
	}

	if _, err := tx.Exec(ctx, `
		UPDATE users
		SET password_hash = $1, updated_at = now()
		WHERE id = $2
	`, passwordHash, userID); err != nil {
		return false, err
	}

	if _, err := tx.Exec(ctx, `
		UPDATE password_reset_tokens
		SET used_at = now()
		WHERE id = $1
	`, tokenID); err != nil {
		return false, err
	}

	if _, err := tx.Exec(ctx, `
		UPDATE sessions
		SET revoked_at = now()
		WHERE user_id = $1 AND revoked_at IS NULL
	`, userID); err != nil {
		return false, err
	}

	if _, err := tx.Exec(ctx, `
		UPDATE project_members
		SET status = 'active', accepted_at = now()
		WHERE user_id = $1 AND status = 'invited'
	`, userID); err != nil {
		return false, err
	}

	if err := tx.Commit(ctx); err != nil {
		return false, err
	}
	return true, nil
}
