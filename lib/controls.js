// Shared controls: background color picker + snapshot button.

import { createCubeGeometry } from "./cube.js";
import { createRenderer } from "./renderer.js";

/**
 * Full setup for simple viz pages: finds #canvas, scales for DPR,
 * creates geometry + renderer, wires controls, returns renderer.
 */
export function initApp() {
  const canvas = document.getElementById("canvas");
  const dpr = window.devicePixelRatio || 1;
  canvas.width = 758 * dpr;
  canvas.height = 758 * dpr;
  const geometry = createCubeGeometry();
  const renderer = createRenderer(canvas, geometry);
  setupControls(canvas, renderer);
  return renderer;
}

/**
 * Wires #bg-color input → renderer.setClearColor() and
 * #snapshot button → canvas PNG download.
 */
export function setupControls(canvas, renderer) {
  const bgColor = document.getElementById("bg-color");
  if (bgColor) {
    // Apply initial value
    const hex = bgColor.value;
    const r = parseInt(hex.slice(1, 3), 16) / 255;
    const g = parseInt(hex.slice(3, 5), 16) / 255;
    const b = parseInt(hex.slice(5, 7), 16) / 255;
    renderer.setClearColor(r, g, b);

    bgColor.addEventListener("input", () => {
      const hex = bgColor.value;
      const r = parseInt(hex.slice(1, 3), 16) / 255;
      const g = parseInt(hex.slice(3, 5), 16) / 255;
      const b = parseInt(hex.slice(5, 7), 16) / 255;
      renderer.setClearColor(r, g, b);
    });
  }

  const snapshot = document.getElementById("snapshot");
  if (snapshot) {
    snapshot.addEventListener("click", () => {
      const a = document.createElement("a");
      a.download = "cubes.png";
      a.href = canvas.toDataURL("image/png");
      a.click();
    });
  }
}
