package domain

import "errors"

var (
	ErrDepartmentNotFound = errors.New("department not found")
	ErrEmployeeNotFound   = errors.New("employee not found")

	ErrInvalidDepartmentName = errors.New("department name must be between 1 and 200 characters")
	ErrInvalidEmployeeName   = errors.New("employee full name must be between 1 and 200 characters")
	ErrInvalidPosition       = errors.New("employee position must be between 1 and 200 characters")

	ErrDepartmentAlreadyExists = errors.New("department with this name already exists in parent")
	ErrDepartmentParentSelf    = errors.New("department cannot be parent of itself")
	ErrDepartmentCycle         = errors.New("department cannot be moved inside its own subtree")

	ErrInvalidDepth        = errors.New("depth must be between 0 and 5")
	ErrInvalidDeleteMode   = errors.New("delete mode must be cascade or reassign")
	ErrReassignTargetEmpty = errors.New("reassign_to_department_id is required")
	ErrInvalidReassignTo   = errors.New("cannot reassign employees to deleted department or its subtree")
)