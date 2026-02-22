// Animated HSV wheel with pulsing brightness — hue rotates and value breathes via sin(t).
import { vec3 } from "../lib/math.js";
import { buildGrid, buildVP, fillInstanceData } from "../lib/hsv.js";

const COLS = 32,
  ROWS = 32,
  SPACING = 1.5;
const DEGREES_PER_SEC = 30;
const BRIGHTNESS_SPEED = 0.5; // radians per second

export function init(renderer) {
  const cameraDir = vec3(0, 0, 1);
  const grid = buildGrid(COLS, ROWS, SPACING);
  const vp = buildVP(grid.cx, grid.cy, grid.halfExtent);
  const instanceData = new Float32Array(grid.cubes.length * 16);
  const count = grid.cubes.length;

  let frameId;
  function frame(t) {
    const tSec = t / 1000;
    const hueOffset = tSec * DEGREES_PER_SEC;
    const gamutT = 0.5 + 0.5 * Math.sin(tSec * BRIGHTNESS_SPEED);
    fillInstanceData(grid, hueOffset, cameraDir, instanceData, gamutT);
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
