package inbound

import (
	"context"
	"crypto/sha256"
	"encoding/base64"
	"fmt"
	"path/filepath"
	"strings"
	"time"

	"github.com/google/uuid"

	"sabree/internal/infrastructure/storage"
	"sabree/internal/shared/apperror"
)

type AudioEnqueuer func(ctx context.Context, projectID, evidenceItemID, filename, audioBase64 string) error

type Service struct {
	repo         *Repository
	store        storage.Store
	enqueueAudio AudioEnqueuer
}

func NewService(repo *Repository, store storage.Store, enqueueAudio AudioEnqueuer) *Service {
	return &Service{
		repo:         repo,
		store:        store,
		enqueueAudio: enqueueAudio,
	}
}

func (s *Service) IngestEmail(ctx context.Context, req InboundEmailRequest) (*InboundEmailResponse, error) {
	req.To = strings.TrimSpace(req.To)
	req.FromEmail = strings.TrimSpace(req.FromEmail)
	req.FromName = strings.TrimSpace(req.FromName)
	req.Subject = strings.TrimSpace(req.Subject)

	target, err := s.repo.FindProjectByInboundEmail(ctx, req.To)
	if err != nil {
		return nil, apperror.Internal(err)
	}
	if target == nil {
		return nil, apperror.NotFound("no active project matches recipient email")
	}

	receivedAt := time.Now().UTC()
	if req.ReceivedAt != nil {
		parsed, err := time.Parse(time.RFC3339, *req.ReceivedAt)
		if err != nil {
			return nil, apperror.BadRequest("invalid received_at timestamp")
		}
		receivedAt = parsed
	}

	senderLabel := req.FromEmail
	if req.FromName != "" {
		senderLabel = fmt.Sprintf("%s <%s>", req.FromName, req.FromEmail)
	}

	bodyText := strings.TrimSpace(req.TextBody)
	if bodyText == "" {
		bodyText = strings.TrimSpace(req.HTMLBody)
	}
	excerpt := bodyText
	if len(excerpt) > 280 {
		excerpt = excerpt[:280]
	}

	records := make([]AttachmentRecord, 0, len(req.Attachments))
	for _, att := range req.Attachments {
		rawBytes, err := base64.StdEncoding.DecodeString(att.ContentBase64)
		if err != nil {
			return nil, apperror.BadRequest("invalid base64 attachment: " + att.Filename)
		}

		fileID := uuid.NewString()
		key := fmt.Sprintf("projects/%s/uploads/%s/%s", target.ProjectID, fileID, strings.TrimSpace(att.Filename))
		if s.store != nil {
			key = s.store.ProjectFileKey(target.ProjectID, fileID, att.Filename)
			if s.store.IsConfigured() {
				if err := s.store.PutObject(ctx, key, att.ContentType, rawBytes); err != nil {
					return nil, apperror.Internal(err)
				}
			}
		}

		sum := sha256.Sum256(rawBytes)
		records = append(records, AttachmentRecord{
			Filename:   strings.TrimSpace(att.Filename),
			MimeType:   strings.TrimSpace(att.ContentType),
			SizeBytes:  int64(len(rawBytes)),
			StorageKey: key,
			Checksum:   sum[:],
			Category:   inferCategory(att.Filename, att.ContentType),
		})
	}

	code := "em-" + uuid.NewString()[:8]
	res, err := s.repo.SaveInboundEmail(ctx, *target, code, req, senderLabel, bodyText, excerpt, receivedAt, records)
	if err != nil {
		return nil, apperror.Internal(err)
	}

	if s.enqueueAudio != nil {
		for i, rec := range records {
			if rec.Category == "voice_note" {
				_ = s.enqueueAudio(ctx, res.ProjectID, res.EvidenceItemID, rec.Filename, req.Attachments[i].ContentBase64)
			}
		}
	}

	return res, nil
}

func inferCategory(filename, mimeType string) string {
	ext := strings.ToLower(filepath.Ext(filename))
	mime := strings.ToLower(mimeType)
	switch {
	case ext == ".pp" || ext == ".mpp" || ext == ".xer" || ext == ".xml":
		return "programme"
	case strings.HasPrefix(mime, "audio/") || ext == ".mp3" || ext == ".m4a" || ext == ".wav" || ext == ".ogg":
		return "voice_note"
	case strings.HasPrefix(mime, "image/") || ext == ".jpg" || ext == ".jpeg" || ext == ".png" || ext == ".webp":
		return "photo"
	case ext == ".dwg" || ext == ".dxf":
		return "drawing"
	case ext == ".pdf" || ext == ".doc" || ext == ".docx" || ext == ".xlsx" || ext == ".csv":
		return "document"
	default:
		return "other"
	}
}
