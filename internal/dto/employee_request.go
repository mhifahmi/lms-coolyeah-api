package dto

type CreateEmployeeRequest struct {
	Username     string `json:"username" binding:"required"`
	Password     string `json:"password" binding:"required,min=8"`
	FullName     string `json:"full_name" binding:"required"`
	Email        string `json:"email" binding:"required,email"`
	Phone        string `json:"phone" binding:"required"`
	BirthDate    string `json:"birth_date"`
	HireDate     string `json:"hire_date" binding:"required"`
	DepartmentID uint64 `json:"department_id" binding:"required"`
	PositionID   uint64 `json:"position_id" binding:"required"`
}

type UpdateEmployeeRequest struct {
	Username     string `json:"username" binding:"required"`
	FullName     string `json:"full_name" binding:"required"`
	Email        string `json:"email" binding:"required,email"`
	Phone        string `json:"phone" binding:"required"`
	BirthDate    string `json:"birth_date"`
	HireDate     string `json:"hire_date" binding:"required"`
	DepartmentID uint64 `json:"department_id" binding:"required"`
	PositionID   uint64 `json:"position_id" binding:"required"`
}

type UpdateEmployeeStatusRequest struct {
	Status string `json:"status" binding:"required,oneof=ACTIVE RESIGNED"`
}
