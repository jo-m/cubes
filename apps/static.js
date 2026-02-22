// Static HSV color wheel — single-frame render.
import { vec3 } from "../lib/math.js";
import { buildGrid, buildVP, fillInstanceData } from "../lib/hsv.js";

const COLS = 32,
  ROWS = 32,
  SPACING = 1.5;

export function init(renderer) {
  const cameraDir = vec3(0, 0, 1);
  const grid = buildGrid(COLS, ROWS, SPACING);
  const vp = buildVP(grid.cx, grid.cy, grid.halfExtent);

  const instanceData = new Float32Array(grid.cubes.length * 16);
  fillInstanceData(grid, 0, cameraDir, instanceData);
  renderer.render(vp, instanceData, grid.cubes.length);

  return { stop() {} };
}
