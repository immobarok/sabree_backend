package review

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

func (s *Service) Create(ctx context.Context, projectID string, req CreateProposalRequest) (*ProposalDetail, error) {
	req.ActivityCode = strings.TrimSpace(req.ActivityCode)
	req.ActivityTitle = strings.TrimSpace(req.ActivityTitle)
	req.ProposedFromLabel = strings.TrimSpace(req.ProposedFromLabel)
	req.Subtitle = utils.TrimPtr(req.Subtitle)
	req.ReasonForVariance = utils.TrimPtr(req.ReasonForVariance)

	detail, err := s.repo.Create(ctx, projectID, req)
	if err != nil {
		if errors.Is(err, ErrForeignKey) {
			return nil, apperror.BadRequest("invalid project_id, target_revision_id, or evidence_item_id")
		}
		return nil, apperror.Internal(err)
	}
	return detail, nil
}

func (s *Service) List(ctx context.Context, projectID string, filter ListFilter, p pagination.Params) ([]Proposal, pagination.Meta, error) {
	if filter.Category != nil {
		switch *filter.Category {
		case "ready", "review", "missing":
		default:
			return nil, pagination.Meta{}, apperror.BadRequest("category must be ready, review, or missing")
		}
	}
	if filter.ApprovalState != nil {
		switch *filter.ApprovalState {
		case "pending", "approved", "adjusted", "rejected", "deferred", "clarification_requested":
		default:
			return nil, pagination.Meta{}, apperror.BadRequest("invalid approval_state")
		}
	}

	items, total, err := s.repo.List(ctx, projectID, filter, p.Limit, p.Offset())
	if err != nil {
		return nil, pagination.Meta{}, apperror.Internal(err)
	}
	return items, pagination.NewMeta(p.Page, p.Limit, total), nil
}

func (s *Service) Summary(ctx context.Context, projectID string) (*QueueSummary, error) {
	summary, err := s.repo.Summary(ctx, projectID)
	if err != nil {
		return nil, apperror.Internal(err)
	}
	return summary, nil
}

func (s *Service) GetByID(ctx context.Context, projectID, proposalID string) (*ProposalDetail, error) {
	if !utils.IsValidUUID(proposalID) {
		return nil, apperror.BadRequest("invalid proposal id")
	}

	prop, err := s.repo.FindByID(ctx, projectID, proposalID)
	if err != nil {
		return nil, apperror.Internal(err)
	}
	if prop == nil {
		return nil, apperror.NotFound("proposal not found")
	}

	fields, err := s.repo.ListFields(ctx, proposalID)
	if err != nil {
		return nil, apperror.Internal(err)
	}

	return &ProposalDetail{
		Proposal: prop,
		Fields:   fields,
	}, nil
}

func (s *Service) Decide(ctx context.Context, projectID, proposalID string, req DecisionRequest, actor *middleware.AuthClaims, ipStr string) (*ProposalDetail, error) {
	if !utils.IsValidUUID(proposalID) {
		return nil, apperror.BadRequest("invalid proposal id")
	}

	req.PlannerComment = utils.TrimPtr(req.PlannerComment)

	detail, err := s.repo.Decide(ctx, projectID, proposalID, actor.UserID, ipStr, req)
	if err != nil {
		return nil, apperror.Internal(err)
	}
	if detail == nil {
		return nil, apperror.NotFound("proposal not found")
	}
	return detail, nil
}

func (s *Service) Delete(ctx context.Context, projectID, proposalID string) error {
	if !utils.IsValidUUID(proposalID) {
		return apperror.BadRequest("invalid proposal id")
	}

	deleted, err := s.repo.Delete(ctx, projectID, proposalID)
	if err != nil {
		return apperror.Internal(err)
	}
	if !deleted {
		return apperror.NotFound("proposal not found")
	}
	return nil
}
