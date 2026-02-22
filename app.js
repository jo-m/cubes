import { createCubeGeometry } from "./cube.js";
import { createRenderer } from "./renderer.js";
import { init as initStatic } from "./static.js";
import { init as initAnimated } from "./animated.js";
import { init as initBreathing } from "./breathing.js";
import { init as initPerlin } from "./perlin.js";
import { init as initSphere } from "./sphere.js";

const visualizations = {
  static: initStatic,
  animated: initAnimated,
  breathing: initBreathing,
  perlin: initPerlin,
  sphere: initSphere,
};

const canvas = document.getElementById("canvas");
const dpr = window.devicePixelRatio || 1;
canvas.width = 758 * dpr;
canvas.height = 758 * dpr;
const geometry = createCubeGeometry();
const renderer = createRenderer(canvas, geometry);

let current = null;

function switchTo(name) {
  if (current) current.stop();
  current = visualizations[name](renderer);
}

const select = document.getElementById("viz-select");
select.addEventListener("change", () => switchTo(select.value));
switchTo(select.value);

const bgColor = document.getElementById("bg-color");
bgColor.addEventListener("input", () => {
  const hex = bgColor.value;
  const r = parseInt(hex.slice(1, 3), 16) / 255;
  const g = parseInt(hex.slice(3, 5), 16) / 255;
  const b = parseInt(hex.slice(5, 7), 16) / 255;
  renderer.setClearColor(r, g, b);
});

document.getElementById("snapshot").addEventListener("click", () => {
  const a = document.createElement("a");
  a.download = "cubes.png";
  a.href = canvas.toDataURL("image/png");
  a.click();
});
