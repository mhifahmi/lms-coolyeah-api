package model

type Role struct {
	BaseModel

	Code        string `gorm:"size:30;unique;not null"`
	Name        string `gorm:"size:100;not null"`
	Description string `gorm:"type:text"`

	Users []User `gorm:"foreignKey:RoleID"`
}
