package dto

const SchemaVersion = "1"

type SuccessEnvelope struct {
	SchemaVersion string `json:"schemaVersion"`
	Command       string `json:"command"`
	Result        any    `json:"result"`
}

func NewSuccessEnvelope(command string, result any) SuccessEnvelope {
	return SuccessEnvelope{SchemaVersion: SchemaVersion, Command: command, Result: result}
}
