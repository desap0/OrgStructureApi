package department

import (
	"context"
	"errors"

	"github.com/desap0/OrgStructureApi/internal/domain"
	"github.com/desap0/OrgStructureApi/internal/repository/postgres"
	"gorm.io/gorm"
)

const (
	DeleteModeCascade  = "cascade"
	DeleteModeReassign = "reassign"
)

func NewDepartmentService(
	departmentRepo repository.DepartmentRepository,
	employeeRepo repository.EmployeeRepository,
) *DepartmentService {
	return &DepartmentService{
		departmentRepo: departmentRepo,
		employeeRepo:   employeeRepo,
	}
}

func (s *DepartmentService) Create(
	ctx context.Context,
	input CreateDepartmentInput,
) (*domain.Department, error) {
	if input.ParentID != nil {
		exists, err := s.departmentRepo.ExistsByID(ctx, *input.ParentID)
		if err != nil {
			return nil, err
		}

		if !exists {
			return nil, domain.ErrDepartmentNotFound
		}
	}

	if err := s.ensureDepartmentNameUnique(ctx, input.Name, input.ParentID, nil); err != nil {
		return nil, err
	}

	department := &domain.Department{
		Name:     input.Name,
		ParentID: input.ParentID,
	}

	if err := s.departmentRepo.Create(ctx, department); err != nil {
		return nil, err
	}

	return department, nil
}

func (s *DepartmentService) GetTree(
	ctx context.Context,
	id int64,
	depth int,
	includeEmployees bool,
	sortEmployeesBy string,
) (*DepartmentTree, error) {
	department, err := s.departmentRepo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	return s.buildTree(ctx, *department, depth, includeEmployees, sortEmployeesBy)
}

func (s *DepartmentService) Update(
	ctx context.Context,
	id int64,
	input UpdateDepartmentInput,
) (*domain.Department, error) {
	department, err := s.departmentRepo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	newName := department.Name
	newParentID := department.ParentID

	if input.Name != nil {
		newName = *input.Name
	}

	if input.ParentIDSet {
		newParentID = input.ParentID
	}

	if newParentID != nil {
		if *newParentID == id {
			return nil, domain.ErrDepartmentParentSelf
		}

		exists, err := s.departmentRepo.ExistsByID(ctx, *newParentID)
		if err != nil {
			return nil, err
		}

		if !exists {
			return nil, domain.ErrDepartmentNotFound
		}

		isInsideSubtree, err := s.isDepartmentInSubtree(ctx, id, *newParentID)
		if err != nil {
			return nil, err
		}

		if isInsideSubtree {
			return nil, domain.ErrDepartmentCycle
		}
	}

	if err := s.ensureDepartmentNameUnique(ctx, newName, newParentID, &id); err != nil {
		return nil, err
	}

	department.Name = newName
	department.ParentID = newParentID

	if err := s.departmentRepo.Update(ctx, department); err != nil {
		return nil, err
	}

	return department, nil
}

func (s *DepartmentService) Delete(
	ctx context.Context,
	id int64,
	input DeleteDepartmentInput,
) error {
	switch input.Mode {
	case DeleteModeCascade:
		return s.deleteCascade(ctx, id)

	case DeleteModeReassign:
		return s.deleteWithReassign(ctx, id, input.ReassignToDepartmentID)

	default:
		return domain.ErrInvalidDeleteMode
	}
}

func (s *DepartmentService) deleteCascade(ctx context.Context, id int64) error {
	_, err := s.departmentRepo.GetByID(ctx, id)
	if err != nil {
		return err
	}

	return s.departmentRepo.Delete(ctx, id)
}

func (s *DepartmentService) deleteWithReassign(
	ctx context.Context,
	id int64,
	reassignToDepartmentID *int64,
) error {
	if reassignToDepartmentID == nil {
		return domain.ErrReassignTargetEmpty
	}

	if id == *reassignToDepartmentID {
		return domain.ErrInvalidReassignTo
	}

	_, err := s.departmentRepo.GetByID(ctx, id)
	if err != nil {
		return err
	}

	exists, err := s.departmentRepo.ExistsByID(ctx, *reassignToDepartmentID)
	if err != nil {
		return err
	}

	if !exists {
		return domain.ErrDepartmentNotFound
	}

	subtreeIDs, err := s.collectSubtreeIDs(ctx, id)
	if err != nil {
		return err
	}

	for _, subtreeID := range subtreeIDs {
		if subtreeID == *reassignToDepartmentID {
			return domain.ErrInvalidReassignTo
		}
	}

	return s.departmentRepo.DB().Transaction(func(tx *gorm.DB) error {
		departmentRepoTx := s.departmentRepo.WithTx(tx)
		employeeRepoTx := s.employeeRepo.WithTx(tx)

		for _, subtreeID := range subtreeIDs {
			if err := employeeRepoTx.ReassignByDepartmentID(ctx, subtreeID, *reassignToDepartmentID); err != nil {
				return err
			}
		}

		if err := departmentRepoTx.Delete(ctx, id); err != nil {
			return err
		}

		return nil
	})
}

func (s *DepartmentService) buildTree(
	ctx context.Context,
	department domain.Department,
	depth int,
	includeEmployees bool,
	sortEmployeesBy string,
) (*DepartmentTree, error) {
	result := &DepartmentTree{
		Department: department,
		Children:   []DepartmentTree{},
	}

	if includeEmployees {
		employees, err := s.employeeRepo.GetByDepartmentID(ctx, department.ID, sortEmployeesBy)
		if err != nil {
			return nil, err
		}

		result.Employees = employees
	}

	if depth == 0 {
		return result, nil
	}

	children, err := s.departmentRepo.GetChildren(ctx, department.ID)
	if err != nil {
		return nil, err
	}

	for _, child := range children {
		childTree, err := s.buildTree(ctx, child, depth-1, includeEmployees, sortEmployeesBy)
		if err != nil {
			return nil, err
		}

		result.Children = append(result.Children, *childTree)
	}

	return result, nil
}

func (s *DepartmentService) ensureDepartmentNameUnique(
	ctx context.Context,
	name string,
	parentID *int64,
	currentDepartmentID *int64,
) error {
	existing, err := s.departmentRepo.GetByNameAndParent(ctx, name, parentID)
	if err != nil {
		if errors.Is(err, domain.ErrDepartmentNotFound) {
			return nil
		}

		return err
	}

	if currentDepartmentID != nil && existing.ID == *currentDepartmentID {
		return nil
	}

	return domain.ErrDepartmentAlreadyExists
}

func (s *DepartmentService) isDepartmentInSubtree(
	ctx context.Context,
	rootID int64,
	targetID int64,
) (bool, error) {
	children, err := s.departmentRepo.GetChildren(ctx, rootID)
	if err != nil {
		return false, err
	}

	for _, child := range children {
		if child.ID == targetID {
			return true, nil
		}

		found, err := s.isDepartmentInSubtree(ctx, child.ID, targetID)
		if err != nil {
			return false, err
		}

		if found {
			return true, nil
		}
	}

	return false, nil
}

func (s *DepartmentService) collectSubtreeIDs(
	ctx context.Context,
	rootID int64,
) ([]int64, error) {
	ids := []int64{rootID}

	children, err := s.departmentRepo.GetChildren(ctx, rootID)
	if err != nil {
		return nil, err
	}

	for _, child := range children {
		childIDs, err := s.collectSubtreeIDs(ctx, child.ID)
		if err != nil {
			return nil, err
		}

		ids = append(ids, childIDs...)
	}

	return ids, nil
}