// WebGL2 renderer: instanced 2-pass draw (faces + edges).

const FACE_VS = `#version 300 es
layout(location = 0) in vec3 a_position;
layout(location = 1) in vec3 a_color;
layout(location = 2) in vec4 a_model0;
layout(location = 3) in vec4 a_model1;
layout(location = 4) in vec4 a_model2;
layout(location = 5) in vec4 a_model3;
uniform mat4 u_vp;
out vec3 v_color;
void main() {
    mat4 model = mat4(a_model0, a_model1, a_model2, a_model3);
    gl_Position = u_vp * model * vec4(a_position, 1.0);
    v_color = a_color;
}`;

const FACE_FS = `#version 300 es
precision mediump float;
in vec3 v_color;
out vec4 fragColor;
void main() {
    fragColor = vec4(v_color, 1.0);
}`;

const EDGE_VS = `#version 300 es
layout(location = 0) in vec3 a_position;
layout(location = 2) in vec4 a_model0;
layout(location = 3) in vec4 a_model1;
layout(location = 4) in vec4 a_model2;
layout(location = 5) in vec4 a_model3;
uniform mat4 u_vp;
void main() {
    mat4 model = mat4(a_model0, a_model1, a_model2, a_model3);
    gl_Position = u_vp * model * vec4(a_position, 1.0);
    gl_Position.z -= 0.001;
}`;

const EDGE_FS = `#version 300 es
precision mediump float;
out vec4 fragColor;
void main() {
    fragColor = vec4(0.0, 0.0, 0.0, 1.0);
}`;

function compileShader(gl, type, source) {
  const shader = gl.createShader(type);
  gl.shaderSource(shader, source);
  gl.compileShader(shader);
  if (!gl.getShaderParameter(shader, gl.COMPILE_STATUS)) {
    throw new Error("Shader compile error: " + gl.getShaderInfoLog(shader));
  }
  return shader;
}

function createProgram(gl, vsSource, fsSource) {
  const vs = compileShader(gl, gl.VERTEX_SHADER, vsSource);
  const fs = compileShader(gl, gl.FRAGMENT_SHADER, fsSource);
  const prog = gl.createProgram();
  gl.attachShader(prog, vs);
  gl.attachShader(prog, fs);
  gl.linkProgram(prog);
  if (!gl.getProgramParameter(prog, gl.LINK_STATUS)) {
    throw new Error("Program link error: " + gl.getProgramInfoLog(prog));
  }
  return prog;
}

export function createRenderer(canvas, geometry) {
  const gl = canvas.getContext("webgl2", { preserveDrawingBuffer: true });
  if (!gl) throw new Error("WebGL2 not supported");

  const faceProgram = createProgram(gl, FACE_VS, FACE_FS);
  const edgeProgram = createProgram(gl, EDGE_VS, EDGE_FS);

  // Geometry buffers
  const posBuf = gl.createBuffer();
  gl.bindBuffer(gl.ARRAY_BUFFER, posBuf);
  gl.bufferData(gl.ARRAY_BUFFER, geometry.positions, gl.STATIC_DRAW);

  const colBuf = gl.createBuffer();
  gl.bindBuffer(gl.ARRAY_BUFFER, colBuf);
  gl.bufferData(gl.ARRAY_BUFFER, geometry.colors, gl.STATIC_DRAW);

  const instanceBuf = gl.createBuffer();

  const triIdxBuf = gl.createBuffer();
  gl.bindBuffer(gl.ELEMENT_ARRAY_BUFFER, triIdxBuf);
  gl.bufferData(gl.ELEMENT_ARRAY_BUFFER, geometry.triIndices, gl.STATIC_DRAW);

  const edgeIdxBuf = gl.createBuffer();
  gl.bindBuffer(gl.ELEMENT_ARRAY_BUFFER, edgeIdxBuf);
  gl.bufferData(gl.ELEMENT_ARRAY_BUFFER, geometry.edgeIndices, gl.STATIC_DRAW);

  // Set up instance attributes (locs 2-5) on current VAO
  function setupInstanceAttribs() {
    gl.bindBuffer(gl.ARRAY_BUFFER, instanceBuf);
    for (let i = 0; i < 4; i++) {
      const loc = 2 + i;
      gl.enableVertexAttribArray(loc);
      gl.vertexAttribPointer(loc, 4, gl.FLOAT, false, 64, i * 16);
      gl.vertexAttribDivisor(loc, 1);
    }
  }

  // Face VAO
  const faceVAO = gl.createVertexArray();
  gl.bindVertexArray(faceVAO);
  gl.bindBuffer(gl.ARRAY_BUFFER, posBuf);
  gl.enableVertexAttribArray(0);
  gl.vertexAttribPointer(0, 3, gl.FLOAT, false, 0, 0);
  gl.bindBuffer(gl.ARRAY_BUFFER, colBuf);
  gl.enableVertexAttribArray(1);
  gl.vertexAttribPointer(1, 3, gl.FLOAT, false, 0, 0);
  setupInstanceAttribs();
  gl.bindBuffer(gl.ELEMENT_ARRAY_BUFFER, triIdxBuf);
  gl.bindVertexArray(null);

  // Edge VAO
  const edgeVAO = gl.createVertexArray();
  gl.bindVertexArray(edgeVAO);
  gl.bindBuffer(gl.ARRAY_BUFFER, posBuf);
  gl.enableVertexAttribArray(0);
  gl.vertexAttribPointer(0, 3, gl.FLOAT, false, 0, 0);
  setupInstanceAttribs();
  gl.bindBuffer(gl.ELEMENT_ARRAY_BUFFER, edgeIdxBuf);
  gl.bindVertexArray(null);

  // GL state
  gl.enable(gl.DEPTH_TEST);
  gl.depthFunc(gl.LEQUAL);
  gl.enable(gl.CULL_FACE);
  gl.cullFace(gl.BACK);
  gl.frontFace(gl.CCW);
  gl.clearColor(1, 1, 1, 1);

  const faceVpLoc = gl.getUniformLocation(faceProgram, "u_vp");
  const edgeVpLoc = gl.getUniformLocation(edgeProgram, "u_vp");

  let lastVP = null;
  let lastInstances = null;
  let lastCount = 0;

  return {
    setClearColor(r, g, b) {
      gl.clearColor(r, g, b, 1);
    },
    rerender() {
      if (lastVP) this.render(lastVP, lastInstances, lastCount);
    },
    render(vpMatrix, instanceMatrices, instanceCount) {
      lastVP = vpMatrix;
      lastInstances = instanceMatrices;
      lastCount = instanceCount;
      gl.viewport(0, 0, canvas.width, canvas.height);

      gl.bindBuffer(gl.ARRAY_BUFFER, instanceBuf);
      gl.bufferData(gl.ARRAY_BUFFER, instanceMatrices, gl.DYNAMIC_DRAW);

      gl.clear(gl.COLOR_BUFFER_BIT | gl.DEPTH_BUFFER_BIT);

      // Pass 1: filled faces
      gl.useProgram(faceProgram);
      gl.uniformMatrix4fv(faceVpLoc, false, vpMatrix);
      gl.bindVertexArray(faceVAO);
      gl.drawElementsInstanced(
        gl.TRIANGLES,
        geometry.triCount,
        gl.UNSIGNED_SHORT,
        0,
        instanceCount,
      );

      // Pass 2: black edges
      gl.useProgram(edgeProgram);
      gl.uniformMatrix4fv(edgeVpLoc, false, vpMatrix);
      gl.bindVertexArray(edgeVAO);
      gl.drawElementsInstanced(
        gl.LINES,
        geometry.edgeCount,
        gl.UNSIGNED_SHORT,
        0,
        instanceCount,
      );

      gl.bindVertexArray(null);
    },
  };
}
