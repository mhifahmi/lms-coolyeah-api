package dto

import "time"

type AdminDashboardSummaryDTO struct {
	TotalEmployee   int `json:"total_employee"`
	PendingRequest  int `json:"pending_request"`
	ApprovedRequest int `json:"approved_request"`
	RejectedRequest int `json:"rejected_request"`
}

type DashboardResponse struct {
	Role string `json:"role"`

	FullName string `json:"full_name"`

	EmployeeCode string `json:"employee_code,omitempty"`

	Department string `json:"department,omitempty"`

	Position string `json:"position,omitempty"`

	LeaveBalance *LeaveBalanceDTO `json:"leave_balance,omitempty"`

	Summary *AdminDashboardSummaryDTO `json:"summary,omitempty"`

	RecentLeave []RecentLeaveDTO `json:"recent_leave,omitempty"`

	RecentApproval []RecentApprovalDTO `json:"recent_approval,omitempty"`
}

type DashboardUserProfileDTO struct {
	FullName     string
	EmployeeCode string
	Department   string
	Position     string
}

type RecentLeaveDTO struct {
	ID            uint64 `json:"id"`
	RequestNumber string `json:"request_number"`
	LeaveType     string `json:"leave_type"`
	StartDate     string `json:"start_date"`
	EndDate       string `json:"end_date"`
	TotalDays     int    `json:"total_days"`
	Status        string `json:"status"`
}

type RecentApprovalDTO struct {
	ID            uint64 `json:"id"`
	RequestNumber string `json:"request_number"`
	FullName      string `json:"full_name"`
	LeaveType     string `json:"leave_type"`
	StartDate     string `json:"start_date"`
	EndDate       string `json:"end_date"`
	Status        string `json:"status"`
}

type RecentApprovalRow struct {
	ID            uint64
	RequestNumber string
	FullName      string
	LeaveType     string
	StartDate     time.Time
	EndDate       time.Time
	Status        string
}
