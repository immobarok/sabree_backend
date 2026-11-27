package auth

import "time"

type User struct {
	ID           string
	Email        string
	PasswordHash *string
	FullName     string
	JobTitle     *string
	AvatarURL    *string
	IsSabreStaff bool
	LastSignInAt *time.Time
}
