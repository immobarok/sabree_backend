package organization

import (
	"context"
	"errors"
	"regexp"
	"strings"

	"github.com/google/uuid"

	"sabree/internal/middleware"
	"sabree/internal/shared/apperror"
	"sabree/internal/shared/pagination"
)

var nonAlnumRegex = regexp.MustCompile(`[^a-z0-9]+`)

type Service struct {
	repo *Repository
}

func NewService(repo *Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) Create(ctx context.Context, req CreateRequest, actor *middleware.AuthClaims) (*Organization, error) {
	if !actor.IsSabreStaff {
		return nil, apperror.Forbidden("only SABRE staff can create organizations")
	}

	name := strings.TrimSpace(req.Name)
	slug := slugify(req.Slug)
	if slug == "" {
		slug = slugify(name)
	}
	if slug == "" {
		return nil, apperror.BadRequest("invalid organization slug")
	}

	kind := req.Kind
	if kind == "" {
		kind = "contractor"
	}

	org, err := s.repo.Create(ctx, name, slug, kind, req.PackageTier, req.BillingEmail)
	if err != nil {
		if errors.Is(err, ErrSlugConflict) {
			return nil, apperror.Conflict("organization slug already exists")
		}
		return nil, apperror.Internal(err)
	}

	return org, nil
}

func (s *Service) List(ctx context.Context, p pagination.Params, actor *middleware.AuthClaims) ([]Organization, pagination.Meta, error) {
	var (
		orgs  []Organization
		total int64
		err   error
	)

	if actor.IsSabreStaff {
		orgs, total, err = s.repo.ListAll(ctx, p.Limit, p.Offset())
	} else {
		orgs, total, err = s.repo.ListByUser(ctx, actor.UserID, p.Limit, p.Offset())
	}
	if err != nil {
		return nil, pagination.Meta{}, apperror.Internal(err)
	}

	return orgs, pagination.NewMeta(p.Page, p.Limit, total), nil
}

func (s *Service) GetByID(ctx context.Context, id string, actor *middleware.AuthClaims) (*Organization, error) {
	if _, err := uuid.Parse(id); err != nil {
		return nil, apperror.BadRequest("invalid organization id")
	}

	if !actor.IsSabreStaff {
		isMember, _, err := s.repo.GetMembership(ctx, id, actor.UserID)
		if err != nil {
			return nil, apperror.Internal(err)
		}
		if !isMember {
			return nil, apperror.Forbidden("access denied")
		}
	}

	org, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return nil, apperror.Internal(err)
	}
	if org == nil {
		return nil, apperror.NotFound("organization not found")
	}

	return org, nil
}

func (s *Service) Update(ctx context.Context, id string, req UpdateRequest, actor *middleware.AuthClaims) (*Organization, error) {
	if _, err := uuid.Parse(id); err != nil {
		return nil, apperror.BadRequest("invalid organization id")
	}

	if !actor.IsSabreStaff {
		isMember, isOwner, err := s.repo.GetMembership(ctx, id, actor.UserID)
		if err != nil {
			return nil, apperror.Internal(err)
		}
		if !isMember || !isOwner {
			return nil, apperror.Forbidden("only SABRE staff or organization owners can update")
		}
	}

	if req.Name != nil {
		trimmed := strings.TrimSpace(*req.Name)
		req.Name = &trimmed
	}

	org, err := s.repo.Update(ctx, id, req)
	if err != nil {
		return nil, apperror.Internal(err)
	}
	if org == nil {
		return nil, apperror.NotFound("organization not found")
	}

	return org, nil
}

func (s *Service) Delete(ctx context.Context, id string, actor *middleware.AuthClaims) error {
	if !actor.IsSabreStaff {
		return apperror.Forbidden("only SABRE staff can delete organizations")
	}
	if _, err := uuid.Parse(id); err != nil {
		return apperror.BadRequest("invalid organization id")
	}

	deleted, err := s.repo.Delete(ctx, id)
	if err != nil {
		return apperror.Internal(err)
	}
	if !deleted {
		return apperror.NotFound("organization not found")
	}

	return nil
}

func (s *Service) ListMembers(ctx context.Context, id string, actor *middleware.AuthClaims) ([]Member, error) {
	if _, err := uuid.Parse(id); err != nil {
		return nil, apperror.BadRequest("invalid organization id")
	}

	if !actor.IsSabreStaff {
		isMember, _, err := s.repo.GetMembership(ctx, id, actor.UserID)
		if err != nil {
			return nil, apperror.Internal(err)
		}
		if !isMember {
			return nil, apperror.Forbidden("access denied")
		}
	}

	org, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return nil, apperror.Internal(err)
	}
	if org == nil {
		return nil, apperror.NotFound("organization not found")
	}

	members, err := s.repo.ListMembers(ctx, id)
	if err != nil {
		return nil, apperror.Internal(err)
	}
	return members, nil
}

func slugify(s string) string {
	s = strings.ToLower(strings.TrimSpace(s))
	s = nonAlnumRegex.ReplaceAllString(s, "-")
	return strings.Trim(s, "-")
}
