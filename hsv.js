// Shared HSV wheel logic: grid layout, camera, instance data building.
import {
  vec3,
  mat4Multiply,
  mat4Translation,
  mat4LookAt,
  mat4Ortho,
} from "./math.js";
import { cubeRotationForColor } from "./color.js";

export function hsvToRGB(h, s, v) {
  h = ((h % 360) + 360) % 360;
  const c = v * s;
  const x = c * (1 - Math.abs(((h / 60) % 2) - 1));
  const m = v - c;
  let r, g, b;
  if (h < 60) {
    r = c;
    g = x;
    b = 0;
  } else if (h < 120) {
    r = x;
    g = c;
    b = 0;
  } else if (h < 180) {
    r = 0;
    g = c;
    b = x;
  } else if (h < 240) {
    r = 0;
    g = x;
    b = c;
  } else if (h < 300) {
    r = x;
    g = 0;
    b = c;
  } else {
    r = c;
    g = 0;
    b = x;
  }
  return [r + m, g + m, b + m];
}

export function buildGrid(cols, rows, spacing) {
  const centerX = (cols - 1) / 2;
  const centerY = (rows - 1) / 2;
  const maxR = Math.min(centerX, centerY);

  const cubes = [];
  for (let row = 0; row < rows; row++) {
    for (let col = 0; col < cols; col++) {
      const dx = col - centerX;
      const dy = row - centerY;
      const dist = Math.sqrt(dx * dx + dy * dy);
      if (dist > maxR + 0.5) continue;

      cubes.push({
        x: col * spacing,
        y: row * spacing,
        hue: (Math.atan2(dy, dx) * 180) / Math.PI,
        sat: Math.min(dist / maxR, 1),
      });
    }
  }

  const cx = ((cols - 1) * spacing) / 2;
  const cy = ((rows - 1) * spacing) / 2;
  const halfExtent = (cols * spacing) / 2;
  return { cubes, cx, cy, halfExtent };
}

export function buildVP(cx, cy, halfExtent) {
  const view = mat4LookAt(vec3(cx, cy, 50), vec3(cx, cy, 0), vec3(0, 1, 0));
  const proj = mat4Ortho(
    -halfExtent,
    halfExtent,
    -halfExtent,
    halfExtent,
    0.1,
    100,
  );
  return mat4Multiply(proj, view);
}

export function fillInstanceData(grid, hueOffset, cameraDir, out, value = 1) {
  for (let i = 0; i < grid.cubes.length; i++) {
    const { x, y, hue, sat } = grid.cubes[i];
    const [r, g, b] = hsvToRGB(hue + hueOffset, sat, value);
    const rotation = cubeRotationForColor(r, g, b, cameraDir);
    const translation = mat4Translation(vec3(x, y, 0));
    const model = mat4Multiply(translation, rotation);
    out.set(model, i * 16);
  }
}
