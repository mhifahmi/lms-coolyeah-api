package model

type Position struct {
	BaseModel

	Code        string `gorm:"size:20;unique;not null"`
	Name        string `gorm:"size:100;not null"`
	Description string `gorm:"type:text"`

	Employees []Employee `gorm:"foreignKey:PositionID"`
}
