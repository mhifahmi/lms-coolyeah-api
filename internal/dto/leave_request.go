package dto

// Leave request
type CreateLeaveRequest struct {
	LeaveTypeID uint64 `json:"leave_type_id" binding:"required"`
	StartDate   string `json:"start_date" binding:"required"`
	EndDate     string `json:"end_date" binding:"required"`
	Reason      string `json:"reason" binding:"required"`
}

type LeaveRequestResponse struct {
	ID            uint64 `json:"id"`
	RequestNumber string `json:"request_number"`
	Status        string `json:"status"`
	Message       string `json:"message"`
}

// Leave History
type LeaveHistoryResponse struct {
	ID            uint64 `json:"id"`
	RequestNumber string `json:"request_number"`
	LeaveType     string `json:"leave_type"`
	StartDate     string `json:"start_date"`
	EndDate       string `json:"end_date"`
	TotalDays     int    `json:"total_days"`
	Status        string `json:"status"`
	DeductionType string `json:"deduction_type"`
}

// Leave Detail
type LeaveRequestDetailResponse struct {
	ID              uint64 `json:"id"`
	RequestNumber   string `json:"request_number"`
	LeaveType       string `json:"leave_type"`
	StartDate       string `json:"start_date"`
	EndDate         string `json:"end_date"`
	TotalDays       int    `json:"total_days"`
	Reason          string `json:"reason"`
	Status          string `json:"status"`
	DeductionType   string `json:"deduction_type"`
	ApprovedAt      string `json:"approved_at,omitempty"`
	RejectionReason string `json:"rejection_reason,omitempty"`
	EmployeeName    string `json:"employee_name,omitempty"`
}

type LeaveRequestSummaryResponse struct {
	ID            uint64 `json:"id"`
	RequestNumber string `json:"request_number"`
	EmployeeName  string `json:"employee_name,omitempty"`
	LeaveType     string `json:"leave_type"`
	StartDate     string `json:"start_date"`
	EndDate       string `json:"end_date"`
	TotalDays     int    `json:"total_days"`
	Status        string `json:"status"`
	DeductionType string `json:"deduction_type"`
}

// approve
type ApproveLeaveRequest struct {
	Notes string `json:"notes"`
}

type RejectLeaveRequest struct {
	Reason string `json:"reason" binding:"required"`
}
