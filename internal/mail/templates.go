package mail

import (
	"bytes"
	"html/template"
	"path/filepath"
)

type TemplateEngine struct {
	baseDir string
}

func NewTemplateEngine(baseDir string) *TemplateEngine {
	return &TemplateEngine{baseDir: baseDir}
}

func (t *TemplateEngine) Render(filename string, data any) (string, error) {
	p := filepath.Join(t.baseDir, filename)
	tpl, err := template.ParseFiles(p)
	if err != nil {
		return "", err
	}
	var buf bytes.Buffer
	if err := tpl.Execute(&buf, data); err != nil {
		return "", err
	}
	return buf.String(), nil
}
