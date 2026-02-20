package main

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
