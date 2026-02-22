// Animated Perlin noise visualization — colors flow smoothly across the grid.
import {
  vec3,
  mat4Multiply,
  mat4Translation,
  mat4LookAt,
  mat4Ortho,
} from "../lib/math.js";
import { cubeRotationForColor, projectToGamut } from "../lib/color.js";
import { hsvToRGB } from "../lib/hsv.js";

// --- Perlin noise (classic gradient, 3D) ---

const PERM = new Uint8Array(512);
{
  const p = [
    151, 160, 137, 91, 90, 15, 131, 13, 201, 95, 96, 53, 194, 233, 7, 225, 140,
    36, 103, 30, 69, 142, 8, 99, 37, 240, 21, 10, 23, 190, 6, 148, 247, 120,
    234, 75, 0, 26, 197, 62, 94, 252, 219, 203, 117, 35, 11, 32, 57, 177, 33,
    88, 237, 149, 56, 87, 174, 20, 125, 136, 171, 168, 68, 175, 74, 165, 71,
    134, 139, 48, 27, 166, 77, 146, 158, 231, 83, 111, 229, 122, 60, 211, 133,
    230, 220, 105, 92, 41, 55, 46, 245, 40, 244, 102, 143, 54, 65, 25, 63, 161,
    1, 216, 80, 73, 209, 76, 132, 187, 208, 89, 18, 169, 200, 196, 135, 130,
    116, 188, 159, 86, 164, 100, 109, 198, 173, 186, 3, 64, 52, 217, 226, 250,
    124, 123, 5, 202, 38, 147, 118, 126, 255, 82, 85, 212, 207, 206, 59, 227,
    47, 16, 58, 17, 182, 189, 28, 42, 223, 183, 170, 213, 119, 248, 152, 2, 44,
    154, 163, 70, 221, 153, 101, 155, 167, 43, 172, 9, 129, 22, 39, 253, 19, 98,
    108, 110, 79, 113, 224, 232, 178, 185, 112, 104, 218, 246, 97, 228, 251, 34,
    242, 193, 238, 210, 144, 12, 191, 179, 162, 241, 81, 51, 145, 235, 249, 14,
    239, 107, 49, 192, 214, 31, 181, 199, 106, 157, 184, 84, 204, 176, 115, 121,
    50, 45, 127, 4, 150, 254, 138, 236, 205, 93, 222, 114, 67, 29, 24, 72, 243,
    141, 128, 195, 78, 66, 215, 61, 156, 180,
  ];
  for (let i = 0; i < 256; i++) {
    PERM[i] = p[i];
    PERM[256 + i] = p[i];
  }
}

const GRAD3 = [
  [1, 1, 0],
  [-1, 1, 0],
  [1, -1, 0],
  [-1, -1, 0],
  [1, 0, 1],
  [-1, 0, 1],
  [1, 0, -1],
  [-1, 0, -1],
  [0, 1, 1],
  [0, -1, 1],
  [0, 1, -1],
  [0, -1, -1],
];

function fade(t) {
  return t * t * t * (t * (t * 6 - 15) + 10);
}
function lerp(a, b, t) {
  return a + t * (b - a);
}

function grad3d(hash, x, y, z) {
  const g = GRAD3[hash % 12];
  return g[0] * x + g[1] * y + g[2] * z;
}

function noise3d(x, y, z) {
  const X = Math.floor(x) & 255;
  const Y = Math.floor(y) & 255;
  const Z = Math.floor(z) & 255;
  x -= Math.floor(x);
  y -= Math.floor(y);
  z -= Math.floor(z);
  const u = fade(x),
    v = fade(y),
    w = fade(z);

  const A = PERM[X] + Y;
  const AA = PERM[A] + Z;
  const AB = PERM[A + 1] + Z;
  const B = PERM[X + 1] + Y;
  const BA = PERM[B] + Z;
  const BB = PERM[B + 1] + Z;

  return lerp(
    lerp(
      lerp(grad3d(PERM[AA], x, y, z), grad3d(PERM[BA], x - 1, y, z), u),
      lerp(grad3d(PERM[AB], x, y - 1, z), grad3d(PERM[BB], x - 1, y - 1, z), u),
      v,
    ),
    lerp(
      lerp(
        grad3d(PERM[AA + 1], x, y, z - 1),
        grad3d(PERM[BA + 1], x - 1, y, z - 1),
        u,
      ),
      lerp(
        grad3d(PERM[AB + 1], x, y - 1, z - 1),
        grad3d(PERM[BB + 1], x - 1, y - 1, z - 1),
        u,
      ),
      v,
    ),
    w,
  );
}

function fbm(x, y, z, octaves) {
  let val = 0,
    amp = 1,
    freq = 1,
    max = 0;
  for (let i = 0; i < octaves; i++) {
    val += amp * noise3d(x * freq, y * freq, z * freq);
    max += amp;
    amp *= 0.5;
    freq *= 2;
  }
  return val / max;
}

// --- Grid & rendering ---

const TOTAL_EXTENT = 48;
const NOISE_SCALE = 0.12;
const TIME_SPEED = 0.3;
const OCTAVES = 4;

function buildGrid(cols, rows, spacing) {
  const cubes = [];
  for (let row = 0; row < rows; row++) {
    for (let col = 0; col < cols; col++) {
      cubes.push({ x: col * spacing, y: row * spacing, col, row });
    }
  }

  const cx = ((cols - 1) * spacing) / 2;
  const cy = ((rows - 1) * spacing) / 2;
  const halfExtent = (cols * spacing) / 2;
  return { cubes, cx, cy, halfExtent };
}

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
    const halfExtent = (cols * spacing) / 2;
    const view = mat4LookAt(
      vec3(grid.cx, grid.cy, 50),
      vec3(grid.cx, grid.cy, 0),
      vec3(0, 1, 0),
    );
    const proj = mat4Ortho(
      -halfExtent,
      halfExtent,
      -halfExtent,
      halfExtent,
      0.1,
      100,
    );
    vp = mat4Multiply(proj, view);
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
    const tz = tSec * TIME_SPEED;
    const cubeScale = parseFloat(cubeSlider.value);

    for (let i = 0; i < count; i++) {
      const { x, y, col, row } = grid.cubes[i];
      const nx = col * NOISE_SCALE;
      const ny = row * NOISE_SCALE;

      const hue = fbm(nx, ny, tz, OCTAVES) * 360;
      const sat = 0.8;
      const val = 0.8;

      const [r, g, b] = projectToGamut(...hsvToRGB(hue, sat, val));
      const rotation = cubeRotationForColor(r, g, b, cameraDir);
      if (cubeScale !== 1) {
        for (let k = 0; k < 12; k++) rotation[k] *= cubeScale;
      }
      const translation = mat4Translation(vec3(x, y, 0));
      const model = mat4Multiply(translation, rotation);
      instanceData.set(model, i * 16);
    }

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
