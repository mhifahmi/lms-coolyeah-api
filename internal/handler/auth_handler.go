package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/mhifahmi/lms-coolyeah-api/internal/dto"
	"github.com/mhifahmi/lms-coolyeah-api/internal/repository"
	"github.com/mhifahmi/lms-coolyeah-api/internal/response"
	"github.com/mhifahmi/lms-coolyeah-api/internal/utils"
)

type AuthHandler struct {
	repository *repository.AuthRepository
}

func NewAuthHandler(
	repository *repository.AuthRepository,
) *AuthHandler {
	return &AuthHandler{
		repository: repository,
	}
}

func (h *AuthHandler) Login(c *gin.Context) {
	var request dto.LoginRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		response.Error(
			c,
			http.StatusBadRequest,
			"Request tidak valid",
			err.Error(),
		)
		return
	}

	user, err := h.repository.FindByUsername(request.Username)
	if err != nil {
		response.Error(
			c,
			http.StatusUnauthorized,
			"Username atau password salah",
			nil,
		)
		return
	}

	err = utils.ComparePassword(
		user.Password,
		request.Password,
	)

	if err != nil {
		response.Error(
			c,
			http.StatusUnauthorized,
			"Username atau password salah",
			nil,
		)
		return
	}

	token, err := utils.GenerateToken(
		user.ID,
		user.Username,
		user.Role.Code,
	)

	if err != nil {
		response.Error(
			c,
			http.StatusInternalServerError,
			"Gagal membuat token",
			nil,
		)
		return
	}

	result := dto.LoginResponse{
		Token:    token,
		UserID:   user.ID,
		Username: user.Username,
		Role:     user.Role.Code,
		FullName: user.Employee.FullName,
	}

	response.Success(
		c,
		http.StatusOK,
		"Login berhasil",
		result,
	)

}

func (h *AuthHandler) Profile(c *gin.Context) {
	userID := c.GetUint64("user_id")
	user, err := h.repository.FindByID(userID)
	if err != nil {
		response.Error(
			c,
			http.StatusNotFound,
			"User tidak ditemukan",
			nil,
		)
		return
	}

	result := dto.ProfileResponse{
		ID:         user.ID,
		Username:   user.Username,
		FullName:   user.Employee.FullName,
		Role:       user.Role.Code,
		Department: user.Employee.Department.Name,
		Position:   user.Employee.Position.Name,
	}

	response.Success(
		c,
		http.StatusOK,
		"Success",
		result,
	)
}
