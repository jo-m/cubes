// Port of color.go: gamut mapping, viewDirForColor, cubeRotationForColor
import { vec3, normalize, cross } from './math.js';

// 8 gamut faces: octant color triangles.
// Each has 3 color vertices (cx for X-axis face, cy for Y, cz for Z)
// and octant signs (sx, sy, sz).
const gamutFaces = [
	// (+,+,+): R, G, B
	{ cx: [1,0,0], cy: [0,1,0], cz: [0,0,1], sx:  1, sy:  1, sz:  1 },
	// (-,-,-): C, M, Y
	{ cx: [0,1,1], cy: [1,0,1], cz: [1,1,0], sx: -1, sy: -1, sz: -1 },
	// (+,+,-): R, G, Y
	{ cx: [1,0,0], cy: [0,1,0], cz: [1,1,0], sx:  1, sy:  1, sz: -1 },
	// (+,-,+): R, M, B
	{ cx: [1,0,0], cy: [1,0,1], cz: [0,0,1], sx:  1, sy: -1, sz:  1 },
	// (-,+,+): C, G, B
	{ cx: [0,1,1], cy: [0,1,0], cz: [0,0,1], sx: -1, sy:  1, sz:  1 },
	// (+,-,-): R, M, Y
	{ cx: [1,0,0], cy: [1,0,1], cz: [1,1,0], sx:  1, sy: -1, sz: -1 },
	// (-,+,-): C, G, Y
	{ cx: [0,1,1], cy: [0,1,0], cz: [1,1,0], sx: -1, sy:  1, sz: -1 },
	// (-,-,+): C, M, B
	{ cx: [0,1,1], cy: [1,0,1], cz: [0,0,1], sx: -1, sy: -1, sz:  1 },
];

function dot3(a, b) {
	return a[0]*b[0] + a[1]*b[1] + a[2]*b[2];
}

function clamp01(v) {
	return v < 0 ? 0 : v > 1 ? 1 : v;
}

function closestPointOnTriangle(p, v0, v1, v2) {
	const e0 = [v1[0]-v0[0], v1[1]-v0[1], v1[2]-v0[2]];
	const e1 = [v2[0]-v0[0], v2[1]-v0[1], v2[2]-v0[2]];
	const d  = [v0[0]-p[0],  v0[1]-p[1],  v0[2]-p[2]];

	const a  = dot3(e0, e0);
	const b  = dot3(e0, e1);
	const c  = dot3(e1, e1);
	const dd = dot3(e0, d);
	const e  = dot3(e1, d);

	const det = a*c - b*b;
	let s = b*e - c*dd;
	let t = b*dd - a*e;

	if (s + t <= det) {
		if (s < 0) {
			if (t < 0) {
				// Region 4
				if (dd < 0) { t = 0; s = clamp01(-dd / a); }
				else        { s = 0; t = clamp01(-e / c); }
			} else {
				// Region 3
				s = 0; t = clamp01(-e / c);
			}
		} else if (t < 0) {
			// Region 5
			t = 0; s = clamp01(-dd / a);
		} else {
			// Region 0: inside triangle
			const invDet = 1 / det;
			s *= invDet;
			t *= invDet;
		}
	} else {
		if (s < 0) {
			// Region 2
			const tmp0 = b + dd;
			const tmp1 = c + e;
			if (tmp1 > tmp0) {
				s = clamp01((tmp1 - tmp0) / (a - 2*b + c));
				t = 1 - s;
			} else {
				s = 0; t = clamp01(-e / c);
			}
		} else if (t < 0) {
			// Region 6
			const tmp0 = b + e;
			const tmp1 = a + dd;
			if (tmp1 > tmp0) {
				t = clamp01((tmp1 - tmp0) / (a - 2*b + c));
				s = 1 - t;
			} else {
				t = 0; s = clamp01(-dd / a);
			}
		} else {
			// Region 1
			s = clamp01(((c + e) - (b + dd)) / (a - 2*b + c));
			t = 1 - s;
		}
	}

	const cp = [
		v0[0] + s*e0[0] + t*e1[0],
		v0[1] + s*e0[1] + t*e1[1],
		v0[2] + s*e0[2] + t*e1[2],
	];
	const dx = cp[0] - p[0], dy = cp[1] - p[1], dz = cp[2] - p[2];
	return { cp, dist2: dx*dx + dy*dy + dz*dz };
}

function barycentricCoords(p, a, b, c) {
	const v0 = [b[0]-a[0], b[1]-a[1], b[2]-a[2]];
	const v1 = [c[0]-a[0], c[1]-a[1], c[2]-a[2]];
	const v2 = [p[0]-a[0], p[1]-a[1], p[2]-a[2]];

	const d00 = dot3(v0, v0);
	const d01 = dot3(v0, v1);
	const d11 = dot3(v1, v1);
	const d20 = dot3(v2, v0);
	const d21 = dot3(v2, v1);

	const denom = d00*d11 - d01*d01;
	if (Math.abs(denom) < 1e-12) return [1, 0, 0];
	const v = (d11*d20 - d01*d21) / denom;
	const w = (d00*d21 - d01*d20) / denom;
	return [1 - v - w, v, w];
}

export function viewDirForColor(tr, tg, tb) {
	const target = [tr, tg, tb];
	let bestDist = Infinity;
	let bestBary = [1, 0, 0];
	let bestFace = 0;

	for (let i = 0; i < gamutFaces.length; i++) {
		const f = gamutFaces[i];
		const { cp, dist2 } = closestPointOnTriangle(target, f.cx, f.cy, f.cz);
		if (dist2 < bestDist) {
			bestDist = dist2;
			bestFace = i;
			bestBary = barycentricCoords(cp, f.cx, f.cy, f.cz);
		}
	}

	const f = gamutFaces[bestFace];
	const vx = f.sx * bestBary[0];
	const vy = f.sy * bestBary[1];
	const vz = f.sz * bestBary[2];
	return normalize(vec3(vx, vy, vz));
}

function orthogonalTo(v) {
	if (Math.abs(v.x) < 0.9) {
		return normalize(cross(v, vec3(1, 0, 0)));
	}
	return normalize(cross(v, vec3(0, 1, 0)));
}

function component(v, i) {
	return i === 0 ? v.x : i === 1 ? v.y : v.z;
}

export function rotationFromViewDir(v, cameraDir) {
	v = normalize(v);
	const d = normalize(cameraDir);

	// Orthonormal basis for source (around v) and target (around d)
	const srcZ = v;
	const srcX = orthogonalTo(srcZ);
	const srcY = cross(srcZ, srcX);

	const dstZ = d;
	const dstX = orthogonalTo(dstZ);
	const dstY = cross(dstZ, dstX);

	const src = [srcX, srcY, srcZ];
	const dst = [dstX, dstY, dstZ];

	// R = Dst * Src^T: R[row][col] = sum_k dst[k][row] * src[k][col]
	const m = new Float32Array(16);
	for (let col = 0; col < 3; col++) {
		for (let row = 0; row < 3; row++) {
			let sum = 0;
			for (let k = 0; k < 3; k++) {
				sum += component(dst[k], row) * component(src[k], col);
			}
			m[col * 4 + row] = sum;
		}
	}
	m[15] = 1;
	return m;
}

export function cubeRotationForColor(r, g, b, cameraDir) {
	const v = viewDirForColor(r, g, b);
	return rotationFromViewDir(v, cameraDir);
}
