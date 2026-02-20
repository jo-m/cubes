package cubes

import (
	"math"
	"testing"
)

func approxEq(a, b, tol float64) bool {
	return math.Abs(a-b) < tol
}

func TestColorForViewDir_Primaries(t *testing.T) {
	tests := []struct {
		name    string
		v       Vec3
		r, g, b float64
	}{
		{"look at +X (Red)", Vec3{1, 0, 0}, 1, 0, 0},
		{"look at -X (Cyan)", Vec3{-1, 0, 0}, 0, 1, 1},
		{"look at +Y (Green)", Vec3{0, 1, 0}, 0, 1, 0},
		{"look at -Y (Magenta)", Vec3{0, -1, 0}, 1, 0, 1},
		{"look at +Z (Blue)", Vec3{0, 0, 1}, 0, 0, 1},
		{"look at -Z (Yellow)", Vec3{0, 0, -1}, 1, 1, 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r, g, b := ColorForViewDir(tt.v)
			if !approxEq(r, tt.r, 1e-9) || !approxEq(g, tt.g, 1e-9) || !approxEq(b, tt.b, 1e-9) {
				t.Errorf("got (%.3f, %.3f, %.3f), want (%.1f, %.1f, %.1f)", r, g, b, tt.r, tt.g, tt.b)
			}
		})
	}
}

func TestColorForViewDir_EqualMix(t *testing.T) {
	// Looking at corner (+,+,+) should give equal R,G,B with sum=1.
	v := (Vec3{1, 1, 1}).Normalize()
	r, g, b := ColorForViewDir(v)
	if !approxEq(r, 1.0/3, 1e-9) || !approxEq(g, 1.0/3, 1e-9) || !approxEq(b, 1.0/3, 1e-9) {
		t.Errorf("got (%.4f, %.4f, %.4f), want (1/3, 1/3, 1/3)", r, g, b)
	}

	// Looking at corner (-,-,-) should give equal C,M,Y → (2/3, 2/3, 2/3).
	v = (Vec3{-1, -1, -1}).Normalize()
	r, g, b = ColorForViewDir(v)
	if !approxEq(r, 2.0/3, 1e-9) || !approxEq(g, 2.0/3, 1e-9) || !approxEq(b, 2.0/3, 1e-9) {
		t.Errorf("got (%.4f, %.4f, %.4f), want (2/3, 2/3, 2/3)", r, g, b)
	}
}

func TestViewDirForColor_ExactPrimaries(t *testing.T) {
	// Each primary/secondary color should be exactly achievable.
	tests := []struct {
		name    string
		r, g, b float64
	}{
		{"Red", 1, 0, 0},
		{"Green", 0, 1, 0},
		{"Blue", 0, 0, 1},
		{"Cyan", 0, 1, 1},
		{"Magenta", 1, 0, 1},
		{"Yellow", 1, 1, 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			v := ViewDirForColor(tt.r, tt.g, tt.b)
			gr, gg, gb := ColorForViewDir(v)
			if !approxEq(gr, tt.r, 1e-6) || !approxEq(gg, tt.g, 1e-6) || !approxEq(gb, tt.b, 1e-6) {
				t.Errorf("roundtrip: got (%.4f, %.4f, %.4f), want (%.1f, %.1f, %.1f)", gr, gg, gb, tt.r, tt.g, tt.b)
			}
		})
	}
}

func TestViewDirForColor_OnGamut(t *testing.T) {
	// Colors known to be on the gamut surface.
	tests := []struct {
		name    string
		r, g, b float64
	}{
		{"RGB midpoint (1/3,1/3,1/3)", 1.0 / 3, 1.0 / 3, 1.0 / 3},
		{"CMY midpoint (2/3,2/3,2/3)", 2.0 / 3, 2.0 / 3, 2.0 / 3},
		{"RG edge (0.5,0.5,0)", 0.5, 0.5, 0},
		{"on r=0 face (0,0.5,0.5)", 0, 0.5, 0.5},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			v := ViewDirForColor(tt.r, tt.g, tt.b)
			gr, gg, gb := ColorForViewDir(v)
			if !approxEq(gr, tt.r, 1e-4) || !approxEq(gg, tt.g, 1e-4) || !approxEq(gb, tt.b, 1e-4) {
				t.Errorf("roundtrip: got (%.4f, %.4f, %.4f), want (%.4f, %.4f, %.4f)", gr, gg, gb, tt.r, tt.g, tt.b)
			}
		})
	}
}

func TestViewDirForColor_OffGamut(t *testing.T) {
	// Black and white are off the gamut. ViewDirForColor should return
	// a valid unit vector whose color is the closest achievable.
	tests := []struct {
		name         string
		r, g, b      float64
		expectSumMin float64
		expectSumMax float64
	}{
		{"black", 0, 0, 0, 0.99, 1.01},        // should snap to r+g+b=1 face
		{"white", 1, 1, 1, 1.99, 2.01},        // should snap to r+g+b=2 face
		{"mid gray", 0.5, 0.5, 0.5, 0.9, 2.1}, // closest to surface
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			v := ViewDirForColor(tt.r, tt.g, tt.b)
			if !approxEq(v.Length(), 1, 1e-9) {
				t.Errorf("not unit vector: length=%.6f", v.Length())
			}
			gr, gg, gb := ColorForViewDir(v)
			sum := gr + gg + gb
			if sum < tt.expectSumMin || sum > tt.expectSumMax {
				t.Errorf("color sum %.4f outside [%.2f, %.2f], color=(%.4f,%.4f,%.4f)",
					sum, tt.expectSumMin, tt.expectSumMax, gr, gg, gb)
			}
		})
	}
}

func TestRotationFromViewDir(t *testing.T) {
	cameraDir := Vec3{0, 0, 1}
	tests := []struct {
		name string
		v    Vec3
	}{
		{"axis-aligned", Vec3{1, 0, 0}},
		{"diagonal", (Vec3{1, 1, 1}).Normalize()},
		{"arbitrary", (Vec3{0.3, -0.7, 0.5}).Normalize()},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			R := RotationFromViewDir(tt.v, cameraDir)

			// Check R * v = cameraDir.
			got := R.MulVec3(tt.v)
			// MulVec3 adds translation (col 3), but our R has zero translation.
			if !approxEq(got.X, cameraDir.X, 1e-9) ||
				!approxEq(got.Y, cameraDir.Y, 1e-9) ||
				!approxEq(got.Z, cameraDir.Z, 1e-9) {
				t.Errorf("R*v = (%.4f,%.4f,%.4f), want (%.1f,%.1f,%.1f)",
					got.X, got.Y, got.Z, cameraDir.X, cameraDir.Y, cameraDir.Z)
			}

			// Check orthogonality: R^T * R ≈ I (check columns are orthonormal).
			for col := range 3 {
				cx := R[col*4+0]
				cy := R[col*4+1]
				cz := R[col*4+2]
				length := math.Sqrt(cx*cx + cy*cy + cz*cz)
				if !approxEq(length, 1, 1e-9) {
					t.Errorf("column %d length = %.6f, want 1", col, length)
				}
			}
		})
	}
}

func TestNormalizeToGamut(t *testing.T) {
	tests := []struct {
		name                string
		r, g, b             float64
		wantR, wantG, wantB float64
	}{
		// Each channel maps: new = 1/3 + old/3
		{"black", 0, 0, 0, 1.0 / 3, 1.0 / 3, 1.0 / 3},
		{"white", 1, 1, 1, 2.0 / 3, 2.0 / 3, 2.0 / 3},
		{"red", 1, 0, 0, 2.0 / 3, 1.0 / 3, 1.0 / 3},
		{"mid gray", 0.5, 0.5, 0.5, 0.5, 0.5, 0.5},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			nr, ng, nb := NormalizeToGamut(tt.r, tt.g, tt.b)
			if !approxEq(nr, tt.wantR, 1e-9) || !approxEq(ng, tt.wantG, 1e-9) || !approxEq(nb, tt.wantB, 1e-9) {
				t.Errorf("got (%.4f, %.4f, %.4f), want (%.4f, %.4f, %.4f)",
					nr, ng, nb, tt.wantR, tt.wantG, tt.wantB)
			}
			// Sum must be in gamut [1, 2].
			sum := nr + ng + nb
			if sum < 1.0-1e-9 || sum > 2.0+1e-9 {
				t.Errorf("sum %.4f outside gamut [1, 2]", sum)
			}
		})
	}
}

func TestNormalizeToGamut_PreservesHue(t *testing.T) {
	// For a non-extreme color, the relative channel ordering should be preserved.
	r, g, b := 0.6, 0.3, 0.1
	nr, ng, nb := NormalizeToGamut(r, g, b)
	if !(nr > ng && ng > nb) {
		t.Errorf("hue order not preserved: (%.4f, %.4f, %.4f) → (%.4f, %.4f, %.4f)",
			r, g, b, nr, ng, nb)
	}
}

func TestCubeRotationForColor_Roundtrip(t *testing.T) {
	cameraDir := Vec3{0, 0, 1}

	// For each primary color, the rotation should produce a cube that
	// shows that color when viewed from cameraDir.
	tests := []struct {
		name string
		c    Color
	}{
		{"Red", Color{255, 0, 0}},
		{"Green", Color{0, 255, 0}},
		{"Blue", Color{0, 0, 255}},
		{"Yellow", Color{255, 255, 0}},
		{"Cyan", Color{0, 255, 255}},
		{"Magenta", Color{255, 0, 255}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			R := CubeRotationForColor(tt.c, cameraDir)

			// The local view dir should be R^T * cameraDir.
			// Column-major: R^T[row,col] = R[col,row] = R[row*4+col].
			localView := Vec3{
				R[0]*cameraDir.X + R[1]*cameraDir.Y + R[2]*cameraDir.Z,
				R[4]*cameraDir.X + R[5]*cameraDir.Y + R[6]*cameraDir.Z,
				R[8]*cameraDir.X + R[9]*cameraDir.Y + R[10]*cameraDir.Z,
			}

			gr, gg, gb := ColorForViewDir(localView)
			wantR := float64(tt.c.R) / 255
			wantG := float64(tt.c.G) / 255
			wantB := float64(tt.c.B) / 255
			if !approxEq(gr, wantR, 1e-4) || !approxEq(gg, wantG, 1e-4) || !approxEq(gb, wantB, 1e-4) {
				t.Errorf("got (%.4f, %.4f, %.4f), want (%.4f, %.4f, %.4f)",
					gr, gg, gb, wantR, wantG, wantB)
			}
		})
	}
}
