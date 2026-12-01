package scenarios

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

func (s *Service) Create(ctx context.Context, projectID string, req CreateScenarioRequest, actor *middleware.AuthClaims) (*ScenarioDetail, error) {
	req.Name = strings.TrimSpace(req.Name)
	req.InputSummary = strings.TrimSpace(req.InputSummary)
	req.ResultNarrative = utils.TrimPtr(req.ResultNarrative)

	detail, err := s.repo.Create(ctx, projectID, actor.UserID, req)
	if err != nil {
		if errors.Is(err, ErrForeignKey) {
			return nil, apperror.BadRequest("invalid project_id or base_revision_id")
		}
		return nil, apperror.Internal(err)
	}
	return detail, nil
}

func (s *Service) List(ctx context.Context, projectID string, savedOnly bool, p pagination.Params) ([]Scenario, pagination.Meta, error) {
	items, total, err := s.repo.List(ctx, projectID, savedOnly, p.Limit, p.Offset())
	if err != nil {
		return nil, pagination.Meta{}, apperror.Internal(err)
	}
	return items, pagination.NewMeta(p.Page, p.Limit, total), nil
}

func (s *Service) GetByID(ctx context.Context, projectID, scenarioID string, onlyMoved bool) (*ScenarioDetail, error) {
	if !utils.IsValidUUID(scenarioID) {
		return nil, apperror.BadRequest("invalid scenario id")
	}

	sc, err := s.repo.FindByID(ctx, projectID, scenarioID)
	if err != nil {
		return nil, apperror.Internal(err)
	}
	if sc == nil {
		return nil, apperror.NotFound("scenario not found")
	}

	inputs, err := s.repo.ListInputs(ctx, scenarioID)
	if err != nil {
		return nil, apperror.Internal(err)
	}

	results, err := s.repo.ListResults(ctx, scenarioID, onlyMoved)
	if err != nil {
		return nil, apperror.Internal(err)
	}

	return &ScenarioDetail{
		Scenario: sc,
		Inputs:   inputs,
		Results:  results,
	}, nil
}

func (s *Service) Update(ctx context.Context, projectID, scenarioID string, req UpdateScenarioRequest) (*Scenario, error) {
	if !utils.IsValidUUID(scenarioID) {
		return nil, apperror.BadRequest("invalid scenario id")
	}

	req.Name = utils.TrimPtr(req.Name)
	req.ResultNarrative = utils.TrimPtr(req.ResultNarrative)

	sc, err := s.repo.Update(ctx, projectID, scenarioID, req)
	if err != nil {
		return nil, apperror.Internal(err)
	}
	if sc == nil {
		return nil, apperror.NotFound("scenario not found")
	}
	return sc, nil
}

func (s *Service) Delete(ctx context.Context, projectID, scenarioID string) error {
	if !utils.IsValidUUID(scenarioID) {
		return apperror.BadRequest("invalid scenario id")
	}

	deleted, err := s.repo.Delete(ctx, projectID, scenarioID)
	if err != nil {
		return apperror.Internal(err)
	}
	if !deleted {
		return apperror.NotFound("scenario not found")
	}
	return nil
}
