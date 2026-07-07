package model

type Department struct {
	BaseModel

	Code        string `gorm:"size:20;unique;not null"`
	Name        string `gorm:"size:100;not null"`
	Description string `gorm:"type:text"`

	Employees []Employee `gorm:"foreignKey:DepartmentID"`
}
