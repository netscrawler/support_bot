// Package browser drives a headless Chromium instance for the pdf and png
// exporters. It loads a full HTML document into about:blank via
// Page.setDocumentContent — no data: URL, so there is no CDP URL-length limit
// with an inlined Chart.js bundle and large tables — then either prints the
// page to PDF or screenshots each rendered report page.
package browser

import (
	"context"
	"fmt"

	"github.com/chromedp/cdproto/cdp"
	"github.com/chromedp/cdproto/page"
	"github.com/chromedp/chromedp"
)

const (
	// pageSelector matches one rendered report page in the html exporter output.
	pageSelector = ".report-page"
)

// Browser renders HTML through headless Chromium. The zero value is unusable;
// construct it with New.
type Browser struct {
	execPath string
}

// New returns a Browser. execPath is the chrome/chromium binary path; an empty
// string lets chromedp discover one on PATH.
func New(execPath string) *Browser {
	return &Browser{execPath: execPath}
}

// RenderHTMLToPDF loads html and prints it to a single PDF, letting the page's
// own @page CSS drive the sheet size and margins.
func (b *Browser) RenderHTMLToPDF(
	ctx context.Context,
	html string,
) ([]byte, error) {
	var pdf []byte

	err := b.run(
		ctx,
		html,
		chromedp.Func(func(ctx context.Context, target *chromedp.Target) error {
			printBackground := true
			preferCSSPageSize := true
			zero := float64(0)

			result, err := cdp.Call(
				ctx,
				target,
				page.PrintToPDF,
				page.PrintToPDFParams{
					PrintBackground:   &printBackground,
					PreferCSSPageSize: &preferCSSPageSize,
					MarginTop:         &zero,
					MarginBottom:      &zero,
					MarginLeft:        &zero,
					MarginRight:       &zero,
				},
			)
			if err != nil {
				return err
			}

			pdf = result.Data

			return nil
		}),
	)
	if err != nil {
		return nil, fmt.Errorf("browser: render pdf: %w", err)
	}

	return pdf, nil
}

// Screenshot loads html and captures one PNG per ".report-page" element, in
// document order. A document with no such wrapper yields a single full-page
// screenshot.
func (b *Browser) Screenshot(
	ctx context.Context,
	html string,
) ([][]byte, error) {
	var shots [][]byte

	err := b.run(
		ctx,
		html,
		chromedp.Func(func(ctx context.Context, target *chromedp.Target) error {
			nodes, err := chromedp.Nodes(
				chromedp.CSSAll(pageSelector),
				chromedp.AtLeast(0),
			)(
				ctx,
				target,
			)
			if err != nil {
				return err
			}

			if len(nodes) == 0 {
				buf, err := chromedp.FullScreenshot(100)(ctx, target)
				if err != nil {
					return err
				}

				shots = append(shots, buf)

				return nil
			}

			for _, n := range nodes {
				buf, err := chromedp.ScreenshotNodes(
					[]*chromedp.Node{n},
					1,
				)(
					ctx,
					target,
				)
				if err != nil {
					return fmt.Errorf("capture page: %w", err)
				}

				shots = append(shots, buf)
			}

			return nil
		}),
	)
	if err != nil {
		return nil, fmt.Errorf("browser: screenshot: %w", err)
	}

	return shots, nil
}

// run allocates a fresh headless browser, loads html into about:blank through
// Page.setDocumentContent, waits for document and font loading, then runs actions.
func (b *Browser) run(
	ctx context.Context,
	html string,
	action chromedp.Action[chromedp.Void],
) error {
	opts := append(
		[]chromedp.ExecAllocatorOption{},
		chromedp.DefaultExecAllocatorOptions[:]...)

	opts = append(opts, chromedp.NoSandbox)

	if b.execPath != "" {
		opts = append(opts, chromedp.ExecPath(b.execPath))
	}

	allocCtx, cancelAlloc := chromedp.NewExecAllocator(ctx, opts...)
	defer cancelAlloc()

	runCtx, cancelRun := chromedp.NewContext(allocCtx)
	defer cancelRun()

	load := []chromedp.Action[chromedp.Void]{
		chromedp.Navigate("about:blank"),
		chromedp.Func(func(ctx context.Context, target *chromedp.Target) error {
			tree, err := cdp.Call(ctx, target, page.GetFrameTree, cdp.Empty{})
			if err != nil {
				return fmt.Errorf("get frame tree: %w", err)
			}

			_, err = cdp.Call(
				ctx,
				target,
				page.SetDocumentContent,
				page.SetDocumentContentParams{
					FrameID: tree.FrameTree.Frame.ID,
					HTML:    html,
				},
			)

			return err
		}),
		chromedp.WaitReady(chromedp.CSS("body")),
		chromedp.Func(func(ctx context.Context, target *chromedp.Target) error {
			_, err := chromedp.Evaluate[bool](`new Promise(resolve => {
				if (document.readyState === "complete") {
					resolve(true)
					return
				}
				window.addEventListener("load", () => resolve(true), {once: true})
			})`, chromedp.EvalAwaitPromise)(ctx, target)

			return err
		}),
		chromedp.Func(func(ctx context.Context, target *chromedp.Target) error {
			_, err := chromedp.Evaluate[bool](
				"document.fonts ? document.fonts.ready.then(() => true) : true",
				chromedp.EvalAwaitPromise,
			)(ctx, target)

			return err
		}),
		action,
	}

	return chromedp.Do(runCtx, load...)
}
