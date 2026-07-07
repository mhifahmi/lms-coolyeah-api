package middleware

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"

	"github.com/mhifahmi/lms-coolyeah-api/internal/response"
	"github.com/mhifahmi/lms-coolyeah-api/internal/utils"
)

func JWTMiddleware() gin.HandlerFunc {

	return func(c *gin.Context) {

		authHeader := c.GetHeader("Authorization")

		if authHeader == "" {

			response.Error(
				c,
				http.StatusUnauthorized,
				"Authorization header is required",
				nil,
			)

			c.Abort()

			return
		}

		header := strings.Split(authHeader, " ")

		if len(header) != 2 {

			response.Error(
				c,
				http.StatusUnauthorized,
				"Invalid authorization header",
				nil,
			)

			c.Abort()

			return
		}

		if header[0] != "Bearer" {

			response.Error(
				c,
				http.StatusUnauthorized,
				"Invalid bearer token",
				nil,
			)

			c.Abort()

			return
		}

		claims, err := utils.ValidateToken(header[1])

		if err != nil {

			response.Error(
				c,
				http.StatusUnauthorized,
				"Invalid token",
				nil,
			)

			c.Abort()

			return
		}

		c.Set("user_id", claims.UserID)
		c.Set("username", claims.Username)
		c.Set("role", claims.Role)

		c.Next()

	}

}
