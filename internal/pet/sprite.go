package pet

import (
	"fmt"
	"image"
	"image/color"
)

const (
	PixelScale   = 4
	SpriteWidth  = 16
	SpriteHeight = 16
	WindowWidth  = SpriteWidth * PixelScale
	WindowHeight = SpriteHeight * PixelScale
)

var palette = map[rune]color.RGBA{
	'.': {R: 0, G: 0, B: 0, A: 0},
	'Y': {R: 255, G: 215, B: 0, A: 255},
	'W': {R: 255, G: 255, B: 255, A: 255},
	'S': {R: 255, G: 224, B: 189, A: 255},
	'E': {R: 40, G: 40, B: 60, A: 255},
	'B': {R: 135, G: 206, B: 250, A: 255},
}

var spriteDefinitions = map[string][]string{
	"wings_up": {
		".....YYYYYY.....",
		"....Y......Y....",
		".....YYYYYY.....",
		"................",
		"WW...SSSSSS...WW",
		"WWW.SSSSSSSS.WWW",
		"WWW.SSESSEES.WWW",
		".WW.SSSSSSSS.WW.",
		"..W..BBBBBB..W..",
		"....WWWWWWWW....",
		"...WWWWWWWWWW...",
		"...WWWWWWWWWW...",
		"....WWWWWWWW....",
		".....WW..WW.....",
		"................",
		"................",
	},
	"wings_down": {
		".....YYYYYY.....",
		"....Y......Y....",
		".....YYYYYY.....",
		"................",
		".....SSSSSS.....",
		"....SSSSSSSS....",
		".WW.SSESSEES.WW.",
		"WWW.SSSSSSSS.WWW",
		"WWW..BBBBBB..WWW",
		"WW..WWWWWWWW..WW",
		"...WWWWWWWWWW...",
		"...WWWWWWWWWW...",
		"....WWWWWWWW....",
		".....WW..WW.....",
		"................",
		"................",
	},
	"walk_left": {
		".....YYYYYY.....",
		"....Y......Y....",
		".....YYYYYY.....",
		"................",
		".....SSSSSS.....",
		"....SSSSSSSS....",
		"....SSESSEES....",
		"....SSSSSSSS....",
		".....BBBBBB.....",
		"....WWWWWWWW....",
		"...WWWWWWWWWW...",
		"...WWWWWWWWWW...",
		"....WWWWWWWW....",
		"....WW....WW....",
		"...WW...........",
		"................",
	},
	"walk_right": {
		".....YYYYYY.....",
		"....Y......Y....",
		".....YYYYYY.....",
		"................",
		".....SSSSSS.....",
		"....SSSSSSSS....",
		"....SSESSEES....",
		"....SSSSSSSS....",
		".....BBBBBB.....",
		"....WWWWWWWW....",
		"...WWWWWWWWWW...",
		"...WWWWWWWWWW...",
		"....WWWWWWWW....",
		"....WW....WW....",
		"...........WW...",
		"................",
	},
	"sleeping": {
		".....YYYYYY.....",
		"....Y......Y....",
		".....YYYYYY.....",
		"................",
		".....SSSSSS.....",
		"....SSSSSSSS....",
		"....SEESSEES....",
		"....SSSSSSSS....",
		".....BBBBBB.....",
		"....WWWWWWWW....",
		"...WWWWWWWWWW...",
		"...WWWWWWWWWW...",
		"....WWWWWWWW....",
		".....WW..WW.....",
		"................",
		"................",
	},
}

func SpriteDefinitions() map[string][]string {
	out := make(map[string][]string, len(spriteDefinitions))
	for name, art := range spriteDefinitions {
		out[name] = append([]string(nil), art...)
	}
	return out
}

func paletteHas(ch rune) bool {
	_, ok := palette[ch]
	return ok
}

func ValidateSprite(art []string) error {
	// PET-R10
	if len(art) != SpriteHeight {
		return fmt.Errorf("sprite has %d rows, want %d", len(art), SpriteHeight)
	}
	for row, line := range art {
		if len(line) != SpriteWidth {
			return fmt.Errorf("sprite row %d has %d columns, want %d", row, len(line), SpriteWidth)
		}
		for column, ch := range line {
			if !paletteHas(ch) {
				return fmt.Errorf("sprite row %d column %d uses unknown palette entry %q", row, column, ch)
			}
		}
	}
	return nil
}

func ValidateSpriteDefinitions() error {
	// PET-R10
	for name, art := range spriteDefinitions {
		if err := ValidateSprite(art); err != nil {
			return fmt.Errorf("%s: %w", name, err)
		}
	}
	return nil
}

func BuildSprite(art []string) *image.RGBA {
	// PET-R10
	if err := ValidateSprite(art); err != nil {
		panic(err)
	}

	// PET-R11
	img := image.NewRGBA(image.Rect(0, 0, WindowWidth, WindowHeight))
	for y, row := range art {
		for x, ch := range row {
			c := palette[ch]
			if c.A == 0 {
				continue
			}
			for dy := 0; dy < PixelScale; dy++ {
				for dx := 0; dx < PixelScale; dx++ {
					img.SetRGBA(x*PixelScale+dx, y*PixelScale+dy, c)
				}
			}
		}
	}
	return img
}

func BuildSprites() map[string]*image.RGBA {
	// PET-R10
	if err := ValidateSpriteDefinitions(); err != nil {
		panic(err)
	}

	// PET-R11
	out := make(map[string]*image.RGBA, len(spriteDefinitions))
	for name, art := range spriteDefinitions {
		out[name] = BuildSprite(art)
	}
	return out
}
