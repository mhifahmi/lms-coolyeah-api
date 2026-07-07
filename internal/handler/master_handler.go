package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/mhifahmi/lms-coolyeah-api/internal/response"
	"github.com/mhifahmi/lms-coolyeah-api/internal/service"
)

type MasterHandler struct {
	service *service.MasterService
}

func NewMasterHandler(
	service *service.MasterService,
) *MasterHandler {

	return &MasterHandler{
		service: service,
	}

}

func (h *MasterHandler) GetDepartments(
	c *gin.Context,
) {

	result, err :=
		h.service.GetDepartments()

	if err != nil {

		response.Error(
			c,
			http.StatusBadRequest,
			err.Error(),
			err.Error(),
		)

		return
	}

	response.SuccessOK(
		c,
		"Data department berhasil diambil",
		result,
	)

}

func (h *MasterHandler) GetPositions(
	c *gin.Context,
) {

	result, err :=
		h.service.GetPositions()

	if err != nil {

		response.Error(
			c,
			http.StatusBadRequest,
			err.Error(),
			err.Error(),
		)

		return
	}

	response.SuccessOK(
		c,
		"Data position berhasil diambil",
		result,
	)

}
