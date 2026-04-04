package helper

import (
	"fmt"

	"github.com/go-playground/validator/v10"
)

func FormatValidationError(err error) interface{} {
	errors := make(map[string]string)
	for _, err := range err.(validator.ValidationErrors) {
		errors[err.Field()] = fmt.Sprintf("Field validation failed for '%s' tag", err.Tag())
	}
	return errors
}
