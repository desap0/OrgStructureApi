package types

import "github.com/desap0/OrgStructureApi/pkg/validation"


type CreateDepartmentRequest struct {
	Name     string `json:"name"`
	ParentID *int64 `json:"parent_id"`
}

type UpdateDepartmentRequest struct {
	Name     *string       `json:"name"`
	ParentID validation.NullableInt64 `json:"parent_id"`
}