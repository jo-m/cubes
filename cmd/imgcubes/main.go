package main

import (
	"flag"
	"fmt"
	"image"
	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"
	"log"
	"math"
	"os"

	"jo-m.ch/go/cubes"
)

// resizeNearest downscales img so the longer side is at most maxPx.
// Uses nearest-neighbor sampling.
func resizeNearest(img image.Image, maxPx int) image.Image {
	b := img.Bounds()
	srcW, srcH := b.Dx(), b.Dy()

	// Determine scale factor.
	longer := srcW
	if srcH > longer {
		longer = srcH
	}
	if longer <= maxPx {
		return img
	}
	scale := float64(maxPx) / float64(longer)
	dstW := int(math.Round(float64(srcW) * scale))
	dstH := int(math.Round(float64(srcH) * scale))
	if dstW < 1 {
		dstW = 1
	}
	if dstH < 1 {
		dstH = 1
	}

	dst := image.NewRGBA(image.Rect(0, 0, dstW, dstH))
	for y := range dstH {
		srcY := b.Min.Y + int(float64(y)/scale)
		if srcY >= b.Max.Y {
			srcY = b.Max.Y - 1
		}
		for x := range dstW {
			srcX := b.Min.X + int(float64(x)/scale)
			if srcX >= b.Max.X {
				srcX = b.Max.X - 1
			}
			dst.Set(x, y, img.At(srcX, srcY))
		}
	}
	return dst
}

func main() {
	outPath := flag.String("o", "output.svg", "output SVG path")
	maxPx := flag.Int("max", 32, "max pixels on longer side")
	svgSize := flag.Int("size", 1024, "SVG width/height in pixels")
	flag.Parse()

	if flag.NArg() < 1 {
		fmt.Fprintf(os.Stderr, "usage: imgcubes [flags] <image>\n")
		flag.PrintDefaults()
		os.Exit(1)
	}

	// Decode image.
	f, err := os.Open(flag.Arg(0))
	if err != nil {
		log.Fatal(err)
	}
	img, _, err := image.Decode(f)
	f.Close()
	if err != nil {
		log.Fatal(err)
	}

	// Downscale.
	img = resizeNearest(img, *maxPx)
	b := img.Bounds()
	cols, rows := b.Dx(), b.Dy()
	log.Printf("image scaled to %dx%d", cols, rows)

	const spacing = 1.5

	// Camera direction (camera looks along -Z, cubes face +Z toward camera).
	cameraDir := cubes.Vec3{X: 0, Y: 0, Z: 1}

	var allFaces cubes.Mesh
	for row := range rows {
		for col := range cols {
			r, g, bb, _ := img.At(b.Min.X+col, b.Min.Y+row).RGBA()
			c := cubes.Color{
				R: uint8(r >> 8),
				G: uint8(g >> 8),
				B: uint8(bb >> 8),
			}

			rotation := cubes.CubeRotationForColor(c, cameraDir)
			// Flip Y: image row 0 is top, but world Y+ is up.
			x := float64(col) * spacing
			y := float64(rows-1-row) * spacing
			model := cubes.Translation(cubes.Vec3{X: x, Y: y, Z: 0}).MulMat(rotation)
			allFaces = append(allFaces, cubes.NewCube().Transform(model)...)
		}
	}

	// Camera centered on the grid.
	cx := float64(cols-1) * spacing / 2
	cy := float64(rows-1) * spacing / 2
	halfW := float64(cols) * spacing / 2
	halfH := float64(rows) * spacing / 2
	// Use the larger extent so everything fits.
	half := halfW
	if halfH > half {
		half = halfH
	}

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

	// Project to screen.
	vp := cam.ViewProjection()
	screenFaces := cubes.ProjectToScreen(allFaces, vp, width, height)

	// Render to SVG.
	out, err := os.Create(*outPath)
	if err != nil {
		log.Fatal(err)
	}
	defer out.Close()

	stroke := cubes.StrokeStyle{Color: cubes.Color{R: 0, G: 0, B: 0}, Width: 0.3}
	cubes.RenderSVG(out, screenFaces, width, height, stroke)
	log.Printf("wrote %s (%dx%d cubes)", *outPath, cols, rows)
}
