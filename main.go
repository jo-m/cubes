package main

import (
	"log"
	"math"
	"math/rand/v2"
	"os"
)

func main() {
	const (
		cols    = 10
		rows    = 10
		spacing = 1.5
		width   = 1024
		height  = 1024
	)

	// Build 10x10 grid of randomly rotated cubes.
	rng := rand.New(rand.NewPCG(42, 0))
	var allFaces Mesh
	for row := range rows {
		for col := range cols {
			cube := NewCube()

			// Full random rotation on each axis.
			rx := rng.Float64() * 2 * math.Pi
			ry := rng.Float64() * 2 * math.Pi
			rz := rng.Float64() * 2 * math.Pi
			rotation := RotationZ(rz).MulMat(RotationY(ry)).MulMat(RotationX(rx))

			// Place on grid.
			x := float64(col) * spacing
			y := float64(row) * spacing
			model := Translation(Vec3{x, y, 0}).MulMat(rotation)
			allFaces = append(allFaces, cube.Transform(model)...)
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

	stroke := StrokeStyle{Color: Color{0, 0, 0}, Width: 0.5}
	RenderSVG(f, screenFaces, width, height, stroke)
	log.Println("wrote output.svg")
}
