package cubes

import (
	"math"
	"testing"
)

func assertMat4Near(t *testing.T, got, want Mat4) {
	t.Helper()
	for i := range got {
		if math.Abs(got[i]-want[i]) > eps {
			t.Errorf("mat4[%d]: got %f, want %f", i, got[i], want[i])
		}
	}
}

func TestIdentity(t *testing.T) {
	m := Identity()
	v := Vec3{1, 2, 3}
	assertVec3Near(t, m.MulVec3(v), v)
}

func TestIdentityMul(t *testing.T) {
	m := Identity()
	assertMat4Near(t, m.MulMat(m), m)
}

func TestTranslation(t *testing.T) {
	m := Translation(Vec3{10, 20, 30})
	assertVec3Near(t, m.MulVec3(Vec3{1, 2, 3}), Vec3{11, 22, 33})
}

func TestScaling(t *testing.T) {
	m := Scaling(Vec3{2, 3, 4})
	assertVec3Near(t, m.MulVec3(Vec3{1, 2, 3}), Vec3{2, 6, 12})
}

func TestRotationZ90(t *testing.T) {
	m := RotationZ(math.Pi / 2)
	// Rotate (1,0,0) by 90° around Z -> (0,1,0)
	assertVec3Near(t, m.MulVec3(Vec3{1, 0, 0}), Vec3{0, 1, 0})
}

func TestRotationX90(t *testing.T) {
	m := RotationX(math.Pi / 2)
	// Rotate (0,1,0) by 90° around X -> (0,0,1)
	assertVec3Near(t, m.MulVec3(Vec3{0, 1, 0}), Vec3{0, 0, 1})
}

func TestRotationY90(t *testing.T) {
	m := RotationY(math.Pi / 2)
	// Rotate (0,0,1) by 90° around Y -> (1,0,0)
	assertVec3Near(t, m.MulVec3(Vec3{0, 0, 1}), Vec3{1, 0, 0})
}

func TestMulMatAssociativity(t *testing.T) {
	a := RotationX(0.3)
	b := Translation(Vec3{1, 2, 3})
	c := RotationY(0.7)
	//lint:ignore ST1003
	ab_c := a.MulMat(b).MulMat(c)
	//lint:ignore ST1003
	a_bc := a.MulMat(b.MulMat(c))
	assertMat4Near(t, ab_c, a_bc)
}

func TestLookAtIdentityLike(t *testing.T) {
	// Camera at origin looking along -Z (OpenGL convention).
	m := LookAt(Vec3{0, 0, 0}, Vec3{0, 0, -1}, Vec3{0, 1, 0})
	// In OpenGL view space, -Z is forward. A point at (0,0,-5) is in front
	// of the camera, so it stays at negative Z in view space.
	got := m.MulVec3(Vec3{0, 0, -5})
	assertVec3Near(t, got, Vec3{0, 0, -5})
}

func TestLookAtFromZ(t *testing.T) {
	// Camera at z=10 looking at origin.
	m := LookAt(Vec3{0, 0, 10}, Vec3{0, 0, 0}, Vec3{0, 1, 0})
	// Origin is 10 units in front of camera -> view Z = -10.
	got := m.MulVec3(Vec3{0, 0, 0})
	assertVec3Near(t, got, Vec3{0, 0, -10})
}

func TestOrtho(t *testing.T) {
	m := Ortho(-1, 1, -1, 1, 0.1, 100)
	// Center of the volume maps to origin in NDC.
	center := Vec3{0, 0, -50.05}
	got := m.MulVec3(center)
	if math.Abs(got.X) > eps || math.Abs(got.Y) > eps {
		t.Errorf("center XY: got (%f,%f), want (0,0)", got.X, got.Y)
	}
}
