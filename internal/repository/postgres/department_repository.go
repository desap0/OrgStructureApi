package repository

import (
	"context"
	"errors"

	"github.com/desap0/OrgStructureApi/internal/domain"
	"gorm.io/gorm"
)

type DepartmentRepository interface {
	Create(ctx context.Context, department *domain.Department) error
	GetByID(ctx context.Context, id int64) (*domain.Department, error)
	ExistsByID(ctx context.Context, id int64) (bool, error)

	GetChildren(ctx context.Context, parentID int64) ([]domain.Department, error)
	GetByNameAndParent(ctx context.Context, name string, parentID *int64) (*domain.Department, error)

	Update(ctx context.Context, department *domain.Department) error
	Delete(ctx context.Context, id int64) error

	WithTx(tx *gorm.DB) DepartmentRepository
	DB() *gorm.DB
}

type departmentRepository struct {
	db *gorm.DB
}

func NewDepartmentRepository(db *gorm.DB) DepartmentRepository {
	return &departmentRepository{db: db}
}

func (r *departmentRepository) DB() *gorm.DB {
	return r.db
}

func (r *departmentRepository) WithTx(tx *gorm.DB) DepartmentRepository {
	return &departmentRepository{db: tx}
}

func (r *departmentRepository) Create(ctx context.Context, department *domain.Department) error {
	return r.db.WithContext(ctx).Create(department).Error
}

func (r *departmentRepository) GetByID(ctx context.Context, id int64) (*domain.Department, error) {
	var department domain.Department

	err := r.db.WithContext(ctx).
		Where("id = ?", id).
		First(&department).
		Error

	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, domain.ErrDepartmentNotFound
	}

	if err != nil {
		return nil, err
	}

	return &department, nil
}

func (r *departmentRepository) ExistsByID(ctx context.Context, id int64) (bool, error) {
	var count int64

	err := r.db.WithContext(ctx).
		Model(&domain.Department{}).
		Where("id = ?", id).
		Count(&count).
		Error

	if err != nil {
		return false, err
	}

	return count > 0, nil
}

func (r *departmentRepository) GetChildren(ctx context.Context, parentID int64) ([]domain.Department, error) {
	var departments []domain.Department

	err := r.db.WithContext(ctx).
		Where("parent_id = ?", parentID).
		Order("created_at ASC").
		Find(&departments).
		Error

	if err != nil {
		return nil, err
	}

	return departments, nil
}

func (r *departmentRepository) GetByNameAndParent(
	ctx context.Context,
	name string,
	parentID *int64,
) (*domain.Department, error) {
	var department domain.Department

	query := r.db.WithContext(ctx).
		Where("lower(name) = lower(?)", name)

	if parentID == nil {
		query = query.Where("parent_id IS NULL")
	} else {
		query = query.Where("parent_id = ?", *parentID)
	}

	err := query.First(&department).Error

	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, domain.ErrDepartmentNotFound
	}

	if err != nil {
		return nil, err
	}

	return &department, nil
}

func (r *departmentRepository) Update(ctx context.Context, department *domain.Department) error {
	err := r.db.WithContext(ctx).
		Model(&domain.Department{}).
		Where("id = ?", department.ID).
		Updates(map[string]any{
			"name":      department.Name,
			"parent_id": department.ParentID,
		}).
		Error

	if err != nil {
		return err
	}

	return nil
}

func (r *departmentRepository) Delete(ctx context.Context, id int64) error {
	result := r.db.WithContext(ctx).
		Delete(&domain.Department{}, id)

	if result.Error != nil {
		return result.Error
	}

	if result.RowsAffected == 0 {
		return domain.ErrDepartmentNotFound
	}

	return nil
}