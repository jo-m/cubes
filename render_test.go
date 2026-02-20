package cubes

import (
	"bytes"
	"math"
	"strings"
	"testing"
)

func TestProjectToScreenCenter(t *testing.T) {
	// A point at NDC origin should map to center of screen.
	faces := []Face{
		{Poly: Poly{{0, 0, 0}}, Color: Color{255, 0, 0}},
	}
	vp := Identity() // NDC = world
	out := ProjectToScreen(faces, vp, 800, 600)
	got := out[0].Poly[0]
	if math.Abs(got.X-400) > eps || math.Abs(got.Y-300) > eps {
		t.Errorf("got (%f,%f), want (400,300)", got.X, got.Y)
	}
}

func TestProjectToScreenCorners(t *testing.T) {
	vp := Identity()
	faces := []Face{
		{Poly: Poly{{-1, 1, 0}}, Color: Color{}}, // NDC top-left -> screen (0,0)
		{Poly: Poly{{1, -1, 0}}, Color: Color{}}, // NDC bottom-right -> screen (800,600)
	}
	out := ProjectToScreen(faces, vp, 800, 600)
	tl := out[0].Poly[0]
	br := out[1].Poly[0]
	if math.Abs(tl.X) > eps || math.Abs(tl.Y) > eps {
		t.Errorf("top-left: got (%f,%f), want (0,0)", tl.X, tl.Y)
	}
	if math.Abs(br.X-800) > eps || math.Abs(br.Y-600) > eps {
		t.Errorf("bottom-right: got (%f,%f), want (800,600)", br.X, br.Y)
	}
}

func TestRenderSVGOutput(t *testing.T) {
	// A front-facing quad in screen space (CW winding in screen = normal Z < 0).
	faces := []Face{
		{
			Poly: Poly{
				{10, 10, 0},
				{10, 90, 0},
				{90, 90, 0},
				{90, 10, 0},
			},
			Color: Color{255, 0, 0},
		},
	}
	var buf bytes.Buffer
	RenderSVG(&buf, faces, 100, 100, StrokeStyle{Color: Color{0, 0, 0}, Width: 1.0})
	svg := buf.String()
	if !strings.Contains(svg, "<svg") {
		t.Error("missing <svg> element")
	}
	if !strings.Contains(svg, "<polygon") {
		t.Error("missing <polygon> element")
	}
	if !strings.Contains(svg, "#ff0000") {
		t.Error("missing red fill color")
	}
}

func TestRenderSVGBackFaceCull(t *testing.T) {
	// A back-facing quad (CCW winding in screen = normal Z > 0).
	faces := []Face{
		{
			Poly: Poly{
				{10, 10, 0},
				{90, 10, 0},
				{90, 90, 0},
				{10, 90, 0},
			},
			Color: Color{0, 255, 0},
		},
	}
	var buf bytes.Buffer
	RenderSVG(&buf, faces, 100, 100, StrokeStyle{Color: Color{0, 0, 0}, Width: 1.0})
	if strings.Contains(buf.String(), "<polygon") {
		t.Error("back-facing polygon should be culled")
	}
}
