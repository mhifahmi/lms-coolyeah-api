package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/mhifahmi/lms-coolyeah-api/internal/response"
	"github.com/mhifahmi/lms-coolyeah-api/internal/service"
)

type LeaveTypeHandler struct {
	service *service.LeaveTypeService
}

func NewLeaveTypeHandler(
	service *service.LeaveTypeService,
) *LeaveTypeHandler {

	return &LeaveTypeHandler{
		service: service,
	}

}

func (h *LeaveTypeHandler) GetAll(c *gin.Context) {

	data, err := h.service.GetAll()

	if err != nil {

		response.Error(
			c,
			http.StatusInternalServerError,
			"Gagal mengambil data jenis cuti",
			nil,
		)

		return

	}

	response.Success(
		c,
		http.StatusOK,
		"Data berhasil diambil",
		data,
	)

}
