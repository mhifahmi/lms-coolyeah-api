package model

import "time"

type LeaveRequest struct {
	BaseModel

	RequestNumber string `gorm:"size:30;unique"`

	EmployeeID uint64

	Employee Employee

	LeaveTypeID uint64

	LeaveType LeaveType

	StartDate time.Time

	EndDate time.Time

	TotalDays int

	Reason string

	Status string

	DeductionType string

	ApprovedBy *uint64

	Admin *User `gorm:"foreignKey:ApprovedBy"`

	ApprovedAt *time.Time

	RejectionReason string

	ApprovalLogs []ApprovalLog
}
