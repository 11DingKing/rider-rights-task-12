package domain

func ValidateCancellation(reason, actor string) error {
	if actor == "" {
		return ValidationError{Field: "actor", Message: "must not be empty"}
	}
	return nil
}
