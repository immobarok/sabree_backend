package user

import (
	"context"

	"sabree/internal/middleware"
	"sabree/internal/shared/apperror"
	"sabree/internal/shared/pagination"
	"sabree/pkg/security"
	"sabree/pkg/utils"
)

type Service struct {
	repo *Repository
}

func NewService(repo *Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) GetMe(ctx context.Context, actor *middleware.AuthClaims) (*Profile, error) {
	p, err := s.repo.FindByID(ctx, actor.UserID)
	if err != nil {
		return nil, apperror.Internal(err)
	}
	if p == nil {
		return nil, apperror.NotFound("user not found")
	}
	return p, nil
}

func (s *Service) UpdateMe(ctx context.Context, req UpdateProfileRequest, actor *middleware.AuthClaims) (*Profile, error) {
	req.FullName = utils.TrimPtr(req.FullName)
	req.JobTitle = utils.TrimPtr(req.JobTitle)
	req.Phone = utils.TrimPtr(req.Phone)
	req.AvatarURL = utils.TrimPtr(req.AvatarURL)

	p, err := s.repo.UpdateProfile(ctx, actor.UserID, req)
	if err != nil {
		return nil, apperror.Internal(err)
	}
	if p == nil {
		return nil, apperror.NotFound("user not found")
	}
	return p, nil
}

func (s *Service) ChangePassword(ctx context.Context, req ChangePasswordRequest, actor *middleware.AuthClaims) error {
	currentHash, err := s.repo.GetPasswordHash(ctx, actor.UserID)
	if err != nil {
		return apperror.Internal(err)
	}
	if currentHash == nil {
		return apperror.BadRequest("password is not set for this account")
	}

	ok, err := security.VerifyPassword(req.CurrentPassword, *currentHash)
	if err != nil || !ok {
		return apperror.Unauthorized("current password is incorrect")
	}

	newHash, err := security.HashPassword(req.NewPassword)
	if err != nil {
		return apperror.Internal(err)
	}

	if err := s.repo.UpdatePasswordHash(ctx, actor.UserID, newHash); err != nil {
		return apperror.Internal(err)
	}
	return nil
}

func (s *Service) List(ctx context.Context, search *string, p pagination.Params, actor *middleware.AuthClaims) ([]Profile, pagination.Meta, error) {
	if !actor.IsSabreStaff {
		return nil, pagination.Meta{}, apperror.Forbidden("only SABRE staff can list all users")
	}

	items, total, err := s.repo.List(ctx, search, p.Limit, p.Offset())
	if err != nil {
		return nil, pagination.Meta{}, apperror.Internal(err)
	}
	return items, pagination.NewMeta(p.Page, p.Limit, total), nil
}
