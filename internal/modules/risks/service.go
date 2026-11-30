package risks

import (
	"context"
	"errors"
	"strings"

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

func (s *Service) Create(ctx context.Context, projectID string, req CreateRequest, actor *middleware.AuthClaims) (*Risk, error) {
	req.Code = strings.TrimSpace(req.Code)
	req.Title = strings.TrimSpace(req.Title)
	req.Assessment = strings.TrimSpace(req.Assessment)
	req.Kind = utils.DefaultString(req.Kind, "risk")
	req.Severity = utils.DefaultString(req.Severity, "medium")
	req.Status = utils.DefaultString(req.Status, "open")
	req.PrimaryActivityCode = utils.TrimPtr(req.PrimaryActivityCode)
	req.OwnerRole = utils.TrimPtr(req.OwnerRole)

	item, err := s.repo.Create(ctx, projectID, actor.UserID, req)
	if err != nil {
		if errors.Is(err, ErrConflict) {
			return nil, apperror.Conflict("risk code already exists in this project")
		}
		if errors.Is(err, ErrForeignKey) {
			return nil, apperror.BadRequest("invalid project_id or owner_user_id")
		}
		return nil, apperror.Internal(err)
	}
	return item, nil
}

func (s *Service) List(ctx context.Context, projectID string, filter ListFilter, p pagination.Params) ([]Risk, pagination.Meta, error) {
	if filter.Kind != nil {
		switch *filter.Kind {
		case "risk", "opportunity":
		default:
			return nil, pagination.Meta{}, apperror.BadRequest("kind must be risk or opportunity")
		}
	}
	if filter.Severity != nil {
		switch *filter.Severity {
		case "high", "medium", "low":
		default:
			return nil, pagination.Meta{}, apperror.BadRequest("severity must be high, medium, or low")
		}
	}
	if filter.Status != nil {
		switch *filter.Status {
		case "open", "monitoring", "assessing", "closed":
		default:
			return nil, pagination.Meta{}, apperror.BadRequest("invalid risk status")
		}
	}

	items, total, err := s.repo.List(ctx, projectID, filter, p.Limit, p.Offset())
	if err != nil {
		return nil, pagination.Meta{}, apperror.Internal(err)
	}
	return items, pagination.NewMeta(p.Page, p.Limit, total), nil
}

func (s *Service) GetByID(ctx context.Context, projectID, riskID string) (*RiskDetail, error) {
	if !utils.IsValidUUID(riskID) {
		return nil, apperror.BadRequest("invalid risk id")
	}

	item, err := s.repo.FindByID(ctx, projectID, riskID)
	if err != nil {
		return nil, apperror.Internal(err)
	}
	if item == nil {
		return nil, apperror.NotFound("risk not found")
	}

	impacts, err := s.repo.ListImpacts(ctx, riskID)
	if err != nil {
		return nil, apperror.Internal(err)
	}

	history, err := s.repo.ListHistory(ctx, riskID)
	if err != nil {
		return nil, apperror.Internal(err)
	}

	return &RiskDetail{
		Risk:    item,
		Impacts: impacts,
		History: history,
	}, nil
}

func (s *Service) Update(ctx context.Context, projectID, riskID string, req UpdateRequest) (*Risk, error) {
	if !utils.IsValidUUID(riskID) {
		return nil, apperror.BadRequest("invalid risk id")
	}

	req.Title = utils.TrimPtr(req.Title)
	req.Assessment = utils.TrimPtr(req.Assessment)
	req.PrimaryActivityCode = utils.TrimPtr(req.PrimaryActivityCode)
	req.OwnerRole = utils.TrimPtr(req.OwnerRole)

	item, err := s.repo.Update(ctx, projectID, riskID, req)
	if err != nil {
		if errors.Is(err, ErrForeignKey) {
			return nil, apperror.BadRequest("invalid owner_user_id")
		}
		return nil, apperror.Internal(err)
	}
	if item == nil {
		return nil, apperror.NotFound("risk not found")
	}
	return item, nil
}

func (s *Service) Delete(ctx context.Context, projectID, riskID string) error {
	if !utils.IsValidUUID(riskID) {
		return apperror.BadRequest("invalid risk id")
	}

	deleted, err := s.repo.Delete(ctx, projectID, riskID)
	if err != nil {
		return apperror.Internal(err)
	}
	if !deleted {
		return apperror.NotFound("risk not found")
	}
	return nil
}

func (s *Service) UpsertImpact(ctx context.Context, projectID, riskID string, req UpsertImpactRequest) (*ActivityImpact, error) {
	if !utils.IsValidUUID(riskID) {
		return nil, apperror.BadRequest("invalid risk id")
	}

	item, err := s.repo.FindByID(ctx, projectID, riskID)
	if err != nil {
		return nil, apperror.Internal(err)
	}
	if item == nil {
		return nil, apperror.NotFound("risk not found")
	}

	req.ActivityCode = strings.TrimSpace(req.ActivityCode)
	req.ActivityName = strings.TrimSpace(req.ActivityName)

	imp, err := s.repo.UpsertImpact(ctx, riskID, req)
	if err != nil {
		return nil, apperror.Internal(err)
	}
	return imp, nil
}

func (s *Service) ListImpacts(ctx context.Context, projectID, riskID string) ([]ActivityImpact, error) {
	if !utils.IsValidUUID(riskID) {
		return nil, apperror.BadRequest("invalid risk id")
	}

	item, err := s.repo.FindByID(ctx, projectID, riskID)
	if err != nil {
		return nil, apperror.Internal(err)
	}
	if item == nil {
		return nil, apperror.NotFound("risk not found")
	}

	impacts, err := s.repo.ListImpacts(ctx, riskID)
	if err != nil {
		return nil, apperror.Internal(err)
	}
	return impacts, nil
}

func (s *Service) DeleteImpact(ctx context.Context, projectID, riskID, activityCode string) error {
	if !utils.IsValidUUID(riskID) {
		return apperror.BadRequest("invalid risk id")
	}

	item, err := s.repo.FindByID(ctx, projectID, riskID)
	if err != nil {
		return apperror.Internal(err)
	}
	if item == nil {
		return apperror.NotFound("risk not found")
	}

	deleted, err := s.repo.DeleteImpact(ctx, riskID, strings.TrimSpace(activityCode))
	if err != nil {
		return apperror.Internal(err)
	}
	if !deleted {
		return apperror.NotFound("activity impact not found")
	}
	return nil
}

func (s *Service) AddHistory(ctx context.Context, projectID, riskID string, req AddHistoryRequest, actor *middleware.AuthClaims) (*HistoryEntry, error) {
	if !utils.IsValidUUID(riskID) {
		return nil, apperror.BadRequest("invalid risk id")
	}

	item, err := s.repo.FindByID(ctx, projectID, riskID)
	if err != nil {
		return nil, apperror.Internal(err)
	}
	if item == nil {
		return nil, apperror.NotFound("risk not found")
	}

	req.Description = strings.TrimSpace(req.Description)

	entry, err := s.repo.AddHistory(ctx, riskID, actor.UserID, req)
	if err != nil {
		return nil, apperror.Internal(err)
	}
	return entry, nil
}

func (s *Service) ListHistory(ctx context.Context, projectID, riskID string) ([]HistoryEntry, error) {
	if !utils.IsValidUUID(riskID) {
		return nil, apperror.BadRequest("invalid risk id")
	}

	item, err := s.repo.FindByID(ctx, projectID, riskID)
	if err != nil {
		return nil, apperror.Internal(err)
	}
	if item == nil {
		return nil, apperror.NotFound("risk not found")
	}

	entries, err := s.repo.ListHistory(ctx, riskID)
	if err != nil {
		return nil, apperror.Internal(err)
	}
	return entries, nil
}
