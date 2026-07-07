package service

import (
	"github.com/mhifahmi/lms-coolyeah-api/internal/dto"
	"github.com/mhifahmi/lms-coolyeah-api/internal/repository"
)

type MasterService struct {
	repo *repository.MasterRepository
}

func NewMasterService(
	repo *repository.MasterRepository,
) *MasterService {

	return &MasterService{
		repo: repo,
	}

}

func (s *MasterService) GetDepartments() (
	[]dto.MasterResponse,
	error,
) {

	return s.repo.GetDepartments()

}

func (s *MasterService) GetPositions() (
	[]dto.MasterResponse,
	error,
) {

	return s.repo.GetPositions()

}
