package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/mhifahmi/lms-coolyeah-api/internal/middleware"
	"github.com/mhifahmi/lms-coolyeah-api/internal/response"
	"github.com/mhifahmi/lms-coolyeah-api/internal/service"
)

type DashboardHandler struct {
	service *service.DashboardService
}

func NewDashboardHandler(
	service *service.DashboardService,
) *DashboardHandler {

	return &DashboardHandler{
		service: service,
	}
}

func (h *DashboardHandler) GetDashboard(c *gin.Context) {
	claims, exists := middleware.GetUser(c)
	if !exists {
		response.Error(
			c,
			http.StatusUnauthorized,
			"Unauthorized",
			nil,
		)
		return
	}

	dashoardData, err := h.service.GetDashboard(claims.UserID, claims.Role)
	if err != nil {
		response.Error(
			c,
			http.StatusUnauthorized,
			err.Error(),
			err.Error(),
		)
		return
	}

	response.SuccessOK(
		c,
		"Dashboard berhasil diambil",
		dashoardData,
	)
}
