package utils

import (
	"net/http"
	"os"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"github.com/mhifahmi/lms-coolyeah-api/internal/response"
)

type JWTClaim struct {
	UserID uint64

	Username string

	Role string

	jwt.RegisteredClaims
}

func GenerateToken(
	userID uint64,
	username string,
	role string,
) (string, error) {

	claims := JWTClaim{
		UserID:   userID,
		Username: username,
		Role:     role,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(
				time.Now().Add(24 * time.Hour),
			),
			IssuedAt: jwt.NewNumericDate(time.Now()),
		},
	}

	token := jwt.NewWithClaims(
		jwt.SigningMethodHS256,
		claims,
	)

	return token.SignedString(
		[]byte(os.Getenv("JWT_SECRET")),
	)

}

func ValidateToken(
	tokenString string,
) (*JWTClaim, error) {

	token, err := jwt.ParseWithClaims(
		tokenString,
		&JWTClaim{},
		func(token *jwt.Token) (interface{}, error) {
			return []byte(os.Getenv("JWT_SECRET")), nil
		},
	)

	if err != nil {
		return nil, err
	}

	claims, ok := token.Claims.(*JWTClaim)

	if !ok || !token.Valid {
		return nil, jwt.ErrTokenInvalidClaims
	}

	return claims, nil
}

func GetUserID(c *gin.Context) (uint64, bool) {
	userID, exists := c.Get("user_id")

	if !exists {
		response.Error(
			c,
			http.StatusUnauthorized,
			"Unauthorized",
			nil,
		)
		return 0, false
	}

	id, ok := userID.(uint64)

	if !ok {
		response.Error(
			c,
			http.StatusUnauthorized,
			"Unauthorized",
			nil,
		)
		return 0, false
	}

	return id, true
}
