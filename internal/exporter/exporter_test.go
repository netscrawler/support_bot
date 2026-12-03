package exporter

import (
	"context"
	"errors"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"
	"time"

	"support_bot/internal/models"
)

func TestExportPDFUsesChromiumForHTMLReport(t *testing.T) {
	findTestBrowser(t)

	ctx, cancel := context.WithTimeout(t.Context(), 30*time.Second)

	defer cancel()

	pdfInfo, err := exec.LookPath("pdfinfo")
	if err != nil {
		t.Skip("pdfinfo is not available")
	}

	pdftotext, err := exec.LookPath("pdftotext")
	if err != nil {
		t.Skip("pdftotext is not available")
	}

	name := "chromium-report"
	template := `<!doctype html><meta charset="utf-8"><style>
@page { size: A4; margin: 15mm }
html, body { margin: 0; padding: 0 }
.report-page + .report-page { break-before: page }
</style><body onload="document.getElementById('second').style.display = 'block'"><div class="report-page">{{ (index (index . "sheet") 0).title }}</div><div id="second" class="report-page" style="display: none">Вторая страница</div></body>`
	data := models.Dataset{
		"sheet": []map[string]any{{"title": "Первая страница"}},
	}

	files, err := Export(ctx, data, models.Export{
		Format:   models.ReportFormatPdf,
		Template: &models.Template{TemplateText: template},
		FileName: &name,
	})
	if err != nil {
		t.Fatal(err)
	}

	if len(files) != 1 || files[0].Name() != name+".pdf" {
		t.Fatalf("got files %#v, want %s.pdf", files, name)
	}

	pdfPath := filepath.Join(t.TempDir(), files[0].Name())
	if writeErr := os.WriteFile(
		pdfPath,
		files[0].Data.Bytes(),
		0o600,
	); writeErr != nil {
		t.Fatal(writeErr)
	}

	info, err := exec.CommandContext(ctx, pdfInfo, pdfPath).CombinedOutput()
	if err != nil {
		t.Fatalf("pdfinfo: %v: %s", err, info)
	}

	infoText := string(info)
	pageMatch := regexp.MustCompile(`(?m)^Pages:\s+(\d+)\s*$`).
		FindStringSubmatch(infoText)

	if len(pageMatch) != 2 || pageMatch[1] != "2" {
		t.Fatalf("pdfinfo did not report two pages: %s", infoText)
	}

	sizeMatch := regexp.MustCompile(`(?m)^Page size:\s+([0-9.]+) x ([0-9.]+)`).
		FindStringSubmatch(infoText)
	if len(sizeMatch) != 3 {
		t.Fatalf("pdfinfo did not report a page size: %s", infoText)
	}

	width, _ := strconv.ParseFloat(sizeMatch[1], 64)
	height, _ := strconv.ParseFloat(sizeMatch[2], 64)

	if math.Abs(width-595.276) > 1 || math.Abs(height-841.89) > 1 {
		t.Fatalf("pdfinfo did not report A4 page size: %s", infoText)
	}

	text, err := exec.CommandContext(ctx, pdftotext, pdfPath, "-").
		CombinedOutput()
	if err != nil {
		t.Fatalf("pdftotext: %v: %s", err, text)
	}

	if !strings.Contains(string(text), "Первая страница") ||
		!strings.Contains(string(text), "Вторая страница") {
		t.Fatalf("PDF text is missing Cyrillic page content: %s", text)
	}
}

func findTestBrowser(t *testing.T) {
	t.Helper()

	for _, name := range []string{"chromium", "chromium-browser", "google-chrome", "google-chrome-stable"} {
		if _, err := exec.LookPath(name); err == nil {
			return
		}
	}

	t.Skip("Chromium is not available")
}

func TestExportPDFHonorsCanceledContext(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	cancel()

	name := "cancelled"
	_, err := Export(ctx, models.Dataset{}, models.Export{
		Format: models.ReportFormatPdf,
		Template: &models.Template{
			TemplateText: "<html><body>cancelled</body></html>",
		},
		FileName: &name,
	})

	if !errors.Is(err, context.Canceled) {
		t.Fatalf("got %v, want context.Canceled", err)
	}
}
