package user

type UpdateProfileRequest struct {
	FullName  *string `json:"full_name" binding:"omitempty,min=2,max=120"`
	JobTitle  *string `json:"job_title" binding:"omitempty,max=120"`
	Phone     *string `json:"phone" binding:"omitempty,max=40"`
	AvatarURL *string `json:"avatar_url" binding:"omitempty,url,max=500"`
}

type ChangePasswordRequest struct {
	CurrentPassword string `json:"current_password" binding:"required,min=8"`
	NewPassword     string `json:"new_password" binding:"required,min=8,max=128"`
}
