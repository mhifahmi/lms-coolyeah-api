package service

import (
	"fmt"
	"strings"

	"github.com/mhifahmi/lms-coolyeah-api/internal/dto"
	"github.com/mhifahmi/lms-coolyeah-api/internal/repository"
)

type DashboardService struct {
	repo *repository.DashboardRepository
}

func NewDashboardService(
	repo *repository.DashboardRepository,
) *DashboardService {

	return &DashboardService{
		repo: repo,
	}
}

func (s *DashboardService) GetDashboard(
	userID uint64,
	role string,
) (*dto.DashboardResponse, error) {

	switch strings.ToUpper(role) {
	case "ADMIN":
		return s.getAdminDashboard(userID)
	case "EMPLOYEE":
		return s.getEmployeeDashboard(userID)
	default:
		return nil, fmt.Errorf(
			"role %s tidak dikenali",
			role,
		)
	}
}
