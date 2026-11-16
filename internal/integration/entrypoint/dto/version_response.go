package dto

type VersionResponse struct {
	Version string `json:"version"`
	Commit  string `json:"commit"`
	Date    string `json:"date"`
}

func NewVersionResponse(version, commit, date string) VersionResponse {
	return VersionResponse{Version: version, Commit: commit, Date: date}
}
