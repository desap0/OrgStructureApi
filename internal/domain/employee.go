package domain

import "time"

type Employee struct {
	ID           int64      `gorm:"column:id;primaryKey" json:"id"`
	DepartmentID int64     `gorm:"column:department_id" json:"department_id"`
	FullName     string    `gorm:"column:full_name" json:"full_name"`
	Position     string    `gorm:"column:position" json:"position"`
	HiredAt      *time.Time `gorm:"column:hired_at" json:"hired_at"`
	CreatedAt    time.Time `gorm:"column:created_at" json:"created_at"`
}

func (Employee) TableName() string {
	return "employees"
}