package employee

import (
	"context"

	"github.com/desap0/OrgStructureApi/internal/domain"
	repository "github.com/desap0/OrgStructureApi/internal/repository/postgres"
)

func NewEmployeeService(
	employeeRepo repository.EmployeeRepository,
	departmentRepo repository.DepartmentRepository,
) *EmployeeService {
	return &EmployeeService{
		employeeRepo:   employeeRepo,
		departmentRepo: departmentRepo,
	}
}

func (s *EmployeeService) Create(ctx context.Context, input CreateEmployeeInput) (*domain.Employee, error) {
	exists, err := s.departmentRepo.ExistsByID(ctx, input.DepartmentID)
	if err != nil {
		return nil, err
	}

	if !exists {
		return nil, domain.ErrDepartmentNotFound
	}

	employee := &domain.Employee{
		DepartmentID: input.DepartmentID,
		FullName:     input.FullName,
		Position:     input.Position,
		HiredAt:      input.HiredAt,
	}

	if err := s.employeeRepo.Create(ctx, employee); err != nil {
		return nil, err
	}

	return employee, nil
}