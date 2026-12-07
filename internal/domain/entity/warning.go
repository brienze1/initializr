package entity

import "fmt"

type Warning struct {
	Code    string
	Message string
}

func TidyWarning(target, reason string) Warning {
	return Warning{
		Code:    "INIT-48502",
		Message: fmt.Sprintf("go mod tidy did not run in %s (%s); go.mod and go.sum hold the locked atom union — run go mod tidy there once online", target, reason),
	}
}
