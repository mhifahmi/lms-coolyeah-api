package repository

import (
	"github.com/mhifahmi/lms-coolyeah-api/internal/model"
	"gorm.io/gorm"
)

type ApprovalLogRepository struct {
	db *gorm.DB
}

func NewApprovalLogRepository(
	db *gorm.DB,
) *ApprovalLogRepository {

	return &ApprovalLogRepository{
		db: db,
	}
}

func (r *ApprovalLogRepository) Create(
	db *gorm.DB,
	log *model.ApprovalLog,
) error {
	if db == nil {
		db = r.db
	}
	return db.Create(log).Error
}
