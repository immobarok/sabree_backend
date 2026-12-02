package inbound

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type ProjectTarget struct {
	ProjectID      string
	OrganizationID string
}

type AttachmentRecord struct {
	Filename   string
	MimeType   string
	SizeBytes  int64
	StorageKey string
	Checksum   []byte
	Category   string
}

type Repository struct {
	db *pgxpool.Pool
}

func NewRepository(db *pgxpool.Pool) *Repository {
	return &Repository{db: db}
}

func (r *Repository) FindProjectByInboundEmail(ctx context.Context, email string) (*ProjectTarget, error) {
	var t ProjectTarget
	err := r.db.QueryRow(ctx, `
		SELECT id, organization_id
		FROM projects
		WHERE inbound_email = $1 AND archived_at IS NULL
	`, email).Scan(&t.ProjectID, &t.OrganizationID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return &t, nil
}

func (r *Repository) SaveInboundEmail(
	ctx context.Context,
	target ProjectTarget,
	evidenceCode string,
	req InboundEmailRequest,
	senderLabel string,
	bodyText string,
	excerpt string,
	receivedAt time.Time,
	attachments []AttachmentRecord,
) (*InboundEmailResponse, error) {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)

	savedAttachments := make([]IngestedAttachment, 0, len(attachments))
	var primaryUploadID *string

	for i, att := range attachments {
		var uploadID string
		err := tx.QueryRow(ctx, `
			INSERT INTO file_uploads (
				project_id,
				uploader_label,
				category,
				original_filename,
				mime_type,
				file_size_bytes,
				storage_key,
				sha256_checksum,
				received_at
			)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
			RETURNING id
		`,
			target.ProjectID,
			senderLabel,
			att.Category,
			att.Filename,
			att.MimeType,
			att.SizeBytes,
			att.StorageKey,
			att.Checksum,
			receivedAt,
		).Scan(&uploadID)
		if err != nil {
			return nil, err
		}

		if i == 0 {
			idCopy := uploadID
			primaryUploadID = &idCopy
		}
		savedAttachments = append(savedAttachments, IngestedAttachment{
			UploadID:   uploadID,
			Filename:   att.Filename,
			MimeType:   att.MimeType,
			SizeBytes:  att.SizeBytes,
			StorageKey: att.StorageKey,
		})
	}

	metadataBytes, err := json.Marshal(map[string]any{
		"subject":          req.Subject,
		"sender_name":      req.FromName,
		"sender_address":   req.FromEmail,
		"recipient":        req.To,
		"received_at":      receivedAt.Format(time.RFC3339),
		"attachment_count": len(savedAttachments),
		"attachments":      savedAttachments,
	})
	if err != nil {
		return nil, err
	}

	var evidenceID string
	err = tx.QueryRow(ctx, `
		INSERT INTO evidence_items (
			project_id,
			file_upload_id,
			code,
			category,
			title,
			author_name,
			author_role,
			occurred_at,
			excerpt,
			extracted_text,
			source_metadata,
			tags
		)
		VALUES ($1, $2, $3, 'email', $4, $5, 'email_sender', $6, $7, $8, $9::jsonb, ARRAY['email'])
		RETURNING id
	`,
		target.ProjectID,
		primaryUploadID,
		evidenceCode,
		req.Subject,
		senderLabel,
		receivedAt,
		excerpt,
		bodyText,
		string(metadataBytes),
	).Scan(&evidenceID)
	if err != nil {
		return nil, err
	}

	if _, err := tx.Exec(ctx, `
		INSERT INTO audit_logs (organization_id, project_id, action, entity_type, entity_id, metadata)
		VALUES ($1, $2, 'email.ingested', 'evidence_item', $3, $4::jsonb)
	`, target.OrganizationID, target.ProjectID, evidenceID, string(metadataBytes)); err != nil {
		return nil, err
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}

	return &InboundEmailResponse{
		ProjectID:      target.ProjectID,
		EvidenceItemID: evidenceID,
		EvidenceCode:   evidenceCode,
		ReceivedAt:     receivedAt,
		Attachments:    savedAttachments,
	}, nil
}
