package service

import "github.com/mhifahmi/lms-coolyeah-api/internal/dto"

func (s *DashboardService) getAdminDashboard(userID uint64) (*dto.DashboardResponse, error) {

	// Summary
	summary, err := s.repo.GetAdminDashboardSummary()
	if err != nil {
		return nil, err
	}

	// Approval terbaru
	recentApproval, err := s.repo.GetRecentApproval(5)
	if err != nil {
		return nil, err
	}

	profile, err := s.repo.GetUserProfile(userID)

	if err != nil {
		return nil, err
	}

	toDto := make([]dto.RecentApprovalDTO, 0, len(recentApproval))

	for _, item := range recentApproval {
		toDto = append(toDto, dto.RecentApprovalDTO{
			ID:            item.ID,
			RequestNumber: item.RequestNumber,
			FullName:      item.FullName,
			LeaveType:     item.LeaveType,
			StartDate:     item.StartDate.Format("2006-01-02"),
			EndDate:       item.EndDate.Format("2006-01-02"),
			Status:        item.Status,
		})
	}

	response := &dto.DashboardResponse{
		Role:           "ADMIN",
		FullName:       profile.FullName,
		Summary:        summary,
		RecentApproval: toDto,
	}

	return response, nil
}
