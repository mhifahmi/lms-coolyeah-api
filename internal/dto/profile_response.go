package dto

type ProfileResponse struct {
	ID uint64 `json:"id"`

	Username string `json:"username"`

	FullName string `json:"full_name"`

	Role string `json:"role"`

	Department string `json:"department"`

	Position string `json:"position"`
}
