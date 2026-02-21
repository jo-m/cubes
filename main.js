import { vec3, mat4Multiply, mat4Translation, mat4LookAt, mat4Ortho } from './math.js';
import { cubeRotationForColor } from './color.js';
import { createCubeGeometry } from './cube.js';
import { createRenderer } from './renderer.js';

function hsvToRGB(h, s, v) {
	h = ((h % 360) + 360) % 360;
	const c = v * s;
	const x = c * (1 - Math.abs((h / 60) % 2 - 1));
	const m = v - c;
	let r, g, b;
	if      (h < 60)  { r = c; g = x; b = 0; }
	else if (h < 120) { r = x; g = c; b = 0; }
	else if (h < 180) { r = 0; g = c; b = x; }
	else if (h < 240) { r = 0; g = x; b = c; }
	else if (h < 300) { r = x; g = 0; b = c; }
	else               { r = c; g = 0; b = x; }
	return [r + m, g + m, b + m];
}

function main() {
	const cols = 32;
	const rows = 32;
	const spacing = 1.5;

	const canvas = document.getElementById('canvas');
	const cameraDir = vec3(0, 0, 1);

	const centerX = (cols - 1) / 2;
	const centerY = (rows - 1) / 2;
	const maxR = Math.min(centerX, centerY);

	// Build per-cube instance matrices
	const instances = [];
	for (let row = 0; row < rows; row++) {
		for (let col = 0; col < cols; col++) {
			const dx = col - centerX;
			const dy = row - centerY;
			const dist = Math.sqrt(dx * dx + dy * dy);
			if (dist > maxR + 0.5) continue;

			const hue = Math.atan2(dy, dx) * 180 / Math.PI;
			const sat = Math.min(dist / maxR, 1);
			const [r, g, b] = hsvToRGB(hue, sat, 1);

			const rotation = cubeRotationForColor(r, g, b, cameraDir);
			const translation = mat4Translation(vec3(col * spacing, row * spacing, 0));
			instances.push(mat4Multiply(translation, rotation));
		}
	}

	// Pack into contiguous Float32Array
	const instanceCount = instances.length;
	const instanceData = new Float32Array(instanceCount * 16);
	for (let i = 0; i < instanceCount; i++) {
		instanceData.set(instances[i], i * 16);
	}

	// Camera centered on grid
	const cx = (cols - 1) * spacing / 2;
	const cy = (rows - 1) * spacing / 2;
	const halfExtent = cols * spacing / 2;

	const view = mat4LookAt(vec3(cx, cy, 50), vec3(cx, cy, 0), vec3(0, 1, 0));
	const proj = mat4Ortho(-halfExtent, halfExtent, -halfExtent, halfExtent, 0.1, 100);
	const vp = mat4Multiply(proj, view);

	// Single-frame render
	const geometry = createCubeGeometry();
	const renderer = createRenderer(canvas, geometry);
	renderer.render(vp, instanceData, instanceCount);

	console.log(`Rendered ${instanceCount} cubes`);
}

main();
