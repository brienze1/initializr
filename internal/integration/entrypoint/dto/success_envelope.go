package dto

const SchemaVersion = "1"

type SuccessEnvelope struct {
	Result        any    `json:"result"`
	SchemaVersion string `json:"schemaVersion"`
	Command       string `json:"command"`
}

func NewSuccessEnvelope(command string, result any) SuccessEnvelope {
	return SuccessEnvelope{SchemaVersion: SchemaVersion, Command: command, Result: result}
}
