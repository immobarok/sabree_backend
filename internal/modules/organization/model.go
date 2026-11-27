package organization

import "time"

type Organization struct {
	ID           string    `json:"id"`
	Name         string    `json:"name"`
	Slug         string    `json:"slug"`
	Kind         string    `json:"kind"`
	PackageTier  *string   `json:"package_tier,omitempty"`
	BillingEmail *string   `json:"billing_email,omitempty"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

type Member struct {
	UserID       string    `json:"user_id"`
	Email        string    `json:"email"`
	FullName     string    `json:"full_name"`
	JobTitle     *string   `json:"job_title,omitempty"`
	IsSabreStaff bool      `json:"is_sabre_staff"`
	IsOrgOwner   bool      `json:"is_org_owner"`
	JoinedAt     time.Time `json:"joined_at"`
}
