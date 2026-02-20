package main

import (
	"flag"
	"fmt"
	"image"
	"image/color"
	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"
	"log"
	"math"
	"os"

	"jo-m.ch/go/cubes"
)

// bicubicWeight returns the Catmull-Rom (a=-0.5) cubic kernel weight for distance t.
func bicubicWeight(t float64) float64 {
	t = math.Abs(t)
	if t <= 1 {
		return (1.5*t-2.5)*t*t + 1
	}
	if t < 2 {
		return ((-0.5*t+2.5)*t-4)*t + 2
	}
	return 0
}

// resizeBicubic downscales img so the longer side is at most maxPx.
// Uses bicubic (Catmull-Rom) interpolation.
func resizeBicubic(img image.Image, maxPx int) image.Image {
	b := img.Bounds()
	srcW, srcH := b.Dx(), b.Dy()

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
		// Map destination pixel center to source coordinates.
		sy := (float64(y)+0.5)/scale - 0.5
		for x := range dstW {
			sx := (float64(x)+0.5)/scale - 0.5

			var rr, gg, bb, aa, ww float64
			iy0 := int(math.Floor(sy)) - 1
			ix0 := int(math.Floor(sx)) - 1
			for ky := range 4 {
				iy := iy0 + ky
				wy := bicubicWeight(sy - float64(iy))
				// Clamp to source bounds.
				iy = clampInt(iy, 0, srcH-1)
				for kx := range 4 {
					ix := ix0 + kx
					wx := bicubicWeight(sx - float64(ix))
					ix = clampInt(ix, 0, srcW-1)

					w := wx * wy
					r, g, b, a := img.At(b.Min.X+ix, b.Min.Y+iy).RGBA()
					rr += float64(r) * w
					gg += float64(g) * w
					bb += float64(b) * w
					aa += float64(a) * w
					ww += w
				}
			}
			if ww > 0 {
				rr /= ww
				gg /= ww
				bb /= ww
				aa /= ww
			}
			dst.SetRGBA(x, y, color.RGBA{
				R: uint8(clampF(rr/256, 0, 255)),
				G: uint8(clampF(gg/256, 0, 255)),
				B: uint8(clampF(bb/256, 0, 255)),
				A: uint8(clampF(aa/256, 0, 255)),
			})
		}
	}
	return dst
}

func clampInt(v, lo, hi int) int {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

func clampF(v, lo, hi float64) float64 {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

// stretch maps v from [lo, hi] to [0, 1].
func stretch(v, lo, hi float64) float64 {
	if hi <= lo {
		return 0.5
	}
	return (v - lo) / (hi - lo)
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
	img = resizeBicubic(img, *maxPx)
	b := img.Bounds()
	cols, rows := b.Dx(), b.Dy()
	log.Printf("image scaled to %dx%d", cols, rows)

	const spacing = 1.5

	// Camera direction (camera looks along -Z, cubes face +Z toward camera).
	cameraDir := cubes.Vec3{X: 0, Y: 0, Z: 1}

	// Pass 1: extract pixel colors and compute per-channel min/max for auto-contrast.
	n := cols * rows
	pixR := make([]float64, n)
	pixG := make([]float64, n)
	pixB := make([]float64, n)
	rMin, gMin, bMin := 1.0, 1.0, 1.0
	rMax, gMax, bMax := 0.0, 0.0, 0.0
	for row := range rows {
		for col := range cols {
			r, g, bb, _ := img.At(b.Min.X+col, b.Min.Y+row).RGBA()
			i := row*cols + col
			pixR[i] = float64(r) / 65535
			pixG[i] = float64(g) / 65535
			pixB[i] = float64(bb) / 65535
			rMin = min(rMin, pixR[i])
			gMin = min(gMin, pixG[i])
			bMin = min(bMin, pixB[i])
			rMax = max(rMax, pixR[i])
			gMax = max(gMax, pixG[i])
			bMax = max(bMax, pixB[i])
		}
	}

	// Pass 2: build cubes with auto-contrast + gamut normalization.
	var allFaces cubes.Mesh
	for row := range rows {
		for col := range cols {
			i := row*cols + col
			// Stretch each channel to [0,1] (auto-contrast).
			fr := stretch(pixR[i], rMin, rMax)
			fg := stretch(pixG[i], gMin, gMax)
			fb := stretch(pixB[i], bMin, bMax)

			// Equalize brightness: scale so channel sum = 1.5 (gamut center).
			// This removes the dark/bright bias and lets hue drive orientation.
			s := fr + fg + fb
			if s > 1e-6 {
				factor := 1.5 / s
				fr = min(fr*factor, 1)
				fg = min(fg*factor, 1)
				fb = min(fb*factor, 1)
			} else {
				fr, fg, fb = 0.5, 0.5, 0.5
			}

			// Contract into the cube's achievable gamut [1/3, 2/3].
			nr, ng, nb := cubes.NormalizeToGamut(fr, fg, fb)
			v := cubes.ViewDirForColor(nr, ng, nb)
			rotation := cubes.RotationFromViewDir(v, cameraDir)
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
