package handler

import (
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/mhifahmi/lms-coolyeah-api/internal/constant"
	"github.com/mhifahmi/lms-coolyeah-api/internal/dto"
	"github.com/mhifahmi/lms-coolyeah-api/internal/middleware"
	"github.com/mhifahmi/lms-coolyeah-api/internal/response"
	"github.com/mhifahmi/lms-coolyeah-api/internal/service"
	"github.com/mhifahmi/lms-coolyeah-api/internal/utils"
)

type LeaveRequestHandler struct {
	service *service.LeaveRequestService
}

func NewLeaveRequestHandler(
	service *service.LeaveRequestService,
) *LeaveRequestHandler {

	return &LeaveRequestHandler{
		service: service,
	}
}

func (h *LeaveRequestHandler) Create(
	c *gin.Context,
) {
	var request dto.CreateLeaveRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		response.Error(
			c,
			http.StatusBadRequest,
			err.Error(),
			err.Error(),
		)
		return
	}

	// get user login dari jwt
	userID, ok := utils.GetUserID(c)
	if !ok {
		return
	}

	createLeave, err := h.service.Create(userID, request)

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
		"Pengajuan cuti berhasil dibuat",
		createLeave,
	)
}

func (h *LeaveRequestHandler) GetMyLeaveRequests(
	c *gin.Context,
) {

	userID, ok := utils.GetUserID(c)
	if !ok {
		return
	}

	leaveRequest, err := h.service.GetMyLeaveRequests(userID)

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
		"Data berhasil diambil",
		leaveRequest,
	)
}

func (h *LeaveRequestHandler) GetDetail(
	c *gin.Context,
) {

	claims, exists := middleware.GetUser(c)

	if !exists {

		c.JSON(
			http.StatusUnauthorized,
			gin.H{
				"success": false,
				"message": "Unauthorized",
			},
		)

		return
	}

	leaveID, err := strconv.ParseUint(
		c.Param("id"),
		10,
		64,
	)

	if err != nil {

		c.JSON(
			http.StatusBadRequest,
			gin.H{
				"success": false,
				"message": "ID tidak valid",
			},
		)

		return
	}

	response, err := h.service.GetLeaveRequestDetail(
		claims.UserID,
		claims.Role,
		leaveID,
	)

	if err != nil {

		c.JSON(
			http.StatusBadRequest,
			gin.H{
				"success": false,
				"message": err.Error(),
			},
		)

		return
	}

	c.JSON(
		http.StatusOK,
		gin.H{
			"success": true,
			"data":    response,
		},
	)
}

func (h *LeaveRequestHandler) Cancel(
	c *gin.Context,
) {

	userIDValue, exists := c.Get("user_id")

	if !exists {

		c.JSON(
			http.StatusUnauthorized,
			gin.H{
				"success": false,
				"message": "Unauthorized",
			},
		)

		return
	}

	userID := userIDValue.(uint64)

	leaveID, err := strconv.ParseUint(
		c.Param("id"),
		10,
		64,
	)

	if err != nil {

		c.JSON(
			http.StatusBadRequest,
			gin.H{
				"success": false,
				"message": "ID tidak valid",
			},
		)

		return
	}

	err = h.service.Cancel(
		userID,
		leaveID,
	)

	if err != nil {

		c.JSON(
			http.StatusBadRequest,
			gin.H{
				"success": false,
				"message": err.Error(),
			},
		)

		return
	}

	c.JSON(
		http.StatusOK,
		gin.H{
			"success": true,
			"message": "Pengajuan cuti berhasil dibatalkan",
		},
	)
}

func (h *LeaveRequestHandler) GetLeaveRequests(
	c *gin.Context,
) {

	claims, exists := middleware.GetUser(c)

	if !exists {

		c.JSON(
			http.StatusUnauthorized,
			gin.H{
				"success": false,
				"message": "Unauthorized",
			},
		)

		return
	}

	statuses := c.QueryArray("status")

	response, err := h.service.GetLeaveRequests(
		claims.UserID,
		claims.Role,
		statuses,
	)

	if err != nil {

		c.JSON(
			http.StatusBadRequest,
			gin.H{
				"success": false,
				"message": err.Error(),
			},
		)

		return
	}

	c.JSON(
		http.StatusOK,
		gin.H{
			"success": true,
			"data":    response,
		},
	)
}

func (h *LeaveRequestHandler) Approve(
	c *gin.Context,
) {

	claims, exists := middleware.GetUser(c)

	if !exists {

		c.JSON(
			http.StatusUnauthorized,
			gin.H{
				"success": false,
				"message": "Unauthorized",
			},
		)

		return
	}

	if strings.ToUpper(claims.Role) != constant.RoleAdmin {

		c.JSON(
			http.StatusForbidden,
			gin.H{
				"success": false,
				"message": "Hanya admin yang dapat melakukan approval",
			},
		)

		return
	}

	leaveID, err := strconv.ParseUint(
		c.Param("id"),
		10,
		64,
	)

	if err != nil {

		c.JSON(
			http.StatusBadRequest,
			gin.H{
				"success": false,
				"message": "ID tidak valid",
			},
		)

		return
	}

	var request dto.ApproveLeaveRequest

	if err := c.ShouldBindJSON(&request); err != nil {

		c.JSON(
			http.StatusBadRequest,
			gin.H{
				"success": false,
				"message": err.Error(),
			},
		)

		return
	}

	err = h.service.Approve(
		claims.UserID,
		leaveID,
		request,
	)

	if err != nil {

		c.JSON(
			http.StatusBadRequest,
			gin.H{
				"success": false,
				"message": err.Error(),
			},
		)

		return
	}

	c.JSON(
		http.StatusOK,
		gin.H{
			"success": true,
			"message": "Pengajuan cuti berhasil disetujui",
		},
	)
}

func (h *LeaveRequestHandler) Reject(
	c *gin.Context,
) {

	claims, exists := middleware.GetUser(c)

	if !exists {

		c.JSON(
			http.StatusUnauthorized,
			gin.H{
				"success": false,
				"message": "Unauthorized",
			},
		)

		return
	}

	if strings.ToUpper(claims.Role) != constant.RoleAdmin {

		c.JSON(
			http.StatusForbidden,
			gin.H{
				"success": false,
				"message": "Hanya admin yang dapat melakukan reject",
			},
		)

		return
	}

	leaveID, err := strconv.ParseUint(
		c.Param("id"),
		10,
		64,
	)

	if err != nil {

		c.JSON(
			http.StatusBadRequest,
			gin.H{
				"success": false,
				"message": "ID tidak valid",
			},
		)

		return
	}

	var request dto.RejectLeaveRequest

	if err := c.ShouldBindJSON(
		&request,
	); err != nil {

		c.JSON(
			http.StatusBadRequest,
			gin.H{
				"success": false,
				"message": err.Error(),
			},
		)

		return
	}

	err = h.service.Reject(
		claims.UserID,
		leaveID,
		request,
	)

	if err != nil {

		c.JSON(
			http.StatusBadRequest,
			gin.H{
				"success": false,
				"message": err.Error(),
			},
		)

		return
	}

	c.JSON(
		http.StatusOK,
		gin.H{
			"success": true,
			"message": "Pengajuan cuti berhasil ditolak",
		},
	)
}
