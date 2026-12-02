package renderer

type lockCorrection struct {
	DropRequire []string           `json:"dropRequire,omitempty"`
	SetRequire  []correctedRequire `json:"setRequire,omitempty"`
	DropSum     []string           `json:"dropSum,omitempty"`
	AddSum      []string           `json:"addSum,omitempty"`
}

type correctedRequire struct {
	Path     string `json:"path"`
	Version  string `json:"version"`
	Indirect bool   `json:"indirect"`
}
