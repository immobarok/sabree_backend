package organization

type CreateRequest struct {
	Name         string  `json:"name" binding:"required,min=2,max=120"`
	Slug         string  `json:"slug" binding:"omitempty,min=2,max=80"`
	Kind         string  `json:"kind" binding:"omitempty,oneof=contractor sabre_internal"`
	PackageTier  *string `json:"package_tier" binding:"omitempty,oneof=planning_assist remote_planner_monthly remote_planner_weekly remote_portfolio_planning"`
	BillingEmail *string `json:"billing_email" binding:"omitempty,email"`
}

type UpdateRequest struct {
	Name         *string `json:"name" binding:"omitempty,min=2,max=120"`
	PackageTier  *string `json:"package_tier" binding:"omitempty,oneof=planning_assist remote_planner_monthly remote_planner_weekly remote_portfolio_planning"`
	BillingEmail *string `json:"billing_email" binding:"omitempty,email"`
}
