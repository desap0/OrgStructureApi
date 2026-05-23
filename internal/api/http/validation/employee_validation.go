package validation

import (
	"fmt"
	"time"

	apiHTTP "github.com/desap0/OrgStructureApi/internal/api/http/handler/employee/types"
	service "github.com/desap0/OrgStructureApi/internal/service/employee"
	validationpkg "github.com/desap0/OrgStructureApi/pkg/validation"
)

func ValidateCreateEmployeeRequest(
	departmentID int64,
	req apiHTTP.CreateEmployeeRequest,
) (service.CreateEmployeeInput, error) {
	fullName, err := validationpkg.NormalizeRequiredString(req.FullName, "full_name", 200)
	if err != nil {
		return service.CreateEmployeeInput{}, err
	}

	position, err := validationpkg.NormalizeRequiredString(req.Position, "position", 200)
	if err != nil {
		return service.CreateEmployeeInput{}, err
	}

	var hiredAt *time.Time

	if req.HiredAt != nil && *req.HiredAt != "" {
		parsedDate, err := time.Parse("2006-01-02", *req.HiredAt)
		if err != nil {
			return service.CreateEmployeeInput{}, fmt.Errorf("hired_at must be in format YYYY-MM-DD")
		}

		hiredAt = &parsedDate
	}

	return service.CreateEmployeeInput{
		DepartmentID: departmentID,
		FullName:     fullName,
		Position:     position,
		HiredAt:      hiredAt,
	}, nil
}