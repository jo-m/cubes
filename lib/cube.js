// Cube geometry: 24 vertices (4 per face), 36 tri indices, 24 edge indices.
// Matches mesh.go NewCube() winding (CCW from outside).
export function createCubeGeometry() {
  const h = 0.5;

  // 6 faces, each with 4 vertices (CCW from outside) and a face color.
  const faceData = [
    // +X (Red)
    {
      verts: [
        [h, -h, -h],
        [h, h, -h],
        [h, h, h],
        [h, -h, h],
      ],
      color: [1, 0, 0],
    },
    // -X (Cyan)
    {
      verts: [
        [-h, -h, h],
        [-h, h, h],
        [-h, h, -h],
        [-h, -h, -h],
      ],
      color: [0, 1, 1],
    },
    // +Y (Green)
    {
      verts: [
        [-h, h, h],
        [h, h, h],
        [h, h, -h],
        [-h, h, -h],
      ],
      color: [0, 1, 0],
    },
    // -Y (Magenta)
    {
      verts: [
        [-h, -h, -h],
        [h, -h, -h],
        [h, -h, h],
        [-h, -h, h],
      ],
      color: [1, 0, 1],
    },
    // +Z (Blue)
    {
      verts: [
        [-h, -h, h],
        [h, -h, h],
        [h, h, h],
        [-h, h, h],
      ],
      color: [0, 0, 1],
    },
    // -Z (Yellow)
    {
      verts: [
        [h, -h, -h],
        [-h, -h, -h],
        [-h, h, -h],
        [h, h, -h],
      ],
      color: [1, 1, 0],
    },
  ];

  const positions = [];
  const colors = [];
  const triIndices = [];

  for (let i = 0; i < 6; i++) {
    const base = i * 4;
    const { verts, color } = faceData[i];
    for (const v of verts) {
      positions.push(v[0], v[1], v[2]);
      colors.push(color[0], color[1], color[2]);
    }
    // Two triangles per quad: v0,v1,v2 and v0,v2,v3
    triIndices.push(base, base + 1, base + 2, base, base + 2, base + 3);
  }

  // 12 unique edges of the cube (2 indices per edge = 24 total).
  // 4 edges from +X face (indices 0-3), 4 from -X face (indices 4-7),
  // 4 connecting edges from +Y/-Y faces.
  const edgeIndices = [
    0,
    1,
    1,
    2,
    2,
    3,
    3,
    0, // +X face edges
    4,
    5,
    5,
    6,
    6,
    7,
    7,
    4, // -X face edges
    8,
    9,
    10,
    11,
    12,
    13,
    14,
    15, // connecting edges
  ];

  return {
    positions: new Float32Array(positions),
    colors: new Float32Array(colors),
    triIndices: new Uint16Array(triIndices),
    edgeIndices: new Uint16Array(edgeIndices),
    triCount: 36,
    edgeCount: 24,
  };
}
