package cubes

import (
	"math"
	"testing"
)

func TestPolyNormalXY(t *testing.T) {
	// Triangle in XY plane, CCW when viewed from +Z.
	p := Poly{
		{0, 0, 0},
		{1, 0, 0},
		{0, 1, 0},
	}
	assertVec3Near(t, p.Normal(), Vec3{0, 0, 1})
}

func TestPolyNormalReversed(t *testing.T) {
	// CW winding -> normal points -Z.
	p := Poly{
		{0, 0, 0},
		{0, 1, 0},
		{1, 0, 0},
	}
	assertVec3Near(t, p.Normal(), Vec3{0, 0, -1})
}

func TestPolyCenterZ(t *testing.T) {
	p := Poly{
		{0, 0, 1},
		{0, 0, 3},
		{0, 0, 5},
		{0, 0, 7},
	}
	got := p.CenterZ()
	if math.Abs(got-4) > eps {
		t.Errorf("got %f, want 4", got)
	}
}

func TestPolyNormalDegenerate(t *testing.T) {
	assertVec3Near(t, Poly{}.Normal(), Vec3{})
	assertVec3Near(t, Poly{{1, 0, 0}, {2, 0, 0}}.Normal(), Vec3{})
}
