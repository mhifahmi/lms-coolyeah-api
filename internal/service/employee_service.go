package service

import (
	"fmt"
	"time"

	"github.com/mhifahmi/lms-coolyeah-api/internal/dto"
	"github.com/mhifahmi/lms-coolyeah-api/internal/model"
	"github.com/mhifahmi/lms-coolyeah-api/internal/repository"
	"golang.org/x/crypto/bcrypt"
)

type EmployeeService struct {
	repo *repository.EmployeeRepository
}

func NewEmployeeService(
	repo *repository.EmployeeRepository,
) *EmployeeService {

	return &EmployeeService{
		repo: repo,
	}
}

func (s *EmployeeService) GetEmployees() (
	[]dto.EmployeeListItem,
	error,
) {

	return s.repo.GetEmployees()

}

func (s *EmployeeService) Create(
	req dto.CreateEmployeeRequest,
) (
	*dto.CreateEmployeeResponse,
	error,
) {
	//---------------------------------------
	// Validate Username
	//---------------------------------------

	exists, err := s.repo.UsernameExists(
		req.Username,
	)

	if err != nil {
		return nil, err
	}

	if exists {
		return nil, fmt.Errorf(
			"username sudah digunakan",
		)
	}

	//---------------------------------------
	// Validate Email
	//---------------------------------------

	exists, err = s.repo.EmailExists(
		req.Email,
	)

	if err != nil {
		return nil, err
	}

	if exists {
		return nil, fmt.Errorf(
			"email sudah digunakan",
		)
	}

	//---------------------------------------
	// Validate Department
	//---------------------------------------

	exists, err = s.repo.DepartmentExists(
		req.DepartmentID,
	)

	if err != nil {
		return nil, err
	}

	if !exists {
		return nil, fmt.Errorf(
			"department tidak ditemukan",
		)
	}

	//---------------------------------------
	// Validate Position
	//---------------------------------------

	exists, err = s.repo.PositionExists(
		req.PositionID,
	)

	if err != nil {
		return nil, err
	}

	if !exists {
		return nil, fmt.Errorf(
			"position tidak ditemukan",
		)
	}

	//---------------------------------------
	// Get Employee Role
	//---------------------------------------

	role, err := s.repo.GetEmployeeRole()

	if err != nil {
		return nil, err
	}

	//---------------------------------------
	// Generate Employee Code
	//---------------------------------------

	employeeCode, err :=
		s.repo.GenerateEmployeeCode()

	if err != nil {
		return nil, err
	}

	//---------------------------------------
	// Hash Password
	//---------------------------------------

	hashedPassword, err := bcrypt.GenerateFromPassword(
		[]byte(req.Password),
		bcrypt.DefaultCost,
	)

	if err != nil {
		return nil, err
	}

	var birthDate *time.Time

	if req.BirthDate != "" {

		date, err := time.Parse(
			"2006-01-02",
			req.BirthDate,
		)

		if err != nil {
			return nil, err
		}

		birthDate = &date

	}

	hireDate, err := time.Parse(
		"2006-01-02",
		req.HireDate,
	)

	if err != nil {
		return nil, err
	}

	user := model.User{

		Username: req.Username,

		Password: string(
			hashedPassword,
		),

		RoleID: role.ID,

		IsActive: true,
	}

	employee := model.Employee{
		EmployeeCode:     employeeCode,
		FullName:         req.FullName,
		Email:            req.Email,
		Phone:            req.Phone,
		BirthDate:        birthDate,
		HireDate:         hireDate,
		DepartmentID:     req.DepartmentID,
		PositionID:       req.PositionID,
		EmploymentStatus: "ACTIVE",
	}

	currentYear := time.Now().Year()

	expiredAt := time.Date(
		currentYear+1,
		time.March,
		31,
		0,
		0,
		0,
		0,
		time.Local,
	)

	balance := model.LeaveBalance{
		Year:               currentYear,
		AnnualQuota:        12,
		AnnualRemaining:    12,
		CarryOverQuota:     3,
		CarryOverRemaining: 3,
		CarryOverExpiredAt: expiredAt,
	}

	err = s.repo.CreateEmployee(
		&user,
		&employee,
		&balance,
	)

	if err != nil {
		return nil, err
	}

	return &dto.CreateEmployeeResponse{
		ID:           employee.ID,
		EmployeeCode: employee.EmployeeCode,
	}, nil
}

func (s *EmployeeService) GetDetail(
	id uint64,
) (
	*dto.EmployeeDetailResponse,
	error,
) {

	return s.repo.GetEmployeeDetail(id)

}

func (s *EmployeeService) Update(
	id uint64,
	req dto.UpdateEmployeeRequest,
) (
	*dto.UpdateEmployeeResponse,
	error,
) {

	//---------------------------------------
	// Get Employee
	//---------------------------------------

	employee, err :=
		s.repo.GetEmployee(id)

	if err != nil {
		return nil, err
	}

	//---------------------------------------
	// Validate Username
	//---------------------------------------

	exists, err :=
		s.repo.UsernameExistsExcept(
			req.Username,
			employee.UserID,
		)

	if err != nil {
		return nil, err
	}

	if exists {

		return nil, fmt.Errorf(
			"username sudah digunakan",
		)

	}

	//---------------------------------------
	// Validate Email
	//---------------------------------------

	exists, err =
		s.repo.EmailExistsExcept(
			req.Email,
			employee.ID,
		)

	if err != nil {
		return nil, err
	}

	if exists {

		return nil, fmt.Errorf(
			"email sudah digunakan",
		)

	}

	//---------------------------------------
	// Validate Department
	//---------------------------------------

	exists, err =
		s.repo.DepartmentExists(
			req.DepartmentID,
		)

	if err != nil {
		return nil, err
	}

	if !exists {

		return nil, fmt.Errorf(
			"department tidak ditemukan",
		)

	}

	//---------------------------------------
	// Validate Position
	//---------------------------------------

	exists, err =
		s.repo.PositionExists(
			req.PositionID,
		)

	if err != nil {
		return nil, err
	}

	if !exists {

		return nil, fmt.Errorf(
			"position tidak ditemukan",
		)

	}

	//---------------------------------------
	// Parse Birth Date
	//---------------------------------------

	var birthDate *time.Time

	if req.BirthDate != "" {

		date, err := time.Parse(
			"2006-01-02",
			req.BirthDate,
		)

		if err != nil {
			return nil, err
		}

		birthDate = &date

	}

	//---------------------------------------
	// Parse Hire Date
	//---------------------------------------

	hireDate, err := time.Parse(
		"2006-01-02",
		req.HireDate,
	)

	if err != nil {
		return nil, err
	}

	//---------------------------------------
	// Mapping User
	//---------------------------------------

	employee.User.Username =
		req.Username

	//---------------------------------------
	// Mapping Employee
	//---------------------------------------

	employee.FullName =
		req.FullName

	employee.Email =
		req.Email

	employee.Phone =
		req.Phone

	employee.BirthDate =
		birthDate

	employee.HireDate =
		hireDate

	employee.DepartmentID =
		req.DepartmentID

	employee.PositionID =
		req.PositionID

	//---------------------------------------
	// Save
	//---------------------------------------

	err = s.repo.UpdateEmployee(
		employee,
	)

	if err != nil {
		return nil, err
	}

	//---------------------------------------
	// Response
	//---------------------------------------

	return &dto.UpdateEmployeeResponse{

		ID: employee.ID,

		EmployeeCode: employee.EmployeeCode,
	}, nil

}

func (s *EmployeeService) UpdateStatus(
	id uint64,
	req dto.UpdateEmployeeStatusRequest,
) (
	*dto.UpdateEmployeeStatusResponse,
	error,
) {

	//---------------------------------------
	// Get Employee
	//---------------------------------------

	employee, err :=
		s.repo.GetEmployee(id)

	if err != nil {
		return nil, err
	}

	//---------------------------------------
	// Mapping Status
	//---------------------------------------

	employee.EmploymentStatus =
		req.Status

	employee.User.IsActive =
		req.Status == "ACTIVE"

	//---------------------------------------
	// Save
	//---------------------------------------

	err = s.repo.UpdateEmployeeStatus(
		employee,
	)

	if err != nil {
		return nil, err
	}

	//---------------------------------------
	// Response
	//---------------------------------------

	return &dto.UpdateEmployeeStatusResponse{

		ID: employee.ID,

		Status: employee.EmploymentStatus,
	}, nil

}
