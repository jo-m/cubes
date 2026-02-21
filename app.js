import { createCubeGeometry } from './cube.js';
import { createRenderer } from './renderer.js';
import { init as initStatic } from './static.js';
import { init as initAnimated } from './animated.js';

const visualizations = {
	static: initStatic,
	animated: initAnimated,
};

const canvas = document.getElementById('canvas');
const geometry = createCubeGeometry();
const renderer = createRenderer(canvas, geometry);

let current = null;

function switchTo(name) {
	if (current) current.stop();
	current = visualizations[name](renderer);
}

const select = document.getElementById('viz-select');
select.addEventListener('change', () => switchTo(select.value));
switchTo(select.value);
