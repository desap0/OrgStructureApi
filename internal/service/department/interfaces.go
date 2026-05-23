package department

import (
	"github.com/desap0/OrgStructureApi/internal/domain"
	repository "github.com/desap0/OrgStructureApi/internal/repository/postgres"
)

type DepartmentService struct {
	departmentRepo repository.DepartmentRepository
	employeeRepo   repository.EmployeeRepository
}

type CreateDepartmentInput struct {
	Name     string
	ParentID *int64
}

type UpdateDepartmentInput struct {
	Name *string
	ParentID    *int64
	ParentIDSet bool
}

type DeleteDepartmentInput struct {
	Mode                   string
	ReassignToDepartmentID *int64
}

type DepartmentTree struct {
	Department domain.Department `json:"department"`
	Employees  []domain.Employee `json:"employees,omitempty"`
	Children   []DepartmentTree  `json:"children"`
}
