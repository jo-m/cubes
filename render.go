package cubes

import (
	"fmt"
	"io"
	"sort"
	"strings"
)

// ProjectToScreen transforms faces from NDC [-1,1] to screen coordinates,
// flipping Y and scaling to the viewport.
func ProjectToScreen(faces []Face, vpMatrix Mat4, width, height int) []Face {
	w, h := float64(width), float64(height)
	out := make([]Face, len(faces))
	for i, f := range faces {
		poly := make(Poly, len(f.Poly))
		for j, v := range f.Poly {
			ndc := vpMatrix.MulVec3(v)
			// NDC [-1,1] -> screen [0, width/height], Y flipped.
			poly[j] = Vec3{
				X: (ndc.X + 1) * 0.5 * w,
				Y: (1 - ndc.Y) * 0.5 * h,
				Z: ndc.Z,
			}
		}
		out[i] = Face{Poly: poly, Color: f.Color}
	}
	return out
}

type StrokeStyle struct {
	Color Color
	Width float64
}

// RenderSVG writes an SVG document with the given faces.
// It performs back-face culling (skipping faces with screen-space normal Z <= 0)
// and depth sorts remaining faces using the painter's algorithm.
// StrokeStyle controls the outline drawn around each polygon.
func RenderSVG(w io.Writer, faces []Face, width, height int, stroke StrokeStyle) {
	// Back-face cull: in screen space, after Y flip, front-facing polygons
	// have normals with Z < 0 (into the screen), but we defined our winding
	// so that after the Y flip the visible faces have cross product Z > 0.
	// Actually: in screen coords (X right, Y down), a CCW polygon in 3D that
	// was facing the camera will appear CW on screen. The cross product of
	// screen edges gives Z < 0 for CW winding. So we keep faces where
	// screen normal Z < 0.
	var visible []Face
	for _, f := range faces {
		n := f.Poly.Normal()
		if n.Z < 0 {
			visible = append(visible, f)
		}
	}

	// Painter's algorithm: sort by average Z descending (far to near).
	// In NDC/screen Z, larger Z = farther.
	sort.Slice(visible, func(i, j int) bool {
		return visible[i].Poly.CenterZ() > visible[j].Poly.CenterZ()
	})
	// // Newell's algorithm: correct depth sort handling overlapping polygons.
	// visible = newellSort(visible)

	fmt.Fprintf(w, `<svg xmlns="http://www.w3.org/2000/svg" width="%d" height="%d">`+"\n", width, height)
	for _, f := range visible {
		var points []string
		for _, v := range f.Poly {
			points = append(points, fmt.Sprintf("%.2f,%.2f", v.X, v.Y))
		}
		fmt.Fprintf(w, `  <polygon points="%s" fill="%s" stroke="%s" stroke-width="%.1f"/>`+"\n",
			strings.Join(points, " "), f.Color.Hex(), stroke.Color.Hex(), stroke.Width)
	}
	fmt.Fprintln(w, `</svg>`)
}
