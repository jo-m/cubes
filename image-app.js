import { createCubeGeometry } from "./cube.js";
import { createRenderer } from "./renderer.js";
import { cubeRotationForColor } from "./color.js";
import { hsvToRGB, gamutValue } from "./hsv.js";
import {
  vec3,
  mat4Multiply,
  mat4Translation,
  mat4LookAt,
  mat4Ortho,
} from "./math.js";

// --- Canvas & renderer setup ---
const canvas = document.getElementById("canvas");
const dpr = window.devicePixelRatio || 1;
canvas.width = 758 * dpr;
canvas.height = 758 * dpr;
const geometry = createCubeGeometry();
const renderer = createRenderer(canvas, geometry);

// --- Controls ---
const dropZone = document.getElementById("drop-zone");
const fileInput = document.getElementById("file-input");
const previewThumb = document.getElementById("preview-thumb");
const gridSlider = document.getElementById("grid-size");
const gridVal = document.getElementById("grid-val");
const gamutCheck = document.getElementById("gamut-map");
const brightSlider = document.getElementById("brightness");
const brightVal = document.getElementById("bright-val");
const spacingSlider = document.getElementById("spacing");
const spacingVal = document.getElementById("spacing-val");
const bgColor = document.getElementById("bg-color");
const downloadBtn = document.getElementById("download");

// --- State ---
let sourceImage = null; // HTMLImageElement

// --- Image upload ---
dropZone.addEventListener("click", () => fileInput.click());
fileInput.addEventListener("change", () => {
  if (fileInput.files.length) loadFile(fileInput.files[0]);
});
dropZone.addEventListener("dragover", (e) => {
  e.preventDefault();
  dropZone.classList.add("drag-over");
});
dropZone.addEventListener("dragleave", () =>
  dropZone.classList.remove("drag-over"),
);
dropZone.addEventListener("drop", (e) => {
  e.preventDefault();
  dropZone.classList.remove("drag-over");
  if (e.dataTransfer.files.length) loadFile(e.dataTransfer.files[0]);
});

function loadFile(file) {
  const url = URL.createObjectURL(file);
  const img = new Image();
  img.onload = () => {
    sourceImage = img;
    previewThumb.src = url;
    previewThumb.style.display = "block";
    render();
  };
  img.src = url;
}

// --- Controls → live preview ---
gridSlider.addEventListener("input", () => {
  gridVal.textContent = gridSlider.value;
  render();
});
gamutCheck.addEventListener("change", render);
spacingSlider.addEventListener("input", () => {
  spacingVal.textContent = parseFloat(spacingSlider.value).toFixed(1);
  render();
});
brightSlider.addEventListener("input", () => {
  brightVal.textContent = parseFloat(brightSlider.value).toFixed(1);
  render();
});
bgColor.addEventListener("input", () => {
  const hex = bgColor.value;
  const r = parseInt(hex.slice(1, 3), 16) / 255;
  const g = parseInt(hex.slice(3, 5), 16) / 255;
  const b = parseInt(hex.slice(5, 7), 16) / 255;
  renderer.setClearColor(r, g, b);
  render();
});

// --- Download ---
downloadBtn.addEventListener("click", () => {
  const a = document.createElement("a");
  a.download = "cubes-image.png";
  a.href = canvas.toDataURL("image/png");
  a.click();
});

// --- Pixel sampling ---
const sampleCanvas = document.createElement("canvas");
const sampleCtx = sampleCanvas.getContext("2d", { willReadFrequently: true });

function samplePixels(img, gridSize) {
  // Fit image into gridSize × gridSize, preserving aspect ratio
  const aspect = img.width / img.height;
  let cols, rows;
  if (aspect >= 1) {
    cols = gridSize;
    rows = Math.max(1, Math.round(gridSize / aspect));
  } else {
    rows = gridSize;
    cols = Math.max(1, Math.round(gridSize * aspect));
  }

  sampleCanvas.width = cols;
  sampleCanvas.height = rows;
  sampleCtx.drawImage(img, 0, 0, cols, rows);
  const data = sampleCtx.getImageData(0, 0, cols, rows).data;
  return { data, cols, rows };
}

// --- Color conversion ---
function rgbToHsv(r, g, b) {
  const max = Math.max(r, g, b);
  const min = Math.min(r, g, b);
  const d = max - min;
  const v = max;
  const s = max === 0 ? 0 : d / max;
  let h = 0;
  if (d > 0) {
    if (max === r) h = ((g - b) / d + 6) % 6;
    else if (max === g) h = (b - r) / d + 2;
    else h = (r - g) / d + 4;
    h *= 60;
  }
  return { h, s, v };
}

// --- Build instances & render ---
const cameraDir = vec3(0, 0, 1); // camera looks along -Z, so cube front faces +Z

function render() {
  if (!sourceImage) return;

  const gridSize = parseInt(gridSlider.value, 10);
  const useGamut = gamutCheck.checked;
  const brightness = parseFloat(brightSlider.value);
  const spacing = parseFloat(spacingSlider.value);
  const { data, cols, rows } = samplePixels(sourceImage, gridSize);

  const count = cols * rows;
  const instances = new Float32Array(count * 16);

  for (let row = 0; row < rows; row++) {
    for (let col = 0; col < cols; col++) {
      const pi = (row * cols + col) * 4;
      let r = (data[pi] / 255) * brightness;
      let g = (data[pi + 1] / 255) * brightness;
      let b = (data[pi + 2] / 255) * brightness;

      // Clamp to [0, 1] after brightness scaling
      r = Math.min(1, Math.max(0, r));
      g = Math.min(1, Math.max(0, g));
      b = Math.min(1, Math.max(0, b));

      if (useGamut) {
        // Remap brightness into the cube's achievable range for this hue/sat
        const hsv = rgbToHsv(r, g, b);
        const v = gamutValue(hsv.h, hsv.s, hsv.v);
        [r, g, b] = hsvToRGB(hsv.h, hsv.s, v);
      }

      const rotation = cubeRotationForColor(r, g, b, cameraDir);
      // Image row 0 is top → flip Y
      const x = col * spacing;
      const y = (rows - 1 - row) * spacing;
      const translation = mat4Translation(vec3(x, y, 0));
      const model = mat4Multiply(translation, rotation);

      instances.set(model, (row * cols + col) * 16);
    }
  }

  // Camera: orthographic, centered on grid
  const cx = ((cols - 1) * spacing) / 2;
  const cy = ((rows - 1) * spacing) / 2;
  const halfW = (cols * spacing) / 2 + 0.2;
  const halfH = (rows * spacing) / 2 + 0.2;
  // Keep aspect square — use the larger extent
  const half = Math.max(halfW, halfH);

  const eye = vec3(cx, cy, 50);
  const center = vec3(cx, cy, 0);
  const up = vec3(0, 1, 0);
  const view = mat4LookAt(eye, center, up);
  const proj = mat4Ortho(-half, half, -half, half, 0.1, 100);
  const vp = mat4Multiply(proj, view);

  renderer.render(vp, instances, count);
}
