package handler

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/mhifahmi/lms-coolyeah-api/internal/dto"
	"github.com/mhifahmi/lms-coolyeah-api/internal/response"
	"github.com/mhifahmi/lms-coolyeah-api/internal/service"
)

type EmployeeHandler struct {
	service *service.EmployeeService
}

func NewEmployeeHandler(
	service *service.EmployeeService,
) *EmployeeHandler {

	return &EmployeeHandler{
		service: service,
	}
}

func (h *EmployeeHandler) GetEmployees(
	c *gin.Context,
) {

	employees, err := h.service.GetEmployees()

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
		"Data karyawan berhasil diambil",
		employees,
	)

}

func (h *EmployeeHandler) Create(
	c *gin.Context,
) {

	var req dto.CreateEmployeeRequest

	if err := c.ShouldBindJSON(&req); err != nil {

		response.Error(
			c,
			http.StatusBadRequest,
			err.Error(),
			err.Error(),
		)

		return

	}

	result, err := h.service.Create(req)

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
		"Data karyawan berhasil dibuat",
		result,
	)

}

func (h *EmployeeHandler) GetDetail(
	c *gin.Context,
) {

	id, err := strconv.ParseUint(
		c.Param("id"),
		10,
		64,
	)

	if err != nil {

		response.Error(
			c,
			http.StatusBadRequest,
			"invalid employee id",
			err.Error(),
		)

		return

	}

	employee, err :=
		h.service.GetDetail(id)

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

		"Detail karyawan berhasil diambil",

		employee,
	)

}

func (h *EmployeeHandler) Update(
	c *gin.Context,
) {

	id, err := strconv.ParseUint(
		c.Param("id"),
		10,
		64,
	)

	if err != nil {

		response.Error(
			c,
			http.StatusBadRequest,
			"invalid employee id",
			err.Error(),
		)

		return

	}

	var req dto.UpdateEmployeeRequest

	if err := c.ShouldBindJSON(&req); err != nil {

		response.Error(
			c,
			http.StatusBadRequest,
			err.Error(),
			err.Error(),
		)

		return

	}

	result, err :=
		h.service.Update(id, req)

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

		"Data karyawan berhasil diperbarui",

		result,
	)

}

func (h *EmployeeHandler) UpdateStatus(
	c *gin.Context,
) {

	id, err := strconv.ParseUint(
		c.Param("id"),
		10,
		64,
	)

	if err != nil {

		response.Error(
			c,
			http.StatusBadRequest,
			"invalid employee id",
			err.Error(),
		)

		return

	}

	var req dto.UpdateEmployeeStatusRequest

	if err := c.ShouldBindJSON(&req); err != nil {

		response.Error(
			c,
			http.StatusBadRequest,
			err.Error(),
			err.Error(),
		)

		return

	}

	result, err :=
		h.service.UpdateStatus(
			id,
			req,
		)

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
		"Status karyawan berhasil diperbarui",
		result,
	)

}
