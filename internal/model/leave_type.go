package model

type LeaveType struct {
	BaseModel

	Code string `gorm:"size:30;unique"`

	Name string `gorm:"size:100"`

	MaxDays int

	RequireAttachment bool

	IsPaid bool

	Description string

	LeaveRequests []LeaveRequest
}
