package cubes

import (
	"math"
	"testing"
)

func TestNewCubeFaceCount(t *testing.T) {
	cube := NewCube()
	if len(cube) != 6 {
		t.Fatalf("got %d faces, want 6", len(cube))
	}
}

func TestNewCubeNormals(t *testing.T) {
	cube := NewCube()
	wantNormals := []Vec3{
		{1, 0, 0},
		{-1, 0, 0},
		{0, 1, 0},
		{0, -1, 0},
		{0, 0, 1},
		{0, 0, -1},
	}
	for i, f := range cube {
		got := f.Poly.Normal()
		assertVec3Near(t, got, wantNormals[i])
	}
}

func TestNewCubeVertexRange(t *testing.T) {
	cube := NewCube()
	for _, f := range cube {
		for _, v := range f.Poly {
			if math.Abs(v.X) > 0.5+eps || math.Abs(v.Y) > 0.5+eps || math.Abs(v.Z) > 0.5+eps {
				t.Errorf("vertex %v outside unit cube", v)
			}
		}
	}
}

func TestMeshTransform(t *testing.T) {
	cube := NewCube()
	moved := cube.Transform(Translation(Vec3{10, 0, 0}))
	// All X coordinates should be shifted by 10.
	for i, f := range moved {
		for j, v := range f.Poly {
			orig := cube[i].Poly[j]
			if math.Abs(v.X-(orig.X+10)) > eps {
				t.Errorf("face %d vert %d: got X=%f, want %f", i, j, v.X, orig.X+10)
			}
		}
	}
}

func TestColorHex(t *testing.T) {
	c := Color{255, 128, 0}
	got := c.Hex()
	want := "#ff8000"
	if got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}
