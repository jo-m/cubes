# Cubes

Visual art project: render 3d shapes to SVG using orthographic (parallel) projection.

## Build & Test

```sh
go test ./...                       # run all tests
go run ./cmd/cubes                  # produce output.svg (HSV color wheel)
go run ./cmd/imgcubes photo.jpg     # produce output.svg from image
```

## Code Conventions

- Write testable code, add tests where it makes sense
- Split code into files to a reasonable extend.
- Always run `gofmt -w` on all edited `.go` files after making changes.

## Coordinate Conventions

- **3D (RHS):** x right, y up, z towards viewer
- **Screen:** origin top-left, x right, y down
- **Mat4:** column-major `[16]float64` (OpenGL convention, `m[col*4+row]`)
- **View space:** camera looks along -Z (OpenGL standard)
- **Face winding:** CCW when viewed from outside → outward normal via `e1 × e2`

## Rendering Pipeline

1. Local → World (rotate around center, then translate)
2. World → View (LookAt matrix)
3. View → Clip (orthographic projection)
4. Clip → Screen (viewport transform, Y flip)
5. Back-face cull (screen-space normal Z < 0 = visible)
6. Depth sort (painter's algorithm, far-to-near by average Z)
7. SVG output (`<polygon>` elements)

## Project Structure

The root package (`package cubes`) is a library. Executables live under `cmd/`.

| File | Purpose |
|------|---------|
| `vec3.go` | `Vec3` — 3D vector math |
| `mat4.go` | `Mat4` — 4x4 transforms (rotation, translation, scale, LookAt, Ortho) |
| `poly.go` | `Poly` — coplanar polygon (normal, center Z) |
| `mesh.go` | `Color`, `Face`, `Mesh`, `NewCube()` with RGBCMY face colors |
| `camera.go` | `Camera` — position, target, orthographic bounds |
| `render.go` | `ProjectToScreen`, `RenderSVG` — projection and SVG output |
| `color.go` | `CubeRotationForColor`, `ViewDirForColor` — color-to-rotation mapping |
| `newell.go` | Newell's depth sort algorithm |
| `cmd/cubes/main.go` | HSV color wheel demo |
| `cmd/imgcubes/main.go` | Image-to-cubes renderer |

## Cube Face Colors

| Face | Normal | Color |
|------|--------|-------|
| +X | right | Red (255,0,0) |
| -X | left | Cyan (0,255,255) |
| +Y | up | Green (0,255,0) |
| -Y | down | Magenta (255,0,255) |
| +Z | front | Blue (0,0,255) |
| -Z | back | Yellow (255,255,0) |
