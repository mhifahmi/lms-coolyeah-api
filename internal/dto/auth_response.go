package dto

type LoginResponse struct {
	Token string `json:"token"`

	UserID uint64 `json:"user_id"`

	Username string `json:"username"`

	FullName string `json:"full_name"`

	Role string `json:"role"`
}
