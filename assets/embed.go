// Package assets встраивает шаблоны и другие статические ресурсы в исполняемый файл.
package assets

import "embed"

// FontFS содержит встроенные шрифты для генерации отчётов.
//
//go:embed fonts/*.ttf
var FontFS embed.FS
