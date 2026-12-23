package ui

import (
	"testing"

	"gioui.org/font"
	"gioui.org/op"
	"gioui.org/text"
	"golang.org/x/image/math/fixed"
)

// Emoji arrive in update messages and titles. They must be drawn from the bundled
// Noto Color Emoji font, including when system fonts are unavailable.
func TestEmojiFont(t *testing.T) {
	collection := fontCollection()
	shaper := text.NewShaper(text.NoSystemFonts(), text.WithCollection(collection))
	for _, sample := range []string{"Party 🎉", "Launch 🚀", "Thumb 👍🏽", "India 🇮🇳", "Check ✅"} {
		shaper.LayoutString(text.Parameters{Font: font.Font{Typeface: appTypeface}, PxPerEm: fixed.I(24)}, sample)
		var glyphs []text.Glyph
		emoji := false
		for {
			g, ok := shaper.NextGlyph()
			if !ok {
				break
			}
			glyphs = append(glyphs, g)
			faceIdx := int(uint64(g.ID) >> 48)
			if faceIdx >= len(collection) {
				t.Fatalf("%q: glyph face %d out of range", sample, faceIdx)
			}
			if collection[faceIdx].Font.Typeface == emojiTypeface {
				emoji = true
			}
		}
		if !emoji {
			t.Errorf("%q: no glyph came from %q", sample, emojiTypeface)
		}
		if call := shaper.Bitmaps(glyphs); call == (op.CallOp{}) {
			t.Errorf("%q: emoji was not drawn as a color bitmap", sample)
		}
	}
}

func TestInterCoversTextAndRupee(t *testing.T) {
	collection := fontCollection()
	shaper := text.NewShaper(text.NoSystemFonts(), text.WithCollection(collection))
	shaper.LayoutString(text.Parameters{Font: font.Font{Typeface: appTypeface}, PxPerEm: fixed.I(24)}, "₹499")
	for {
		g, ok := shaper.NextGlyph()
		if !ok {
			break
		}
		faceIdx := int(uint64(g.ID) >> 48)
		if faceIdx >= len(collection) || collection[faceIdx].Font.Typeface != appTypeface {
			t.Fatalf("text glyph came from face %d, want %q", faceIdx, appTypeface)
		}
	}
}

func TestBengaliFont(t *testing.T) {
	collection := fontCollection()
	shaper := text.NewShaper(text.NoSystemFonts(), text.WithCollection(collection))
	sample := "আমরা যে Quiz Contest-এর কথা বলেছিলাম"
	shaper.LayoutString(text.Parameters{Font: font.Font{Typeface: appTypeface}, PxPerEm: fixed.I(24)}, sample)
	bengali := false
	for {
		g, ok := shaper.NextGlyph()
		if !ok {
			break
		}
		faceIdx := int(uint64(g.ID) >> 48)
		if faceIdx >= len(collection) {
			t.Fatalf("glyph face %d out of range", faceIdx)
		}
		if collection[faceIdx].Font.Typeface == bengaliTypeface {
			bengali = true
			if g.ID&0xffffffff == 0 {
				t.Fatalf("Bengali rune shaped to missing glyph (.notdef)")
			}
		}
	}
	if !bengali {
		t.Fatalf("%q: no glyph came from %q", sample, bengaliTypeface)
	}
}
