package validation

import (
	"errors"

	apiHTTP "github.com/desap0/OrgStructureApi/internal/api/http/handler/department/types"
	service "github.com/desap0/OrgStructureApi/internal/service/department"
	"github.com/desap0/OrgStructureApi/pkg/validation"
)

var (
	ErrInvalidDepth      = errors.New("depth must be between 0 and 5")
	ErrInvalidDeleteMode = errors.New("mode must be cascade or reassign")
	ErrReassignRequired = errors.New("reassign_to_department_id is required when mode is reassign")
)

func ValidateCreateDepartmentRequest(
	req apiHTTP.CreateDepartmentRequest,
) (service.CreateDepartmentInput, error) {
	name, err := validation.NormalizeRequiredString(req.Name, "name", 200)
	if err != nil {
		return service.CreateDepartmentInput{}, err
	}

	return service.CreateDepartmentInput{
		Name:     name,
		ParentID: req.ParentID,
	}, nil
}

func ValidateUpdateDepartmentRequest(
	req apiHTTP.UpdateDepartmentRequest,
) (service.UpdateDepartmentInput, error) {
	var name *string

	if req.Name != nil {
		normalizedName, err := validation.NormalizeRequiredString(*req.Name, "name", 200)
		if err != nil {
			return service.UpdateDepartmentInput{}, err
		}

		name = &normalizedName
	}

	return service.UpdateDepartmentInput{
		Name:        name,
		ParentID:    req.ParentID.Value,
		ParentIDSet: req.ParentID.Set,
	}, nil
}

func ValidateGetDepartmentQuery(depth int) error {
	if depth < 0 || depth > 5 {
		return ErrInvalidDepth
	}

	return nil
}

func ValidateDeleteDepartmentQuery(
	mode string,
	reassignToDepartmentID *int64,
) (service.DeleteDepartmentInput, error) {
	if mode == "" {
		mode = service.DeleteModeCascade
	}

	if mode != service.DeleteModeCascade && mode != service.DeleteModeReassign {
		return service.DeleteDepartmentInput{}, ErrInvalidDeleteMode
	}

	if mode == service.DeleteModeReassign && reassignToDepartmentID == nil {
		return service.DeleteDepartmentInput{}, ErrReassignRequired
	}

	return service.DeleteDepartmentInput{
		Mode:                   mode,
		ReassignToDepartmentID: reassignToDepartmentID,
	}, nil
}