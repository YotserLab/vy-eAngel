package pet

import (
	"reflect"
	"testing"
)

type testRandom struct{ values []int }

func (r *testRandom) Intn(n int) int {
	if len(r.values) == 0 {
		return 0
	}
	v := r.values[0] % n
	r.values = r.values[1:]
	return v
}

func Test_PET_R10_PET_R10aSameInputsProduceIdenticalSceneGraph(t *testing.T) {
	first := BuildScene(StateFlying, 24, true, false)
	second := BuildScene(StateFlying, 24, true, false)

	if !reflect.DeepEqual(first, second) {
		t.Fatal("same state, tick, direction and alert flag produced different scene graphs")
	}
}

func Test_PET_R10_PET_R10bNormalSceneFits96By112Canvas(t *testing.T) {
	scene := BuildScene(StateFlying, 0, false, false)

	if scene.Width != 96 || scene.Height != 112 {
		t.Fatalf("normal canvas = %dx%d, want 96x112", scene.Width, scene.Height)
	}
	for _, primitive := range scene.Primitives {
		minX, minY, maxX, maxY := primitive.Bounds()
		if minX < 0 || minY < 0 || maxX > float64(scene.Width) || maxY > float64(scene.Height) {
			t.Fatalf("primitive %q bounds (%v,%v)-(%v,%v) exceed normal canvas", primitive.ID, minX, minY, maxX, maxY)
		}
	}
}

func Test_PET_R10_PET_R10cAlertSceneFits260By200Canvas(t *testing.T) {
	scene := BuildScene(StateFlying, 0, false, true)

	if scene.Width != 260 || scene.Height != 200 {
		t.Fatalf("alert canvas = %dx%d, want 260x200", scene.Width, scene.Height)
	}
	for _, primitive := range scene.Primitives {
		minX, minY, maxX, maxY := primitive.Bounds()
		if minX < 0 || minY < 0 || maxX > float64(scene.Width) || maxY > float64(scene.Height) {
			t.Fatalf("primitive %q bounds (%v,%v)-(%v,%v) exceed alert canvas", primitive.ID, minX, minY, maxX, maxY)
		}
	}
}

func Test_PET_R11VectorSceneContainsOnlyEmbeddedPrimitiveData(t *testing.T) {
	scene := BuildScene(StateFlying, 0, false, false)
	if len(scene.Primitives) == 0 {
		t.Fatal("scene has no embedded vector primitives")
	}
	for _, primitive := range scene.Primitives {
		if len(primitive.Points) < 2 {
			t.Fatalf("primitive %q has %d points, want embedded vector geometry", primitive.ID, len(primitive.Points))
		}
	}
}

func Test_PET_R15_PET_R15aNormalSceneIncludesChibiElementsAndDirectionAwareFace(t *testing.T) {
	scene := BuildScene(StateFlying, 0, false, false)
	for _, id := range []string{"halo", "left-wing", "right-wing", "head", "robe", "left-eye", "right-eye"} {
		if _, ok := scene.Primitive(id); !ok {
			t.Fatalf("normal scene missing chibi element %q", id)
		}
	}

	rightFacing := BuildScene(StateFlying, 0, false, false)
	leftFacing := BuildScene(StateFlying, 0, true, false)
	rightEyeRight, _ := rightFacing.Primitive("right-eye")
	rightEyeLeft, _ := leftFacing.Primitive("right-eye")
	if reflect.DeepEqual(rightEyeRight, rightEyeLeft) {
		t.Fatal("movement direction did not affect the face primitives")
	}
}

func Test_PET_R15_PET_R15bAlertSceneIncludesTrumpetAndBalloonDoesNotOverlapAngelParts(t *testing.T) {
	scene := BuildScene(StateFlying, 0, false, true)
	for _, id := range []string{"trumpet-body", "trumpet-bell", "balloon"} {
		if _, ok := scene.Primitive(id); !ok {
			t.Fatalf("alert scene missing %q", id)
		}
	}

	balloon, _ := scene.Primitive("balloon")
	for _, id := range []string{"halo", "head", "trumpet-body", "trumpet-bell"} {
		other, ok := scene.Primitive(id)
		if !ok {
			t.Fatalf("alert scene missing comparison element %q", id)
		}
		if primitivesOverlap(balloon, other) {
			t.Fatalf("balloon overlaps %q", id)
		}
	}
}

func primitivesOverlap(a, b Primitive) bool {
	aMinX, aMinY, aMaxX, aMaxY := a.Bounds()
	bMinX, bMinY, bMaxX, bMaxY := b.Bounds()
	return aMinX < bMaxX && aMaxX > bMinX && aMinY < bMaxY && aMaxY > bMinY
}

func Test_CMP_R01BlinkingUsesInjectedRandomSchedule(t *testing.T) {
	rng := &testRandom{values: []int{0, 0, 0, 0}}
	m := NewModel(800, 600, rng)
	if m.nextBlink < 180 || m.nextBlink > 600 {
		t.Fatalf("next blink = %d outside bounds", m.nextBlink)
	}
	for i := 0; i < m.nextBlink; i++ {
		m.Update()
	}
	if !m.Blinking() {
		t.Fatal("angel is not blinking at scheduled tick")
	}
}

func Test_CMP_R02CursorGazeChangesEyesWithoutMovingBody(t *testing.T) {
	plain := BuildSceneWithOptions(StateFlying, 0, false, false, SceneOptions{})
	gazing := BuildSceneWithOptions(StateFlying, 0, false, false, SceneOptions{GazeX: 2, GazeY: 1})
	h0, _ := plain.Primitive("head")
	h1, _ := gazing.Primitive("head")
	if !reflect.DeepEqual(h0, h1) {
		t.Fatal("gaze moved the body")
	}
	e0, _ := plain.Primitive("right-eye-highlight")
	e1, _ := gazing.Primitive("right-eye-highlight")
	if reflect.DeepEqual(e0, e1) {
		t.Fatal("gaze did not change eye highlight")
	}
}

func Test_CMP_R07SubtleProceduralEffectsDoNotOverlapFace(t *testing.T) {
	scene := BuildScene(StateFlying, 6, false, false)
	if _, ok := scene.Primitive("halo-glow"); !ok {
		t.Fatal("missing halo glow")
	}
	head, _ := scene.Primitive("head")
	for _, id := range []string{"halo-glow", "left-wing-sparkle", "right-wing-sparkle"} {
		p, ok := scene.Primitive(id)
		if !ok {
			t.Fatalf("missing %s", id)
		}
		if primitivesOverlap(p, head) {
			t.Fatalf("%s overlaps face", id)
		}
	}
}
