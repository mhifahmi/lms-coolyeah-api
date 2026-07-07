package repository

import (
	"github.com/mhifahmi/lms-coolyeah-api/internal/constant"
	"github.com/mhifahmi/lms-coolyeah-api/internal/dto"
	"gorm.io/gorm"
)

type DashboardRepository struct {
	db *gorm.DB
}

func NewDashboardRepository(db *gorm.DB) *DashboardRepository {
	return &DashboardRepository{
		db: db,
	}
}

func (r *DashboardRepository) GetEmployeeProfile(userID uint64) (*dto.EmployeeProfileDTO, error) {

	var profile dto.EmployeeProfileDTO

	err := r.db.
		Table("employees e").
		Select(`
			e.id,
			e.full_name,
			e.employee_code,
			d.name AS department_name,
			p.name AS position_name,
			u.username,
			r.code AS role
		`).
		Joins("JOIN users u ON u.id = e.user_id").
		Joins("JOIN roles r ON r.id = u.role_id").
		Joins("JOIN departments d ON d.id = e.department_id").
		Joins("JOIN positions p ON p.id = e.position_id").
		Where("u.id = ?", userID).
		Scan(&profile).Error

	if err != nil {
		return nil, err
	}

	return &profile, nil
}

func (r *DashboardRepository) GetLeaveBalance(employeeID uint64) (*dto.LeaveBalanceDTO, error) {

	var balance dto.LeaveBalanceDTO

	err := r.db.
		Table("leave_balances").
		Select(`
			annual_remaining,
			carry_over_remaining
		`).
		Where("employee_id = ?", employeeID).
		Order("year DESC").
		Limit(1).
		Scan(&balance).Error

	if err != nil {
		return nil, err
	}

	return &balance, nil
}

func (r *DashboardRepository) GetRecentLeaveRequests(
	employeeID uint64,
	limit int,
) ([]dto.RecentLeaveDTO, error) {

	var leaves []dto.RecentLeaveDTO

	err := r.db.
		Table("leave_requests lr").
		Select(`
			lr.id,
			lr.request_number,
			lt.name AS leave_type,
			lr.start_date,
			lr.end_date,
			lr.total_days,
			lr.status
		`).
		Joins("JOIN leave_types lt ON lt.id = lr.leave_type_id").
		Where("lr.employee_id = ?", employeeID).
		Order("lr.created_at DESC").
		Limit(limit).
		Scan(&leaves).Error

	if err != nil {
		return nil, err
	}

	return leaves, nil
}

func (r *DashboardRepository) GetAdminDashboardSummary() (*dto.AdminDashboardSummaryDTO, error) {

	var summary dto.AdminDashboardSummaryDTO

	err := r.db.Raw(`
		SELECT

			(SELECT COUNT(*) FROM employees WHERE employment_status='ACTIVE') AS total_employee,

			(SELECT COUNT(*) FROM leave_requests WHERE status='PENDING') AS pending_request,

			(SELECT COUNT(*) FROM leave_requests WHERE status='APPROVED') AS approved_request,

			(SELECT COUNT(*) FROM leave_requests WHERE status='REJECTED') AS rejected_request
	`).Scan(&summary).Error

	if err != nil {
		return nil, err
	}

	return &summary, nil
}

func (r *DashboardRepository) GetRecentApproval(limit int) ([]dto.RecentApprovalRow, error) {

	var approvals []dto.RecentApprovalRow

	err := r.db.
		Table("leave_requests lr").
		Select(`
			lr.id,
			lr.request_number,
			e.full_name,
			lt.name AS leave_type,
			lr.start_date,
			lr.end_date,
			lr.status
		`).
		Joins("JOIN employees e ON e.id = lr.employee_id").
		Joins("JOIN leave_types lt ON lt.id = lr.leave_type_id").
		Where(
			"lr.status IN ?",
			[]string{
				constant.StatusPending,
			},
		).
		Order("lr.updated_at DESC").
		Limit(limit).
		Scan(&approvals).Error

	if err != nil {
		return nil, err
	}

	return approvals, nil
}

func (r *DashboardRepository) GetUserProfile(
	userID uint64,
) (*dto.DashboardUserProfileDTO, error) {

	var profile dto.DashboardUserProfileDTO

	err := r.db.
		Table("users u").
		Select(`
			e.full_name,
			e.employee_code,
			d.name AS department,
			p.name AS position
		`).
		Joins("LEFT JOIN employees e ON e.user_id = u.id").
		Joins("LEFT JOIN departments d ON d.id = e.department_id").
		Joins("LEFT JOIN positions p ON p.id = e.position_id").
		Where("u.id = ?", userID).
		Scan(&profile).Error

	if err != nil {
		return nil, err
	}

	return &profile, nil
}
