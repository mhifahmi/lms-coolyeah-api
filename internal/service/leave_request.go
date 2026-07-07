package service

import (
	"fmt"
	"strings"
	"time"

	"github.com/mhifahmi/lms-coolyeah-api/internal/constant"
	"github.com/mhifahmi/lms-coolyeah-api/internal/dto"
	"github.com/mhifahmi/lms-coolyeah-api/internal/model"
	"github.com/mhifahmi/lms-coolyeah-api/internal/repository"
	"gorm.io/gorm"
)

type LeaveRequestService struct {
	db           *gorm.DB
	leaveRepo    *repository.LeaveRequestRepository
	balanceRepo  *repository.LeaveBalanceRepository
	approvalRepo *repository.ApprovalLogRepository
}

func NewLeaveRequestService(
	db *gorm.DB,
	leaveRepo *repository.LeaveRequestRepository,
	balanceRepo *repository.LeaveBalanceRepository,
	approvalRepo *repository.ApprovalLogRepository,
) *LeaveRequestService {
	return &LeaveRequestService{
		db:           db,
		leaveRepo:    leaveRepo,
		balanceRepo:  balanceRepo,
		approvalRepo: approvalRepo,
	}
}

func (s *LeaveRequestService) Create(
	userID uint64,
	req dto.CreateLeaveRequest,
) (*dto.LeaveRequestResponse, error) {

	//---------------------------------------
	// Resolve Employee
	//---------------------------------------

	employeeID, err := s.leaveRepo.GetEmployeeIDByUserID(userID)

	if err != nil {
		return nil, err
	}

	//---------------------------------------
	// Validate Leave Type
	//---------------------------------------

	exists, err := s.leaveRepo.LeaveTypeExists(req.LeaveTypeID)

	if err != nil {
		return nil, err
	}

	if !exists {
		return nil, fmt.Errorf("jenis cuti tidak ditemukan")
	}

	//---------------------------------------
	// Parse Date
	//---------------------------------------

	startDate, err := time.Parse(
		"2006-01-02",
		req.StartDate,
	)

	if err != nil {
		return nil, err
	}

	endDate, err := time.Parse(
		"2006-01-02",
		req.EndDate,
	)

	if err != nil {
		return nil, err
	}

	//---------------------------------------
	// Validate Date
	//---------------------------------------

	if startDate.After(endDate) {
		return nil, fmt.Errorf("start date tidak boleh lebih besar dari end date")
	}

	today := time.Now().Truncate(24 * time.Hour)

	if startDate.Before(today) {
		return nil, fmt.Errorf("tanggal mulai tidak boleh sebelum hari ini")
	}

	//---------------------------------------
	// Calculate Total Days
	//---------------------------------------

	totalDays := int(
		endDate.Sub(startDate).Hours()/24,
	) + 1

	//---------------------------------------
	// Get Balance
	//---------------------------------------

	balance, err := s.leaveRepo.GetLeaveBalanceByEmployeeID(employeeID)

	if err != nil {
		return nil, err
	}

	//---------------------------------------
	// Calculate Deduction
	//---------------------------------------

	deductionType, err := calculateDeductionType(
		balance,
		totalDays,
	)

	if err != nil {
		return nil, err
	}

	//---------------------------------------
	// Generate Request Number
	//---------------------------------------

	now := time.Now()

	date := now.Format("20060102")

	prefix := fmt.Sprintf(
		"LR-%s-",
		date,
	)

	runningNumber, err := s.leaveRepo.GetTodayRunningNumber(prefix)

	if err != nil {
		return nil, err
	}

	requestNumber := fmt.Sprintf(
		"%s%04d",
		prefix,
		runningNumber,
	)

	//---------------------------------------
	// Mapping Model
	//---------------------------------------

	leave := model.LeaveRequest{
		RequestNumber: requestNumber,
		EmployeeID:    employeeID,
		LeaveTypeID:   req.LeaveTypeID,
		StartDate:     startDate,
		EndDate:       endDate,
		TotalDays:     totalDays,
		Reason:        req.Reason,
		Status:        "PENDING",
		DeductionType: deductionType,
	}

	//---------------------------------------
	// Save
	//---------------------------------------

	err = s.leaveRepo.CreateWithBalance(
		&leave,
		balance,
	)

	if err != nil {
		return nil, err
	}

	return &dto.LeaveRequestResponse{
		ID:            leave.ID,
		RequestNumber: leave.RequestNumber,
		Status:        leave.Status,
		Message:       "Pengajuan cuti berhasil dibuat",
	}, nil
}

func (s *LeaveRequestService) GetMyLeaveRequests(
	userID uint64,
) ([]dto.LeaveHistoryResponse, error) {

	employeeID, err := s.leaveRepo.GetEmployeeIDByUserID(userID)
	if err != nil {
		return nil, err
	}

	leaves, err := s.leaveRepo.FindByEmployeeID(employeeID)
	if err != nil {
		return nil, err
	}

	response := make([]dto.LeaveHistoryResponse, 0, len(leaves))

	for _, leave := range leaves {

		response = append(response, dto.LeaveHistoryResponse{
			ID:            leave.ID,
			RequestNumber: leave.RequestNumber,
			LeaveType:     leave.LeaveType.Name,
			StartDate:     leave.StartDate.Format("2006-01-02"),
			EndDate:       leave.EndDate.Format("2006-01-02"),
			TotalDays:     leave.TotalDays,
			Status:        leave.Status,
			DeductionType: leave.DeductionType,
		})
	}

	return response, nil
}

func (s *LeaveRequestService) GetLeaveRequestDetail(
	userID uint64,
	role string,
	leaveID uint64,
) (*dto.LeaveRequestDetailResponse, error) {

	switch strings.ToUpper(role) {

	case constant.RoleEmployee:
		return s.getEmployeeLeaveRequestDetail(
			userID,
			leaveID,
		)
	case constant.RoleAdmin:
		return s.getAdminLeaveRequestDetail(
			leaveID,
		)
	default:
		return nil, fmt.Errorf(
			"role %s tidak dikenali",
			role,
		)
	}
}

func (s *LeaveRequestService) getEmployeeLeaveRequestDetail(
	userID uint64,
	leaveID uint64,
) (*dto.LeaveRequestDetailResponse, error) {

	employeeID, err := s.leaveRepo.GetEmployeeIDByUserID(userID)

	if err != nil {
		return nil, err
	}

	leave, err := s.leaveRepo.FindByIDAndEmployeeID(
		leaveID,
		employeeID,
	)

	if err != nil {
		return nil, err
	}

	return mapLeaveDetail(leave), nil
}

func (s *LeaveRequestService) getAdminLeaveRequestDetail(
	leaveID uint64,
) (*dto.LeaveRequestDetailResponse, error) {

	leave, err := s.leaveRepo.FindByID(
		leaveID,
	)

	if err != nil {
		return nil, err
	}

	return mapLeaveDetail(leave), nil
}

func mapLeaveDetail(
	leave *model.LeaveRequest,
) *dto.LeaveRequestDetailResponse {
	response := &dto.LeaveRequestDetailResponse{
		ID:            leave.ID,
		RequestNumber: leave.RequestNumber,
		LeaveType:     leave.LeaveType.Name,
		StartDate:     leave.StartDate.Format("2006-01-02"),
		EndDate:       leave.EndDate.Format("2006-01-02"),
		TotalDays:     leave.TotalDays,
		Reason:        leave.Reason,
		Status:        leave.Status,
		DeductionType: leave.DeductionType,
		EmployeeName:  leave.Employee.FullName,
	}

	if leave.ApprovedAt != nil {
		response.ApprovedAt = leave.ApprovedAt.Format("2006-01-02 15:04:05")
	}
	response.RejectionReason = leave.RejectionReason

	return response
}

func (s *LeaveRequestService) Cancel(
	userID uint64,
	leaveID uint64,
) error {

	//---------------------------------------
	// Cari Employee
	//---------------------------------------

	employeeID, err := s.leaveRepo.GetEmployeeIDByUserID(userID)

	if err != nil {
		return err
	}

	//---------------------------------------
	// Cari Leave
	//---------------------------------------

	leave, err := s.leaveRepo.FindByIDAndEmployeeID(
		leaveID,
		employeeID,
	)

	if err != nil {
		return err
	}

	//---------------------------------------
	// Validasi Status
	//---------------------------------------

	if leave.Status != "PENDING" {

		return fmt.Errorf(
			"hanya pengajuan dengan status PENDING yang dapat dibatalkan",
		)
	}

	//---------------------------------------
	// Update Status
	//---------------------------------------

	leave.Status = "CANCELLED"

	err = s.leaveRepo.Update(s.db, leave)

	if err != nil {
		return err
	}

	return nil
}

func (s *LeaveRequestService) GetLeaveRequests(
	userID uint64,
	role string,
	statuses []string,
) ([]dto.LeaveRequestSummaryResponse, error) {

	switch strings.ToUpper(role) {

	case constant.RoleEmployee:
		return s.getEmployeeLeaveRequests(userID)
	case constant.RoleAdmin:
		return s.getAdminLeaveRequests(statuses)

	default:

		return nil, fmt.Errorf(
			"role %s tidak dikenali",
			role,
		)
	}
}

func (s *LeaveRequestService) getEmployeeLeaveRequests(
	userID uint64,
) ([]dto.LeaveRequestSummaryResponse, error) {

	employeeID, err := s.leaveRepo.GetEmployeeIDByUserID(userID)

	if err != nil {
		return nil, err
	}

	leaves, err := s.leaveRepo.FindByEmployeeID(employeeID)

	if err != nil {
		return nil, err
	}

	response := make([]dto.LeaveRequestSummaryResponse, 0, len(leaves))

	for _, leave := range leaves {

		response = append(response, dto.LeaveRequestSummaryResponse{

			ID: leave.ID,

			RequestNumber: leave.RequestNumber,

			LeaveType: leave.LeaveType.Name,

			StartDate: leave.StartDate.Format("2006-01-02"),

			EndDate: leave.EndDate.Format("2006-01-02"),

			TotalDays: leave.TotalDays,

			Status: leave.Status,

			DeductionType: leave.DeductionType,
		})
	}

	return response, nil
}

func (s *LeaveRequestService) getAdminLeaveRequests(
	statuses []string,
) ([]dto.LeaveRequestSummaryResponse, error) {

	leaves, err := s.leaveRepo.FindAll(statuses)

	if err != nil {
		return nil, err
	}

	response := make([]dto.LeaveRequestSummaryResponse, 0, len(leaves))

	for _, leave := range leaves {

		response = append(response, dto.LeaveRequestSummaryResponse{

			ID: leave.ID,

			RequestNumber: leave.RequestNumber,

			EmployeeName: leave.Employee.FullName,

			LeaveType: leave.LeaveType.Name,

			StartDate: leave.StartDate.Format("2006-01-02"),

			EndDate: leave.EndDate.Format("2006-01-02"),

			TotalDays: leave.TotalDays,

			Status: leave.Status,

			DeductionType: leave.DeductionType,
		})
	}

	return response, nil
}

func (s *LeaveRequestService) Approve(
	adminID uint64,
	leaveID uint64,
	request dto.ApproveLeaveRequest,
) error {

	//---------------------------------------
	// Cari Leave Request
	//---------------------------------------

	leave, err := s.leaveRepo.FindByID(leaveID)
	if err != nil {
		return err
	}

	//---------------------------------------
	// Validasi Status
	//---------------------------------------

	if err := validateApprovalStatus(leave); err != nil {
		return err
	}

	//---------------------------------------
	// Ambil Leave Balance
	//---------------------------------------

	balance, err := s.balanceRepo.FindByEmployeeID(
		leave.EmployeeID,
	)

	if err != nil {
		return err
	}

	//---------------------------------------
	// Potong Saldo
	//---------------------------------------

	err = applyDeduction(
		balance,
		leave.DeductionType,
		leave.TotalDays,
	)

	if err != nil {
		return err
	}

	//---------------------------------------
	// Update Leave Request
	//---------------------------------------

	now := time.Now()

	leave.Status = constant.StatusApproved
	leave.ApprovedBy = &adminID
	leave.ApprovedAt = &now

	//---------------------------------------
	// Approval Log
	//---------------------------------------

	log := newApprovalLog(
		leave,
		adminID,
		constant.StatusApproved,
		request.Notes,
	)

	//---------------------------------------
	// Transaction
	//---------------------------------------

	return s.db.Transaction(func(tx *gorm.DB) error {

		if err := s.balanceRepo.Update(tx, balance); err != nil {
			return err
		}

		if err := s.leaveRepo.Update(tx, leave); err != nil {
			return err
		}

		if err := s.approvalRepo.Create(tx, log); err != nil {
			return err
		}

		return nil
	})
}

func (s *LeaveRequestService) Reject(
	adminID uint64,
	leaveID uint64,
	request dto.RejectLeaveRequest,
) error {

	//---------------------------------------
	// Cari Leave Request
	//---------------------------------------

	leave, err := s.leaveRepo.FindByID(leaveID)

	if err != nil {
		return err
	}

	//---------------------------------------
	// Validasi Status
	//---------------------------------------

	if err := validateApprovalStatus(
		leave,
	); err != nil {

		return err
	}

	//---------------------------------------
	// Update Leave Request
	//---------------------------------------

	now := time.Now()

	leave.Status = constant.StatusRejected
	leave.ApprovedBy = &adminID
	leave.ApprovedAt = &now
	leave.RejectionReason = request.Reason

	//---------------------------------------
	// Approval Log
	//---------------------------------------

	log := newApprovalLog(
		leave,
		adminID,
		constant.StatusRejected,
		request.Reason,
	)

	//---------------------------------------
	// Transaction
	//---------------------------------------

	return s.db.Transaction(func(tx *gorm.DB) error {

		if err := s.leaveRepo.Update(
			tx,
			leave,
		); err != nil {

			return err
		}

		if err := s.approvalRepo.Create(
			tx,
			log,
		); err != nil {

			return err
		}

		return nil
	})
}
