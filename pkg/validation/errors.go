package validation

import "errors"

var (
	ErrInvalidDepth = errors.New("depth must be between 0 and 5")
)