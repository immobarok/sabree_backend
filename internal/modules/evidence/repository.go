package evidence

import (
	"context"
	"encoding/hex"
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

const uploadColumns = `
	id,
	project_id,
	uploaded_by,
	uploader_label,
	category,
	original_filename,
	mime_type,
	file_size_bytes,
	storage_key,
	sha256_checksum,
	processing_status,
	processing_error,
	received_at,
	processed_at,
	created_at
`

const evidenceColumns = `
	id,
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
	tags,
	created_at
`

const traceColumns = `
	id,
	project_id,
	evidence_item_id,
	activity_code,
	event_id,
	risk_id,
	proposal_id,
	page_number,
	quoted_text,
	target_field,
	explanation,
	confidence,
	created_at
`

type Repository struct {
	db *pgxpool.Pool
}

func NewRepository(db *pgxpool.Pool) *Repository {
	return &Repository{db: db}
}

func (r *Repository) CreateUpload(ctx context.Context, projectID, uploadedBy string, req CreateUploadRequest, checksum []byte, receivedAt time.Time) (*FileUpload, error) {
	row := r.db.QueryRow(ctx, `
		INSERT INTO file_uploads (
			project_id,
			uploaded_by,
			uploader_label,
			category,
			original_filename,
			mime_type,
			file_size_bytes,
			storage_key,
			sha256_checksum,
			received_at
		)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
		RETURNING `+uploadColumns,
		projectID,
		uploadedBy,
		req.UploaderLabel,
		req.Category,
		req.OriginalFilename,
		req.MimeType,
		req.FileSizeBytes,
		req.StorageKey,
		checksum,
		receivedAt,
	)

	u, err := scanUpload(row)
	if err != nil {
		return nil, mapPgError(err)
	}
	return u, nil
}

func (r *Repository) ListUploads(ctx context.Context, projectID string, filter UploadFilter, limit, offset int) ([]FileUpload, int64, error) {
	var total int64
	err := r.db.QueryRow(ctx, `
		SELECT count(*)
		FROM file_uploads
		WHERE project_id = $1
		  AND ($2::upload_category IS NULL OR category = $2)
		  AND ($3::upload_processing_status IS NULL OR processing_status = $3)
	`, projectID, filter.Category, filter.Status).Scan(&total)
	if err != nil {
		return nil, 0, err
	}

	rows, err := r.db.Query(ctx, `
		SELECT `+uploadColumns+`
		FROM file_uploads
		WHERE project_id = $1
		  AND ($2::upload_category IS NULL OR category = $2)
		  AND ($3::upload_processing_status IS NULL OR processing_status = $3)
		ORDER BY received_at DESC, created_at DESC
		LIMIT $4 OFFSET $5
	`, projectID, filter.Category, filter.Status, limit, offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	items := make([]FileUpload, 0)
	for rows.Next() {
		u, err := scanUpload(rows)
		if err != nil {
			return nil, 0, err
		}
		items = append(items, *u)
	}
	return items, total, rows.Err()
}

func (r *Repository) FindUploadByID(ctx context.Context, projectID, uploadID string) (*FileUpload, error) {
	row := r.db.QueryRow(ctx, `
		SELECT `+uploadColumns+`
		FROM file_uploads
		WHERE project_id = $1 AND id = $2
	`, projectID, uploadID)

	u, err := scanUpload(row)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return u, nil
}

func (r *Repository) UpdateUploadStatus(ctx context.Context, projectID, uploadID string, req UpdateUploadStatusRequest) (*FileUpload, error) {
	row := r.db.QueryRow(ctx, `
		UPDATE file_uploads
		SET processing_status = $3,
		    processing_error = $4,
		    processed_at = CASE
		      WHEN $3::upload_processing_status IN ('processed', 'current_programme') THEN COALESCE(processed_at, now())
		      ELSE processed_at
		    END
		WHERE project_id = $1 AND id = $2
		RETURNING `+uploadColumns,
		projectID, uploadID, req.ProcessingStatus, req.ProcessingError,
	)

	u, err := scanUpload(row)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return u, nil
}

func (r *Repository) DeleteUpload(ctx context.Context, projectID, uploadID string) (bool, error) {
	tag, err := r.db.Exec(ctx, `
		DELETE FROM file_uploads
		WHERE project_id = $1 AND id = $2
	`, projectID, uploadID)
	if err != nil {
		return false, err
	}
	return tag.RowsAffected() > 0, nil
}

func (r *Repository) CreateEvidence(ctx context.Context, projectID string, req CreateEvidenceRequest, occurredAt time.Time) (*EvidenceItem, error) {
	meta := req.SourceMetadata
	if len(meta) == 0 {
		meta = []byte("{}")
	}
	tags := req.Tags
	if tags == nil {
		tags = []string{}
	}

	row := r.db.QueryRow(ctx, `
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
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11::jsonb, $12)
		RETURNING `+evidenceColumns,
		projectID,
		req.FileUploadID,
		req.Code,
		req.Category,
		req.Title,
		req.AuthorName,
		req.AuthorRole,
		occurredAt,
		req.Excerpt,
		req.ExtractedText,
		string(meta),
		tags,
	)

	item, err := scanEvidence(row)
	if err != nil {
		return nil, mapPgError(err)
	}
	return item, nil
}

func (r *Repository) ListEvidence(ctx context.Context, projectID string, filter EvidenceFilter, limit, offset int) ([]EvidenceItem, int64, error) {
	var total int64
	err := r.db.QueryRow(ctx, `
		SELECT count(*)
		FROM evidence_items
		WHERE project_id = $1
		  AND ($2::upload_category IS NULL OR category = $2)
		  AND ($3::text IS NULL OR tags @> ARRAY[$3]::text[])
		  AND ($4::text IS NULL OR search_vector @@ websearch_to_tsquery('english', $4))
	`, projectID, filter.Category, filter.Tag, filter.Query).Scan(&total)
	if err != nil {
		return nil, 0, err
	}

	rows, err := r.db.Query(ctx, `
		SELECT `+evidenceColumns+`
		FROM evidence_items
		WHERE project_id = $1
		  AND ($2::upload_category IS NULL OR category = $2)
		  AND ($3::text IS NULL OR tags @> ARRAY[$3]::text[])
		  AND ($4::text IS NULL OR search_vector @@ websearch_to_tsquery('english', $4))
		ORDER BY
		  CASE WHEN $4::text IS NOT NULL THEN ts_rank(search_vector, websearch_to_tsquery('english', $4)) ELSE 0 END DESC,
		  occurred_at DESC,
		  created_at DESC
		LIMIT $5 OFFSET $6
	`, projectID, filter.Category, filter.Tag, filter.Query, limit, offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	items := make([]EvidenceItem, 0)
	for rows.Next() {
		item, err := scanEvidence(rows)
		if err != nil {
			return nil, 0, err
		}
		items = append(items, *item)
	}
	return items, total, rows.Err()
}

func (r *Repository) FindEvidenceByID(ctx context.Context, projectID, evidenceID string) (*EvidenceItem, error) {
	row := r.db.QueryRow(ctx, `
		SELECT `+evidenceColumns+`
		FROM evidence_items
		WHERE project_id = $1 AND id = $2
	`, projectID, evidenceID)

	item, err := scanEvidence(row)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return item, nil
}

func (r *Repository) DeleteEvidence(ctx context.Context, projectID, evidenceID string) (bool, error) {
	tag, err := r.db.Exec(ctx, `
		DELETE FROM evidence_items
		WHERE project_id = $1 AND id = $2
	`, projectID, evidenceID)
	if err != nil {
		return false, err
	}
	return tag.RowsAffected() > 0, nil
}

func (r *Repository) CreateTrace(ctx context.Context, projectID string, req CreateTraceRequest) (*EvidenceTrace, error) {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)

	row := tx.QueryRow(ctx, `
		INSERT INTO evidence_traces (
			project_id,
			evidence_item_id,
			activity_code,
			event_id,
			risk_id,
			proposal_id,
			page_number,
			quoted_text,
			target_field,
			explanation,
			confidence
		)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)
		RETURNING `+traceColumns,
		projectID,
		req.EvidenceItemID,
		req.ActivityCode,
		req.EventID,
		req.RiskID,
		req.ProposalID,
		req.PageNumber,
		req.QuotedText,
		req.TargetField,
		req.Explanation,
		req.Confidence,
	)

	trace, err := scanTrace(row)
	if err != nil {
		return nil, mapPgError(err)
	}

	if req.ActivityCode != nil {
		if _, err := tx.Exec(ctx, `
			UPDATE programme_activities pa
			SET evidence_count = evidence_count + 1
			FROM projects p
			WHERE p.id = $1
			  AND pa.revision_id = p.current_revision_id
			  AND pa.activity_code = $2
		`, projectID, *req.ActivityCode); err != nil {
			return nil, err
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	return trace, nil
}

func (r *Repository) ListTraces(ctx context.Context, projectID string, filter TraceFilter) ([]EvidenceTrace, error) {
	rows, err := r.db.Query(ctx, `
		SELECT `+traceColumns+`
		FROM evidence_traces
		WHERE project_id = $1
		  AND ($2::uuid IS NULL OR evidence_item_id = $2)
		  AND ($3::text IS NULL OR activity_code = $3)
		  AND ($4::uuid IS NULL OR event_id = $4)
		  AND ($5::uuid IS NULL OR risk_id = $5)
		  AND ($6::uuid IS NULL OR proposal_id = $6)
		ORDER BY created_at DESC
	`, projectID, filter.EvidenceItemID, filter.ActivityCode, filter.EventID, filter.RiskID, filter.ProposalID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := make([]EvidenceTrace, 0)
	for rows.Next() {
		t, err := scanTrace(rows)
		if err != nil {
			return nil, err
		}
		items = append(items, *t)
	}
	return items, rows.Err()
}

func (r *Repository) DeleteTrace(ctx context.Context, projectID, traceID string) (bool, error) {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return false, err
	}
	defer tx.Rollback(ctx)

	var activityCode *string
	err = tx.QueryRow(ctx, `
		DELETE FROM evidence_traces
		WHERE project_id = $1 AND id = $2
		RETURNING activity_code
	`, projectID, traceID).Scan(&activityCode)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return false, nil
		}
		return false, err
	}

	if activityCode != nil {
		if _, err := tx.Exec(ctx, `
			UPDATE programme_activities pa
			SET evidence_count = GREATEST(evidence_count - 1, 0)
			FROM projects p
			WHERE p.id = $1
			  AND pa.revision_id = p.current_revision_id
			  AND pa.activity_code = $2
		`, projectID, *activityCode); err != nil {
			return false, err
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return false, err
	}
	return true, nil
}

type rowScanner interface {
	Scan(dest ...any) error
}

func scanUpload(row rowScanner) (*FileUpload, error) {
	var u FileUpload
	var checksumBytes []byte
	err := row.Scan(
		&u.ID,
		&u.ProjectID,
		&u.UploadedBy,
		&u.UploaderLabel,
		&u.Category,
		&u.OriginalFilename,
		&u.MimeType,
		&u.FileSizeBytes,
		&u.StorageKey,
		&checksumBytes,
		&u.ProcessingStatus,
		&u.ProcessingError,
		&u.ReceivedAt,
		&u.ProcessedAt,
		&u.CreatedAt,
	)
	if err != nil {
		return nil, err
	}
	u.SHA256Checksum = hex.EncodeToString(checksumBytes)
	return &u, nil
}

func scanEvidence(row rowScanner) (*EvidenceItem, error) {
	var e EvidenceItem
	err := row.Scan(
		&e.ID,
		&e.ProjectID,
		&e.FileUploadID,
		&e.Code,
		&e.Category,
		&e.Title,
		&e.AuthorName,
		&e.AuthorRole,
		&e.OccurredAt,
		&e.Excerpt,
		&e.ExtractedText,
		&e.SourceMetadata,
		&e.Tags,
		&e.CreatedAt,
	)
	if err != nil {
		return nil, err
	}
	return &e, nil
}

func scanTrace(row rowScanner) (*EvidenceTrace, error) {
	var t EvidenceTrace
	err := row.Scan(
		&t.ID,
		&t.ProjectID,
		&t.EvidenceItemID,
		&t.ActivityCode,
		&t.EventID,
		&t.RiskID,
		&t.ProposalID,
		&t.PageNumber,
		&t.QuotedText,
		&t.TargetField,
		&t.Explanation,
		&t.Confidence,
		&t.CreatedAt,
	)
	if err != nil {
		return nil, err
	}
	return &t, nil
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
