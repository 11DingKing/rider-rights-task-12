package domain

import "strings"

func ValidateCancellation(reason, actor string) error {
	if strings.TrimSpace(reason) == "" {
		return ValidationError{Field: "reason", Message: "must not be empty"}
	}
	if strings.TrimSpace(actor) == "" {
		return ValidationError{Field: "actor", Message: "must not be empty"}
	}
	return nil
}
