package validator

import (
	"errors"
	"reflect"
	"strings"

	"github.com/go-playground/validator/v10"

	"github.com/brienze1/initializr/pkg/errs"
)

type Validate interface {
	Struct(code string, s any) error
}

type customValidator struct {
	validator *validator.Validate
}

func CustomValidator() Validate {
	validate := validator.New()
	validate.RegisterTagNameFunc(func(field reflect.StructField) string {
		name := strings.SplitN(field.Tag.Get("json"), ",", 2)[0]
		if name == "-" {
			return ""
		}
		return name
	})
	return &customValidator{validator: validate}
}

func (c *customValidator) Struct(code string, s any) error {
	err := c.validator.Struct(s)
	if err == nil {
		return nil
	}
	var validationErrors validator.ValidationErrors
	if !errors.As(err, &validationErrors) {
		return errs.BadRequestError(err.Error(), code)
	}
	details := make([]errs.ErrorDetails, 0, len(validationErrors))
	for _, fieldError := range validationErrors {
		details = append(details, errs.ErrorDetails{Attribute: fieldError.Field(), Messages: []string{messageFor(fieldError)}})
	}
	return errs.BadRequestError(details[0].Messages[0], code, details...)
}

func messageFor(fieldError validator.FieldError) string {
	if fieldError.Tag() == "required" {
		return "required"
	}
	return "failed the " + fieldError.Tag() + " rule"
}
