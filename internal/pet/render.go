package pet

import (
	"bytes"
	"image/color"
	"math"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
	"github.com/yotserlab/vy-eangel/internal/messages"
	"golang.org/x/image/font/gofont/goregular"
)

const (
	NormalCanvasWidth  = 96
	NormalCanvasHeight = 112
	AlertCanvasWidth   = 260
	AlertCanvasHeight  = 200
	// ALT-R01: display scale for alert mode — logical primitives stay small
	// and crisp because vector rendering upscales cleanly.
	AlertRenderScale   = 1.8
	AlertDisplayWidth  = int(AlertCanvasWidth * AlertRenderScale)
	AlertDisplayHeight = int(AlertCanvasHeight * AlertRenderScale)
	WindowWidth        = NormalCanvasWidth
	WindowHeight       = NormalCanvasHeight
)

type Point struct {
	X float64
	Y float64
}

type Primitive struct {
	ID          string
	Points      []Point
	Closed      bool
	Fill        color.RGBA
	Stroke      color.RGBA
	StrokeWidth float64
}

func (p Primitive) Bounds() (float64, float64, float64, float64) {
	minX, minY := p.Points[0].X, p.Points[0].Y
	maxX, maxY := minX, minY
	for _, point := range p.Points[1:] {
		minX = math.Min(minX, point.X)
		minY = math.Min(minY, point.Y)
		maxX = math.Max(maxX, point.X)
		maxY = math.Max(maxY, point.Y)
	}
	padding := 0.0
	// PET-R10
	if p.Stroke.A != 0 {
		padding = p.StrokeWidth / 2
	}
	return minX - padding, minY - padding, maxX + padding, maxY + padding
}

type Scene struct {
	Width      int
	Height     int
	Primitives []Primitive
}

func (s Scene) Primitive(id string) (Primitive, bool) {
	for _, primitive := range s.Primitives {
		if primitive.ID == id {
			return primitive, true
		}
	}
	return Primitive{}, false
}

var (
	colorHalo        = color.RGBA{R: 255, G: 230, B: 138, A: 255}
	colorWing        = color.RGBA{R: 251, G: 253, B: 255, A: 255}
	colorWingStroke  = color.RGBA{R: 155, G: 179, B: 216, A: 255}
	colorSkin        = color.RGBA{R: 255, G: 227, B: 207, A: 255}
	colorSkinStroke  = color.RGBA{R: 173, G: 123, B: 94, A: 255}
	colorHair        = color.RGBA{R: 244, G: 201, B: 142, A: 255}
	colorEye         = color.RGBA{R: 38, G: 53, B: 82, A: 255}
	colorCheek       = color.RGBA{R: 255, G: 184, B: 184, A: 170}
	colorMouth       = color.RGBA{R: 155, G: 80, B: 80, A: 255}
	colorRobe        = color.RGBA{R: 251, G: 253, B: 255, A: 255}
	colorAccent      = color.RGBA{R: 149, G: 220, B: 255, A: 255}
	colorTrumpet     = color.RGBA{R: 245, G: 200, B: 76, A: 255}
	colorTrumpetHi   = color.RGBA{R: 255, G: 229, B: 138, A: 210}
	colorTrumpetDark = color.RGBA{R: 138, G: 100, B: 21, A: 255}
	colorBubble      = color.RGBA{R: 255, G: 244, B: 199, A: 255}
	colorBubbleLine  = color.RGBA{R: 154, G: 116, B: 36, A: 255}
	colorSleepMark   = color.RGBA{R: 207, G: 231, B: 255, A: 255}
)

func ellipsePrimitive(id string, cx, cy, rx, ry float64, fill, stroke color.RGBA, strokeWidth float64) Primitive {
	const segments = 28
	points := make([]Point, 0, segments)
	for i := 0; i < segments; i++ {
		angle := 2 * math.Pi * float64(i) / segments
		points = append(points, Point{X: cx + math.Cos(angle)*rx, Y: cy + math.Sin(angle)*ry})
	}
	return Primitive{ID: id, Points: points, Closed: true, Fill: fill, Stroke: stroke, StrokeWidth: strokeWidth}
}

func polygonPrimitive(id string, points []Point, fill, stroke color.RGBA, strokeWidth float64) Primitive {
	return Primitive{ID: id, Points: append([]Point(nil), points...), Closed: true, Fill: fill, Stroke: stroke, StrokeWidth: strokeWidth}
}

func linePrimitive(id string, points []Point, stroke color.RGBA, strokeWidth float64) Primitive {
	return Primitive{ID: id, Points: append([]Point(nil), points...), Closed: false, Stroke: stroke, StrokeWidth: strokeWidth}
}

func translatePrimitive(primitive Primitive, dx, dy float64) Primitive {
	out := primitive
	out.Points = make([]Point, len(primitive.Points))
	for i, point := range primitive.Points {
		out.Points[i] = Point{X: point.X + dx, Y: point.Y + dy}
	}
	return out
}

func mirrorPrimitive(primitive Primitive, width int) Primitive {
	out := primitive
	out.Points = make([]Point, len(primitive.Points))
	for i, point := range primitive.Points {
		out.Points[i] = Point{X: float64(width) - point.X, Y: point.Y}
	}
	return out
}

type SceneOptions struct {
	Blinking  bool
	GazeX     float64
	GazeY     float64
	Wave      bool
	Surprised bool
	OpenWings bool
	Action    int
	Affection bool
}

func chibiPrimitives(state State, tick int, options SceneOptions) []Primitive {
	wingsDown := state == StateFalling || (state == StateFlying && (tick/12)%2 == 1)
	leftWing := []Point{{X: 31, Y: 38}, {X: 16, Y: 29}, {X: 7, Y: 42}, {X: 15, Y: 64}, {X: 31, Y: 57}, {X: 39, Y: 46}}
	rightWing := []Point{{X: 65, Y: 38}, {X: 80, Y: 29}, {X: 89, Y: 42}, {X: 81, Y: 64}, {X: 65, Y: 57}, {X: 57, Y: 46}}
	if wingsDown {
		leftWing = []Point{{X: 33, Y: 43}, {X: 15, Y: 61}, {X: 10, Y: 78}, {X: 28, Y: 72}, {X: 39, Y: 58}, {X: 41, Y: 48}}
		rightWing = []Point{{X: 63, Y: 43}, {X: 81, Y: 61}, {X: 86, Y: 78}, {X: 68, Y: 72}, {X: 57, Y: 58}, {X: 55, Y: 48}}
	}

	// CMP-R07
	sparkle := 130 + uint8((tick%8)*12)
	primitives := []Primitive{
		ellipsePrimitive("halo-glow", 48, 11, 22, 8, color.RGBA{R: 255, G: 230, B: 138, A: 35 + sparkle/12}, color.RGBA{}, 0),
		ellipsePrimitive("left-wing-sparkle", 17, 43, 1.5, 1.5, color.RGBA{R: 210, G: 235, B: 255, A: sparkle}, color.RGBA{}, 0),
		ellipsePrimitive("right-wing-sparkle", 79, 43, 1.5, 1.5, color.RGBA{R: 210, G: 235, B: 255, A: sparkle}, color.RGBA{}, 0),
		polygonPrimitive("left-wing", leftWing, colorWing, colorWingStroke, 1.4),
		polygonPrimitive("right-wing", rightWing, colorWing, colorWingStroke, 1.4),
		ellipsePrimitive("halo", 48, 11, 18, 5, color.RGBA{}, colorHalo, 3),
		ellipsePrimitive("head", 48, 48, 23, 24, colorSkin, colorSkinStroke, 1.2),
		polygonPrimitive("hair", []Point{{X: 27, Y: 42}, {X: 35, Y: 29}, {X: 48, Y: 25}, {X: 62, Y: 29}, {X: 69, Y: 42}, {X: 57, Y: 35}, {X: 48, Y: 34}, {X: 38, Y: 35}}, colorHair, color.RGBA{}, 0),
		ellipsePrimitive("left-cheek", 36, 58, 5, 3.5, colorCheek, color.RGBA{}, 0),
		ellipsePrimitive("right-cheek", 60, 58, 5, 3.5, colorCheek, color.RGBA{}, 0),
		polygonPrimitive("robe", []Point{{X: 33, Y: 68}, {X: 63, Y: 68}, {X: 72, Y: 104}, {X: 48, Y: 110}, {X: 24, Y: 104}}, colorRobe, colorWingStroke, 1.4),
		linePrimitive("robe-accent", []Point{{X: 39, Y: 74}, {X: 48, Y: 78}, {X: 57, Y: 74}}, colorAccent, 3),
	}

	// PET-R15a
	if state == StateSleeping || options.Blinking {
		primitives = append(primitives,
			linePrimitive("left-eye", []Point{{X: 36, Y: 50}, {X: 40, Y: 53}, {X: 44, Y: 50}}, colorEye, 1.6),
			linePrimitive("right-eye", []Point{{X: 52, Y: 50}, {X: 56, Y: 53}, {X: 60, Y: 50}}, colorEye, 1.6),
			linePrimitive("sleep-z-one", []Point{{X: 69, Y: 31}, {X: 77, Y: 31}, {X: 69, Y: 39}, {X: 77, Y: 39}}, colorSleepMark, 2),
		)
	} else {
		gaze := 1.4 + options.GazeX
		gazeY := options.GazeY
		primitives = append(primitives,
			ellipsePrimitive("left-eye", 40, 50, 3.7, 5.4, colorEye, color.RGBA{}, 0),
			ellipsePrimitive("right-eye", 56, 50, 3.7, 5.4, colorEye, color.RGBA{}, 0),
			ellipsePrimitive("left-eye-highlight", 41+gaze, 48+gazeY, 1.2, 1.6, color.RGBA{R: 255, G: 255, B: 255, A: 255}, color.RGBA{}, 0),
			ellipsePrimitive("right-eye-highlight", 57+gaze, 48+gazeY, 1.2, 1.6, color.RGBA{R: 255, G: 255, B: 255, A: 255}, color.RGBA{}, 0),
			linePrimitive("mouth", []Point{{X: 44, Y: 60}, {X: 48, Y: 63}, {X: 52, Y: 60}}, colorMouth, 1.4),
		)
	}

	// PET-R15a
	if state == StateWalking {
		primitives = append(primitives,
			linePrimitive("left-foot", []Point{{X: 40, Y: 105}, {X: 33, Y: 110}}, colorWingStroke, 3),
			linePrimitive("right-foot", []Point{{X: 56, Y: 105}, {X: 64, Y: 108}}, colorWingStroke, 3),
		)
	}
	// CMP-R05
	if options.Action == 1 {
		primitives = append(primitives, linePrimitive("action-sitting", []Point{{X: 35, Y: 105}, {X: 61, Y: 105}}, colorAccent, 3))
	}
	if options.Action == 2 {
		primitives = append(primitives, linePrimitive("action-stretch-left", []Point{{X: 28, Y: 60}, {X: 16, Y: 52}}, colorSkinStroke, 2), linePrimitive("action-stretch-right", []Point{{X: 68, Y: 60}, {X: 80, Y: 52}}, colorSkinStroke, 2))
	}
	if options.Action == 3 {
		primitives = append(primitives, linePrimitive("action-looking", []Point{{X: 68, Y: 38}, {X: 76, Y: 34}}, colorSleepMark, 2))
	}
	// CMP-R03
	if options.Wave {
		primitives = append(primitives, linePrimitive("wave-arm", []Point{{X: 64, Y: 72}, {X: 76, Y: 64 + float64((tick/4)%2*4)}}, colorSkinStroke, 3))
	}
	// CMP-R04
	if options.Surprised {
		primitives = append(primitives, ellipsePrimitive("surprised-mouth", 48, 61, 3, 4, colorMouth, color.RGBA{}, 0))
	}
	if options.OpenWings {
		primitives = append(primitives, linePrimitive("open-wing-accent-left", []Point{{X: 12, Y: 30}, {X: 32, Y: 44}}, colorAccent, 2), linePrimitive("open-wing-accent-right", []Point{{X: 84, Y: 30}, {X: 64, Y: 44}}, colorAccent, 2))
	}
	// MNU-R07: the affection animation overlays floating hearts and happy
	// closed eyes without changing the underlying behavior state.
	if options.Affection {
		heartColor := color.RGBA{R: 255, G: 120, B: 150, A: 255}
		rise := float64((tick / 6) % 10)
		heart := func(id string, cx, cy float64) Primitive {
			return polygonPrimitive(id, []Point{
				{X: cx, Y: cy + 3}, {X: cx - 4, Y: cy - 1}, {X: cx - 2, Y: cy - 4},
				{X: cx, Y: cy - 2}, {X: cx + 2, Y: cy - 4}, {X: cx + 4, Y: cy - 1},
			}, heartColor, color.RGBA{}, 0)
		}
		primitives = append(primitives,
			heart("affection-heart-left", 30, 26-rise),
			heart("affection-heart-right", 66, 22-rise/2),
			linePrimitive("affection-left-eye", []Point{{X: 36, Y: 52}, {X: 40, Y: 49}, {X: 44, Y: 52}}, colorEye, 1.6),
			linePrimitive("affection-right-eye", []Point{{X: 52, Y: 52}, {X: 56, Y: 49}, {X: 60, Y: 52}}, colorEye, 1.6),
		)
	}
	return primitives
}

func normalScene(state State, tick int, mirrored bool) Scene {
	return normalSceneWithOptions(state, tick, mirrored, SceneOptions{})
}

func normalSceneWithOptions(state State, tick int, mirrored bool, options SceneOptions) Scene {
	// PET-R10b
	primitives := chibiPrimitives(state, tick, options)
	// PET-R09
	if mirrored {
		for i, primitive := range primitives {
			primitives[i] = mirrorPrimitive(primitive, NormalCanvasWidth)
		}
	}
	return Scene{Width: NormalCanvasWidth, Height: NormalCanvasHeight, Primitives: primitives}
}

func alertScene(state State, tick int, options SceneOptions) Scene {
	// PET-R10c
	base := normalSceneWithOptions(state, tick, false, options).Primitives
	primitives := make([]Primitive, 0, len(base)+10)
	for _, primitive := range base {
		primitives = append(primitives, translatePrimitive(primitive, 8, 54))
	}

	// PET-R15b
	balloon := []Point{{X: 96, Y: 4}, {X: 240, Y: 4}, {X: 248, Y: 12}, {X: 248, Y: 58}, {X: 240, Y: 66}, {X: 96, Y: 66}, {X: 88, Y: 58}, {X: 88, Y: 12}}
	primitives = append(primitives,
		polygonPrimitive("balloon", balloon, colorBubble, colorBubbleLine, 2),
		polygonPrimitive("trumpet-body", []Point{{X: 69, Y: 111}, {X: 143, Y: 94}, {X: 145, Y: 101}, {X: 71, Y: 118}}, colorTrumpet, colorTrumpetDark, 1.4),
		polygonPrimitive("trumpet-bell", []Point{{X: 140, Y: 91}, {X: 177, Y: 78}, {X: 188, Y: 124}, {X: 145, Y: 111}}, colorTrumpet, colorTrumpetDark, 1.6),
		ellipsePrimitive("trumpet-opening", 183, 101, 7, 22, colorTrumpetHi, colorTrumpetDark, 1.5),
		polygonPrimitive("trumpet-highlight", []Point{{X: 146, Y: 95}, {X: 174, Y: 84}, {X: 176, Y: 90}, {X: 149, Y: 101}}, colorTrumpetHi, color.RGBA{}, 0),
		ellipsePrimitive("trumpet-valve-one", 111, 101, 3.5, 7, colorTrumpet, colorTrumpetDark, 1),
		ellipsePrimitive("trumpet-valve-two", 123, 98.5, 3.5, 7, colorTrumpet, colorTrumpetDark, 1),
		ellipsePrimitive("trumpet-valve-three", 135, 96, 3.5, 7, colorTrumpet, colorTrumpetDark, 1),
		ellipsePrimitive("trumpet-hand", 75, 117, 5, 5, colorSkin, colorSkinStroke, 1),
		linePrimitive("trumpet-sound-one", []Point{{X: 194, Y: 85}, {X: 207, Y: 78}, {X: 218, Y: 79}}, colorHalo, 2),
		linePrimitive("trumpet-sound-two", []Point{{X: 197, Y: 103}, {X: 213, Y: 105}, {X: 222, Y: 113}}, colorHalo, 2),
	)
	return Scene{Width: AlertCanvasWidth, Height: AlertCanvasHeight, Primitives: primitives}
}

func BuildScene(state State, tick int, mirrored bool, alert bool) Scene {
	return BuildSceneWithOptions(state, tick, mirrored, alert, SceneOptions{})
}

func BuildSceneWithOptions(state State, tick int, mirrored bool, alert bool, options SceneOptions) Scene {
	// PET-R10a
	// PET-R15
	if alert {
		return alertScene(state, tick, options)
	}
	return normalSceneWithOptions(state, tick, mirrored, options)
}

var alertTextFaceSource = mustAlertTextFaceSource()

func mustAlertTextFaceSource() *text.GoTextFaceSource {
	source, err := text.NewGoTextFaceSource(bytes.NewReader(goregular.TTF))
	if err != nil {
		panic(err)
	}
	return source
}

func alertTextFace(size float64) *text.GoTextFace {
	return &text.GoTextFace{Source: alertTextFaceSource, Size: size}
}

func wrapAlertText(value string, face text.Face, maxWidth float64) []string {
	words := strings.Fields(value)
	if len(words) == 0 {
		return nil
	}
	lines := []string{words[0]}
	for _, word := range words[1:] {
		candidate := lines[len(lines)-1] + " " + word
		width, _ := text.Measure(candidate, face, 0)
		// PET-R15b
		if width <= maxWidth {
			lines[len(lines)-1] = candidate
		} else {
			lines = append(lines, word)
		}
	}
	return lines
}

func drawCenteredText(dst *ebiten.Image, value string, face text.Face, x, y float64, size float64, fill color.RGBA) {
	op := &text.DrawOptions{}
	op.GeoM.Translate(x, y)
	op.ColorScale.ScaleWithColor(fill)
	op.PrimaryAlign = text.AlignCenter
	op.LineSpacing = size * 1.15
	text.Draw(dst, value, face, op)
}

func DrawAlertMessage(dst *ebiten.Image, messageText, reference string) {
	DrawAlertMessageScaled(dst, messageText, reference, 1)
}

// DrawAlertMessageScaled renders the balloon text rasterizing the font at the
// final display size, keeping glyphs sharp at any scale.
func DrawAlertMessageScaled(dst *ebiten.Image, messageText, reference string, scale float64) {
	if strings.TrimSpace(messageText) == "" {
		return
	}
	messageSize := 9.5 * scale
	referenceSize := 8.0 * scale
	messageFace := alertTextFace(messageSize)
	referenceFace := alertTextFace(referenceSize)
	// ALT-R03
	pages := messages.PaginateText(messageText, 96)
	lines := wrapAlertText(pages[0], messageFace, 140*scale)
	lineSpacing := 11.5 * scale
	textHeight := float64(len(lines)) * lineSpacing
	startY := 6.0 * scale
	// PET-R15b
	if textHeight < 52*scale {
		startY += (52*scale - textHeight) / 2
	}
	textColor := color.RGBA{R: 72, G: 48, B: 24, A: 255}
	for i, line := range lines {
		drawCenteredText(dst, line, messageFace, 168*scale, startY+float64(i)*lineSpacing, messageSize, textColor)
	}
	// the reference sits right below the message text, not pinned to the
	// balloon bottom — short verses should not leave a visual gap.
	referenceY := startY + textHeight + 3.0*scale
	drawCenteredText(dst, reference, referenceFace, 168*scale, referenceY, referenceSize, color.RGBA{R: 112, G: 78, B: 32, A: 255})
}

func DrawScene(dst *ebiten.Image, scene Scene) {
	DrawSceneScaled(dst, scene, 1)
}

// DrawSceneScaled draws vector primitives with a source-applied scale, so
// geometry stays crisp at any factor (unlike bitmap upscaling).
func DrawSceneScaled(dst *ebiten.Image, scene Scene, scale float64) {
	for _, primitive := range scene.Primitives {
		// PET-R11
		if len(primitive.Points) < 2 {
			continue
		}
		var path vector.Path
		path.MoveTo(float32(primitive.Points[0].X*scale), float32(primitive.Points[0].Y*scale))
		for _, point := range primitive.Points[1:] {
			path.LineTo(float32(point.X*scale), float32(point.Y*scale))
		}
		if primitive.Closed {
			path.Close()
		}

		// PET-R11
		if primitive.Fill.A != 0 {
			op := &vector.DrawPathOptions{AntiAlias: true}
			op.ColorScale.ScaleWithColor(primitive.Fill)
			vector.FillPath(dst, &path, nil, op)
		}

		// PET-R11
		if primitive.Stroke.A != 0 && primitive.StrokeWidth > 0 {
			op := &vector.DrawPathOptions{AntiAlias: true}
			op.ColorScale.ScaleWithColor(primitive.Stroke)
			strokeOp := &vector.StrokeOptions{Width: float32(primitive.StrokeWidth * scale), LineCap: vector.LineCapRound, LineJoin: vector.LineJoinRound}
			vector.StrokePath(dst, &path, strokeOp, op)
		}
	}
}

// MNU-R08: the about panel has its own canvas size, scaled like the menu.
const (
	AboutCanvasWidth  = 240
	AboutCanvasHeight = 90
)

// MNU-R08: the about panel is an in-window procedurally rendered overlay
// with the application version and repository URL.
func DrawAboutPanel(dst *ebiten.Image, lines []string, scale float64) {
	panel := color.RGBA{R: 20, G: 26, B: 44, A: 235}
	border := color.RGBA{R: 78, G: 108, B: 184, A: 255}
	fg := color.RGBA{R: 238, G: 242, B: 252, A: 255}
	titleColor := color.RGBA{R: 255, G: 218, B: 92, A: 255}

	x := float32(6 * scale)
	y := float32(6 * scale)
	w := float32(AboutCanvasWidth)*float32(scale) - 2*x
	h := float32(AboutCanvasHeight)*float32(scale) - 2*y
	vector.DrawFilledRect(dst, x, y, w, h, panel, false)
	vector.StrokeRect(dst, x+1, y+1, w-2, h-2, float32(scale), border, false)

	for i, line := range lines {
		face := alertTextFace(7.5 * scale)
		fill := fg
		if i == 0 {
			face = alertTextFace(9.5 * scale)
			fill = titleColor
		}
		op := &text.DrawOptions{}
		op.GeoM.Translate(float64(x)+10*scale, float64(y)+12*scale+float64(i)*18*scale)
		op.ColorScale.ScaleWithColor(fill)
		text.Draw(dst, line, face, op)
	}
}
