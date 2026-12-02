package leads

import "encoding/json"

type CreateLeadRequest struct {
	Name        string          `json:"name" binding:"required,min=2,max=120"`
	WorkEmail   string          `json:"work_email" binding:"required,email"`
	Company     string          `json:"company" binding:"required,min=2,max=160"`
	Phone       *string         `json:"phone" binding:"omitempty,max=40"`
	NeedMost    string          `json:"need_most" binding:"required,oneof=no_planner planner_overloaded poor_programme delay tender"`
	Notes       *string         `json:"notes"`
	UTMMetadata json.RawMessage `json:"utm_metadata"`
}

type UpdateLeadRequest struct {
	Status *string `json:"status" binding:"omitempty,oneof=new contacted qualified closed"`
	Notes  *string `json:"notes"`
}
