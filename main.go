package main

import (
	"log"
	"math"
	"math/rand/v2"
	"os"
)

func main() {
	// Create unit cube with RGBCMY face colors.
	cube := NewCube()

	// Apply small random rotation (±15° on each axis) around cube center.
	maxAngle := 15.0 * math.Pi / 180.0
	rx := (rand.Float64()*2 - 1) * maxAngle
	ry := (rand.Float64()*2 - 1) * maxAngle
	rz := (rand.Float64()*2 - 1) * maxAngle

	rotation := RotationZ(rz).MulMat(RotationY(ry)).MulMat(RotationX(rx))

	// Translate to world position (1,1,1).
	model := Translation(Vec3{1, 1, 1}).MulMat(rotation)
	cube = cube.Transform(model)

	// Set up camera.
	cam := Camera{
		Position: Vec3{1, 1, 11},
		Target:   Vec3{1, 1, 1},
		Up:       Vec3{0, 1, 0},
		Left:     -1,
		Right:    1,
		Bottom:   -1,
		Top:      1,
		Near:     0.1,
		Far:      100,
	}

	// Project to screen.
	const width, height = 512, 512
	vp := cam.ViewProjection()
	screenFaces := ProjectToScreen(cube, vp, width, height)

	// Render to SVG.
	f, err := os.Create("output.svg")
	if err != nil {
		log.Fatal(err)
	}
	defer f.Close()

	RenderSVG(f, screenFaces, width, height)
	log.Println("wrote output.svg")
}
