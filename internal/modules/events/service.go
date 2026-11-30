package events

import (
	"context"
	"errors"
	"strings"
	"time"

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

func (s *Service) Create(ctx context.Context, projectID string, req CreateRequest, actor *middleware.AuthClaims) (*Event, error) {
	req.Code = strings.TrimSpace(req.Code)
	req.Title = strings.TrimSpace(req.Title)
	req.Description = strings.TrimSpace(req.Description)
	req.Status = utils.DefaultString(req.Status, "open")
	req.PlannerAssessmentStatus = utils.DefaultString(req.PlannerAssessmentStatus, "pending")
	req.PrimaryActivityCode = utils.TrimPtr(req.PrimaryActivityCode)

	ev, err := s.repo.Create(ctx, projectID, actor.UserID, req)
	if err != nil {
		if errors.Is(err, ErrConflict) {
			return nil, apperror.Conflict("event code already exists in this project")
		}
		if errors.Is(err, ErrForeignKey) {
			return nil, apperror.BadRequest("invalid project_id")
		}
		return nil, apperror.Internal(err)
	}
	return ev, nil
}

func (s *Service) List(ctx context.Context, projectID string, filter ListFilter, p pagination.Params) ([]Event, pagination.Meta, error) {
	if filter.Status != nil {
		switch *filter.Status {
		case "open", "closed":
		default:
			return nil, pagination.Meta{}, apperror.BadRequest("status must be open or closed")
		}
	}
	if filter.Category != nil {
		switch *filter.Category {
		case "access", "design_information", "instruction", "third_party", "weather", "other":
		default:
			return nil, pagination.Meta{}, apperror.BadRequest("invalid event category")
		}
	}

	items, total, err := s.repo.List(ctx, projectID, filter, p.Limit, p.Offset())
	if err != nil {
		return nil, pagination.Meta{}, apperror.Internal(err)
	}
	return items, pagination.NewMeta(p.Page, p.Limit, total), nil
}

func (s *Service) GetByID(ctx context.Context, projectID, eventID string) (*EventDetail, error) {
	if !utils.IsValidUUID(eventID) {
		return nil, apperror.BadRequest("invalid event id")
	}

	ev, err := s.repo.FindByID(ctx, projectID, eventID)
	if err != nil {
		return nil, apperror.Internal(err)
	}
	if ev == nil {
		return nil, apperror.NotFound("event not found")
	}

	chronology, err := s.repo.ListChronology(ctx, eventID)
	if err != nil {
		return nil, apperror.Internal(err)
	}

	links, err := s.repo.ListActivityLinks(ctx, eventID)
	if err != nil {
		return nil, apperror.Internal(err)
	}

	return &EventDetail{
		Event:         ev,
		Chronology:    chronology,
		ActivityLinks: links,
	}, nil
}

func (s *Service) Update(ctx context.Context, projectID, eventID string, req UpdateRequest) (*Event, error) {
	if !utils.IsValidUUID(eventID) {
		return nil, apperror.BadRequest("invalid event id")
	}

	req.Title = utils.TrimPtr(req.Title)
	req.Description = utils.TrimPtr(req.Description)
	req.PrimaryActivityCode = utils.TrimPtr(req.PrimaryActivityCode)

	ev, err := s.repo.Update(ctx, projectID, eventID, req)
	if err != nil {
		return nil, apperror.Internal(err)
	}
	if ev == nil {
		return nil, apperror.NotFound("event not found")
	}
	return ev, nil
}

func (s *Service) Delete(ctx context.Context, projectID, eventID string) error {
	if !utils.IsValidUUID(eventID) {
		return apperror.BadRequest("invalid event id")
	}

	deleted, err := s.repo.Delete(ctx, projectID, eventID)
	if err != nil {
		return apperror.Internal(err)
	}
	if !deleted {
		return apperror.NotFound("event not found")
	}
	return nil
}

func (s *Service) AddChronology(ctx context.Context, projectID, eventID string, req AddChronologyRequest) (*ChronologyEntry, error) {
	if !utils.IsValidUUID(eventID) {
		return nil, apperror.BadRequest("invalid event id")
	}

	ev, err := s.repo.FindByID(ctx, projectID, eventID)
	if err != nil {
		return nil, apperror.Internal(err)
	}
	if ev == nil {
		return nil, apperror.NotFound("event not found")
	}

	occurredAt, err := time.Parse(time.RFC3339, req.OccurredAt)
	if err != nil {
		return nil, apperror.BadRequest("invalid occurred_at timestamp")
	}

	entry, err := s.repo.AddChronology(
		ctx,
		eventID,
		req.EvidenceItemID,
		occurredAt,
		strings.TrimSpace(req.SourceLabel),
		strings.TrimSpace(req.Excerpt),
	)
	if err != nil {
		if errors.Is(err, ErrForeignKey) {
			return nil, apperror.BadRequest("invalid evidence_item_id")
		}
		return nil, apperror.Internal(err)
	}
	return entry, nil
}

func (s *Service) ListChronology(ctx context.Context, projectID, eventID string) ([]ChronologyEntry, error) {
	if !utils.IsValidUUID(eventID) {
		return nil, apperror.BadRequest("invalid event id")
	}

	ev, err := s.repo.FindByID(ctx, projectID, eventID)
	if err != nil {
		return nil, apperror.Internal(err)
	}
	if ev == nil {
		return nil, apperror.NotFound("event not found")
	}

	items, err := s.repo.ListChronology(ctx, eventID)
	if err != nil {
		return nil, apperror.Internal(err)
	}
	return items, nil
}

func (s *Service) LinkActivity(ctx context.Context, projectID, eventID string, req LinkActivityRequest) (*ActivityLink, error) {
	if !utils.IsValidUUID(eventID) {
		return nil, apperror.BadRequest("invalid event id")
	}

	ev, err := s.repo.FindByID(ctx, projectID, eventID)
	if err != nil {
		return nil, apperror.Internal(err)
	}
	if ev == nil {
		return nil, apperror.NotFound("event not found")
	}

	link, err := s.repo.UpsertActivityLink(ctx, eventID, projectID, strings.TrimSpace(req.ActivityCode), utils.TrimPtr(req.ImpactNote))
	if err != nil {
		return nil, apperror.Internal(err)
	}
	return link, nil
}

func (s *Service) UnlinkActivity(ctx context.Context, projectID, eventID, activityCode string) error {
	if !utils.IsValidUUID(eventID) {
		return apperror.BadRequest("invalid event id")
	}

	ev, err := s.repo.FindByID(ctx, projectID, eventID)
	if err != nil {
		return apperror.Internal(err)
	}
	if ev == nil {
		return apperror.NotFound("event not found")
	}

	deleted, err := s.repo.DeleteActivityLink(ctx, eventID, strings.TrimSpace(activityCode))
	if err != nil {
		return apperror.Internal(err)
	}
	if !deleted {
		return apperror.NotFound("activity link not found")
	}
	return nil
}
