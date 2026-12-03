// Package html экспортирует данные отчётов в HTML.
package html

import (
	"bytes"
	"html/template"
	"maps"

	"support_bot/internal/models"
	"support_bot/internal/pkg/text"

	"github.com/Masterminds/sprig/v3"
)

// Exporter формирует HTML-документ из данных и шаблона.
type Exporter struct {
	// data — значения, доступные HTML-шаблону.
	data any
	// template — текст HTML-шаблона.
	template string
	// name — основа имени выходного файла.
	name string
}

// New создаёт экспортёр HTML с данными, шаблоном и именем файла.
func New(data any, tmpl, name string) *Exporter {
	return &Exporter{
		data:     data,
		template: tmpl,
		name:     name,
	}
}

// Export выполняет HTML-шаблон и возвращает готовый файл.
func (e *Exporter) Export() (*models.Data, error) {
	allFuncs := sprig.FuncMap()
	maps.Copy(allFuncs, text.FuncMap)

	t, err := template.New("html_tmpl").
		Funcs(allFuncs).
		Parse(e.template)
	if err != nil {
		return nil, err
	}

	var buf bytes.Buffer

	if execErr := t.Execute(&buf, e.data); execErr != nil {
		return nil, execErr
	}

	fd, err := models.NewFileData(&buf, e.name+".html")
	if err != nil {
		return nil, err
	}

	return &fd, nil
}
