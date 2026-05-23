package repository

import (
	"context"

	"github.com/desap0/OrgStructureApi/internal/domain"
	"gorm.io/gorm"
)

type EmployeeRepository interface {
	Create(ctx context.Context, employee *domain.Employee) error
	GetByDepartmentID(ctx context.Context, departmentID int64, sortBy string) ([]domain.Employee, error)
	ReassignByDepartmentID(ctx context.Context, fromDepartmentID int64, toDepartmentID int64) error
	DeleteByDepartmentID(ctx context.Context, departmentID int64) error

	WithTx(tx *gorm.DB) EmployeeRepository
	DB() *gorm.DB
}

type employeeRepository struct {
	db *gorm.DB
}

func NewEmployeeRepository(db *gorm.DB) EmployeeRepository {
	return &employeeRepository{db: db}
}

func (r *employeeRepository) DB() *gorm.DB {
	return r.db
}

func (r *employeeRepository) WithTx(tx *gorm.DB) EmployeeRepository {
	return &employeeRepository{db: tx}
}

func (r *employeeRepository) Create(ctx context.Context, employee *domain.Employee) error {
	return r.db.WithContext(ctx).Create(employee).Error
}

func (r *employeeRepository) GetByDepartmentID(
	ctx context.Context,
	departmentID int64,
	sortBy string,
) ([]domain.Employee, error) {
	var employees []domain.Employee

	order := "created_at ASC"

	if sortBy == "full_name" {
		order = "full_name ASC"
	}

	err := r.db.WithContext(ctx).
		Where("department_id = ?", departmentID).
		Order(order).
		Find(&employees).
		Error

	if err != nil {
		return nil, err
	}

	return employees, nil
}

func (r *employeeRepository) ReassignByDepartmentID(
	ctx context.Context,
	fromDepartmentID int64,
	toDepartmentID int64,
) error {
	return r.db.WithContext(ctx).
		Model(&domain.Employee{}).
		Where("department_id = ?", fromDepartmentID).
		Update("department_id", toDepartmentID).
		Error
}

func (r *employeeRepository) DeleteByDepartmentID(ctx context.Context, departmentID int64) error {
	return r.db.WithContext(ctx).
		Where("department_id = ?", departmentID).
		Delete(&domain.Employee{}).
		Error
}