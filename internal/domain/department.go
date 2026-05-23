package domain

import "time"

type Department struct {
	ID        int64      `gorm:"column:id;primaryKey" json:"id"`
	Name      string     `gorm:"column:name" json:"name"`
	ParentID  *int64     `gorm:"column:parent_id" json:"parent_id"`
	CreatedAt time.Time  `gorm:"column:created_at" json:"created_at"`

	Employees []Employee   `gorm:"foreignKey:DepartmentID" json:"-"`
	Children  []Department `gorm:"foreignKey:ParentID" json:"-"`
}

func (Department) TableName() string {
	return "departments"
}