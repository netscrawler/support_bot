package browser

import (
	"bytes"
	"context"
	"errors"
	"image"
	"os/exec"
	"testing"
	"time"

	_ "image/png"
)

func TestScreenshotPages(t *testing.T) {
	browserPath := findBrowser(t)
	b := New(browserPath)
	ctx, cancel := context.WithTimeout(t.Context(), time.Minute)

	defer cancel()

	shots, err := b.Screenshot(ctx, `<!doctype html>
<style>.report-page { width: 80px; height: 40px; background: #123; margin: 4px }</style>
<div class="report-page"></div><div class="report-page" style="width: 120px; height: 60px"></div>`)
	if err != nil {
		t.Fatal(err)
	}

	if len(shots) != 2 {
		t.Fatalf("got %d screenshots, want 2", len(shots))
	}

	width, height := pngSize(t, shots[0])
	if width != 80 || height != 40 {
		t.Fatalf("first screenshot has size %dx%d, want 80x40", width, height)
	}

	width, height = pngSize(t, shots[1])
	if width != 120 || height != 60 {
		t.Fatalf("second screenshot has size %dx%d, want 120x60", width, height)
	}
}

func TestScreenshotFallsBackToFullPage(t *testing.T) {
	browserPath := findBrowser(t)
	b := New(browserPath)
	ctx, cancel := context.WithTimeout(t.Context(), time.Minute)

	defer cancel()

	shots, err := b.Screenshot(
		ctx,
		`<!doctype html><body><div style="width: 80px; height: 1600px"></div></body>`,
	)
	if err != nil {
		t.Fatal(err)
	}

	if len(shots) != 1 {
		t.Fatalf("got %d screenshots, want 1", len(shots))
	}

	_, height := pngSize(t, shots[0])
	if height < 1600 {
		t.Fatalf("fallback screenshot height is %d, want at least 1600", height)
	}
}

func TestScreenshotHonorsCanceledContext(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := New("").Screenshot(ctx, "<html><body>cancelled</body></html>")
	if err == nil {
		t.Fatal("expected canceled context error")
	}

	if !errors.Is(err, context.Canceled) {
		t.Fatalf("got %v, want context.Canceled", err)
	}
}

func findBrowser(t *testing.T) string {
	t.Helper()

	for _, name := range []string{"chromium", "chromium-browser", "google-chrome", "google-chrome-stable"} {
		if path, err := exec.LookPath(name); err == nil {
			return path
		}
	}

	t.Skip("Chromium is not available")

	return ""
}

func pngSize(t *testing.T, data []byte) (int, int) {
	t.Helper()

	img, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		t.Fatalf("decode screenshot PNG: %v", err)
	}

	bounds := img.Bounds()

	return bounds.Dx(), bounds.Dy()
}
