package validator

import (
	"fmt"
	"reflect"
	"strings"

	"modular-monolith-template/internal/shared/errors"

	"github.com/gin-gonic/gin/binding"
	"github.com/go-playground/validator/v10"
)

var validate *validator.Validate

func init() {
	// Get the validator instance from gin
	if v, ok := binding.Validator.Engine().(*validator.Validate); ok {
		validate = v

		// Register custom tag name function to use json tags
		validate.RegisterTagNameFunc(func(fld reflect.StructField) string {
			name := strings.SplitN(fld.Tag.Get("json"), ",", 2)[0]
			if name == "-" {
				return ""
			}
			return name
		})

		// Register custom validators
		registerCustomValidators()
	}
}

// Validate validates a struct and returns validation errors
func Validate(data interface{}) error {
	if err := validate.Struct(data); err != nil {
		return formatValidationErrors(err)
	}
	return nil
}

// formatValidationErrors converts validator errors to our error format
func formatValidationErrors(err error) *errors.AppError {
	validationErrors, ok := err.(validator.ValidationErrors)
	if !ok {
		return errors.NewValidationError(err.Error())
	}

	var fieldErrors []errors.ValidationError
	for _, e := range validationErrors {
		fieldErrors = append(fieldErrors, errors.ValidationError{
			Field:   e.Field(),
			Message: getErrorMessage(e),
		})
	}

	return errors.NewValidationErrorWithFields(fieldErrors)
}

// getErrorMessage returns a human-readable error message for a validation error
func getErrorMessage(e validator.FieldError) string {
	field := e.Field()

	switch e.Tag() {
	case "required":
		return fmt.Sprintf("%s is required", field)
	case "email":
		return fmt.Sprintf("%s must be a valid email address", field)
	case "min":
		return fmt.Sprintf("%s must be at least %s characters", field, e.Param())
	case "max":
		return fmt.Sprintf("%s must not exceed %s characters", field, e.Param())
	case "gte":
		return fmt.Sprintf("%s must be greater than or equal to %s", field, e.Param())
	case "lte":
		return fmt.Sprintf("%s must be less than or equal to %s", field, e.Param())
	case "oneof":
		return fmt.Sprintf("%s must be one of: %s", field, e.Param())
	case "uuid":
		return fmt.Sprintf("%s must be a valid UUID", field)
	case "url":
		return fmt.Sprintf("%s must be a valid URL", field)
	case "alphanum":
		return fmt.Sprintf("%s must contain only alphanumeric characters", field)
	default:
		return fmt.Sprintf("%s is invalid", field)
	}
}

// registerCustomValidators registers custom validation rules
func registerCustomValidators() {
	// Add custom validators here
	// Example: validate.RegisterValidation("custom_tag", customValidatorFunc)
}
