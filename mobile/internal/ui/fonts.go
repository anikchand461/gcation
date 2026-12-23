package ui

import (
	"embed"

	"gioui.org/font"
	"gioui.org/font/gofont"
	"gioui.org/font/opentype"
)

// Inter (the website's font, SIL Open Font License) in the weights the app uses.
// It includes the ₹ sign in every weight, which the Go fonts lack.
//
// Noto Sans Bengali (also SIL Open Font License) covers Bengali and Assamese text
// in updates, names and messages.
//
// Noto Color Emoji (also SIL Open Font License) supplies the emoji glyphs as
// embedded bitmap images; Gio's shaper draws those through text.Shaper.Bitmaps.
//
//go:embed assets/fonts/*.ttf
var fontFiles embed.FS

const (
	appTypeface     font.Typeface = "Inter"
	bengaliTypeface font.Typeface = "Noto Sans Bengali"
	emojiTypeface   font.Typeface = "Noto Color Emoji"
)

// fontCollection returns Inter first, then Noto Sans Bengali, then Noto Color
// Emoji (before the fallback Go fonts so emoji don't fall into a missing-glyph
// box), then the Go fonts.
func fontCollection() []font.FontFace {
	var inter, bengali, emoji, other []font.FontFace
	entries, _ := fontFiles.ReadDir("assets/fonts")
	for _, e := range entries {
		data, err := fontFiles.ReadFile("assets/fonts/" + e.Name())
		if err != nil {
			continue
		}
		parsed, err := opentype.ParseCollection(data)
		if err != nil {
			continue
		}
		for _, face := range parsed {
			switch face.Font.Typeface {
			case appTypeface:
				inter = append(inter, face)
			case bengaliTypeface:
				bengali = append(bengali, face)
			case emojiTypeface:
				emoji = append(emoji, face)
			default:
				other = append(other, face)
			}
		}
	}
	faces := append(inter, bengali...)
	faces = append(faces, emoji...)
	faces = append(faces, other...)
	return append(faces, gofont.Collection()...)
}
