package repository

import (
	"github.com/mhifahmi/lms-coolyeah-api/internal/dto"
	"github.com/mhifahmi/lms-coolyeah-api/internal/model"
	"gorm.io/gorm"
)

type MasterRepository struct {
	db *gorm.DB
}

func NewMasterRepository(
	db *gorm.DB,
) *MasterRepository {

	return &MasterRepository{
		db: db,
	}

}

func (r *MasterRepository) GetDepartments() (
	[]dto.MasterResponse,
	error,
) {

	var departments []dto.MasterResponse

	err := r.db.
		Model(&model.Department{}).
		Select("id, name").
		Order("name ASC").
		Scan(&departments).
		Error

	if err != nil {
		return nil, err
	}

	return departments, nil

}

func (r *MasterRepository) GetPositions() (
	[]dto.MasterResponse,
	error,
) {

	var positions []dto.MasterResponse

	err := r.db.
		Model(&model.Position{}).
		Select("id, name").
		Order("name ASC").
		Scan(&positions).
		Error

	if err != nil {
		return nil, err
	}

	return positions, nil

}
