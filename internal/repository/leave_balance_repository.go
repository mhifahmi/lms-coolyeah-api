package repository

import (
	"github.com/mhifahmi/lms-coolyeah-api/internal/model"
	"gorm.io/gorm"
)

type LeaveBalanceRepository struct {
	db *gorm.DB
}

func NewLeaveBalanceRepository(
	db *gorm.DB,
) *LeaveBalanceRepository {

	return &LeaveBalanceRepository{
		db: db,
	}
}

func (r *LeaveBalanceRepository) FindByEmployeeID(
	employeeID uint64,
) (*model.LeaveBalance, error) {

	var balance model.LeaveBalance

	err := r.db.
		Where(
			"employee_id = ?",
			employeeID,
		).
		First(&balance).Error

	if err != nil {
		return nil, err
	}

	return &balance, nil
}

func (r *LeaveBalanceRepository) Update(
	db *gorm.DB,
	balance *model.LeaveBalance,
) error {

	if db == nil {
		db = r.db
	}

	return db.Save(balance).Error
}
