package pkg

import (
	"embed"

	"support_bot/assets"

	"golang.org/x/image/font"
	"golang.org/x/image/font/opentype"
)

// GetFontFaceBold загружает встроенный жирный шрифт указанного размера.
func GetFontFaceBold(fontSize float64) (font.Face, error) {
	return getFontFaceFromEmbedFS(assets.FontFS, "fonts/bold.ttf", fontSize)
}

// GetFontFaceNormal загружает встроенный обычный шрифт указанного размера.
func GetFontFaceNormal(fontSize float64) (font.Face, error) {
	return getFontFaceFromEmbedFS(assets.FontFS, "fonts/font.ttf", fontSize)
}

// getFontFaceFromEmbedFS читает TTF из встроенных файлов и создаёт шрифтовую грань.
func getFontFaceFromEmbedFS(
	fs embed.FS,
	path string,
	fontSize float64,
) (font.Face, error) {
	// Чтение шрифта из embed.FS
	fontBytes, err := fs.ReadFile(path)
	if err != nil {
		return nil, err
	}

	fnt, err := opentype.Parse(fontBytes)
	if err != nil {
		return nil, err
	}

	face, err := opentype.NewFace(fnt, &opentype.FaceOptions{
		Size:    fontSize,
		DPI:     72,
		Hinting: font.HintingFull,
	})
	if err != nil {
		return nil, err
	}

	return face, nil
}
