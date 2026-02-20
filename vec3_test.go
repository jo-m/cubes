package cubes

import (
	"math"
	"testing"
)

const eps = 1e-9

func assertVec3Near(t *testing.T, got, want Vec3) {
	t.Helper()
	if math.Abs(got.X-want.X) > eps || math.Abs(got.Y-want.Y) > eps || math.Abs(got.Z-want.Z) > eps {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestVec3Add(t *testing.T) {
	assertVec3Near(t, Vec3{1, 2, 3}.Add(Vec3{4, 5, 6}), Vec3{5, 7, 9})
}

func TestVec3Sub(t *testing.T) {
	assertVec3Near(t, Vec3{4, 5, 6}.Sub(Vec3{1, 2, 3}), Vec3{3, 3, 3})
}

func TestVec3Scale(t *testing.T) {
	assertVec3Near(t, Vec3{1, 2, 3}.Scale(2), Vec3{2, 4, 6})
}

func TestVec3Dot(t *testing.T) {
	got := Vec3{1, 0, 0}.Dot(Vec3{0, 1, 0})
	if math.Abs(got) > eps {
		t.Errorf("got %f, want 0", got)
	}
	got = Vec3{1, 2, 3}.Dot(Vec3{4, 5, 6})
	if math.Abs(got-32) > eps {
		t.Errorf("got %f, want 32", got)
	}
}

func TestVec3Cross(t *testing.T) {
	// x cross y = z
	assertVec3Near(t, Vec3{1, 0, 0}.Cross(Vec3{0, 1, 0}), Vec3{0, 0, 1})
	// y cross x = -z
	assertVec3Near(t, Vec3{0, 1, 0}.Cross(Vec3{1, 0, 0}), Vec3{0, 0, -1})
}

func TestVec3Length(t *testing.T) {
	got := Vec3{3, 4, 0}.Length()
	if math.Abs(got-5) > eps {
		t.Errorf("got %f, want 5", got)
	}
}

func TestVec3Normalize(t *testing.T) {
	n := Vec3{3, 0, 0}.Normalize()
	assertVec3Near(t, n, Vec3{1, 0, 0})
	if math.Abs(n.Length()-1) > eps {
		t.Errorf("normalized length %f, want 1", n.Length())
	}
}

func TestVec3NormalizeZero(t *testing.T) {
	assertVec3Near(t, Vec3{}.Normalize(), Vec3{})
}
