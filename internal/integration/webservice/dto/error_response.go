package dto

import "strings"

const alreadyExistsCode = "already_exists"

type ErrorResponse struct {
	Message string        `json:"message"`
	Errors  []ErrorDetail `json:"errors"`
}

type ErrorDetail struct {
	Code    string `json:"code"`
	Field   string `json:"field"`
	Message string `json:"message"`
}

func (e ErrorResponse) IsNameTaken() bool {
	for _, detail := range e.Errors {
		if detail.Code == alreadyExistsCode || (detail.Field == "name" && strings.Contains(detail.Message, "already exists")) {
			return true
		}
	}
	return false
}
