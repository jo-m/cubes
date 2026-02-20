package main

import (
	"flag"
	"log"
	"math"
	"math/rand/v2"
	"os"

	"jo-m.ch/go/cubes"
)

// source is a color source at a position in the grid.
type source struct {
	x, y    float64
	r, g, b float64
}

func main() {
	outPath := flag.String("o", "output.svg", "output SVG path")
	cols := flag.Int("cols", 32, "grid columns")
	rows := flag.Int("rows", 32, "grid rows")
	nSources := flag.Int("sources", 6, "number of random color sources")
	svgSize := flag.Int("size", 1024, "SVG width/height in pixels")
	seed := flag.Uint64("seed", 0, "random seed (0 = random)")
	flag.Parse()

	var rng *rand.Rand
	if *seed != 0 {
		rng = rand.New(rand.NewPCG(*seed, 0))
	} else {
		rng = rand.New(rand.NewPCG(rand.Uint64(), rand.Uint64()))
	}

	// Generate random color sources.
	sources := make([]source, *nSources)
	for i := range sources {
		sources[i] = source{
			x: rng.Float64() * float64(*cols-1),
			y: rng.Float64() * float64(*rows-1),
			r: rng.Float64(),
			g: rng.Float64(),
			b: rng.Float64(),
		}
	}
	log.Printf("generated %d color sources on %dx%d grid", *nSources, *cols, *rows)

	const spacing = 1.5
	cameraDir := cubes.Vec3{X: 0, Y: 0, Z: 1}

	var allFaces cubes.Mesh
	for row := range *rows {
		for col := range *cols {
			// Inverse-distance weighted interpolation of sources.
			r, g, b := interpolate(float64(col), float64(row), sources)

			// Normalize into cube gamut and build rotation.
			nr, ng, nb := cubes.NormalizeToGamut(r, g, b)
			v := cubes.ViewDirForColor(nr, ng, nb)
			rotation := cubes.RotationFromViewDir(v, cameraDir)

			x := float64(col) * spacing
			y := float64(*rows-1-row) * spacing
			model := cubes.Translation(cubes.Vec3{X: x, Y: y, Z: 0}).MulMat(rotation)
			allFaces = append(allFaces, cubes.NewCube().Transform(model)...)
		}
	}

	// Camera centered on the grid.
	cx := float64(*cols-1) * spacing / 2
	cy := float64(*rows-1) * spacing / 2
	halfW := float64(*cols) * spacing / 2
	halfH := float64(*rows) * spacing / 2
	half := math.Max(halfW, halfH)

	width, height := *svgSize, *svgSize
	cam := cubes.Camera{
		Position: cubes.Vec3{X: cx, Y: cy, Z: 50},
		Target:   cubes.Vec3{X: cx, Y: cy, Z: 0},
		Up:       cubes.Vec3{X: 0, Y: 1, Z: 0},
		Left:     -half,
		Right:    half,
		Bottom:   -half,
		Top:      half,
		Near:     0.1,
		Far:      100,
	}

	vp := cam.ViewProjection()
	screenFaces := cubes.ProjectToScreen(allFaces, vp, width, height)

	out, err := os.Create(*outPath)
	if err != nil {
		log.Fatal(err)
	}
	defer out.Close()

	stroke := cubes.StrokeStyle{Color: cubes.Color{R: 0, G: 0, B: 0}, Width: 0.3}
	cubes.RenderSVG(out, screenFaces, width, height, stroke)
	log.Printf("wrote %s (%dx%d grid, %d sources)", *outPath, *cols, *rows, *nSources)
}

// interpolate computes the color at (px, py) using inverse-distance weighting
// from all sources. Uses squared inverse distance for smoother falloff.
func interpolate(px, py float64, sources []source) (r, g, b float64) {
	var wTotal float64
	for _, s := range sources {
		dx := px - s.x
		dy := py - s.y
		dist2 := dx*dx + dy*dy
		if dist2 < 1e-6 {
			return s.r, s.g, s.b
		}
		w := 1.0 / dist2
		r += w * s.r
		g += w * s.g
		b += w * s.b
		wTotal += w
	}
	return r / wTotal, g / wTotal, b / wTotal
}
