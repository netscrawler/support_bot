package text

import (
	"bytes"
	"maps"
	"text/template"

	"support_bot/internal/models"
	"support_bot/internal/pkg/text"

	"github.com/Masterminds/sprig/v3"
)

// Exporter формирует текстовое сообщение из данных и шаблона.
type Exporter struct {
	// data — значения, доступные текстовому шаблону.
	data any
	// template — текст шаблона сообщения.
	template string
	// eType — вид текстового сообщения для доставки.
	eType string
}

// New создаёт экспортёр текстового сообщения с данными и шаблоном.
func New(data any, tmpl, eType string) *Exporter {
	return &Exporter{
		data:     data,
		template: tmpl,
		eType:    eType,
	}
}

// Export выполняет текстовый шаблон и возвращает сообщение для доставки.
func (e *Exporter) Export() (*models.Data, error) {
	allFuncs := sprig.TxtFuncMap()
	maps.Copy(allFuncs, text.FuncMap)

	t, err := template.New("text_templ").
		Funcs(allFuncs).
		Parse(e.template)
	if err != nil {
		return nil, err
	}

	var buf bytes.Buffer

	if err := t.Execute(&buf, e.data); err != nil {
		return nil, err
	}

	dt := models.NewTextData(&buf, e.eType)

	return &dt, nil
}
