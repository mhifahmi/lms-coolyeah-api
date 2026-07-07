package model

import "time"

type LeaveBalance struct {
	BaseModel

	EmployeeID uint64

	Employee Employee

	Year int

	AnnualQuota int

	AnnualRemaining int

	CarryOverQuota int

	CarryOverRemaining int

	CarryOverExpiredAt time.Time
}
