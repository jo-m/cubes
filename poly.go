package cubes

import "math"

// Poly is a coplanar polygon defined by its vertices.
type Poly []Vec3

// Normal returns the face normal using the cross product of the first two edges.
func (p Poly) Normal() Vec3 {
	if len(p) < 3 {
		return Vec3{}
	}
	e1 := p[1].Sub(p[0])
	e2 := p[2].Sub(p[0])
	return e1.Cross(e2).Normalize()
}

// CenterZ returns the average Z coordinate of all vertices.
func (p Poly) CenterZ() float64 {
	if len(p) == 0 {
		return 0
	}
	var sum float64
	for _, v := range p {
		sum += v.Z
	}
	return sum / float64(len(p))
}

// MinZ returns the smallest Z coordinate of any vertex.
func (p Poly) MinZ() float64 {
	z := math.Inf(1)
	for _, v := range p {
		if v.Z < z {
			z = v.Z
		}
	}
	return z
}

// MaxZ returns the largest Z coordinate of any vertex.
func (p Poly) MaxZ() float64 {
	z := math.Inf(-1)
	for _, v := range p {
		if v.Z > z {
			z = v.Z
		}
	}
	return z
}

// BoundsXY returns the axis-aligned bounding box in screen X/Y.
func (p Poly) BoundsXY() (minX, maxX, minY, maxY float64) {
	minX, minY = math.Inf(1), math.Inf(1)
	maxX, maxY = math.Inf(-1), math.Inf(-1)
	for _, v := range p {
		if v.X < minX {
			minX = v.X
		}
		if v.X > maxX {
			maxX = v.X
		}
		if v.Y < minY {
			minY = v.Y
		}
		if v.Y > maxY {
			maxY = v.Y
		}
	}
	return
}

// PlaneNormalAndD returns the plane equation coefficients: n.Dot(v) = d
// for all points v on the polygon's plane.
func (p Poly) PlaneNormalAndD() (Vec3, float64) {
	n := p.Normal()
	return n, n.Dot(p[0])
}

// SplitByPlane splits the polygon by the plane n.Dot(v) = d.
// Returns (behind, inFront) where behind has n.Dot(v) < d
// and inFront has n.Dot(v) > d. Vertices on the plane go to both.
func (p Poly) SplitByPlane(n Vec3, d float64) (behind, inFront Poly) {
	const eps = 1e-8
	if len(p) < 3 {
		return nil, nil
	}

	for i := range len(p) {
		j := (i + 1) % len(p)
		di := n.Dot(p[i]) - d
		dj := n.Dot(p[j]) - d

		if di < -eps {
			behind = append(behind, p[i])
		} else if di > eps {
			inFront = append(inFront, p[i])
		} else {
			// On the plane — add to both sides.
			behind = append(behind, p[i])
			inFront = append(inFront, p[i])
		}

		// If the edge crosses the plane, compute the intersection.
		if (di < -eps && dj > eps) || (di > eps && dj < -eps) {
			t := di / (di - dj)
			ix := Vec3{
				X: p[i].X + t*(p[j].X-p[i].X),
				Y: p[i].Y + t*(p[j].Y-p[i].Y),
				Z: p[i].Z + t*(p[j].Z-p[i].Z),
			}
			behind = append(behind, ix)
			inFront = append(inFront, ix)
		}
	}

	if len(behind) < 3 {
		behind = nil
	}
	if len(inFront) < 3 {
		inFront = nil
	}
	return
}
