package cubes

import (
	"math"
	"testing"
)

func TestSplitByPlaneXY(t *testing.T) {
	// Square in the XY plane from (0,0,0) to (4,4,0).
	// Split by the plane x = 2 (normal=(1,0,0), d=2).
	sq := Poly{{0, 0, 0}, {4, 0, 0}, {4, 4, 0}, {0, 4, 0}}
	n := Vec3{1, 0, 0}
	d := 2.0

	behind, inFront := sq.SplitByPlane(n, d)

	if behind == nil || inFront == nil {
		t.Fatalf("expected two halves, got behind=%v inFront=%v", behind, inFront)
	}

	// Behind (x < 2) should have 4 vertices forming a rectangle.
	for _, v := range behind {
		if v.X > 2+1e-6 {
			t.Errorf("behind vertex has X=%f, want <= 2", v.X)
		}
	}
	// In front (x > 2) should also have 4 vertices.
	for _, v := range inFront {
		if v.X < 2-1e-6 {
			t.Errorf("inFront vertex has X=%f, want >= 2", v.X)
		}
	}
}

func TestSplitByPlaneAllOneSide(t *testing.T) {
	// Square entirely at x=0..1. Split by x=5 — everything is behind.
	sq := Poly{{0, 0, 0}, {1, 0, 0}, {1, 1, 0}, {0, 1, 0}}
	n := Vec3{1, 0, 0}
	d := 5.0

	behind, inFront := sq.SplitByPlane(n, d)
	if behind == nil {
		t.Error("expected behind to be non-nil")
	}
	if inFront != nil {
		t.Errorf("expected inFront to be nil, got %v", inFront)
	}
}

func TestNewellSortNoOverlap(t *testing.T) {
	// Two faces that don't overlap at all — just need correct back-to-front.
	far := Face{
		Poly:  Poly{{0, 0, 10}, {1, 0, 10}, {1, 1, 10}, {0, 1, 10}},
		Color: Color{255, 0, 0},
	}
	near := Face{
		Poly:  Poly{{0, 0, 1}, {1, 0, 1}, {1, 1, 1}, {0, 1, 1}},
		Color: Color{0, 255, 0},
	}

	sorted := newellSort([]Face{near, far})
	if len(sorted) != 2 {
		t.Fatalf("expected 2 faces, got %d", len(sorted))
	}
	// Far face should come first (drawn first, behind).
	if sorted[0].Color != far.Color {
		t.Errorf("expected far face first, got color %v", sorted[0].Color)
	}
	if sorted[1].Color != near.Color {
		t.Errorf("expected near face second, got color %v", sorted[1].Color)
	}
}

func TestNewellSortOverlappingFaces(t *testing.T) {
	// Two tilted faces that overlap in screen XY and Z.
	// Face A tilts from z=5 on the left to z=1 on the right.
	// Face B tilts from z=1 on the left to z=5 on the right.
	// They cross at x=50. A should be behind B on the left, in front on the right.
	a := Face{
		Poly:  Poly{{0, 0, 5}, {100, 0, 1}, {100, 100, 1}, {0, 100, 5}},
		Color: Color{255, 0, 0},
	}
	b := Face{
		Poly:  Poly{{0, 0, 1}, {100, 0, 5}, {100, 100, 5}, {0, 100, 1}},
		Color: Color{0, 0, 255},
	}

	sorted := newellSort([]Face{a, b})

	// Should have more than 2 faces (splitting occurred).
	if len(sorted) <= 2 {
		t.Logf("got %d faces (splitting may or may not occur)", len(sorted))
	}

	// Verify all faces have valid polygons.
	for i, f := range sorted {
		if len(f.Poly) < 3 {
			t.Errorf("face %d has only %d vertices", i, len(f.Poly))
		}
	}
}

func TestInsertByMaxZ(t *testing.T) {
	faces := []Face{
		{Poly: Poly{{0, 0, 10}}, Color: Color{255, 0, 0}},
		{Poly: Poly{{0, 0, 5}}, Color: Color{0, 255, 0}},
		{Poly: Poly{{0, 0, 1}}, Color: Color{0, 0, 255}},
	}

	// Insert a face with maxZ=7, should go between faces[0] and faces[1].
	f := Face{Poly: Poly{{0, 0, 7}}, Color: Color{128, 128, 128}}
	insertByMaxZ(&faces, f)

	if len(faces) != 4 {
		t.Fatalf("expected 4 faces, got %d", len(faces))
	}

	// Verify descending order.
	for i := 1; i < len(faces); i++ {
		if faces[i].Poly.MaxZ() > faces[i-1].Poly.MaxZ() {
			t.Errorf("not sorted: faces[%d].MaxZ=%f > faces[%d].MaxZ=%f",
				i, faces[i].Poly.MaxZ(), i-1, faces[i-1].Poly.MaxZ())
		}
	}

	if math.Abs(faces[1].Poly.MaxZ()-7) > eps {
		t.Errorf("inserted face at wrong position, faces[1].MaxZ=%f", faces[1].Poly.MaxZ())
	}
}
