// Port of color.go: gamut mapping, viewDirForColor, cubeRotationForColor
import { vec3, normalize, cross, dot, len, mat4Identity } from "./math.js";

// 8 gamut faces: octant color triangles.
// Each has 3 color vertices (cx for X-axis face, cy for Y, cz for Z)
// and octant signs (sx, sy, sz).
const gamutFaces = [
  // (+,+,+): R, G, B
  { cx: [1, 0, 0], cy: [0, 1, 0], cz: [0, 0, 1], sx: 1, sy: 1, sz: 1 },
  // (-,-,-): C, M, Y
  { cx: [0, 1, 1], cy: [1, 0, 1], cz: [1, 1, 0], sx: -1, sy: -1, sz: -1 },
  // (+,+,-): R, G, Y
  { cx: [1, 0, 0], cy: [0, 1, 0], cz: [1, 1, 0], sx: 1, sy: 1, sz: -1 },
  // (+,-,+): R, M, B
  { cx: [1, 0, 0], cy: [1, 0, 1], cz: [0, 0, 1], sx: 1, sy: -1, sz: 1 },
  // (-,+,+): C, G, B
  { cx: [0, 1, 1], cy: [0, 1, 0], cz: [0, 0, 1], sx: -1, sy: 1, sz: 1 },
  // (+,-,-): R, M, Y
  { cx: [1, 0, 0], cy: [1, 0, 1], cz: [1, 1, 0], sx: 1, sy: -1, sz: -1 },
  // (-,+,-): C, G, Y
  { cx: [0, 1, 1], cy: [0, 1, 0], cz: [1, 1, 0], sx: -1, sy: 1, sz: -1 },
  // (-,-,+): C, M, B
  { cx: [0, 1, 1], cy: [1, 0, 1], cz: [0, 0, 1], sx: -1, sy: -1, sz: 1 },
];

// Möller–Trumbore ray-triangle intersection.
// Returns { t, u, v } where t is ray parameter, (u, v) are barycentric
// coords for v1 and v2 (v0 weight = 1-u-v). Returns null on miss.
function rayTriangleHit(origin, dir, v0, v1, v2) {
  const e1 = [v1[0] - v0[0], v1[1] - v0[1], v1[2] - v0[2]];
  const e2 = [v2[0] - v0[0], v2[1] - v0[1], v2[2] - v0[2]];
  // h = dir × e2
  const h0 = dir[1] * e2[2] - dir[2] * e2[1];
  const h1 = dir[2] * e2[0] - dir[0] * e2[2];
  const h2 = dir[0] * e2[1] - dir[1] * e2[0];
  const a = e1[0] * h0 + e1[1] * h1 + e1[2] * h2;
  if (a > -1e-10 && a < 1e-10) return null;
  const f = 1 / a;
  const s = [origin[0] - v0[0], origin[1] - v0[1], origin[2] - v0[2]];
  const u = f * (s[0] * h0 + s[1] * h1 + s[2] * h2);
  if (u < -1e-6 || u > 1 + 1e-6) return null;
  // q = s × e1
  const q0 = s[1] * e1[2] - s[2] * e1[1];
  const q1 = s[2] * e1[0] - s[0] * e1[2];
  const q2 = s[0] * e1[1] - s[1] * e1[0];
  const v = f * (dir[0] * q0 + dir[1] * q1 + dir[2] * q2);
  if (v < -1e-6 || u + v > 1 + 1e-6) return null;
  const t = f * (e2[0] * q0 + e2[1] * q1 + e2[2] * q2);
  if (t < 1e-10) return null;
  return { t, u: Math.max(0, u), v: Math.max(0, v) };
}

/**
 * Map an RGB color to the view direction that makes the cube display it.
 *
 * Accepts any RGB values — colors are projected radially from the gamut
 * center (0.5, 0.5, 0.5) onto the gamut octahedron, so out-of-gamut colors
 * (sum < 1 or sum > 2) map to the same direction as their in-gamut
 * projection. Hue is always preserved, but brightness information is lost
 * for out-of-gamut inputs.
 *
 * @param {number} tr - Red (any value, typically 0–1)
 * @param {number} tg - Green (any value, typically 0–1)
 * @param {number} tb - Blue (any value, typically 0–1)
 * @returns {{x,y,z}} Normalized view direction in local cube frame
 */
export function viewDirForColor(tr, tg, tb) {
  const dir = [tr - 0.5, tg - 0.5, tb - 0.5];
  const dirLen = Math.sqrt(dir[0] * dir[0] + dir[1] * dir[1] + dir[2] * dir[2]);
  if (dirLen < 1e-10) {
    // Exact gamut center (gray 0.5): no hue, use default
    return normalize(vec3(1, 1, 1));
  }

  const origin = [0.5, 0.5, 0.5];
  let bestT = Infinity;
  let bestBary = [1 / 3, 1 / 3, 1 / 3];
  let bestFace = 0;

  for (let i = 0; i < gamutFaces.length; i++) {
    const f = gamutFaces[i];
    const hit = rayTriangleHit(origin, dir, f.cx, f.cy, f.cz);
    if (hit && hit.t < bestT) {
      bestT = hit.t;
      bestFace = i;
      bestBary = [1 - hit.u - hit.v, hit.u, hit.v];
    }
  }

  const f = gamutFaces[bestFace];
  const vx = f.sx * bestBary[0];
  const vy = f.sy * bestBary[1];
  const vz = f.sz * bestBary[2];
  return normalize(vec3(vx, vy, vz));
}

/**
 * Minimum-arc rotation from view direction v to camera direction d.
 *
 * Uses Rodrigues' formula. Continuous everywhere except the single
 * anti-parallel case (v = -d), which is a measure-zero discontinuity.
 *
 * @param {{x,y,z}} v - Source direction (e.g. from viewDirForColor)
 * @param {{x,y,z}} cameraDir - Camera look direction (typically (0,0,1))
 * @returns {Float32Array} 4x4 rotation matrix (column-major)
 */
export function rotationFromViewDir(v, cameraDir) {
  v = normalize(v);
  const d = normalize(cameraDir);

  const cosA = dot(v, d);
  const cr = cross(v, d);
  const sinA = len(cr);

  let kx, ky, kz, s, c;
  if (sinA < 1e-6) {
    if (cosA > 0) return mat4Identity();
    // Anti-parallel: 180° around any axis perpendicular to d
    let perp = cross(d, vec3(1, 0, 0));
    if (len(perp) < 0.1) perp = cross(d, vec3(0, 1, 0));
    const axis = normalize(perp);
    kx = axis.x;
    ky = axis.y;
    kz = axis.z;
    s = 0;
    c = -1;
  } else {
    kx = cr.x / sinA;
    ky = cr.y / sinA;
    kz = cr.z / sinA;
    s = sinA;
    c = cosA;
  }

  // R = cos(θ)I + sin(θ)K + (1-cos(θ))kkᵀ
  const t = 1 - c;
  const m = new Float32Array(16);
  m[0] = c + t * kx * kx;
  m[1] = t * kx * ky + s * kz;
  m[2] = t * kx * kz - s * ky;
  m[4] = t * kx * ky - s * kz;
  m[5] = c + t * ky * ky;
  m[6] = t * ky * kz + s * kx;
  m[8] = t * kx * kz + s * ky;
  m[9] = t * ky * kz - s * kx;
  m[10] = c + t * kz * kz;
  m[15] = 1;
  return m;
}

/**
 * Project an arbitrary RGB color onto the cube's achievable gamut.
 *
 * The achievable gamut is {(r,g,b) in [0,1]^3 : 1 <= r+g+b <= 2} — the
 * convex hull of the 6 face colors RGBCMY. Colors already in gamut are
 * returned unchanged. Out-of-gamut colors are scaled along the ray from the
 * gamut center (0.5, 0.5, 0.5) to the nearest gamut boundary (sum=1 or
 * sum=2), preserving hue direction.
 *
 * This is the RGB-space counterpart of gamutValue() in hsv.js. Use this
 * when you have an arbitrary RGB color; use gamutValue() when constructing
 * colors in HSV space.
 *
 * @param {number} r - Red (any value, typically 0–1)
 * @param {number} g - Green (any value, typically 0–1)
 * @param {number} b - Blue (any value, typically 0–1)
 * @returns {number[]} [r, g, b] within the achievable gamut
 */
export function projectToGamut(r, g, b) {
  const sum = r + g + b;
  if (sum >= 1 && sum <= 2) return [r, g, b];

  const dr = r - 0.5,
    dg = g - 0.5,
    db = b - 0.5;
  const dSum = dr + dg + db;

  if (Math.abs(dSum) < 1e-10) return [0.5, 0.5, 0.5];

  const targetSum = sum < 1 ? 1 : 2;
  const t = (targetSum - 1.5) / dSum;

  return [
    Math.max(0, Math.min(1, 0.5 + t * dr)),
    Math.max(0, Math.min(1, 0.5 + t * dg)),
    Math.max(0, Math.min(1, 0.5 + t * db)),
  ];
}

/**
 * Compute the cube rotation that best displays a target RGB color.
 *
 * Accepts any RGB color. The cube's achievable gamut is
 * {(r,g,b) : 1 <= r+g+b <= 2} — colors outside this range still produce a
 * valid rotation (the hue is preserved), but the cube won't visually match
 * the target brightness. For accurate display, ensure colors are within
 * gamut first — use projectToGamut() for arbitrary RGB, or gamutValue()
 * from hsv.js when working in HSV space.
 *
 * @param {number} r - Red (any value, typically 0–1)
 * @param {number} g - Green (any value, typically 0–1)
 * @param {number} b - Blue (any value, typically 0–1)
 * @param {{x,y,z}} cameraDir - Camera look direction
 * @returns {Float32Array} 4x4 rotation matrix (column-major)
 */
export function cubeRotationForColor(r, g, b, cameraDir) {
  const v = viewDirForColor(r, g, b);
  return rotationFromViewDir(v, cameraDir);
}
