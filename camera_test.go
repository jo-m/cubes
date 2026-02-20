package cubes

import (
	"math"
	"testing"
)

func TestCameraViewProjection(t *testing.T) {
	cam := Camera{
		Position: Vec3{0, 0, 10},
		Target:   Vec3{0, 0, 0},
		Up:       Vec3{0, 1, 0},
		Left:     -1,
		Right:    1,
		Bottom:   -1,
		Top:      1,
		Near:     0.1,
		Far:      100,
	}
	vp := cam.ViewProjection()
	// The target (origin) should map near NDC origin.
	got := vp.MulVec3(Vec3{0, 0, 0})
	if math.Abs(got.X) > eps || math.Abs(got.Y) > eps {
		t.Errorf("target mapped to (%f,%f), want near (0,0)", got.X, got.Y)
	}
}

func TestCameraViewMatrix(t *testing.T) {
	cam := Camera{
		Position: Vec3{0, 0, 5},
		Target:   Vec3{0, 0, 0},
		Up:       Vec3{0, 1, 0},
	}
	view := cam.ViewMatrix()
	// Origin is 5 units in front of camera -> view Z = -5.
	got := view.MulVec3(Vec3{0, 0, 0})
	assertVec3Near(t, got, Vec3{0, 0, -5})
}
