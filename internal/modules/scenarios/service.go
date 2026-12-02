package scenarios

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"sabree/internal/domain/cpm"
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

func (s *Service) Simulate(ctx context.Context, projectID string, req SimulateScenarioRequest, actor *middleware.AuthClaims) (*ScenarioDetail, error) {
	revisionID, nodes, links, err := s.repo.LoadRevisionGraph(ctx, projectID, req.BaseRevisionID)
	if err != nil {
		return nil, apperror.Internal(err)
	}
	if revisionID == "" {
		return nil, apperror.NotFound("base programme revision not found")
	}

	overrides := make([]cpm.Override, 0, len(req.Inputs))
	summaryParts := make([]string, 0, len(req.Inputs))
	for _, in := range req.Inputs {
		code := strings.TrimSpace(in.ActivityCode)
		overrides = append(overrides, cpm.Override{
			ActivityCode:      code,
			DurationDeltaDays: in.DurationDeltaDays,
			StartShiftDays:    in.StartShiftDays,
		})
		summaryParts = append(summaryParts, fmt.Sprintf("%s (dur %+dd, start %+dd)", code, in.DurationDeltaDays, in.StartShiftDays))
	}

	sim, err := cpm.Simulate(nodes, links, overrides)
	if err != nil {
		if errors.Is(err, cpm.ErrEmptyGraph) || errors.Is(err, cpm.ErrCycleDetected) {
			return nil, apperror.BadRequest(err.Error())
		}
		return nil, apperror.Internal(err)
	}

	name := utils.DefaultString(req.Name, "What-If Simulation")
	inputSummary := utils.DefaultString(req.InputSummary, strings.Join(summaryParts, "; "))
	baseComp := sim.BaseCompletionDate.Format("2006-01-02")
	scenComp := sim.ScenarioCompletionDate.Format("2006-01-02")

	resultItems := make([]ResultItem, 0, len(sim.Results))
	modelResults := make([]ScenarioResult, 0, len(sim.Results))
	for _, r := range sim.Results {
		bs := r.BaseStart.Format("2006-01-02")
		bf := r.BaseFinish.Format("2006-01-02")
		ss := r.ScenarioStart.Format("2006-01-02")
		sf := r.ScenarioFinish.Format("2006-01-02")

		resultItems = append(resultItems, ResultItem{
			ActivityCode:       r.ActivityCode,
			ActivityName:       r.ActivityName,
			IsMilestone:        r.IsMilestone,
			ImpactStatus:       r.ImpactStatus,
			BaseStart:          &bs,
			BaseFinish:         bf,
			ScenarioStart:      &ss,
			ScenarioFinish:     sf,
			FinishVarianceDays: r.FinishVarianceDays,
		})
		modelResults = append(modelResults, ScenarioResult{
			ActivityCode:       r.ActivityCode,
			ActivityName:       r.ActivityName,
			IsMilestone:        r.IsMilestone,
			ImpactStatus:       r.ImpactStatus,
			BaseStart:          &bs,
			BaseFinish:         bf,
			ScenarioStart:      &ss,
			ScenarioFinish:     sf,
			FinishVarianceDays: r.FinishVarianceDays,
		})
	}

	if req.Save {
		return s.Create(ctx, projectID, CreateScenarioRequest{
			BaseRevisionID:          revisionID,
			Name:                    name,
			InputSummary:            inputSummary,
			BaseCompletionDate:      baseComp,
			ScenarioCompletionDate:  scenComp,
			CompletionVarianceDays:  sim.CompletionVarianceDays,
			FloatAbsorbedDays:       sim.FloatAbsorbedDays,
			ActivitiesAffectedCount: sim.ActivitiesAffectedCount,
			MilestonesAffectedCount: sim.MilestonesAffectedCount,
			IsSaved:                 true,
			Inputs:                  req.Inputs,
			Results:                 resultItems,
		}, actor)
	}

	modelInputs := make([]ScenarioInput, 0, len(req.Inputs))
	for _, in := range req.Inputs {
		modelInputs = append(modelInputs, ScenarioInput{
			ActivityCode:      strings.TrimSpace(in.ActivityCode),
			DurationDeltaDays: in.DurationDeltaDays,
			StartShiftDays:    in.StartShiftDays,
			Note:              in.Note,
		})
	}

	return &ScenarioDetail{
		Scenario: &Scenario{
			ProjectID:               projectID,
			BaseRevisionID:          revisionID,
			CreatedBy:               &actor.UserID,
			Name:                    name,
			InputSummary:            inputSummary,
			BaseCompletionDate:      baseComp,
			ScenarioCompletionDate:  scenComp,
			CompletionVarianceDays:  sim.CompletionVarianceDays,
			FloatAbsorbedDays:       sim.FloatAbsorbedDays,
			ActivitiesAffectedCount: sim.ActivitiesAffectedCount,
			MilestonesAffectedCount: sim.MilestonesAffectedCount,
		},
		Inputs:  modelInputs,
		Results: modelResults,
	}, nil
}
