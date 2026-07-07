package service

import "github.com/mhifahmi/lms-coolyeah-api/internal/dto"

func (s *DashboardService) getEmployeeDashboard(
	userID uint64,
) (*dto.DashboardResponse, error) {

	// 1. Ambil profil employee
	profile, err := s.repo.GetEmployeeProfile(userID)
	if err != nil {
		return nil, err
	}

	// 2. Ambil saldo cuti
	balance, err := s.repo.GetLeaveBalance(profile.ID)
	if err != nil {
		return nil, err
	}

	// 3. Ambil 3 riwayat terakhir
	recentLeave, err := s.repo.GetRecentLeaveRequests(profile.ID, 3)
	if err != nil {
		return nil, err
	}

	// 4. Bentuk response
	response := &dto.DashboardResponse{
		Role:         profile.Role,
		FullName:     profile.FullName,
		EmployeeCode: profile.EmployeeCode,
		Department:   profile.DepartmentName,
		Position:     profile.PositionName,
		LeaveBalance: balance,
		RecentLeave:  recentLeave,
	}

	return response, nil
}
