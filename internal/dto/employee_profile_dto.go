package dto

type EmployeeProfileDTO struct {
	ID             uint64 `json:"id"`
	FullName       string `json:"full_name"`
	EmployeeCode   string `json:"employee_code"`
	Username       string `json:"username"`
	Role           string `json:"role"`
	DepartmentName string `json:"department_name"`
	PositionName   string `json:"position_name"`
}
