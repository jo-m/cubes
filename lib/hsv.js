// Shared HSV wheel logic: grid layout, camera, instance data building.
import {
  vec3,
  mat4Multiply,
  mat4Translation,
  mat4LookAt,
  mat4Ortho,
} from "./math.js";
import { cubeRotationForColor } from "./color.js";

/**
 * Convert HSV to RGB.
 *
 * Standard HSV-to-RGB conversion. The output spans the full RGB cube
 * [0,1]^3, which is larger than the cube's achievable gamut
 * {(r,g,b) : 1 <= r+g+b <= 2}. To ensure the result is displayable by
 * the cube, use gamutValue() to pick V, or apply projectToGamut() from
 * color.js to the output.
 *
 * @param {number} h - Hue in degrees (wraps at 360)
 * @param {number} s - Saturation, 0–1
 * @param {number} v - Value (brightness), 0–1
 * @returns {number[]} [r, g, b] each in 0–1
 */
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

/**
 * Build a circular grid of cube positions with HSV wheel coordinates.
 *
 * Each cube gets a position (x, y), a hue (angle from center in degrees),
 * and a saturation (normalized distance from center, 0–1).
 *
 * @param {number} cols - Grid columns
 * @param {number} rows - Grid rows
 * @param {number} spacing - Distance between cube centers
 * @returns {{cubes: {x: number, y: number, hue: number, sat: number}[], cx: number, cy: number, halfExtent: number}}
 */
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

/**
 * Build the view-projection matrix for an orthographic camera centered on
 * the grid, looking along -Z.
 *
 * @param {number} cx - Grid center X
 * @param {number} cy - Grid center Y
 * @param {number} halfExtent - Half the grid width (sets ortho bounds)
 * @returns {Float32Array} 4x4 VP matrix (column-major)
 */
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

/**
 * Compute the HSV value (brightness) that places a color within the cube's
 * achievable gamut for a given hue and saturation.
 *
 * The achievable V range depends on H and S. This function interpolates
 * between the darkest achievable color (RGB sum = 1) and the brightest
 * (RGB sum = 2):
 *   t=0   -> V_min (darkest achievable)
 *   t=0.5 -> V_mid (gamut center, RGB sum = 1.5)
 *   t=1   -> V_max (brightest achievable)
 *
 * This is the HSV-space counterpart of projectToGamut() in color.js. Use
 * this when constructing colors in HSV space; use projectToGamut() when
 * you already have an arbitrary RGB color.
 *
 * @param {number} h - Hue in degrees
 * @param {number} s - Saturation, 0–1
 * @param {number} t - Gamut position, 0 (darkest) to 1 (brightest)
 * @returns {number} V value to pass to hsvToRGB
 */
export function gamutValue(h, s, t) {
  h = ((h % 360) + 360) % 360;
  const k = 3 - s * (1 + Math.abs(((h / 60) % 2) - 1));
  const vMin = 1 / k;
  const vMax = Math.min(1, 2 / k);
  return vMin + t * (vMax - vMin);
}

/**
 * Fill instance model matrices for an HSV wheel grid.
 *
 * For each cube in the grid, computes an in-gamut color using gamutValue()
 * and builds the rotation + translation matrix. The t parameter controls
 * brightness across the entire wheel:
 *   t=0   -> darkest achievable color per cube
 *   t=0.5 -> gamut center (default)
 *   t=1   -> brightest achievable color per cube
 *
 * @param {{cubes: {x: number, y: number, hue: number, sat: number}[]}} grid - From buildGrid()
 * @param {number} hueOffset - Degrees to add to each cube's hue
 * @param {{x,y,z}} cameraDir - Camera look direction
 * @param {Float32Array} out - Output buffer (16 floats per cube)
 * @param {number} [t=0.5] - Gamut brightness position, 0–1
 * @param {number} [cubeScale=1] - Scale factor for each cube
 */
export function fillInstanceData(
  grid,
  hueOffset,
  cameraDir,
  out,
  t = 0.5,
  cubeScale = 1,
) {
  for (let i = 0; i < grid.cubes.length; i++) {
    const { x, y, hue, sat } = grid.cubes[i];
    const h = hue + hueOffset;
    const value = gamutValue(h, sat, t);
    const [r, g, b] = hsvToRGB(h, sat, value);
    const rotation = cubeRotationForColor(r, g, b, cameraDir);
    if (cubeScale !== 1) {
      for (let k = 0; k < 12; k++) rotation[k] *= cubeScale;
    }
    const translation = mat4Translation(vec3(x, y, 0));
    const model = mat4Multiply(translation, rotation);
    out.set(model, i * 16);
  }
}
