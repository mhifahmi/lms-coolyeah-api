package service

import "github.com/mhifahmi/lms-coolyeah-api/internal/model"

func newApprovalLog(
	leave *model.LeaveRequest,
	adminID uint64,
	currentStatus string,
	notes string,
) *model.ApprovalLog {
	return &model.ApprovalLog{
		LeaveRequestID: leave.ID,
		AdminID:        adminID,
		PreviousStatus: leave.Status,
		CurrentStatus:  currentStatus,
		Notes:          notes,
	}
}
