package auth

import "time"

type LoginRequest struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required,min=8"`
}

type InviteRequest struct {
	Email          string  `json:"email" binding:"required,email"`
	FullName       string  `json:"full_name" binding:"required,min=2,max=120"`
	JobTitle       *string `json:"job_title"`
	OrganizationID *string `json:"organization_id" binding:"omitempty,uuid"`
	ProjectID      *string `json:"project_id" binding:"omitempty,uuid"`
	ProjectRole    *string `json:"project_role"`
	AccessRole     string  `json:"access_role" binding:"omitempty,oneof=client_admin can_ask_and_review read_only uploads_only senior_planner"`
}

type InviteResponse struct {
	UserID    string    `json:"user_id"`
	Email     string    `json:"email"`
	ExpiresAt time.Time `json:"expires_at"`
}

type AcceptInviteRequest struct {
	Token    string `json:"token" binding:"required"`
	Password string `json:"password" binding:"required,min=8,max=128"`
}

type ForgotPasswordRequest struct {
	Email string `json:"email" binding:"required,email"`
}

type ResetPasswordRequest struct {
	Token    string `json:"token" binding:"required"`
	Password string `json:"password" binding:"required,min=8,max=128"`
}

type UserResponse struct {
	ID           string  `json:"id"`
	Email        string  `json:"email"`
	FullName     string  `json:"full_name"`
	JobTitle     *string `json:"job_title,omitempty"`
	AvatarURL    *string `json:"avatar_url,omitempty"`
	IsSabreStaff bool    `json:"is_sabre_staff"`
}

type LoginResponse struct {
	Token     string       `json:"token"`
	ExpiresAt time.Time    `json:"expires_at"`
	User      UserResponse `json:"user"`
}
