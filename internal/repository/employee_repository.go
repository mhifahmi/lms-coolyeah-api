package repository

import (
	"fmt"

	"github.com/mhifahmi/lms-coolyeah-api/internal/dto"
	"github.com/mhifahmi/lms-coolyeah-api/internal/model"
	"gorm.io/gorm"
)

type EmployeeRepository struct {
	db *gorm.DB
}

func NewEmployeeRepository(db *gorm.DB) *EmployeeRepository {
	return &EmployeeRepository{
		db: db,
	}
}

func (r *EmployeeRepository) GetEmployees() (
	[]dto.EmployeeListItem,
	error,
) {

	var employees []dto.EmployeeListItem

	err := r.db.
		Table("employees e").
		Select(`
			e.id,
			e.employee_code,
			e.full_name,
			e.email,
			d.name AS department,
			p.name AS position,
			e.employment_status
		`).
		Joins("JOIN departments d ON d.id = e.department_id").
		Joins("JOIN positions p ON p.id = e.position_id").
		Order("e.employee_code ASC").
		Scan(&employees).Error

	if err != nil {
		return nil, err
	}

	return employees, nil
}

func (r *EmployeeRepository) UsernameExists(
	username string,
) (bool, error) {

	var count int64

	err := r.db.
		Model(&model.User{}).
		Where(
			"username = ?",
			username,
		).
		Count(&count).
		Error

	if err != nil {
		return false, err
	}

	return count > 0, nil

}

func (r *EmployeeRepository) EmailExists(
	email string,
) (bool, error) {

	var count int64

	err := r.db.
		Model(&model.Employee{}).
		Where(
			"email = ?",
			email,
		).
		Count(&count).
		Error

	if err != nil {
		return false, err
	}

	return count > 0, nil

}

func (r *EmployeeRepository) DepartmentExists(
	id uint64,
) (bool, error) {

	var count int64

	err := r.db.
		Model(&model.Department{}).
		Where(
			"id = ?",
			id,
		).
		Count(&count).
		Error

	if err != nil {
		return false, err
	}

	return count > 0, nil

}

func (r *EmployeeRepository) PositionExists(
	id uint64,
) (bool, error) {

	var count int64

	err := r.db.
		Model(&model.Position{}).
		Where(
			"id = ?",
			id,
		).
		Count(&count).
		Error

	if err != nil {
		return false, err
	}

	return count > 0, nil

}

func (r *EmployeeRepository) GetEmployeeRole() (
	*model.Role,
	error,
) {

	var role model.Role

	err := r.db.
		Where(
			"code = ?",
			"EMPLOYEE",
		).
		First(&role).
		Error

	if err != nil {
		return nil, err
	}

	return &role, nil

}

func (r *EmployeeRepository) GenerateEmployeeCode() (
	string,
	error,
) {

	var lastID uint64

	err := r.db.
		Model(&model.Employee{}).
		Select(
			"COALESCE(MAX(id),0)",
		).
		Scan(&lastID).
		Error

	if err != nil {
		return "", err
	}

	code := fmt.Sprintf(
		"EMP%04d",
		lastID+1,
	)

	return code, nil

}

func (r *EmployeeRepository) CreateEmployee(
	user *model.User,
	employee *model.Employee,
	balance *model.LeaveBalance,
) error {

	return r.db.Transaction(func(tx *gorm.DB) error {

		//---------------------------------------
		// Create User
		//---------------------------------------

		if err := tx.Create(user).Error; err != nil {
			return err
		}

		//---------------------------------------
		// Create Employee
		//---------------------------------------

		employee.UserID = user.ID

		if err := tx.Create(employee).Error; err != nil {
			return err
		}

		//---------------------------------------
		// Create Leave Balance
		//---------------------------------------

		balance.EmployeeID = employee.ID

		if err := tx.Create(balance).Error; err != nil {
			return err
		}

		return nil

	})

}

func (r *EmployeeRepository) GetEmployeeDetail(
	id uint64,
) (
	*dto.EmployeeDetailResponse,
	error,
) {

	var employee dto.EmployeeDetailResponse

	err := r.db.
		Table("employees e").
		Select(`
			e.id,
			e.employee_code,
			u.username,
			e.full_name,
			e.email,
			e.phone,
			DATE_FORMAT(e.birth_date,'%Y-%m-%d') AS birth_date,
			DATE_FORMAT(e.hire_date,'%Y-%m-%d') AS hire_date,
			d.id AS department_id,
			d.name AS department_name,
			p.id AS position_id,
			p.name AS position_name,
			e.employment_status,
			u.is_active
		`).
		Joins("JOIN users u ON u.id = e.user_id").
		Joins("JOIN departments d ON d.id = e.department_id").
		Joins("JOIN positions p ON p.id = e.position_id").
		Where("e.id = ?", id).
		First(&employee).
		Error

	if err != nil {

		return nil, err

	}

	return &employee, nil

}

func (r *EmployeeRepository) GetEmployee(
	id uint64,
) (
	*model.Employee,
	error,
) {

	var employee model.Employee

	err := r.db.
		Preload("User").
		First(
			&employee,
			id,
		).
		Error

	if err != nil {
		return nil, err
	}

	return &employee, nil

}

func (r *EmployeeRepository) UsernameExistsExcept(
	username string,
	userID uint64,
) (
	bool,
	error,
) {

	var count int64

	err := r.db.
		Model(&model.User{}).
		Where(
			"username = ? AND id <> ?",
			username,
			userID,
		).
		Count(&count).
		Error

	if err != nil {
		return false, err
	}

	return count > 0, nil

}

func (r *EmployeeRepository) EmailExistsExcept(
	email string,
	employeeID uint64,
) (
	bool,
	error,
) {

	var count int64

	err := r.db.
		Model(&model.Employee{}).
		Where(
			"email = ? AND id <> ?",
			email,
			employeeID,
		).
		Count(&count).
		Error

	if err != nil {
		return false, err
	}

	return count > 0, nil

}

func (r *EmployeeRepository) UpdateEmployee(
	employee *model.Employee,
) error {

	return r.db.Transaction(func(tx *gorm.DB) error {

		//---------------------------------------
		// Update User
		//---------------------------------------

		if err := tx.
			Model(&employee.User).
			Update(
				"username",
				employee.User.Username,
			).Error; err != nil {

			return err

		}

		//---------------------------------------
		// Update Employee
		//---------------------------------------

		if err := tx.
			Model(employee).
			Updates(map[string]any{

				"full_name": employee.FullName,

				"email": employee.Email,

				"phone": employee.Phone,

				"birth_date": employee.BirthDate,

				"hire_date": employee.HireDate,

				"department_id": employee.DepartmentID,

				"position_id": employee.PositionID,
			}).Error; err != nil {

			return err

		}

		return nil

	})

}

func (r *EmployeeRepository) UpdateEmployeeStatus(
	employee *model.Employee,
) error {

	return r.db.Transaction(func(tx *gorm.DB) error {

		//---------------------------------------
		// Update User
		//---------------------------------------

		if err := tx.
			Model(&employee.User).
			Update(
				"is_active",
				employee.User.IsActive,
			).Error; err != nil {

			return err

		}

		//---------------------------------------
		// Update Employee
		//---------------------------------------

		if err := tx.
			Model(employee).
			Update(
				"employment_status",
				employee.EmploymentStatus,
			).Error; err != nil {

			return err

		}

		return nil

	})

}
