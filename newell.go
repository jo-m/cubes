package cubes

import (
	"math"
	"sort"
)

// planeEps is the tolerance for plane-side classification in Newell's tests.
// Lenient: vertices near the plane are accepted by both "behind" and "in front"
// tests, avoiding unnecessary polygon splits.
const planeEps = 1e-4

// newellSort performs Newell's algorithm for correct depth sorting of
// overlapping polygons. Input faces should be in screen space (X/Y = screen
// coordinates, Z = depth where larger Z = farther from viewer).
// Returns faces in back-to-front order for painter's algorithm rendering.
func newellSort(faces []Face) []Face {
	if len(faces) <= 1 {
		return faces
	}

	// Initial sort by max Z descending (farthest first).
	sort.Slice(faces, func(i, j int) bool {
		return faces[i].Poly.MaxZ() > faces[j].Poly.MaxZ()
	})

	var result []Face
	// Safety limit: cap total polygon count to prevent split explosion.
	maxTotal := len(faces) * 100

	for len(faces) > 0 && len(result)+len(faces) < maxTotal {
		// Take the farthest face — candidate to render next (behind everything).
		p := faces[0]
		faces = faces[1:]

		conflict := -1
		for i := 0; i < len(faces); i++ {
			q := faces[i]

			// Test 1: Z extents don't overlap — p is entirely behind q.
			if p.Poly.MinZ() >= q.Poly.MaxZ() {
				break // remaining faces have even smaller maxZ
			}

			// Test 2: actual polygon overlap in screen XY (SAT).
			if !polygonsOverlapXY(p.Poly, q.Poly) {
				continue
			}

			// Test 3: all of p is behind q's plane.
			qn, qd := q.Poly.PlaneNormalAndD()
			if allBehindPlane(p.Poly, qn, qd) {
				continue
			}

			// Test 4: all of q is in front of p's plane.
			pn, pd := p.Poly.PlaneNormalAndD()
			if allInFrontOfPlane(q.Poly, pn, pd) {
				continue
			}

			conflict = i
			break
		}

		if conflict == -1 {
			// No conflicts — p can safely be rendered behind everything remaining.
			result = append(result, p)
		} else {
			// Split p by the conflicting face's plane.
			q := faces[conflict]
			qn, qd := q.Poly.PlaneNormalAndD()
			behind, inFront := p.Poly.SplitByPlane(qn, qd)

			if behind != nil && inFront != nil {
				insertByMaxZ(&faces, Face{Poly: behind, Color: p.Color})
				insertByMaxZ(&faces, Face{Poly: inFront, Color: p.Color})
			} else {
				// Degenerate split (coplanar or nearly so); render as-is.
				result = append(result, p)
			}
		}
	}

	// Append any remaining faces if safety limit was reached.
	result = append(result, faces...)
	return result
}

// allBehindPlane returns true if every vertex of p is on the far side
// (away from viewer) of the plane n·v = d. Vertices within planeEps of
// the plane are treated as behind (lenient — avoids unnecessary splits).
func allBehindPlane(p Poly, n Vec3, d float64) bool {
	for _, v := range p {
		if n.Dot(v)-d > planeEps {
			return false // clearly in front
		}
	}
	return true
}

// allInFrontOfPlane returns true if every vertex of p is on the near side
// (towards viewer) of the plane n·v = d. Vertices within planeEps of
// the plane are treated as in front (lenient — avoids unnecessary splits).
func allInFrontOfPlane(p Poly, n Vec3, d float64) bool {
	for _, v := range p {
		if n.Dot(v)-d < -planeEps {
			return false // clearly behind
		}
	}
	return true
}

// insertByMaxZ inserts f into faces maintaining descending maxZ sort order.
func insertByMaxZ(faces *[]Face, f Face) {
	maxZ := f.Poly.MaxZ()
	i := sort.Search(len(*faces), func(i int) bool {
		return (*faces)[i].Poly.MaxZ() < maxZ
	})
	*faces = append(*faces, Face{})
	copy((*faces)[i+1:], (*faces)[i:])
	(*faces)[i] = f
}

// polygonsOverlapXY tests whether two convex polygons overlap in screen X/Y
// using the Separating Axis Theorem.
func polygonsOverlapXY(a, b Poly) bool {
	if hasSeparatingAxis(a, b) {
		return false
	}
	if hasSeparatingAxis(b, a) {
		return false
	}
	return true
}

// hasSeparatingAxis checks whether any edge normal of 'source' is a
// separating axis between source and other (2D, ignoring Z).
func hasSeparatingAxis(source, other Poly) bool {
	for i := range len(source) {
		j := (i + 1) % len(source)
		// 2D outward normal of this edge.
		nx := source[j].Y - source[i].Y
		ny := -(source[j].X - source[i].X)

		aMin, aMax := projectAxis(source, nx, ny)
		bMin, bMax := projectAxis(other, nx, ny)

		if aMax < bMin || bMax < aMin {
			return true
		}
	}
	return false
}

// projectAxis projects all vertices of p onto the 2D axis (nx, ny)
// and returns the min and max scalar projections.
func projectAxis(p Poly, nx, ny float64) (float64, float64) {
	min := math.Inf(1)
	max := math.Inf(-1)
	for _, v := range p {
		d := v.X*nx + v.Y*ny
		if d < min {
			min = d
		}
		if d > max {
			max = d
		}
	}
	return min, max
}
