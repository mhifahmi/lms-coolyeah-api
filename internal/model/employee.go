package model

import "time"

type Employee struct {
	BaseModel
	UserID           uint64
	User             *User `gorm:"foreignKey:UserID"`
	DepartmentID     uint64
	Department       Department
	PositionID       uint64
	Position         Position
	EmployeeCode     string `gorm:"size:30;unique"`
	FullName         string `gorm:"size:150"`
	Email            string `gorm:"size:100;unique"`
	Phone            string `gorm:"size:20"`
	BirthDate        *time.Time
	HireDate         time.Time
	EmploymentStatus string `gorm:"type:enum('ACTIVE','RESIGNED');default:'ACTIVE'"`

	LeaveBalances []LeaveBalance
	LeaveRequests []LeaveRequest
}
