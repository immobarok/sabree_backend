package notifications

import (
	"context"

	"sabree/internal/middleware"
	"sabree/internal/shared/apperror"
	"sabree/internal/shared/pagination"
	"sabree/pkg/utils"
)

type Service struct {
	repo *Repository
}

func NewService(repo *Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) List(ctx context.Context, unreadOnly bool, p pagination.Params, actor *middleware.AuthClaims) ([]Notification, pagination.Meta, error) {
	items, total, err := s.repo.ListByUser(ctx, actor.UserID, unreadOnly, p.Limit, p.Offset())
	if err != nil {
		return nil, pagination.Meta{}, apperror.Internal(err)
	}
	return items, pagination.NewMeta(p.Page, p.Limit, total), nil
}

func (s *Service) UnreadCount(ctx context.Context, actor *middleware.AuthClaims) (int64, error) {
	count, err := s.repo.UnreadCount(ctx, actor.UserID)
	if err != nil {
		return 0, apperror.Internal(err)
	}
	return count, nil
}

func (s *Service) MarkRead(ctx context.Context, notificationID string, actor *middleware.AuthClaims) error {
	if !utils.IsValidUUID(notificationID) {
		return apperror.BadRequest("invalid notification id")
	}

	updated, err := s.repo.MarkRead(ctx, actor.UserID, notificationID)
	if err != nil {
		return apperror.Internal(err)
	}
	if !updated {
		return apperror.NotFound("notification not found")
	}
	return nil
}

func (s *Service) MarkAllRead(ctx context.Context, actor *middleware.AuthClaims) (int64, error) {
	count, err := s.repo.MarkAllRead(ctx, actor.UserID)
	if err != nil {
		return 0, apperror.Internal(err)
	}
	return count, nil
}

func (s *Service) RecordAudit(ctx context.Context, in RecordAuditInput) error {
	return s.repo.RecordAudit(ctx, in)
}

func (s *Service) ListAuditLogs(ctx context.Context, projectID string, filter AuditFilter, p pagination.Params) ([]AuditLog, pagination.Meta, error) {
	items, total, err := s.repo.ListAuditLogs(ctx, projectID, filter, p.Limit, p.Offset())
	if err != nil {
		return nil, pagination.Meta{}, apperror.Internal(err)
	}
	return items, pagination.NewMeta(p.Page, p.Limit, total), nil
}
