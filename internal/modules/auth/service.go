package auth

import (
	"context"
	"fmt"
	"net/netip"
	"net/url"
	"strings"
	"time"

	"sabree/internal/infrastructure/mailer"
	"sabree/internal/middleware"
	"sabree/internal/shared/apperror"
	"sabree/pkg/security"
)

const (
	inviteTokenTTL = 48 * time.Hour
	resetTokenTTL  = time.Hour
)

type Service struct {
	repo        *Repository
	mailer      mailer.Mailer
	frontendURL string
	sessionTTL  time.Duration
}

func NewService(repo *Repository, mail mailer.Mailer, frontendURL string, sessionTTL time.Duration) *Service {
	if sessionTTL <= 0 {
		sessionTTL = 7 * 24 * time.Hour
	}
	return &Service{
		repo:        repo,
		mailer:      mail,
		frontendURL: strings.TrimRight(frontendURL, "/"),
		sessionTTL:  sessionTTL,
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

func (s *Service) Invite(ctx context.Context, req InviteRequest, inviter *middleware.AuthClaims) (*InviteResponse, error) {
	req.Email = strings.TrimSpace(req.Email)
	req.FullName = strings.TrimSpace(req.FullName)

	rawToken, err := security.GenerateToken(32)
	if err != nil {
		return nil, apperror.Internal(err)
	}

	expiresAt := time.Now().UTC().Add(inviteTokenTTL)
	userID, err := s.repo.CreateInvite(ctx, req, inviter.UserID, security.HashToken(rawToken), expiresAt)
	if err != nil {
		return nil, apperror.Internal(err)
	}

	inviteLink := fmt.Sprintf("%s/accept-invite?token=%s", s.frontendURL, url.QueryEscape(rawToken))
	emailHTML := mailer.RenderInviteEmail(req.FullName, inviter.FullName, inviteLink)

	if err := s.mailer.Send(ctx, req.Email, "You're invited to SABRE", emailHTML); err != nil {
		return nil, apperror.Internal(err)
	}

	return &InviteResponse{
		UserID:    userID,
		Email:     req.Email,
		ExpiresAt: expiresAt,
	}, nil
}

func (s *Service) AcceptInvite(ctx context.Context, req AcceptInviteRequest) error {
	passwordHash, err := security.HashPassword(req.Password)
	if err != nil {
		return apperror.Internal(err)
	}

	accepted, err := s.repo.AcceptInvite(ctx, security.HashToken(strings.TrimSpace(req.Token)), passwordHash)
	if err != nil {
		return apperror.Internal(err)
	}
	if !accepted {
		return apperror.BadRequest("invalid or expired invite token")
	}

	return nil
}

func (s *Service) ForgotPassword(ctx context.Context, req ForgotPasswordRequest) error {
	email := strings.TrimSpace(req.Email)
	user, err := s.repo.FindUserByEmail(ctx, email)
	if err != nil {
		return apperror.Internal(err)
	}
	if user == nil {
		return nil
	}

	rawToken, err := security.GenerateToken(32)
	if err != nil {
		return apperror.Internal(err)
	}

	expiresAt := time.Now().UTC().Add(resetTokenTTL)
	if err := s.repo.CreatePasswordResetToken(ctx, user.ID, security.HashToken(rawToken), expiresAt); err != nil {
		return apperror.Internal(err)
	}

	resetLink := fmt.Sprintf("%s/reset-password?token=%s", s.frontendURL, url.QueryEscape(rawToken))
	emailHTML := mailer.RenderPasswordResetEmail(user.FullName, resetLink)

	if err := s.mailer.Send(ctx, user.Email, "Reset your SABRE password", emailHTML); err != nil {
		return apperror.Internal(err)
	}
	return nil
}

func (s *Service) ResetPassword(ctx context.Context, req ResetPasswordRequest) error {
	passwordHash, err := security.HashPassword(req.Password)
	if err != nil {
		return apperror.Internal(err)
	}

	ok, err := s.repo.ResetPassword(ctx, security.HashToken(strings.TrimSpace(req.Token)), passwordHash)
	if err != nil {
		return apperror.Internal(err)
	}
	if !ok {
		return apperror.BadRequest("invalid or expired reset token")
	}
	return nil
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
