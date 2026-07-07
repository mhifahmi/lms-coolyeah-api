package middleware

import "github.com/gin-gonic/gin"

type UserContext struct {
	UserID   uint64
	Username string
	Role     string
}

func GetUser(c *gin.Context) (*UserContext, bool) {

	userIDValue, ok := c.Get("user_id")
	if !ok {
		return nil, false
	}

	usernameValue, ok := c.Get("username")
	if !ok {
		return nil, false
	}

	roleValue, ok := c.Get("role")
	if !ok {
		return nil, false
	}

	userID, ok := userIDValue.(uint64)
	if !ok {
		return nil, false
	}

	username, ok := usernameValue.(string)
	if !ok {
		return nil, false
	}

	role, ok := roleValue.(string)
	if !ok {
		return nil, false
	}

	return &UserContext{
		UserID:   userID,
		Username: username,
		Role:     role,
	}, true
}
