package repository

import (
	"github.com/mhifahmi/lms-coolyeah-api/internal/model"
	"gorm.io/gorm"
)

type LeaveRequestRepository struct {
	db *gorm.DB
}

func NewLeaveRequestRepository(
	db *gorm.DB,
) *LeaveRequestRepository {

	return &LeaveRequestRepository{
		db: db,
	}

}

func (r *LeaveRequestRepository) Create(
	request *model.LeaveRequest,
) error {

	return r.db.Create(request).Error

}

func (r *LeaveRequestRepository) GetTodayRunningNumber(
	prefix string,
) (int64, error) {

	var count int64

	err := r.db.
		Model(&model.LeaveRequest{}).
		Where("request_number LIKE ?", prefix+"%").
		Count(&count).Error

	if err != nil {
		return 0, err
	}

	return count + 1, nil
}

func (r *LeaveRequestRepository) GetEmployeeIDByUserID(
	userID uint64,
) (uint64, error) {

	var employee model.Employee

	err := r.db.
		Select("id").
		Where("user_id = ?", userID).
		First(&employee).Error

	if err != nil {
		return 0, err
	}

	return employee.ID, nil
}

func (r *LeaveRequestRepository) GetLeaveBalanceByEmployeeID(
	employeeID uint64,
) (*model.LeaveBalance, error) {

	var balance model.LeaveBalance

	err := r.db.
		Where("employee_id = ?", employeeID).
		First(&balance).Error

	if err != nil {
		return nil, err
	}

	return &balance, nil
}

func (r *LeaveRequestRepository) UpdateLeaveBalance(
	balance *model.LeaveBalance,
) error {

	return r.db.Save(balance).Error
}

func (r *LeaveRequestRepository) CreateWithBalance(
	leave *model.LeaveRequest,
	balance *model.LeaveBalance,
) error {

	tx := r.db.Begin()

	if err := tx.Save(balance).Error; err != nil {

		tx.Rollback()

		return err
	}

	if err := tx.Create(leave).Error; err != nil {

		tx.Rollback()

		return err
	}

	return tx.Commit().Error
}

func (r *LeaveRequestRepository) LeaveTypeExists(
	id uint64,
) (bool, error) {

	var count int64

	err := r.db.
		Model(&model.LeaveType{}).
		Where("id = ?", id).
		Count(&count).Error

	if err != nil {

		return false, err
	}

	return count > 0, nil
}

func (r *LeaveRequestRepository) FindByEmployeeID(
	employeeID uint64,
) ([]model.LeaveRequest, error) {

	var leaves []model.LeaveRequest

	err := r.db.
		Preload("LeaveType").
		Where("employee_id = ?", employeeID).
		Order("created_at DESC").
		Find(&leaves).Error

	if err != nil {
		return nil, err
	}

	return leaves, nil
}

func (r *LeaveRequestRepository) FindByIDAndEmployeeID(
	leaveID uint64,
	employeeID uint64,
) (*model.LeaveRequest, error) {

	var leave model.LeaveRequest

	err := r.db.
		Preload("LeaveType").
		Where("id = ? AND employee_id = ?", leaveID, employeeID).
		First(&leave).Error

	if err != nil {
		return nil, err
	}

	return &leave, nil
}

func (r *LeaveRequestRepository) Update(
	db *gorm.DB,
	leave *model.LeaveRequest,
) error {
	if db == nil {
		db = r.db
	}
	return db.Save(leave).Error
}

func (r *LeaveRequestRepository) FindAll(
	statuses []string,
) ([]model.LeaveRequest, error) {

	var leaves []model.LeaveRequest

	query := r.db.
		Preload("Employee").
		Preload("LeaveType").
		Order("created_at DESC")

	if len(statuses) > 0 {
		query = query.Where(
			"status IN ?",
			statuses,
		)
	}

	err := query.Find(&leaves).Error

	if err != nil {
		return nil, err
	}

	return leaves, nil
}

func (r *LeaveRequestRepository) FindByID(
	id uint64,
) (*model.LeaveRequest, error) {

	var leave model.LeaveRequest

	err := r.db.
		Preload("Employee").
		Preload("LeaveType").
		First(&leave, id).Error

	if err != nil {
		return nil, err
	}

	return &leave, nil
}
