package leads

import (
	"context"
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

func (s *Service) Create(ctx context.Context, req CreateLeadRequest) (*Lead, error) {
	req.Name = strings.TrimSpace(req.Name)
	req.WorkEmail = strings.TrimSpace(req.WorkEmail)
	req.Company = strings.TrimSpace(req.Company)
	req.Phone = utils.TrimPtr(req.Phone)
	req.Notes = utils.TrimPtr(req.Notes)

	lead, err := s.repo.Create(ctx, req)
	if err != nil {
		return nil, apperror.Internal(err)
	}
	return lead, nil
}

func (s *Service) List(ctx context.Context, status *string, p pagination.Params, actor *middleware.AuthClaims) ([]Lead, pagination.Meta, error) {
	if !actor.IsSabreStaff {
		return nil, pagination.Meta{}, apperror.Forbidden("only SABRE staff can view leads")
	}
	if status != nil {
		switch *status {
		case "new", "contacted", "qualified", "closed":
		default:
			return nil, pagination.Meta{}, apperror.BadRequest("status must be new, contacted, qualified, or closed")
		}
	}

	items, total, err := s.repo.List(ctx, status, p.Limit, p.Offset())
	if err != nil {
		return nil, pagination.Meta{}, apperror.Internal(err)
	}
	return items, pagination.NewMeta(p.Page, p.Limit, total), nil
}

func (s *Service) Update(ctx context.Context, id string, req UpdateLeadRequest, actor *middleware.AuthClaims) (*Lead, error) {
	if !actor.IsSabreStaff {
		return nil, apperror.Forbidden("only SABRE staff can update leads")
	}
	if !utils.IsValidUUID(id) {
		return nil, apperror.BadRequest("invalid lead id")
	}

	req.Notes = utils.TrimPtr(req.Notes)

	lead, err := s.repo.Update(ctx, id, req)
	if err != nil {
		return nil, apperror.Internal(err)
	}
	if lead == nil {
		return nil, apperror.NotFound("lead not found")
	}
	return lead, nil
}
