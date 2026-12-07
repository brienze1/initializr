package entity

import "fmt"

const TidyWarningCode = "INIT-48502"

type Warning struct {
	Code    string
	Message string
}

func TidyWarning(target, reason string) Warning {
	return Warning{
		Code:    TidyWarningCode,
		Message: fmt.Sprintf("go mod tidy did not run in %s (%s); go.mod and go.sum hold the locked atom union — run go mod tidy there once online", target, reason),
	}
}
