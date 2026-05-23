package validation

import (
	"fmt"
	"strings"
)

func NormalizeRequiredString(value string, fieldName string, maxLength int) (string, error) {
	normalized := strings.TrimSpace(value)

	if normalized == "" {
		return "", fmt.Errorf("%s is required", fieldName)
	}

	if len([]rune(normalized)) > maxLength {
		return "", fmt.Errorf("%s must be no longer than %d characters", fieldName, maxLength)
	}

	return normalized, nil
}