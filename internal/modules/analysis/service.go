package analysis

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

func (s *Service) CreateThread(ctx context.Context, projectID string, req CreateThreadRequest, actor *middleware.AuthClaims) (*ThreadDetail, error) {
	req.Title = strings.TrimSpace(req.Title)
	req.InitialMessage = utils.TrimPtr(req.InitialMessage)

	detail, err := s.repo.CreateThread(ctx, projectID, actor.UserID, req)
	if err != nil {
		if errors.Is(err, ErrForeignKey) {
			return nil, apperror.BadRequest("invalid project_id or revision_id")
		}
		return nil, apperror.Internal(err)
	}
	return detail, nil
}

func (s *Service) ListThreads(ctx context.Context, projectID string, mine bool, p pagination.Params, actor *middleware.AuthClaims) ([]Thread, pagination.Meta, error) {
	var userID *string
	if mine {
		id := actor.UserID
		userID = &id
	}

	items, total, err := s.repo.ListThreads(ctx, projectID, userID, p.Limit, p.Offset())
	if err != nil {
		return nil, pagination.Meta{}, apperror.Internal(err)
	}
	return items, pagination.NewMeta(p.Page, p.Limit, total), nil
}

func (s *Service) GetThread(ctx context.Context, projectID, threadID string) (*ThreadDetail, error) {
	if !utils.IsValidUUID(threadID) {
		return nil, apperror.BadRequest("invalid thread id")
	}

	thread, err := s.repo.FindThreadByID(ctx, projectID, threadID)
	if err != nil {
		return nil, apperror.Internal(err)
	}
	if thread == nil {
		return nil, apperror.NotFound("analysis thread not found")
	}

	messages, err := s.repo.ListMessages(ctx, threadID)
	if err != nil {
		return nil, apperror.Internal(err)
	}

	return &ThreadDetail{
		Thread:   thread,
		Messages: messages,
	}, nil
}

func (s *Service) AddMessage(ctx context.Context, projectID, threadID string, req CreateMessageRequest) (*Message, error) {
	if !utils.IsValidUUID(threadID) {
		return nil, apperror.BadRequest("invalid thread id")
	}

	thread, err := s.repo.FindThreadByID(ctx, projectID, threadID)
	if err != nil {
		return nil, apperror.Internal(err)
	}
	if thread == nil {
		return nil, apperror.NotFound("analysis thread not found")
	}

	req.Role = utils.DefaultString(req.Role, "user")
	req.Content = strings.TrimSpace(req.Content)

	msg, err := s.repo.AddMessage(ctx, threadID, req)
	if err != nil {
		return nil, apperror.Internal(err)
	}
	return msg, nil
}

func (s *Service) DeleteThread(ctx context.Context, projectID, threadID string, actor *middleware.AuthClaims, projectRole string) error {
	if !utils.IsValidUUID(threadID) {
		return apperror.BadRequest("invalid thread id")
	}

	thread, err := s.repo.FindThreadByID(ctx, projectID, threadID)
	if err != nil {
		return apperror.Internal(err)
	}
	if thread == nil {
		return apperror.NotFound("analysis thread not found")
	}

	isOwner := thread.UserID != nil && *thread.UserID == actor.UserID
	isAdmin := actor.IsSabreStaff || projectRole == "senior_planner" || projectRole == "client_admin"
	if !isOwner && !isAdmin {
		return apperror.Forbidden("insufficient permissions to delete this thread")
	}

	deleted, err := s.repo.DeleteThread(ctx, projectID, threadID)
	if err != nil {
		return apperror.Internal(err)
	}
	if !deleted {
		return apperror.NotFound("analysis thread not found")
	}
	return nil
}

func (s *Service) CreatePlannerRequest(ctx context.Context, projectID string, req CreatePlannerRequestDTO, actor *middleware.AuthClaims) (*PlannerRequest, error) {
	req.Topic = strings.TrimSpace(req.Topic)
	req.Message = strings.TrimSpace(req.Message)

	pr, err := s.repo.CreatePlannerRequest(ctx, projectID, actor.UserID, req)
	if err != nil {
		if errors.Is(err, ErrForeignKey) {
			return nil, apperror.BadRequest("invalid project_id or scenario_id")
		}
		return nil, apperror.Internal(err)
	}
	return pr, nil
}

func (s *Service) ListPlannerRequests(ctx context.Context, projectID string, status *string, p pagination.Params) ([]PlannerRequest, pagination.Meta, error) {
	if status != nil {
		switch *status {
		case "open", "in_review", "replied", "closed":
		default:
			return nil, pagination.Meta{}, apperror.BadRequest("status must be open, in_review, replied, or closed")
		}
	}

	items, total, err := s.repo.ListPlannerRequests(ctx, projectID, status, p.Limit, p.Offset())
	if err != nil {
		return nil, pagination.Meta{}, apperror.Internal(err)
	}
	return items, pagination.NewMeta(p.Page, p.Limit, total), nil
}

func (s *Service) GetPlannerRequest(ctx context.Context, projectID, requestID string) (*PlannerRequest, error) {
	if !utils.IsValidUUID(requestID) {
		return nil, apperror.BadRequest("invalid planner request id")
	}

	pr, err := s.repo.FindPlannerRequestByID(ctx, projectID, requestID)
	if err != nil {
		return nil, apperror.Internal(err)
	}
	if pr == nil {
		return nil, apperror.NotFound("planner request not found")
	}
	return pr, nil
}

func (s *Service) UpdatePlannerRequest(ctx context.Context, projectID, requestID string, req UpdatePlannerRequestDTO) (*PlannerRequest, error) {
	if !utils.IsValidUUID(requestID) {
		return nil, apperror.BadRequest("invalid planner request id")
	}

	req.PlannerReply = utils.TrimPtr(req.PlannerReply)

	pr, err := s.repo.UpdatePlannerRequest(ctx, projectID, requestID, req)
	if err != nil {
		if errors.Is(err, ErrForeignKey) {
			return nil, apperror.BadRequest("invalid assigned_to user id")
		}
		return nil, apperror.Internal(err)
	}
	if pr == nil {
		return nil, apperror.NotFound("planner request not found")
	}
	return pr, nil
}

func (s *Service) DeletePlannerRequest(ctx context.Context, projectID, requestID string) error {
	if !utils.IsValidUUID(requestID) {
		return apperror.BadRequest("invalid planner request id")
	}

	deleted, err := s.repo.DeletePlannerRequest(ctx, projectID, requestID)
	if err != nil {
		return apperror.Internal(err)
	}
	if !deleted {
		return apperror.NotFound("planner request not found")
	}
	return nil
}
