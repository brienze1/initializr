package dto

type ErrorEnvelope struct {
	SchemaVersion string        `json:"schemaVersion"`
	Command       string        `json:"command"`
	Error         ErrorResponse `json:"error"`
}

func NewErrorEnvelope(command string, response ErrorResponse) ErrorEnvelope {
	return ErrorEnvelope{SchemaVersion: SchemaVersion, Command: command, Error: response}
}
