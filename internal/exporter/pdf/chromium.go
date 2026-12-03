package pdf

import (
	"bytes"
	"context"
	"fmt"

	"support_bot/internal/config"
	"support_bot/internal/exporter/browser"
	"support_bot/internal/models"
)

// Export renders a complete HTML document to one PDF file.
func Export(ctx context.Context, name, html string) (models.Data, error) {
	cfg := config.GetGlobal()
	if cfg == nil {
		return models.Data{}, fmt.Errorf("config is nil")
	}

	pdf, err := browser.New(cfg.BrowserPath).RenderHTMLToPDF(ctx, html)
	if err != nil {
		return models.Data{}, fmt.Errorf("pdf export: %w", err)
	}

	fd, err := models.NewFileData(bytes.NewBuffer(pdf), name+".pdf")
	if err != nil {
		return models.Data{}, fmt.Errorf("pdf export: create file: %w", err)
	}

	return fd, nil
}
