package employee

import (
	"time"

	repository "github.com/desap0/OrgStructureApi/internal/repository/postgres"
)

type EmployeeService struct {
	employeeRepo   repository.EmployeeRepository
	departmentRepo repository.DepartmentRepository
}

type CreateEmployeeInput struct {
	DepartmentID int64
	FullName     string
	Position     string
	HiredAt      *time.Time
}