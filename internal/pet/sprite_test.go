package pet

import (
	"image/color"
	"testing"
)

func Test_PET_R10SpriteDefinitionsAreSixteenBySixteen(t *testing.T) {
	for name, art := range SpriteDefinitions() {
		if len(art) != SpriteHeight {
			t.Fatalf("%s has %d rows, want %d", name, len(art), SpriteHeight)
		}
		for row, line := range art {
			if len(line) != SpriteWidth {
				t.Fatalf("%s row %d has %d columns, want %d", name, row, len(line), SpriteWidth)
			}
		}
	}
}

func Test_PET_R10SpriteDefinitionsUseOnlyPaletteOrTransparency(t *testing.T) {
	for name, art := range SpriteDefinitions() {
		for row, line := range art {
			for column, ch := range line {
				if !paletteHas(ch) {
					t.Fatalf("%s row %d column %d uses unknown palette entry %q", name, row, column, ch)
				}
			}
		}
	}
}

func Test_PET_R10BuildSpriteMapsColorsAndTransparency(t *testing.T) {
	art := []string{
		"W...............",
		"................",
		"................",
		"................",
		"................",
		"................",
		"................",
		"................",
		"................",
		"................",
		"................",
		"................",
		"................",
		"................",
		"................",
		"................",
	}

	img := BuildSprite(art)
	if got := img.Bounds().Dx(); got != SpriteWidth*PixelScale {
		t.Fatalf("width = %d, want %d", got, SpriteWidth*PixelScale)
	}
	if got := img.Bounds().Dy(); got != SpriteHeight*PixelScale {
		t.Fatalf("height = %d, want %d", got, SpriteHeight*PixelScale)
	}

	if got := img.RGBAAt(0, 0); got != (color.RGBA{R: 255, G: 255, B: 255, A: 255}) {
		t.Fatalf("opaque pixel = %#v, want white", got)
	}
	if got := img.RGBAAt(PixelScale, 0); got != (color.RGBA{}) {
		t.Fatalf("transparent pixel = %#v, want zero alpha pixel", got)
	}
}

func Test_PET_R11RuntimeSpriteDataIsEmbedded(t *testing.T) {
	definitions := SpriteDefinitions()
	for _, name := range []string{"wings_up", "wings_down", "walk_left", "walk_right", "sleeping"} {
		if len(definitions[name]) == 0 {
			t.Fatalf("embedded sprite %q is missing", name)
		}
	}
}
