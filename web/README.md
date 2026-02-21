# Cubes

A WebGL2 visualization that renders a circular HSV color wheel made of rotated 3D cubes. Each cube has six colored faces (RGBCMY) and is rotated so the visible face mixture approximates a target color derived from its position in the wheel.

![HSV color wheel of cubes](https://github.com/user-attachments/assets/placeholder)

## Quick Start

```sh
python3 -m http.server 8000
```

Open [http://localhost:8000](http://localhost:8000).

## How It Works

A 32×32 grid of cubes is laid out in a circle. Each cube's position maps to an HSV color (hue from angle, saturation from radius, value=1). The cube is then rotated so the combination of its visible RGBCMY faces best approximates that color.

The color-to-rotation mapping works by:
1. Finding the closest achievable color on the cube's gamut (8 triangular faces in RGB space)
2. Computing barycentric coordinates to determine the view direction
3. Building a rotation matrix that aligns that view direction with the camera

Rendering uses WebGL2 instanced drawing — all cubes share the same geometry and are differentiated only by their per-instance model matrix. A two-pass approach draws filled faces first, then black wireframe edges on top.
