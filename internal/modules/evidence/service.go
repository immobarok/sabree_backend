package evidence

import (
	"context"
	"encoding/hex"
	"errors"
	"strings"
	"time"

	"github.com/google/uuid"

	"sabree/internal/infrastructure/storage"
	"sabree/internal/middleware"
	"sabree/internal/shared/apperror"
	"sabree/internal/shared/pagination"
	"sabree/pkg/utils"
)

const presignTTL = 15 * time.Minute

type Service struct {
	repo  *Repository
	store storage.Store
}

func NewService(repo *Repository, store storage.Store) *Service {
	return &Service{repo: repo, store: store}
}

func (s *Service) PresignUpload(projectID string, req PresignUploadRequest) (*PresignUploadResponse, error) {
	if s.store == nil || !s.store.IsConfigured() {
		return nil, apperror.New(503, "object storage is not configured")
	}

	key := s.store.ProjectFileKey(projectID, uuid.NewString(), req.OriginalFilename)
	uploadURL, err := s.store.PresignPut(key, strings.TrimSpace(req.MimeType), presignTTL)
	if err != nil {
		return nil, apperror.Internal(err)
	}

	return &PresignUploadResponse{
		StorageKey:       key,
		UploadURL:        uploadURL,
		ExpiresInSeconds: int(presignTTL.Seconds()),
	}, nil
}

func (s *Service) GetDownloadURL(ctx context.Context, projectID, uploadID string) (*DownloadURLResponse, error) {
	if s.store == nil || !s.store.IsConfigured() {
		return nil, apperror.New(503, "object storage is not configured")
	}

	upload, err := s.GetUpload(ctx, projectID, uploadID)
	if err != nil {
		return nil, err
	}

	downloadURL, err := s.store.PresignGet(upload.StorageKey, presignTTL)
	if err != nil {
		return nil, apperror.Internal(err)
	}

	return &DownloadURLResponse{
		DownloadURL:      downloadURL,
		ExpiresInSeconds: int(presignTTL.Seconds()),
	}, nil
}

func (s *Service) CreateUpload(ctx context.Context, projectID string, req CreateUploadRequest, actor *middleware.AuthClaims) (*FileUpload, error) {
	checksum, err := hex.DecodeString(strings.TrimSpace(req.SHA256Checksum))
	if err != nil || len(checksum) != 32 {
		return nil, apperror.BadRequest("sha256_checksum must be a valid 64-character hex string")
	}

	receivedAt := time.Now().UTC()
	if req.ReceivedAt != nil {
		parsed, err := time.Parse(time.RFC3339, *req.ReceivedAt)
		if err != nil {
			return nil, apperror.BadRequest("invalid received_at timestamp")
		}
		receivedAt = parsed
	}

	req.OriginalFilename = strings.TrimSpace(req.OriginalFilename)
	req.MimeType = strings.TrimSpace(req.MimeType)
	req.StorageKey = strings.TrimSpace(req.StorageKey)
	req.UploaderLabel = utils.TrimPtr(req.UploaderLabel)

	upload, err := s.repo.CreateUpload(ctx, projectID, actor.UserID, req, checksum, receivedAt)
	if err != nil {
		if errors.Is(err, ErrConflict) {
			return nil, apperror.Conflict("storage_key already exists")
		}
		if errors.Is(err, ErrForeignKey) {
			return nil, apperror.BadRequest("invalid project_id")
		}
		return nil, apperror.Internal(err)
	}
	return upload, nil
}

func (s *Service) ListUploads(ctx context.Context, projectID string, filter UploadFilter, p pagination.Params) ([]FileUpload, pagination.Meta, error) {
	if filter.Category != nil && !isValidUploadCategory(*filter.Category) {
		return nil, pagination.Meta{}, apperror.BadRequest("invalid upload category")
	}
	if filter.Status != nil && !isValidProcessingStatus(*filter.Status) {
		return nil, pagination.Meta{}, apperror.BadRequest("invalid processing status")
	}

	items, total, err := s.repo.ListUploads(ctx, projectID, filter, p.Limit, p.Offset())
	if err != nil {
		return nil, pagination.Meta{}, apperror.Internal(err)
	}
	return items, pagination.NewMeta(p.Page, p.Limit, total), nil
}

func (s *Service) GetUpload(ctx context.Context, projectID, uploadID string) (*FileUpload, error) {
	if !utils.IsValidUUID(uploadID) {
		return nil, apperror.BadRequest("invalid upload id")
	}

	upload, err := s.repo.FindUploadByID(ctx, projectID, uploadID)
	if err != nil {
		return nil, apperror.Internal(err)
	}
	if upload == nil {
		return nil, apperror.NotFound("upload not found")
	}
	return upload, nil
}

func (s *Service) UpdateUploadStatus(ctx context.Context, projectID, uploadID string, req UpdateUploadStatusRequest) (*FileUpload, error) {
	if !utils.IsValidUUID(uploadID) {
		return nil, apperror.BadRequest("invalid upload id")
	}

	upload, err := s.repo.UpdateUploadStatus(ctx, projectID, uploadID, req)
	if err != nil {
		return nil, apperror.Internal(err)
	}
	if upload == nil {
		return nil, apperror.NotFound("upload not found")
	}
	return upload, nil
}

func (s *Service) DeleteUpload(ctx context.Context, projectID, uploadID string) error {
	if !utils.IsValidUUID(uploadID) {
		return apperror.BadRequest("invalid upload id")
	}

	deleted, err := s.repo.DeleteUpload(ctx, projectID, uploadID)
	if err != nil {
		return apperror.Internal(err)
	}
	if !deleted {
		return apperror.NotFound("upload not found")
	}
	return nil
}

func (s *Service) CreateEvidence(ctx context.Context, projectID string, req CreateEvidenceRequest) (*EvidenceItem, error) {
	occurredAt, err := time.Parse(time.RFC3339, req.OccurredAt)
	if err != nil {
		return nil, apperror.BadRequest("invalid occurred_at timestamp")
	}

	req.Code = strings.TrimSpace(req.Code)
	req.Title = strings.TrimSpace(req.Title)
	req.AuthorName = utils.TrimPtr(req.AuthorName)
	req.AuthorRole = utils.TrimPtr(req.AuthorRole)
	req.Excerpt = utils.TrimPtr(req.Excerpt)

	item, err := s.repo.CreateEvidence(ctx, projectID, req, occurredAt)
	if err != nil {
		if errors.Is(err, ErrConflict) {
			return nil, apperror.Conflict("evidence code already exists in this project")
		}
		if errors.Is(err, ErrForeignKey) {
			return nil, apperror.BadRequest("invalid project_id or file_upload_id")
		}
		return nil, apperror.Internal(err)
	}
	return item, nil
}

func (s *Service) ListEvidence(ctx context.Context, projectID string, filter EvidenceFilter, p pagination.Params) ([]EvidenceItem, pagination.Meta, error) {
	if filter.Category != nil && !isValidUploadCategory(*filter.Category) {
		return nil, pagination.Meta{}, apperror.BadRequest("invalid evidence category")
	}

	items, total, err := s.repo.ListEvidence(ctx, projectID, filter, p.Limit, p.Offset())
	if err != nil {
		return nil, pagination.Meta{}, apperror.Internal(err)
	}
	return items, pagination.NewMeta(p.Page, p.Limit, total), nil
}

func (s *Service) GetEvidence(ctx context.Context, projectID, evidenceID string) (*EvidenceDetail, error) {
	if !utils.IsValidUUID(evidenceID) {
		return nil, apperror.BadRequest("invalid evidence id")
	}

	item, err := s.repo.FindEvidenceByID(ctx, projectID, evidenceID)
	if err != nil {
		return nil, apperror.Internal(err)
	}
	if item == nil {
		return nil, apperror.NotFound("evidence item not found")
	}

	traces, err := s.repo.ListTraces(ctx, projectID, TraceFilter{EvidenceItemID: &evidenceID})
	if err != nil {
		return nil, apperror.Internal(err)
	}

	return &EvidenceDetail{
		Item:   item,
		Traces: traces,
	}, nil
}

func (s *Service) DeleteEvidence(ctx context.Context, projectID, evidenceID string) error {
	if !utils.IsValidUUID(evidenceID) {
		return apperror.BadRequest("invalid evidence id")
	}

	deleted, err := s.repo.DeleteEvidence(ctx, projectID, evidenceID)
	if err != nil {
		return apperror.Internal(err)
	}
	if !deleted {
		return apperror.NotFound("evidence item not found")
	}
	return nil
}

func (s *Service) CreateTrace(ctx context.Context, projectID string, req CreateTraceRequest) (*EvidenceTrace, error) {
	req.ActivityCode = utils.TrimPtr(req.ActivityCode)
	req.QuotedText = strings.TrimSpace(req.QuotedText)
	req.TargetField = strings.TrimSpace(req.TargetField)
	req.Explanation = utils.TrimPtr(req.Explanation)
	req.Confidence = utils.DefaultString(req.Confidence, "confirmed")

	trace, err := s.repo.CreateTrace(ctx, projectID, req)
	if err != nil {
		if errors.Is(err, ErrForeignKey) {
			return nil, apperror.BadRequest("invalid evidence_item_id, event_id, risk_id, or proposal_id")
		}
		return nil, apperror.Internal(err)
	}
	return trace, nil
}

func (s *Service) ListTraces(ctx context.Context, projectID string, filter TraceFilter) ([]EvidenceTrace, error) {
	if filter.EvidenceItemID != nil && !utils.IsValidUUID(*filter.EvidenceItemID) {
		return nil, apperror.BadRequest("invalid evidence_item_id")
	}
	if filter.EventID != nil && !utils.IsValidUUID(*filter.EventID) {
		return nil, apperror.BadRequest("invalid event_id")
	}
	if filter.RiskID != nil && !utils.IsValidUUID(*filter.RiskID) {
		return nil, apperror.BadRequest("invalid risk_id")
	}
	if filter.ProposalID != nil && !utils.IsValidUUID(*filter.ProposalID) {
		return nil, apperror.BadRequest("invalid proposal_id")
	}

	items, err := s.repo.ListTraces(ctx, projectID, filter)
	if err != nil {
		return nil, apperror.Internal(err)
	}
	return items, nil
}

func (s *Service) DeleteTrace(ctx context.Context, projectID, traceID string) error {
	if !utils.IsValidUUID(traceID) {
		return apperror.BadRequest("invalid trace id")
	}

	deleted, err := s.repo.DeleteTrace(ctx, projectID, traceID)
	if err != nil {
		return apperror.Internal(err)
	}
	if !deleted {
		return apperror.NotFound("evidence trace not found")
	}
	return nil
}

func isValidUploadCategory(v string) bool {
	switch v {
	case "programme", "site_diary", "email", "photo", "voice_note", "report", "document", "drawing", "markup", "chronex", "other":
		return true
	default:
		return false
	}
}

func isValidProcessingStatus(v string) bool {
	switch v {
	case "queued", "processing", "processed", "needs_review", "current_programme", "failed":
		return true
	default:
		return false
	}
}
