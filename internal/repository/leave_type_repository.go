package repository

import (
	"github.com/mhifahmi/lms-coolyeah-api/internal/dto"
	"github.com/mhifahmi/lms-coolyeah-api/internal/model"
	"gorm.io/gorm"
)

type LeaveTypeRepository struct {
	db *gorm.DB
}

func NewLeaveTypeRepository(db *gorm.DB) *LeaveTypeRepository {
	return &LeaveTypeRepository{
		db: db,
	}
}

func (r *LeaveTypeRepository) GetAll() ([]dto.LeaveTypeResponse, error) {

	var leaveTypes []model.LeaveType

	err := r.db.
		Order("name ASC").
		Find(&leaveTypes).Error

	if err != nil {
		return nil, err
	}

	result := make([]dto.LeaveTypeResponse, 0)

	for _, item := range leaveTypes {

		result = append(result, dto.LeaveTypeResponse{

			ID: item.ID,

			Code: item.Code,

			Name: item.Name,

			MaxDays: item.MaxDays,

			RequireAttachment: item.RequireAttachment,

			IsPaid: item.IsPaid,

			Description: item.Description,
		})

	}

	return result, nil

}
