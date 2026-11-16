package renderer

import (
	"bytes"
	"context"
	"errors"
	"io/fs"
	"path"
	"slices"
	"strings"
	"text/template"

	"github.com/brienze1/initializr/internal/domain/entity"
	"github.com/brienze1/initializr/internal/integration/adapter"
	"github.com/brienze1/initializr/pkg/errs"
	"github.com/brienze1/initializr/pkg/logger"
)

const (
	templateSuffix = ".tmpl"
	goSumFragment  = "go.sum.part"
	goSumFile      = "go.sum"
)

type projectRenderer struct {
	templates fs.FS
}

func NewProjectRenderer(templates fs.FS) adapter.ProjectRenderer {
	return &projectRenderer{templates: templates}
}

func (p *projectRenderer) Render(ctx context.Context, request entity.GenerationRequest) ([]entity.GeneratedFile, error) {
	logger.Debug(ctx, "Started", request)

	data := newRenderContext(request)
	output := &renderOutput{files: map[string][]byte{}}
	for _, source := range sourcesFor(data, request.Language) {
		if err := p.renderSource(source, data, output); err != nil {
			return nil, err
		}
	}
	files := output.generatedFiles()

	logger.Debug(ctx, "Finished", map[string]any{"files": len(files)})
	return files, nil
}

func (p *projectRenderer) renderSource(source source, data renderContext, output *renderOutput) error {
	err := fs.WalkDir(p.templates, source.directory, func(file string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() {
			return err
		}
		content, err := fs.ReadFile(p.templates, file)
		if err != nil {
			return errs.InternalServerError(err, "INIT-07500", "failed to read template "+file)
		}
		relative := strings.TrimPrefix(file, source.directory+"/")
		if path.Base(relative) == goSumFragment {
			output.goSum = append(output.goSum, string(content))
			return nil
		}
		return p.addFile(path.Join(source.destination, relative), content, data, output)
	})
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	return err
}

func (p *projectRenderer) addFile(destination string, content []byte, data renderContext, output *renderOutput) error {
	if strings.HasSuffix(destination, templateSuffix) {
		destination = strings.TrimSuffix(destination, templateSuffix)
		rendered, err := renderTemplate(destination, content, data)
		if err != nil {
			return err
		}
		if len(bytes.TrimSpace(rendered)) == 0 {
			return nil
		}
		content = rendered
	}
	if _, exists := output.files[destination]; exists {
		return errs.InternalServerError(errors.New(destination), "INIT-08500", "two templates produce the same file "+destination)
	}
	output.files[destination] = content
	return nil
}

func renderTemplate(name string, content []byte, data renderContext) ([]byte, error) {
	parsed, err := template.New(name).
		Delims("[[", "]]").
		Option("missingkey=error").
		Funcs(template.FuncMap{"has": data.has}).
		Parse(string(content))
	if err != nil {
		return nil, errs.InternalServerError(err, "INIT-09500", "failed to parse template "+name)
	}
	var rendered bytes.Buffer
	if err := parsed.Execute(&rendered, data); err != nil {
		return nil, errs.InternalServerError(err, "INIT-10500", "failed to render template "+name)
	}
	return rendered.Bytes(), nil
}

type renderOutput struct {
	files map[string][]byte
	goSum []string
}

func (r *renderOutput) generatedFiles() []entity.GeneratedFile {
	if len(r.goSum) > 0 {
		r.files[goSumFile] = mergeGoSum(r.goSum)
	}
	paths := make([]string, 0, len(r.files))
	for file := range r.files {
		paths = append(paths, file)
	}
	slices.Sort(paths)
	files := make([]entity.GeneratedFile, 0, len(paths))
	for _, file := range paths {
		files = append(files, entity.GeneratedFile{Path: file, Content: r.files[file]})
	}
	return files
}

func mergeGoSum(fragments []string) []byte {
	lines := []string{}
	for _, fragment := range fragments {
		for _, line := range strings.Split(fragment, "\n") {
			if trimmed := strings.TrimSpace(line); trimmed != "" && !slices.Contains(lines, trimmed) {
				lines = append(lines, trimmed)
			}
		}
	}
	slices.Sort(lines)
	return []byte(strings.Join(lines, "\n") + "\n")
}
