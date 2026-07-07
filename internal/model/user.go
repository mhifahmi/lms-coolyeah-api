package model

import "time"

type User struct {
	BaseModel

	Username string `gorm:"size:50;unique;not null"`

	Password string `gorm:"size:255;not null"`

	RoleID uint64

	Role Role

	IsActive bool `gorm:"default:true"`

	LastLogin *time.Time

	PasswordChangedAt *time.Time

	Employee *Employee `gorm:"foreignKey:UserID"`
}
