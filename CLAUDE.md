# Cubes

## Run

```sh
python3 -m http.server 8000
# open http://localhost:8000
```

## Lint & Format

After every code change, run:

```sh
npm run check
```

This runs ESLint and Prettier. To auto-fix issues:

```sh
npm run lint:fix   # fix lint issues
npm run format     # fix formatting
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
| `index.html` | Dropdown selector + iframe loader for all apps |
| `apps/experiment.html` | Interactive RGB/HSV color picker with cube grid showing gamut mapping |
| `apps/hsv-wheel.html` | Static HSV color wheel — 32×32 cubes in circular layout |
| `apps/hsv-wheel-rotating.html` | Animated HSV wheel with continuously rotating hues |
| `apps/hsv-wheel-breathing.html` | Animated HSV wheel with rotating hues and pulsing brightness |
| `apps/image.html` | Image-to-cubes converter with drag-and-drop, grid sampling, gamut mapping |
| `apps/perlin.html` | Animated Perlin noise colors flowing across a cube grid |
| `apps/sphere.html` | 3D sphere of cubes showing full HSV gamut |
| `lib/cube.js` | Cube geometry: 24 vertices, 6 RGB+CMY face colors, triangle/edge indices |
| `lib/math.js` | Vec3 ops and mat4 transforms (translate, LookAt, Ortho, multiply) |
| `lib/color.js` | Gamut mapping: RGB→view-direction projection, Rodrigues rotation |
| `lib/hsv.js` | HSV→RGB conversion, gamut value interpolation, HSV wheel builder |
| `lib/renderer.js` | WebGL2 instanced renderer, two-pass draw (faces + edges), shader setup |
| `lib/controls.js` | Shared UI: canvas DPR scaling, background picker, screenshot button |
| `lib/app.css` | Base app styling: dark theme, layout, control panel |

## Cube Face Colors

| Face | Normal | Color |
|------|--------|-------|
| +X | right | Red (1,0,0) |
| -X | left | Cyan (0,1,1) |
| +Y | up | Green (0,1,0) |
| -Y | down | Magenta (1,0,1) |
| +Z | front | Blue (0,0,1) |
| -Z | back | Yellow (1,1,0) |

## Color-to-Rotation Mapping (`color.js`)

The cube has 6 fixed face colors: RGBCMY. By rotating the cube, different faces
become visible and their areas blend to approximate a target color. The mapping
from an RGB target to a cube rotation is:

### 1. Gamut surface

The set of achievable colors forms an octahedron in RGB space centered at
(0.5, 0.5, 0.5), with vertices at the 6 face colors. It has 8 triangular faces,
one per octant of view-direction space. Colors on the RGB-face (sum=1) show
primary mixes; colors on the CMY-face (sum=2) show secondary mixes.

### 2. Radial projection (`viewDirForColor`)

Given target RGB, shoot a ray from the gamut center (0.5, 0.5, 0.5) through the
target and intersect with the gamut octahedron (Moller-Trumbore). The barycentric
hit coordinates on the intersected face, combined with that face's octant signs,
give the local-frame view direction.

This is continuous everywhere: brightness only changes the ray's length, not its
direction, so varying HSV value never causes the selected gamut face to flip.
(An earlier closest-point approach caused 180-degree rotation jumps when RGB sum
crossed 1.5 — the equidistant boundary between the RGB and CMY shells.)

### 3. Minimum-arc rotation (`rotationFromViewDir`)

Given the view direction `v` and camera direction `d`, build the rotation R such
that `R * v = d` using Rodrigues' formula:

    R = cos(theta) * I + sin(theta) * K + (1 - cos(theta)) * k * k^T

where `k = normalize(v x d)` and `theta = acos(v . d)`. This is the unique
shortest-arc rotation, continuous everywhere except the anti-parallel point
(`v = -d`, i.e. pure yellow for camera along +Z — a single cube, not a band).

(An earlier orthonormal-basis approach used `orthogonalTo()` with a hard branch
at `|v.x| = 0.9`, causing visible discontinuities near red and cyan.)
