// Animated HSV wheel with pulsing brightness — hue rotates and value breathes via sin(t).
import { vec3 } from "../lib/math.js";
import { buildGrid, buildVP, fillInstanceData } from "../lib/hsv.js";

const TOTAL_EXTENT = 48;
const DEGREES_PER_SEC = 30;
const BRIGHTNESS_SPEED = 0.5; // radians per second

export function init(renderer) {
  const cameraDir = vec3(0, 0, 1);

  const gridSlider = document.getElementById("grid-size");
  const gridVal = document.getElementById("grid-val");
  const cubeSlider = document.getElementById("cube-size");
  const cubeVal = document.getElementById("cube-val");

  let grid, vp, instanceData, count;

  function rebuild() {
    const cols = parseInt(gridSlider.value, 10);
    const spacing = TOTAL_EXTENT / cols;

    gridVal.textContent = cols;
    cubeVal.textContent = parseFloat(cubeSlider.value).toFixed(1);

    grid = buildGrid(cols, cols, spacing);
    vp = buildVP(grid.cx, grid.cy, grid.halfExtent);
    instanceData = new Float32Array(grid.cubes.length * 16);
    count = grid.cubes.length;
  }

  gridSlider.addEventListener("input", rebuild);
  cubeSlider.addEventListener("input", () => {
    cubeVal.textContent = parseFloat(cubeSlider.value).toFixed(1);
  });
  rebuild();

  let frameId;
  function frame(t) {
    const tSec = t / 1000;
    const hueOffset = tSec * DEGREES_PER_SEC;
    const gamutT = 0.5 + 0.5 * Math.sin(tSec * BRIGHTNESS_SPEED);
    const cubeScale = parseFloat(cubeSlider.value);
    fillInstanceData(
      grid,
      hueOffset,
      cameraDir,
      instanceData,
      gamutT,
      cubeScale,
    );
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
