package pet

import (
	"reflect"
	"testing"
)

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
