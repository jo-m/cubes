# Cubes

A WebGL2 visualization that renders a circular HSV color wheel made of rotated 3D cubes. Each cube has six colored faces (RGBCMY) and is rotated so the visible face mixture approximates a target color derived from its position in the wheel.

## Quick Start

```sh
python3 -m http.server 8000
```

Open [http://localhost:8000](http://localhost:8000).

## Visualizations

Use the dropdown to switch between modes:

- **Static** — a single HSV color wheel (hue from angle, saturation from radius)
- **Animated** — the hue rotates continuously, cubes spin in place to shift colors
- **Breathing** — hue rotates and brightness pulses via a sine wave on HSV value

## How It Works

A 32x32 grid of cubes is laid out in a circle. Each cube's grid position maps to an HSV color. The cube is then rotated so that the combination of its visible RGBCMY faces best approximates that color.

### Color-to-rotation mapping

The achievable colors form an octahedron in RGB space (vertices at R, G, B, C, M, Y, centered at gray). To find the rotation for a target color:

1. **Gamut projection** — a ray from the octahedron center (0.5, 0.5, 0.5) through the target color is intersected with the gamut surface. The hit point's barycentric coordinates encode which faces should be visible and in what proportion.

2. **View direction** — the barycentric weights, signed by the octant of the hit face, give the local-frame view direction that produces the desired color mix.

3. **Rotation** — Rodrigues' formula builds the minimum-arc rotation aligning the view direction with the camera, giving the final model matrix.

### Rendering

All cubes share a single set of GPU buffers (24 vertices, 36 triangle indices, 24 edge indices). Each cube's rotation and position are packed into a per-instance 4x4 model matrix. A two-pass instanced draw renders filled faces, then black wireframe edges with a small depth bias to prevent z-fighting.
