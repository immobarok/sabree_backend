package projects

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

func (s *Service) Create(ctx context.Context, req CreateRequest, actor *middleware.AuthClaims) (*Project, error) {
	if !actor.IsSabreStaff {
		return nil, apperror.Forbidden("only SABRE staff can create projects")
	}

	req.Code = strings.TrimSpace(req.Code)
	req.Name = strings.TrimSpace(req.Name)

	slug := utils.Slugify(req.Slug)
	if slug == "" {
		slug = utils.Slugify(req.Name)
	}
	if slug == "" {
		return nil, apperror.BadRequest("invalid project slug")
	}

	req.PackageTier = utils.DefaultString(req.PackageTier, "remote_planner_monthly")
	req.PlanningSoftware = utils.DefaultString(req.PlanningSoftware, "asta_powerproject")
	req.Timezone = utils.DefaultString(req.Timezone, "Europe/London")
	req.WorkingWeek = utils.DefaultString(req.WorkingWeek, "Mon to Fri")
	req.LanguageCode = utils.DefaultString(req.LanguageCode, "en-GB")

	cutoffDay := int16(5)
	if req.ReportingCutoffDay != nil {
		cutoffDay = *req.ReportingCutoffDay
	}

	project, err := s.repo.Create(ctx, req, slug, cutoffDay)
	if err != nil {
		if errors.Is(err, ErrSlugConflict) {
			return nil, apperror.Conflict("project slug already exists in this organization")
		}
		if errors.Is(err, ErrForeignKey) {
			return nil, apperror.BadRequest("invalid organization_id or lead_planner_user_id")
		}
		return nil, apperror.Internal(err)
	}

	return project, nil
}

func (s *Service) List(ctx context.Context, orgID *string, includeArchived bool, p pagination.Params, actor *middleware.AuthClaims) ([]Project, pagination.Meta, error) {
	if orgID != nil && !utils.IsValidUUID(*orgID) {
		return nil, pagination.Meta{}, apperror.BadRequest("invalid organization_id")
	}

	var (
		items []Project
		total int64
		err   error
	)

	if actor.IsSabreStaff {
		items, total, err = s.repo.ListAll(ctx, orgID, includeArchived, p.Limit, p.Offset())
	} else {
		items, total, err = s.repo.ListByUser(ctx, actor.UserID, orgID, includeArchived, p.Limit, p.Offset())
	}
	if err != nil {
		return nil, pagination.Meta{}, apperror.Internal(err)
	}

	return items, pagination.NewMeta(p.Page, p.Limit, total), nil
}

func (s *Service) GetByID(ctx context.Context, id string, actor *middleware.AuthClaims) (*Project, error) {
	if !utils.IsValidUUID(id) {
		return nil, apperror.BadRequest("invalid project id")
	}

	if err := s.requireProjectAccess(ctx, id, actor, false); err != nil {
		return nil, err
	}

	project, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return nil, apperror.Internal(err)
	}
	if project == nil {
		return nil, apperror.NotFound("project not found")
	}

	return project, nil
}

func (s *Service) Update(ctx context.Context, id string, req UpdateRequest, actor *middleware.AuthClaims) (*Project, error) {
	if !utils.IsValidUUID(id) {
		return nil, apperror.BadRequest("invalid project id")
	}

	if err := s.requireProjectAccess(ctx, id, actor, true); err != nil {
		return nil, err
	}

	if !actor.IsSabreStaff && (req.DeepAnalysisEnabled != nil || req.MonthlyAnalysisLimit != nil || req.MonthlyDeepAnalysisLimit != nil || req.InboundEmail != nil) {
		return nil, apperror.Forbidden("only SABRE staff can update AI limits, deep analysis lock, or inbound email")
	}

	req.Code = utils.TrimPtr(req.Code)
	req.Name = utils.TrimPtr(req.Name)
	req.InboundEmail = utils.TrimPtr(req.InboundEmail)

	project, err := s.repo.Update(ctx, id, req)
	if err != nil {
		if errors.Is(err, ErrSlugConflict) {
			return nil, apperror.Conflict("inbound email is already assigned to another project")
		}
		if errors.Is(err, ErrForeignKey) {
			return nil, apperror.BadRequest("invalid lead_planner_user_id")
		}
		return nil, apperror.Internal(err)
	}
	if project == nil {
		return nil, apperror.NotFound("project not found")
	}

	return project, nil
}

func (s *Service) Delete(ctx context.Context, id string, actor *middleware.AuthClaims) error {
	if !actor.IsSabreStaff {
		return apperror.Forbidden("only SABRE staff can delete projects")
	}
	if !utils.IsValidUUID(id) {
		return apperror.BadRequest("invalid project id")
	}

	deleted, err := s.repo.Delete(ctx, id)
	if err != nil {
		return apperror.Internal(err)
	}
	if !deleted {
		return apperror.NotFound("project not found")
	}

	return nil
}

func (s *Service) ListMembers(ctx context.Context, projectID string, status *string, actor *middleware.AuthClaims) ([]Member, error) {
	if !utils.IsValidUUID(projectID) {
		return nil, apperror.BadRequest("invalid project id")
	}
	if status != nil {
		switch *status {
		case "invited", "active", "revoked":
		default:
			return nil, apperror.BadRequest("status must be one of: invited, active, revoked")
		}
	}

	if err := s.requireProjectAccess(ctx, projectID, actor, false); err != nil {
		return nil, err
	}

	project, err := s.repo.FindByID(ctx, projectID)
	if err != nil {
		return nil, apperror.Internal(err)
	}
	if project == nil {
		return nil, apperror.NotFound("project not found")
	}

	members, err := s.repo.ListMembers(ctx, projectID, status)
	if err != nil {
		return nil, apperror.Internal(err)
	}
	return members, nil
}

func (s *Service) UpdateMember(ctx context.Context, projectID, userID string, req UpdateMemberRequest, actor *middleware.AuthClaims) (*Member, error) {
	if !utils.IsValidUUID(projectID) {
		return nil, apperror.BadRequest("invalid project id")
	}
	if !utils.IsValidUUID(userID) {
		return nil, apperror.BadRequest("invalid user id")
	}

	if err := s.requireProjectAccess(ctx, projectID, actor, true); err != nil {
		return nil, err
	}

	member, err := s.repo.UpdateMember(ctx, projectID, userID, req)
	if err != nil {
		return nil, apperror.Internal(err)
	}
	if member == nil {
		return nil, apperror.NotFound("project member not found")
	}

	return member, nil
}

func (s *Service) GetNotificationPrefs(ctx context.Context, projectID string, actor *middleware.AuthClaims) (*NotificationPrefs, error) {
	if !utils.IsValidUUID(projectID) {
		return nil, apperror.BadRequest("invalid project id")
	}

	if err := s.requireProjectAccess(ctx, projectID, actor, false); err != nil {
		return nil, err
	}

	prefs, err := s.repo.GetNotificationPrefs(ctx, projectID, actor.UserID)
	if err != nil {
		return nil, apperror.Internal(err)
	}
	return prefs, nil
}

func (s *Service) UpdateNotificationPrefs(ctx context.Context, projectID string, req UpdateNotificationPrefsRequest, actor *middleware.AuthClaims) (*NotificationPrefs, error) {
	if !utils.IsValidUUID(projectID) {
		return nil, apperror.BadRequest("invalid project id")
	}

	if err := s.requireProjectAccess(ctx, projectID, actor, false); err != nil {
		return nil, err
	}

	prefs, err := s.repo.UpsertNotificationPrefs(ctx, projectID, actor.UserID, req)
	if err != nil {
		if errors.Is(err, ErrForeignKey) {
			return nil, apperror.NotFound("project not found")
		}
		return nil, apperror.Internal(err)
	}
	return prefs, nil
}

func (s *Service) GetAIUsage(ctx context.Context, projectID string, actor *middleware.AuthClaims) (*AIUsageSummary, error) {
	if !utils.IsValidUUID(projectID) {
		return nil, apperror.BadRequest("invalid project id")
	}

	if err := s.requireProjectAccess(ctx, projectID, actor, false); err != nil {
		return nil, err
	}

	summary, err := s.repo.GetAIUsageSummary(ctx, projectID)
	if err != nil {
		return nil, apperror.Internal(err)
	}
	if summary == nil {
		return nil, apperror.NotFound("project not found")
	}
	return summary, nil
}

func (s *Service) GetDashboard(ctx context.Context, projectID string, actor *middleware.AuthClaims) (*DashboardSummary, error) {
	if !utils.IsValidUUID(projectID) {
		return nil, apperror.BadRequest("invalid project id")
	}

	if err := s.requireProjectAccess(ctx, projectID, actor, false); err != nil {
		return nil, err
	}

	dash, err := s.repo.GetDashboard(ctx, projectID, actor.UserID)
	if err != nil {
		return nil, apperror.Internal(err)
	}
	if dash == nil {
		return nil, apperror.NotFound("project not found")
	}
	return dash, nil
}

func (s *Service) requireProjectAccess(ctx context.Context, projectID string, actor *middleware.AuthClaims, requireAdmin bool) error {
	if actor.IsSabreStaff {
		return nil
	}

	role, status, ok, err := s.repo.GetMembership(ctx, projectID, actor.UserID)
	if err != nil {
		return apperror.Internal(err)
	}
	if !ok || status != "active" {
		return apperror.Forbidden("access denied")
	}
	if requireAdmin && role != "client_admin" && role != "senior_planner" {
		return apperror.Forbidden("insufficient project permissions")
	}
	return nil
}
