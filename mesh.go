package cubes

import "fmt"

// Color represents an RGB color.
type Color struct {
	R, G, B uint8
}

func (c Color) Hex() string {
	return fmt.Sprintf("#%02x%02x%02x", c.R, c.G, c.B)
}

// Face is a colored polygon.
type Face struct {
	Poly  Poly
	Color Color
}

// Mesh is a collection of faces.
type Mesh []Face

// NewCube creates a unit cube centered at the origin with RGBCMY face colors.
// Vertices use CCW winding order when viewed from outside (outward normals).
func NewCube() Mesh {
	// Half-extent.
	const h = 0.5
	return Mesh{
		// +X face (Red) — normal (1,0,0)
		{
			Poly: Poly{
				{h, -h, -h},
				{h, h, -h},
				{h, h, h},
				{h, -h, h},
			},
			Color: Color{255, 0, 0},
		},
		// -X face (Cyan) — normal (-1,0,0)
		{
			Poly: Poly{
				{-h, -h, h},
				{-h, h, h},
				{-h, h, -h},
				{-h, -h, -h},
			},
			Color: Color{0, 255, 255},
		},
		// +Y face (Green) — normal (0,1,0)
		{
			Poly: Poly{
				{-h, h, h},
				{h, h, h},
				{h, h, -h},
				{-h, h, -h},
			},
			Color: Color{0, 255, 0},
		},
		// -Y face (Magenta) — normal (0,-1,0)
		{
			Poly: Poly{
				{-h, -h, -h},
				{h, -h, -h},
				{h, -h, h},
				{-h, -h, h},
			},
			Color: Color{255, 0, 255},
		},
		// +Z face (Blue) — normal (0,0,1)
		{
			Poly: Poly{
				{-h, -h, h},
				{h, -h, h},
				{h, h, h},
				{-h, h, h},
			},
			Color: Color{0, 0, 255},
		},
		// -Z face (Yellow) — normal (0,0,-1)
		{
			Poly: Poly{
				{h, -h, -h},
				{-h, -h, -h},
				{-h, h, -h},
				{h, h, -h},
			},
			Color: Color{255, 255, 0},
		},
	}
}

// Transform applies a matrix to all vertices in the mesh, returning a new mesh.
func (m Mesh) Transform(mat Mat4) Mesh {
	out := make(Mesh, len(m))
	for i, f := range m {
		poly := make(Poly, len(f.Poly))
		for j, v := range f.Poly {
			poly[j] = mat.MulVec3(v)
		}
		out[i] = Face{Poly: poly, Color: f.Color}
	}
	return out
}
