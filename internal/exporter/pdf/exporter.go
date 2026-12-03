// Package pdf экспортирует данные отчётов в PDF.
package pdf

import (
	"strings"

	"support_bot/internal/models"

	"github.com/SebastiaanKlippert/go-wkhtmltopdf"
)

// Exporter собирает PDF-документ из HTML-страниц.
type Exporter struct {
	// data — HTML-страницы входного документа.
	data []models.Data
	// name — основа имени PDF-файла.
	name string
}

// New создаёт экспортёр PDF для заданных HTML-страниц.
func New(name string, data ...models.Data) *Exporter {
	return &Exporter{
		data: data,
		name: name,
	}
}

// Export преобразует HTML-страницы в один PDF-файл.
func (e *Exporter) Export() (*models.Data, error) {
	pdfg, err := wkhtmltopdf.NewPDFGenerator()
	if err != nil {
		return nil, err
	}

	for _, b := range e.data {
		page := wkhtmltopdf.NewPageReader(strings.NewReader(b.Data.String()))
		page.DisableJavascript.Set(false)
		page.EnablePlugins.Set(true)
		page.EnableForms.Set(true)
		page.JavascriptDelay.Set(2000)
		pdfg.AddPage(page)
	}

	if createErr := pdfg.Create(); createErr != nil {
		return nil, createErr
	}

	fd, err := models.NewFileData(pdfg.Buffer(), e.name+".pdf")
	if err != nil {
		return nil, err
	}

	return &fd, nil
}
