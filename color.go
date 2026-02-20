package cubes

import "math"

// ColorForViewDir computes the perceived color (in [0,1]) for a given
// local-frame view direction (unit vector from cube center towards camera).
func ColorForViewDir(v Vec3) (r, g, b float64) {
	A := math.Abs(v.X) + math.Abs(v.Y) + math.Abs(v.Z)
	if A < 1e-10 {
		return 0, 0, 0
	}
	r = (math.Max(v.X, 0) + math.Max(-v.Y, 0) + math.Max(-v.Z, 0)) / A
	g = (math.Max(-v.X, 0) + math.Max(v.Y, 0) + math.Max(-v.Z, 0)) / A
	b = (math.Max(-v.X, 0) + math.Max(-v.Y, 0) + math.Max(v.Z, 0)) / A
	return
}

// gamutFace defines one of the 8 triangular faces of the achievable color gamut.
// The three vertices are the face colors visible in this octant, ordered by
// which cube axis (X, Y, Z) they correspond to.
type gamutFace struct {
	// Color vertices (in [0,1]) for the X-axis, Y-axis, Z-axis face.
	cx, cy, cz [3]float64
	// Octant signs for vx, vy, vz.
	sx, sy, sz float64
}

var gamutFaces = [8]gamutFace{
	// (+,+,+): R, G, B — plane r+g+b=1
	{[3]float64{1, 0, 0}, [3]float64{0, 1, 0}, [3]float64{0, 0, 1}, 1, 1, 1},
	// (-,-,-): C, M, Y — plane r+g+b=2
	{[3]float64{0, 1, 1}, [3]float64{1, 0, 1}, [3]float64{1, 1, 0}, -1, -1, -1},
	// (+,+,-): R, G, Y — plane b=0
	{[3]float64{1, 0, 0}, [3]float64{0, 1, 0}, [3]float64{1, 1, 0}, 1, 1, -1},
	// (+,-,+): R, M, B — plane g=0
	{[3]float64{1, 0, 0}, [3]float64{1, 0, 1}, [3]float64{0, 0, 1}, 1, -1, 1},
	// (-,+,+): C, G, B — plane r=0
	{[3]float64{0, 1, 1}, [3]float64{0, 1, 0}, [3]float64{0, 0, 1}, -1, 1, 1},
	// (+,-,-): R, M, Y — plane r=1
	{[3]float64{1, 0, 0}, [3]float64{1, 0, 1}, [3]float64{1, 1, 0}, 1, -1, -1},
	// (-,+,-): C, G, Y — plane g=1
	{[3]float64{0, 1, 1}, [3]float64{0, 1, 0}, [3]float64{1, 1, 0}, -1, 1, -1},
	// (-,-,+): C, M, B — plane b=1
	{[3]float64{0, 1, 1}, [3]float64{1, 0, 1}, [3]float64{0, 0, 1}, -1, -1, 1},
}

// closestPointOnTriangle returns the closest point on triangle (v0,v1,v2)
// to point p, plus the squared distance.
func closestPointOnTriangle(p, v0, v1, v2 [3]float64) ([3]float64, float64) {
	// Edge vectors
	e0 := [3]float64{v1[0] - v0[0], v1[1] - v0[1], v1[2] - v0[2]}
	e1 := [3]float64{v2[0] - v0[0], v2[1] - v0[1], v2[2] - v0[2]}
	d := [3]float64{v0[0] - p[0], v0[1] - p[1], v0[2] - p[2]}

	a := dot3(e0, e0)
	b := dot3(e0, e1)
	c := dot3(e1, e1)
	dd := dot3(e0, d)
	e := dot3(e1, d)

	det := a*c - b*b
	s := b*e - c*dd
	t := b*dd - a*e

	// Determine which Voronoi region p projects into and clamp.
	if s+t <= det {
		if s < 0 {
			if t < 0 {
				// Region 4: closest to v0 or edges 0,2
				if dd < 0 {
					t = 0
					s = clamp01(-dd / a)
				} else {
					s = 0
					t = clamp01(-e / c)
				}
			} else {
				// Region 3: closest to edge v0-v2
				s = 0
				t = clamp01(-e / c)
			}
		} else if t < 0 {
			// Region 5: closest to edge v0-v1
			t = 0
			s = clamp01(-dd / a)
		} else {
			// Region 0: inside triangle
			invDet := 1.0 / det
			s *= invDet
			t *= invDet
		}
	} else {
		if s < 0 {
			// Region 2: closest to edge v0-v2 or v1-v2
			tmp0 := b + dd
			tmp1 := c + e
			if tmp1 > tmp0 {
				numer := tmp1 - tmp0
				denom := a - 2*b + c
				s = clamp01(numer / denom)
				t = 1 - s
			} else {
				s = 0
				t = clamp01(-e / c)
			}
		} else if t < 0 {
			// Region 6: closest to edge v0-v1 or v1-v2
			tmp0 := b + e
			tmp1 := a + dd
			if tmp1 > tmp0 {
				numer := tmp1 - tmp0
				denom := a - 2*b + c
				t = clamp01(numer / denom)
				s = 1 - t
			} else {
				t = 0
				s = clamp01(-dd / a)
			}
		} else {
			// Region 1: closest to edge v1-v2
			numer := (c + e) - (b + dd)
			denom := a - 2*b + c
			s = clamp01(numer / denom)
			t = 1 - s
		}
	}

	// Closest point = v0 + s*e0 + t*e1
	cp := [3]float64{
		v0[0] + s*e0[0] + t*e1[0],
		v0[1] + s*e0[1] + t*e1[1],
		v0[2] + s*e0[2] + t*e1[2],
	}
	dx := cp[0] - p[0]
	dy := cp[1] - p[1]
	dz := cp[2] - p[2]
	return cp, dx*dx + dy*dy + dz*dz
}

func dot3(a, b [3]float64) float64 {
	return a[0]*b[0] + a[1]*b[1] + a[2]*b[2]
}

func clamp01(v float64) float64 {
	if v < 0 {
		return 0
	}
	if v > 1 {
		return 1
	}
	return v
}

// ViewDirForColor returns the local-frame view direction (unit vector) whose
// cube face color mixing best approximates the target color (each channel 0–1).
func ViewDirForColor(tr, tg, tb float64) Vec3 {
	target := [3]float64{tr, tg, tb}

	bestDist := math.Inf(1)
	var bestBary [3]float64 // barycentric coords (λx, λy, λz)
	bestFace := 0

	for i, f := range gamutFaces {
		cp, dist2 := closestPointOnTriangle(target, f.cx, f.cy, f.cz)
		if dist2 < bestDist {
			bestDist = dist2
			bestFace = i
			// Compute barycentric coords of cp w.r.t. (cx, cy, cz).
			bestBary = barycentricCoords(cp, f.cx, f.cy, f.cz)
		}
	}

	f := gamutFaces[bestFace]
	// Map barycentric weights to view direction components.
	vx := f.sx * bestBary[0]
	vy := f.sy * bestBary[1]
	vz := f.sz * bestBary[2]
	return (Vec3{vx, vy, vz}).Normalize()
}

// barycentricCoords computes barycentric coordinates of p in triangle (a, b, c).
func barycentricCoords(p, a, b, c [3]float64) [3]float64 {
	v0 := [3]float64{b[0] - a[0], b[1] - a[1], b[2] - a[2]}
	v1 := [3]float64{c[0] - a[0], c[1] - a[1], c[2] - a[2]}
	v2 := [3]float64{p[0] - a[0], p[1] - a[1], p[2] - a[2]}

	d00 := dot3(v0, v0)
	d01 := dot3(v0, v1)
	d11 := dot3(v1, v1)
	d20 := dot3(v2, v0)
	d21 := dot3(v2, v1)

	denom := d00*d11 - d01*d01
	if math.Abs(denom) < 1e-12 {
		return [3]float64{1, 0, 0}
	}
	v := (d11*d20 - d01*d21) / denom
	w := (d00*d21 - d01*d20) / denom
	u := 1 - v - w
	return [3]float64{u, v, w}
}

// RotationFromViewDir builds a rotation matrix that makes the cube show the
// color corresponding to view direction v, given the camera's world-space
// direction from cube to camera (cameraDir).
//
// The returned Mat4 is the cube's model rotation: it orients the cube so that
// the camera sees the face mixture determined by v.
func RotationFromViewDir(v, cameraDir Vec3) Mat4 {
	v = v.Normalize()
	d := cameraDir.Normalize()

	// We need R such that R^T * d = v, i.e. the camera direction in the
	// cube's local frame equals v. Equivalently R * v = d.
	//
	// Build orthonormal basis for source (around v) and target (around d).
	srcZ := v
	srcX := orthogonalTo(srcZ)
	srcY := srcZ.Cross(srcX)

	dstZ := d
	dstX := orthogonalTo(dstZ)
	dstY := dstZ.Cross(dstX)

	// R maps srcX→dstX, srcY→dstY, srcZ→dstZ.
	// R = [dstX|dstY|dstZ] * [srcX|srcY|srcZ]^T
	//
	// In column-major Mat4 (ignoring translation):
	var m Mat4
	// Column 0: R * (1,0,0) = dstX.x*srcX + dstX.y*srcY + dstX.z*srcZ ... no.
	// R = Dst * Src^T where Dst and Src have columns dstX,dstY,dstZ etc.
	// R[i][j] = sum_k Dst[i][k] * Src[j][k]

	src := [3]Vec3{srcX, srcY, srcZ}
	dst := [3]Vec3{dstX, dstY, dstZ}

	for col := range 3 {
		for row := range 3 {
			var sum float64
			for k := range 3 {
				sum += component(dst[k], row) * component(src[k], col)
			}
			m[col*4+row] = sum
		}
	}
	m[15] = 1
	return m
}

func component(v Vec3, i int) float64 {
	switch i {
	case 0:
		return v.X
	case 1:
		return v.Y
	default:
		return v.Z
	}
}

func orthogonalTo(v Vec3) Vec3 {
	if math.Abs(v.X) < 0.9 {
		return v.Cross(Vec3{1, 0, 0}).Normalize()
	}
	return v.Cross(Vec3{0, 1, 0}).Normalize()
}

// NormalizeToGamut contracts an RGB color (each channel 0–1) into the
// cube's achievable gamut by mapping each channel from [0,1] to [1/3, 2/3].
// This guarantees the sum r+g+b ∈ [1, 2], placing the color in the gamut
// interior where cubes show a mix of faces rather than a single extreme.
//
// For best results, apply per-channel histogram stretching (auto-contrast)
// before calling this, so that relative hue differences are maximized.
func NormalizeToGamut(r, g, b float64) (float64, float64, float64) {
	const lo, hi = 1.0 / 3, 2.0 / 3
	span := hi - lo
	return lo + r*span, lo + g*span, lo + b*span
}

// CubeRotationForColor returns a rotation matrix that makes a cube display
// the closest achievable approximation to the given RGB color (0–255),
// assuming the camera looks from cameraDir toward the cube.
func CubeRotationForColor(c Color, cameraDir Vec3) Mat4 {
	v := ViewDirForColor(float64(c.R)/255, float64(c.G)/255, float64(c.B)/255)
	return RotationFromViewDir(v, cameraDir)
}
