// Animated sphere of cubes — full HSV wheel visible from the observer.
// Hue = screen-space angle (so all 360° face the camera at all times),
// Saturation = polar angle (phi), V = gamut mid (t=0.5, matching static wheel).
// The sphere rotates around Y; colors recompute each frame to stay anchored
// to the observer's viewpoint.
import {
  vec3,
  normalize,
  sub,
  cross,
  mat4Multiply,
  mat4Translation,
  mat4LookAt,
  mat4Ortho,
} from "../lib/math.js";
import { cubeRotationForColor } from "../lib/color.js";
import { hsvToRGB, gamutValue } from "../lib/hsv.js";

const RADIUS = 18;
const DEG_PER_SEC = 20;

export function init(renderer) {
  const gridSlider = document.getElementById("grid-size");
  const gridVal = document.getElementById("grid-val");
  const cubeSlider = document.getElementById("cube-size");
  const cubeVal = document.getElementById("cube-val");

  const eye = vec3(40, 30, 40);
  const center = vec3(0, 0, 0);
  const cameraDir = normalize(sub(eye, center));

  // Camera basis vectors for screen-space projection
  const forward = normalize(sub(center, eye));
  const right = normalize(cross(forward, vec3(0, 1, 0)));
  const camUp = cross(right, forward);

  const view = mat4LookAt(eye, center, vec3(0, 1, 0));
  const half = 22;
  const proj = mat4Ortho(-half, half, -half, half, 1, 200);
  const vp = mat4Multiply(proj, view);

  let cubes, n, instanceData;

  function rebuild() {
    const rings = parseInt(gridSlider.value, 10);

    gridVal.textContent = rings;
    cubeVal.textContent = parseFloat(cubeSlider.value).toFixed(1);

    cubes = [];
    for (let i = 1; i <= rings; i++) {
      const phi = (i / rings) * Math.PI;
      const sat = i / rings;
      const ringR = Math.sin(phi);
      const count = Math.max(1, Math.round(2 * rings * ringR));

      for (let j = 0; j < count; j++) {
        const theta = (j / count) * 2 * Math.PI;
        const x = RADIUS * ringR * Math.cos(theta);
        const y = RADIUS * Math.cos(phi);
        const z = RADIUS * ringR * Math.sin(theta);
        cubes.push({ x, y, z, sat });
      }
    }

    n = cubes.length;
    instanceData = new Float32Array(n * 16);
  }

  gridSlider.addEventListener("input", rebuild);
  cubeSlider.addEventListener("input", () => {
    cubeVal.textContent = parseFloat(cubeSlider.value).toFixed(1);
  });
  rebuild();

  let frameId;
  function frame(t) {
    const a = ((t / 1000) * DEG_PER_SEC * Math.PI) / 180;
    const cosA = Math.cos(a);
    const sinA = Math.sin(a);
    const cubeScale = parseFloat(cubeSlider.value);

    for (let i = 0; i < n; i++) {
      const { x, y, z, sat } = cubes[i];
      // Rotate position around Y
      const rx = x * cosA + z * sinA;
      const rz = -x * sinA + z * cosA;

      // Screen-space angle → hue (full 360° always visible)
      const sx = rx * right.x + y * right.y + rz * right.z;
      const sy = rx * camUp.x + y * camUp.y + rz * camUp.z;
      const hue = ((Math.atan2(sy, sx) * 180) / Math.PI + 360) % 360;

      const value = gamutValue(hue, sat, 0.5);
      const [r, g, b] = hsvToRGB(hue, sat, value);
      const rotation = cubeRotationForColor(r, g, b, cameraDir);
      for (let k = 0; k < 12; k++) rotation[k] *= cubeScale;

      const translation = mat4Translation(vec3(rx, y, rz));
      const model = mat4Multiply(translation, rotation);
      instanceData.set(model, i * 16);
    }

    renderer.render(vp, instanceData, n);
    frameId = requestAnimationFrame(frame);
  }
  frameId = requestAnimationFrame(frame);

  return {
    stop() {
      cancelAnimationFrame(frameId);
    },
  };
}
