# Cubes

Visual art project: render 3D shapes to WebGL2 using orthographic (parallel) projection.

## Run

```sh
cd web && python3 -m http.server 8000
# open http://localhost:8000
```

## Code Conventions

- Pure ES modules, no frameworks or build tools
- Serve from any static HTTP server

## Coordinate Conventions

- **3D (RHS):** x right, y up, z towards viewer
- **Mat4:** column-major `Float32Array(16)` (WebGL convention, `m[col*4+row]`)
- **View space:** camera looks along -Z (OpenGL standard)
- **Face winding:** CCW when viewed from outside → hardware back-face culling

## Rendering Pipeline

1. Local → World (rotation around center, then translation) — per-instance model matrix
2. World → Clip (VP = ortho projection × LookAt view) — single uniform
3. Hardware back-face cull (`GL_CULL_FACE`, `GL_BACK`, `GL_CCW`)
4. Hardware depth test (`GL_LEQUAL`)
5. Two-pass instanced draw: filled faces (`GL_TRIANGLES`), then black edges (`GL_LINES`)

## Project Structure

| File | Purpose |
|------|---------|
| `index.html` | Canvas (1024×1024), module script entry |
| `main.js` | Entry point: HSV wheel layout, camera, instance data |
| `math.js` | `Vec3` ({x,y,z} objects) + `Mat4` (Float32Array(16), column-major) |
| `color.js` | Gamut mapping, `viewDirForColor`, `cubeRotationForColor` |
| `cube.js` | Cube geometry: 24 vertices (4/face), 36 tri indices, 24 edge indices |
| `renderer.js` | WebGL2 context, shaders, VAOs, instanced 2-pass draw |

## Cube Face Colors

| Face | Normal | Color |
|------|--------|-------|
| +X | right | Red (1,0,0) |
| -X | left | Cyan (0,1,1) |
| +Y | up | Green (0,1,0) |
| -Y | down | Magenta (1,0,1) |
| +Z | front | Blue (0,0,1) |
| -Z | back | Yellow (1,1,0) |
