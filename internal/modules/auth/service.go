package auth

import (
	"context"
	"net/netip"
	"strings"
	"time"

	"sabree/internal/middleware"
	"sabree/internal/shared/apperror"
	"sabree/pkg/security"
)

type Service struct {
	repo       *Repository
	sessionTTL time.Duration
}

func NewService(repo *Repository, sessionTTL time.Duration) *Service {
	if sessionTTL <= 0 {
		sessionTTL = 7 * 24 * time.Hour
	}
	return &Service{
		repo:       repo,
		sessionTTL: sessionTTL,
	}
}

func (s *Service) Login(ctx context.Context, req LoginRequest, ipStr, userAgent string) (*LoginResponse, error) {
	email := strings.TrimSpace(req.Email)

	user, err := s.repo.FindUserByEmail(ctx, email)
	if err != nil {
		return nil, apperror.Internal(err)
	}
	if user == nil || user.PasswordHash == nil {
		return nil, apperror.Unauthorized("invalid email or password")
	}

	ok, err := security.VerifyPassword(req.Password, *user.PasswordHash)
	if err != nil || !ok {
		return nil, apperror.Unauthorized("invalid email or password")
	}

	rawToken, err := security.GenerateToken(32)
	if err != nil {
		return nil, apperror.Internal(err)
	}

	tokenHash := security.HashToken(rawToken)
	expiresAt := time.Now().UTC().Add(s.sessionTTL)

	var ipAddr *netip.Addr
	if parsed, err := netip.ParseAddr(ipStr); err == nil {
		ipAddr = &parsed
	}

	if err := s.repo.CreateSession(ctx, user.ID, tokenHash, ipAddr, userAgent, expiresAt); err != nil {
		return nil, apperror.Internal(err)
	}

	_ = s.repo.UpdateLastSignIn(ctx, user.ID)

	return &LoginResponse{
		Token:     rawToken,
		ExpiresAt: expiresAt,
		User: UserResponse{
			ID:           user.ID,
			Email:        user.Email,
			FullName:     user.FullName,
			JobTitle:     user.JobTitle,
			AvatarURL:    user.AvatarURL,
			IsSabreStaff: user.IsSabreStaff,
		},
	}, nil
}

func (s *Service) ValidateToken(ctx context.Context, rawToken string) (*middleware.AuthClaims, error) {
	user, err := s.repo.FindActiveUserByTokenHash(ctx, security.HashToken(rawToken))
	if err != nil {
		return nil, apperror.Internal(err)
	}
	if user == nil {
		return nil, apperror.Unauthorized("invalid or expired session")
	}

	return &middleware.AuthClaims{
		UserID:       user.ID,
		Email:        user.Email,
		FullName:     user.FullName,
		JobTitle:     user.JobTitle,
		AvatarURL:    user.AvatarURL,
		IsSabreStaff: user.IsSabreStaff,
	}, nil
}

func (s *Service) Logout(ctx context.Context, rawToken string) error {
	if rawToken == "" {
		return nil
	}
	if err := s.repo.RevokeSession(ctx, security.HashToken(rawToken)); err != nil {
		return apperror.Internal(err)
	}
	return nil
}
