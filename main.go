package main

import (
	"log"
	"math"
	"os"
)

func hsvToRGB(h, s, v float64) (r, g, b float64) {
	h = math.Mod(h, 360)
	if h < 0 {
		h += 360
	}
	c := v * s
	x := c * (1 - math.Abs(math.Mod(h/60, 2)-1))
	m := v - c
	switch {
	case h < 60:
		r, g, b = c, x, 0
	case h < 120:
		r, g, b = x, c, 0
	case h < 180:
		r, g, b = 0, c, x
	case h < 240:
		r, g, b = 0, x, c
	case h < 300:
		r, g, b = x, 0, c
	default:
		r, g, b = c, 0, x
	}
	return r + m, g + m, b + m
}

func main() {
	const (
		cols    = 32
		rows    = 32
		spacing = 1.5
		width   = 1024
		height  = 1024
	)

	// Camera direction (camera looks along -Z, so cubes face +Z toward camera).
	cameraDir := Vec3{0, 0, 1}

	// Center of the grid.
	centerX := float64(cols-1) / 2
	centerY := float64(rows-1) / 2
	maxR := math.Min(centerX, centerY)

	var allFaces Mesh
	for row := range rows {
		for col := range cols {
			dx := float64(col) - centerX
			dy := float64(row) - centerY
			dist := math.Sqrt(dx*dx + dy*dy)

			// Skip cells outside the circle.
			if dist > maxR+0.5 {
				continue
			}

			// HSV: hue from angle, saturation from radius, value=1.
			hue := math.Atan2(dy, dx) * 180 / math.Pi
			sat := math.Min(dist/maxR, 1)
			r, g, b := hsvToRGB(hue, sat, 1)

			c := Color{
				R: uint8(math.Round(r * 255)),
				G: uint8(math.Round(g * 255)),
				B: uint8(math.Round(b * 255)),
			}

			rotation := CubeRotationForColor(c, cameraDir)
			x := float64(col) * spacing
			y := float64(row) * spacing
			model := Translation(Vec3{x, y, 0}).MulMat(rotation)
			allFaces = append(allFaces, NewCube().Transform(model)...)
		}
	}

	// Camera centered on the grid.
	cx := float64(cols-1) * spacing / 2
	cy := float64(rows-1) * spacing / 2
	halfExtent := float64(cols) * spacing / 2
	cam := Camera{
		Position: Vec3{cx, cy, 50},
		Target:   Vec3{cx, cy, 0},
		Up:       Vec3{0, 1, 0},
		Left:     -halfExtent,
		Right:    halfExtent,
		Bottom:   -halfExtent,
		Top:      halfExtent,
		Near:     0.1,
		Far:      100,
	}

	// Project to screen.
	vp := cam.ViewProjection()
	screenFaces := ProjectToScreen(allFaces, vp, width, height)

	// Render to SVG.
	f, err := os.Create("output.svg")
	if err != nil {
		log.Fatal(err)
	}
	defer f.Close()

	stroke := StrokeStyle{Color: Color{0, 0, 0}, Width: 0.3}
	RenderSVG(f, screenFaces, width, height, stroke)
	log.Println("wrote output.svg")
}
