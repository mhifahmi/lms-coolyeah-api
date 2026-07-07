package service

import (
	"github.com/mhifahmi/lms-coolyeah-api/internal/dto"
	"github.com/mhifahmi/lms-coolyeah-api/internal/repository"
)

type LeaveTypeService struct {
	repository *repository.LeaveTypeRepository
}

func NewLeaveTypeService(
	repository *repository.LeaveTypeRepository,
) *LeaveTypeService {

	return &LeaveTypeService{
		repository: repository,
	}

}

func (s *LeaveTypeService) GetAll() ([]dto.LeaveTypeResponse, error) {

	return s.repository.GetAll()

}
