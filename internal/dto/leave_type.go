package dto

type LeaveTypeResponse struct {
	ID                uint64 `json:"id"`
	Code              string `json:"code"`
	Name              string `json:"name"`
	MaxDays           int    `json:"max_days"`
	RequireAttachment bool   `json:"require_attachment"`
	IsPaid            bool   `json:"is_paid"`
	Description       string `json:"description"`
}
