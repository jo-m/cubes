// Animated HSV color wheel — cubes rotate in place to shift colors over time.
import { vec3 } from "../lib/math.js";
import { buildGrid, buildVP, fillInstanceData } from "../lib/hsv.js";

const COLS = 32,
  ROWS = 32,
  SPACING = 1.5;
const DEGREES_PER_SEC = 30;

export function init(renderer) {
  const cameraDir = vec3(0, 0, 1);
  const grid = buildGrid(COLS, ROWS, SPACING);
  const vp = buildVP(grid.cx, grid.cy, grid.halfExtent);
  const instanceData = new Float32Array(grid.cubes.length * 16);
  const count = grid.cubes.length;

  let frameId;
  function frame(t) {
    const hueOffset = (t / 1000) * DEGREES_PER_SEC;
    fillInstanceData(grid, hueOffset, cameraDir, instanceData);
    renderer.render(vp, instanceData, count);
    frameId = requestAnimationFrame(frame);
  }
  frameId = requestAnimationFrame(frame);

  return {
    stop() {
      cancelAnimationFrame(frameId);
    },
  };
}
