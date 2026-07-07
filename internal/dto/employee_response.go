package dto

type EmployeeListItem struct {
	ID               uint64 `json:"id"`
	EmployeeCode     string `json:"employee_code"`
	FullName         string `json:"full_name"`
	Email            string `json:"email"`
	Department       string `json:"department"`
	Position         string `json:"position"`
	EmploymentStatus string `json:"employment_status"`
}

type CreateEmployeeResponse struct {
	ID           uint64 `json:"id"`
	EmployeeCode string `json:"employee_code"`
}

// detail
type EmployeeDetailResponse struct {
	ID               uint64  `json:"id"`
	EmployeeCode     string  `json:"employee_code"`
	Username         string  `json:"username"`
	FullName         string  `json:"full_name"`
	Email            string  `json:"email"`
	Phone            string  `json:"phone"`
	BirthDate        *string `json:"birth_date"`
	HireDate         string  `json:"hire_date"`
	DepartmentID     uint64  `json:"department_id"`
	DepartmentName   string  `json:"department_name"`
	PositionID       uint64  `json:"position_id"`
	PositionName     string  `json:"position_name"`
	EmploymentStatus string  `json:"employment_status"`
	IsActive         bool    `json:"is_active"`
}

type UpdateEmployeeResponse struct {
	ID           uint64 `json:"id"`
	EmployeeCode string `json:"employee_code"`
}

type UpdateEmployeeStatusResponse struct {
	ID     uint64 `json:"id"`
	Status string `json:"status"`
}
