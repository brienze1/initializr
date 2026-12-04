package renderer

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"go/format"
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
	goSuffix       = ".go"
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
	if err := p.lockDependencies(request.Language, data, output); err != nil {
		return nil, err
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
		destination := path.Join(source.destination, strings.TrimPrefix(file, source.directory+"/"))
		if !strings.Contains(destination, "__db") {
			return p.addFile(destination, content, data, output)
		}
		for _, database := range data.Databases {
			instanceData := data
			instanceData.Db = database
			if err := p.addFile(database.expand(destination), content, instanceData, output); err != nil {
				return err
			}
		}
		return nil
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
	if strings.HasSuffix(destination, goSuffix) {
		formatted, err := formatGoSource(destination, content)
		if err != nil {
			return err
		}
		content = formatted
	}
	if _, exists := output.files[destination]; exists {
		return errs.InternalServerError(errors.New(destination), "INIT-08500", "two templates produce the same file "+destination)
	}
	output.files[destination] = content
	return nil
}

func (p *projectRenderer) lockDependencies(language string, data renderContext, output *renderOutput) error {
	atoms := make([]lockfile, 0, len(data.lockAtoms()))
	for _, atom := range data.lockAtoms() {
		directory := "templates/" + language + "/modules/" + atom
		goMod, modErr := fs.ReadFile(p.templates, directory+"/go.mod.lock")
		goSum, sumErr := fs.ReadFile(p.templates, directory+"/go.sum")
		if modErr != nil || sumErr != nil {
			return nil
		}
		atoms = append(atoms, lockfile{goMod: goMod, goSum: goSum})
	}
	correction, err := p.lockCorrection(language, data)
	if err != nil {
		return err
	}
	goMod, goSum, err := mergeLockfiles(output.files["go.mod"], atoms, correction)
	if err != nil {
		return err
	}
	output.files["go.mod"] = goMod
	output.files["go.sum"] = goSum
	return nil
}

func (p *projectRenderer) lockCorrection(language string, data renderContext) (lockCorrection, error) {
	content, err := fs.ReadFile(p.templates, "templates/"+language+"/modules/corrections.json")
	if err != nil {
		return lockCorrection{}, nil
	}
	corrections := map[string]lockCorrection{}
	if err := json.Unmarshal(content, &corrections); err != nil {
		return lockCorrection{}, errs.InternalServerError(err, "INIT-15500", "failed to parse lockfile corrections")
	}
	return corrections[data.lockKey()], nil
}

func renderTemplate(name string, content []byte, data renderContext) ([]byte, error) {
	parsed, err := template.New(name).
		Delims("[[", "]]").
		Option("missingkey=error").
		Funcs(template.FuncMap{"has": data.has, "option": data.option}).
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

func formatGoSource(name string, content []byte) ([]byte, error) {
	formatted, err := format.Source(content)
	if err != nil {
		return nil, errs.InternalServerError(err, "INIT-16500", "failed to format generated Go file "+name)
	}
	return formatted, nil
}

type renderOutput struct {
	files map[string][]byte
}

func (r *renderOutput) generatedFiles() []entity.GeneratedFile {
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
