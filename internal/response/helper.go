package response

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func Success(
	c *gin.Context,
	status int,
	message string,
	data interface{},
) {

	c.JSON(status, Response{
		Success: true,
		Message: message,
		Data:    data,
	})

}

func SuccessOK(
	c *gin.Context,
	message string,
	data interface{},
) {

	c.JSON(http.StatusOK, Response{
		Success: true,
		Message: message,
		Data:    data,
	})

}

func Error(
	c *gin.Context,
	status int,
	message string,
	err interface{},
) {

	c.JSON(status, Response{
		Success: false,
		Message: message,
		Error:   err,
	})

}
