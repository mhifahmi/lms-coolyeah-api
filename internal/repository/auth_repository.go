package repository

import (
	"github.com/mhifahmi/lms-coolyeah-api/internal/app"
	"github.com/mhifahmi/lms-coolyeah-api/internal/model"
)

type AuthRepository struct {
	app *app.Application
}

func NewAuthRepository(
	app *app.Application,
) *AuthRepository {

	return &AuthRepository{
		app: app,
	}

}

func (r *AuthRepository) FindByUsername(username string) (*model.User, error) {

	var user model.User

	err := r.app.DB.
		Preload("Role").
		Preload("Employee").
		Preload("Employee.Department").
		Preload("Employee.Position").
		Where("username = ?", username).
		First(&user).Error

	if err != nil {
		return nil, err
	}

	return &user, nil
}

func (r *AuthRepository) FindByID(
	id uint64,
) (*model.User, error) {

	var user model.User

	err := r.app.DB.
		Preload("Role").
		Preload("Employee").
		Preload("Employee.Department").
		Preload("Employee.Position").
		First(&user, id).Error

	if err != nil {
		return nil, err
	}

	return &user, nil

}
