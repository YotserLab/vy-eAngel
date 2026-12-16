package window

import (
	"errors"
	"testing"
)

type fakeProvider struct {
	g   Geometry
	err error
}

func (f fakeProvider) TopWindowGeometry() (Geometry, error) { return f.g, f.err }
func Test_INT_R09UsesOnlyGeometryMetadata(t *testing.T) {
	p := NewPercher(fakeProvider{g: Geometry{ID: 1, X: 100, Y: 150, Width: 500, Height: 300}})
	x, y, ok := p.PerchTarget(96, 112)
	if !ok || x != 302 || y != 38 {
		t.Fatalf("target=(%d,%d,%v)", x, y, ok)
	}
}
func Test_INT_R10InvalidGeometryReleasesPerch(t *testing.T) {
	p := NewPercher(fakeProvider{err: errors.New("closed")})
	_, _, ok := p.PerchTarget(96, 112)
	if ok {
		t.Fatal("invalid geometry remained perched")
	}
}
