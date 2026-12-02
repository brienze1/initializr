package dto

import "github.com/brienze1/initializr/internal/domain/entity"

type SkippedFile struct {
	Path   string `json:"path"`
	Reason string `json:"reason"`
}

func NewSkippedFiles(skipped []entity.SkippedFile) []SkippedFile {
	files := make([]SkippedFile, 0, len(skipped))
	for _, file := range skipped {
		files = append(files, SkippedFile{Path: file.Path, Reason: file.Reason})
	}
	return files
}
