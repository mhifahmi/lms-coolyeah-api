package model

type ApprovalLog struct {
	BaseModel
	LeaveRequestID uint64
	LeaveRequest   LeaveRequest
	AdminID        uint64
	Admin          User `gorm:"foreignKey:AdminID"`
	PreviousStatus string
	CurrentStatus  string
	Notes          string
}
