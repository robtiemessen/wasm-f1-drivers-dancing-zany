// WebGL2 renderer: shadow map, planar reflection, MSAA HDR pass, bloom, tone mapping.
import * as S from './shaders.js';

const mul = (a, b) => { const o = new Float32Array(16); for (let c = 0; c < 4; c++) for (let r = 0; r < 4; r++) { let s = 0; for (let k = 0; k < 4; k++) s += a[k * 4 + r] * b[c * 4 + k]; o[c * 4 + r] = s; } return o; };
const persp = (f, a, n, z) => { const t = 1 / Math.tan(f / 2); return new Float32Array([t / a, 0, 0, 0, 0, t, 0, 0, 0, 0, (z + n) / (n - z), -1, 0, 0, 2 * z * n / (n - z), 0]); };
const ortho = (w, h, n, f) => new Float32Array([1 / w, 0, 0, 0, 0, 1 / h, 0, 0, 0, 0, -2 / (f - n), 0, 0, 0, -(f + n) / (f - n), 1]);
const nrm = v => { const l = Math.hypot(...v); return v.map(x => x / l); };
const crs = (a, b) => [a[1] * b[2] - a[2] * b[1], a[2] * b[0] - a[0] * b[2], a[0] * b[1] - a[1] * b[0]];
const look = (e, t) => { const z = nrm(e.map((v, i) => v - t[i])), x = nrm(crs([0, 1, 0], z)), y = crs(z, x), d = (a) => -(a[0] * e[0] + a[1] * e[1] + a[2] * e[2]); return new Float32Array([x[0], y[0], z[0], 0, x[1], y[1], z[1], 0, x[2], y[2], z[2], 0, d(x), d(y), d(z), 1]); };
const inv = m => { // general 4x4 inverse
  const a = Array.from(m), o = [1, 0, 0, 0, 0, 1, 0, 0, 0, 0, 1, 0, 0, 0, 0, 1];
  for (let i = 0; i < 4; i++) {
    let p = i; for (let r = i + 1; r < 4; r++) if (Math.abs(a[r * 4 + i]) > Math.abs(a[p * 4 + i])) p = r;
    for (let k = 0; k < 4; k++) { [a[i * 4 + k], a[p * 4 + k]] = [a[p * 4 + k], a[i * 4 + k]]; [o[i * 4 + k], o[p * 4 + k]] = [o[p * 4 + k], o[i * 4 + k]]; }
    const d = a[i * 4 + i]; for (let k = 0; k < 4; k++) { a[i * 4 + k] /= d; o[i * 4 + k] /= d; }
    for (let r = 0; r < 4; r++) if (r !== i) { const f = a[r * 4 + i]; for (let k = 0; k < 4; k++) { a[r * 4 + k] -= f * a[i * 4 + k]; o[r * 4 + k] -= f * o[i * 4 + k]; } }
  }
  return new Float32Array(o);
};
const lin = h => [h >> 16, h >> 8, h].map(v => { const x = (v & 255) / 255; return x * (.0123 + x * (.6717 * x + .3160)); });
const SHADOW = 2048, KEY = [-2.6, 5.4, 4.6];

export class Renderer {
  constructor(canvas, bones, face) {
    const g = this.g = canvas.getContext('webgl2', { antialias: false, alpha: false, powerPreference: 'high-performance' });
    if (!g) throw new Error('This page needs WebGL 2, which this browser does not offer.');
    if (!g.getExtension('EXT_color_buffer_float')) throw new Error('This graphics chip cannot render HDR colour, which this page needs.');
    g.getExtension('OES_texture_float_linear');
    this.canvas = canvas; this.bones = bones; this.face = face; this.scale = 1;
    const vs = S.bodyVS(bones);
    this.p = { body: this.prog(vs, S.bodyFS), shadow: this.prog(vs, S.shadowFS), world: this.prog(S.quadVS, S.worldFS), down: this.prog(S.quadVS, S.brightFS), up: this.prog(S.quadVS, S.upFS), final: this.prog(S.quadVS, S.finalFS), conf: this.prog(S.confVS, S.confFS), crowd: this.prog(S.crowdVS, S.confFS) };
    this.empty = g.createVertexArray();
    this.fl = g.createTexture(); this.nfl = 0; g.bindTexture(g.TEXTURE_2D_ARRAY, this.fl); g.texStorage3D(g.TEXTURE_2D_ARRAY, 6, g.SRGB8_ALPHA8, 192, 128, 24);
    for (const [k, v] of [[g.TEXTURE_MIN_FILTER, g.LINEAR_MIPMAP_LINEAR], [g.TEXTURE_WRAP_S, g.CLAMP_TO_EDGE], [g.TEXTURE_WRAP_T, g.CLAMP_TO_EDGE]]) g.texParameteri(g.TEXTURE_2D_ARRAY, k, v);
    this.sh = g.createTexture(); g.bindTexture(g.TEXTURE_2D, this.sh);
    g.texStorage2D(g.TEXTURE_2D, 1, g.DEPTH_COMPONENT24, SHADOW, SHADOW);
    for (const [k, v] of [[g.TEXTURE_COMPARE_MODE, g.COMPARE_REF_TO_TEXTURE], [g.TEXTURE_COMPARE_FUNC, g.LEQUAL], [g.TEXTURE_MIN_FILTER, g.LINEAR], [g.TEXTURE_MAG_FILTER, g.LINEAR], [g.TEXTURE_WRAP_S, g.CLAMP_TO_EDGE], [g.TEXTURE_WRAP_T, g.CLAMP_TO_EDGE]]) g.texParameteri(g.TEXTURE_2D, k, v);
    this.shF = g.createFramebuffer(); g.bindFramebuffer(g.FRAMEBUFFER, this.shF);
    g.framebufferTexture2D(g.FRAMEBUFFER, g.DEPTH_ATTACHMENT, g.TEXTURE_2D, this.sh, 0); g.drawBuffers([g.NONE]);
  }
  prog(v, f) {
    const g = this.g, p = g.createProgram();
    for (const [t, s] of [[g.VERTEX_SHADER, v], [g.FRAGMENT_SHADER, f]]) {
      const h = g.createShader(t); g.shaderSource(h, s); g.compileShader(h);
      if (!g.getShaderParameter(h, g.COMPILE_STATUS)) throw new Error('Shader: ' + g.getShaderInfoLog(h));
      g.attachShader(p, h);
    }
    g.linkProgram(p); if (!g.getProgramParameter(p, g.LINK_STATUS)) throw new Error('Link: ' + g.getProgramInfoLog(p));
    const u = {}; for (let i = 0, n = g.getProgramParameter(p, g.ACTIVE_UNIFORMS); i < n; i++) { const a = g.getActiveUniform(p, i).name; u[a.replace('[0]', '')] = g.getUniformLocation(p, a); }
    return { p, u };
  }
  target(w, h, depth, ms) {
    const g = this.g, o = { w, h, f: g.createFramebuffer(), t: g.createTexture(), rb: [] };
    g.bindTexture(g.TEXTURE_2D, o.t); g.texStorage2D(g.TEXTURE_2D, 1, g.RGBA16F, w, h);
    for (const [k, v] of [[g.TEXTURE_MIN_FILTER, g.LINEAR], [g.TEXTURE_MAG_FILTER, g.LINEAR], [g.TEXTURE_WRAP_S, g.CLAMP_TO_EDGE], [g.TEXTURE_WRAP_T, g.CLAMP_TO_EDGE]]) g.texParameteri(g.TEXTURE_2D, k, v);
    g.bindFramebuffer(g.FRAMEBUFFER, o.f); g.framebufferTexture2D(g.FRAMEBUFFER, g.COLOR_ATTACHMENT0, g.TEXTURE_2D, o.t, 0);
    const rb = (fmt, at) => { const r = g.createRenderbuffer(); o.rb.push(r); g.bindRenderbuffer(g.RENDERBUFFER, r); g.renderbufferStorageMultisample(g.RENDERBUFFER, ms || 0, fmt, w, h); g.framebufferRenderbuffer(g.FRAMEBUFFER, at, g.RENDERBUFFER, r); };
    if (ms) { o.mf = g.createFramebuffer(); g.bindFramebuffer(g.FRAMEBUFFER, o.mf); rb(g.RGBA16F, g.COLOR_ATTACHMENT0); }
    if (depth) rb(g.DEPTH_COMPONENT24, g.DEPTH_ATTACHMENT);
    return o;
  }
  free(o) { if (!o) return; const g = this.g; g.deleteTexture(o.t); g.deleteFramebuffer(o.f); if (o.mf) g.deleteFramebuffer(o.mf); o.rb.forEach(r => g.deleteRenderbuffer(r)); }
  resize() {
    const d = Math.min(devicePixelRatio || 1, 2) * this.scale, w = Math.max(2, Math.round(innerWidth * d)), h = Math.max(2, Math.round(innerHeight * d));
    if (w === this.w && h === this.h) return;
    this.w = this.canvas.width = w; this.h = this.canvas.height = h;
    this.free(this.main); this.free(this.refl); this.bl?.forEach(b => this.free(b));
    const g = this.g, ms = Math.min(4, Math.max(0, ...g.getInternalformatParameter(g.RENDERBUFFER, g.RGBA16F, g.SAMPLES)));
    this.main = this.target(w, h, true, ms); this.refl = this.target(w >> 1, h >> 1, true);
    this.bl = []; for (let i = 1; i <= 6; i++) this.bl.push(this.target(Math.max(2, w >> i), Math.max(2, h >> i)));
  }
  avatar(mesh, driver, team, canvas, shrink = 1) {
    const g = this.g, a = { parts: mesh.parts, driver, team, B: new Float32Array(this.bones * 12), M: new Float32Array(16) };
    a.vao = g.createVertexArray(); g.bindVertexArray(a.vao);
    a.vb = g.createBuffer(); g.bindBuffer(g.ARRAY_BUFFER, a.vb); g.bufferData(g.ARRAY_BUFFER, mesh.verts, g.STATIC_DRAW);
    a.ib = g.createBuffer(); g.bindBuffer(g.ELEMENT_ARRAY_BUFFER, a.ib); g.bufferData(g.ELEMENT_ARRAY_BUFFER, mesh.index, g.STATIC_DRAW);
    for (let i = 0; i < 6; i++) g.enableVertexAttribArray(i);
    g.vertexAttribPointer(0, 3, g.FLOAT, false, 36, 0); g.vertexAttribPointer(1, 3, g.SHORT, true, 36, 12); g.vertexAttribPointer(2, 3, g.BYTE, true, 36, 20);
    g.vertexAttribIPointer(3, 4, g.UNSIGNED_BYTE, 36, 24); g.vertexAttribPointer(4, 4, g.UNSIGNED_BYTE, true, 36, 28); g.vertexAttribPointer(5, 1, g.UNSIGNED_BYTE, true, 36, 32);
    g.bindVertexArray(null);
    a.lod = Math.log2(shrink); a.tex = g.createTexture(); g.bindTexture(g.TEXTURE_2D, a.tex); g.pixelStorei(g.UNPACK_PREMULTIPLY_ALPHA_WEBGL, true);
    g.texImage2D(g.TEXTURE_2D, 0, g.RGBA, g.RGBA, g.UNSIGNED_BYTE, canvas); g.generateMipmap(g.TEXTURE_2D);
    g.texParameteri(g.TEXTURE_2D, g.TEXTURE_MIN_FILTER, g.LINEAR_MIPMAP_LINEAR);
    a.second = lin(team.second); a.accent = lin(team.accent);
    return a;
  }
  // the flags waved in the grandstand, one per nationality
  flags(codes, draw) {
    const g = this.g, c = document.createElement('canvas'); c.width = 192; c.height = 128; const x = c.getContext('2d');
    g.bindTexture(g.TEXTURE_2D_ARRAY, this.fl);
    codes.forEach((f, i) => { x.clearRect(0, 0, 192, 128); draw(x, f, 0, 0, 192, 128); g.texSubImage3D(g.TEXTURE_2D_ARRAY, 0, 0, 0, i, 192, 128, 1, g.RGBA, g.UNSIGNED_BYTE, c); });
    g.generateMipmap(g.TEXTURE_2D_ARRAY); this.nfl = codes.length;
  }
  // Hands the flags out to the crowd, a full round of all countries at a time, starting with the seats this
  // camera can see past the dancers, so that every driver on the grid has fans in the picture.
  deal(spots, eye, at, fov) {
    this.vp = mul(persp(fov, this.w / this.h, .1, 80), look(eye, at)); // where the camera is heading
    const g = this.g, n = this.nfl, who = this.who = new Uint8Array(32 * 8), mix = a => { for (let j = a.length - 1; j > 0; j--) { const k = Math.floor(Math.random() * (j + 1)); [a[j], a[k]] = [a[k], a[j]]; } return a; };
    const heads = spots.map(([x, z]) => { const p = this.project([x, 1.95, z]), q = this.project([x + .33, 1.95, z]); return [p[0], p[1], Math.abs(q[0] - p[0])]; });
    const open = [], rest = []; let bag = [];
    for (let y = 0; y < 5; y++) for (let x = -13; x <= 13; x++) {
      const X = (x + .5 - y % 2 / 2) * 2.05, Y = (y + .5) * 1.3, p = this.project([X, Y, -17]), wall = this.project([X * .8, .95, -11.5]);
      const seen = Y < 5.6 && p[0] > .05 && p[0] < .95 && p[1] > .03 && p[1] < wall[1] - .015 && !heads.some(h => Math.abs(p[0] - h[0]) < h[2] && p[1] > h[1]);
      (seen ? open : rest).push([x, y]);
    }
    this.open = open.length;
    [...mix(open), ...mix(rest)].forEach(([x, y], i) => {
      if (i >= n * 2 && Math.random() > .64) return;
      if (!bag.length) bag = mix(Array.from({ length: n }, (_, j) => j + 1));
      who[y * 32 + x + 16] = bag.pop();
    });
    this.seat ||= g.createTexture(); g.bindTexture(g.TEXTURE_2D, this.seat); g.pixelStorei(g.UNPACK_ALIGNMENT, 1); g.pixelStorei(g.UNPACK_PREMULTIPLY_ALPHA_WEBGL, false);
    g.texImage2D(g.TEXTURE_2D, 0, g.R8, 32, 8, 0, g.RED, g.UNSIGNED_BYTE, who); g.texParameteri(g.TEXTURE_2D, g.TEXTURE_MIN_FILTER, g.NEAREST); g.texParameteri(g.TEXTURE_2D, g.TEXTURE_MAG_FILTER, g.NEAREST);
  }
  drop(a) { const g = this.g; g.deleteVertexArray(a.vao); g.deleteBuffer(a.vb); g.deleteBuffer(a.ib); g.deleteTexture(a.tex); }
  place(a, x, z, yaw, s, sy = 1) { const c = Math.cos(yaw), n = Math.sin(yaw); a.M.set([c * s, 0, -n * s, 0, 0, s * sy, 0, 0, n * s, 0, c * s, 0, x, 0, z, 1]); a.x = x; a.z = z; }
  project(p) { const m = this.vp, w = m[3] * p[0] + m[7] * p[1] + m[11] * p[2] + m[15]; return [(m[0] * p[0] + m[4] * p[1] + m[8] * p[2] + m[12]) / w * .5 + .5, .5 - (m[1] * p[0] + m[5] * p[1] + m[9] * p[2] + m[13]) / w * .5]; }

  bodies(list, prog, vp, cam, clip) {
    const g = this.g, { p, u } = prog, full = prog === this.p.body;
    g.useProgram(p); g.uniformMatrix4fv(u.uVP, false, vp);
    if (full) {
      g.uniform3fv(u.uCam, cam); g.uniform3fv(u.uKey, KEY); g.uniform1f(u.uClip, clip ? 1 : 0); g.uniformMatrix4fv(u.uLVP, false, this.lvp);
      g.uniform3f(u.uHC, ...this.face.slice(0, 3)); g.uniform3f(u.uEye, ...this.face.slice(3, 6));
      g.activeTexture(g.TEXTURE1); g.bindTexture(g.TEXTURE_2D, this.sh); g.uniform1i(u.uSh, 1); g.uniform1i(u.uTex, 0); g.activeTexture(g.TEXTURE0);
    }
    for (const a of list) {
      g.uniform4fv(u.uB, a.B); g.uniformMatrix4fv(u.uM, false, a.M); g.bindVertexArray(a.vao);
      if (!full) { const l = a.parts[a.parts.length - 1]; g.drawElements(g.TRIANGLES, l.start + l.count, g.UNSIGNED_INT, 0); continue; }
      g.bindTexture(g.TEXTURE_2D, a.tex); g.uniform1f(u.uLod, a.lod); g.uniform3fv(u.uSecond, a.second); g.uniform3fv(u.uAccent, a.accent); g.uniform1i(u.uStyle, a.team.style);
      for (const q of a.parts) { g.uniform3fv(u.uColor, q.color); g.uniform1f(u.uRough, q.rough); g.uniform1i(u.uMat, q.mat); g.uniform1i(u.uDecal, q.decal); g.drawElements(g.TRIANGLES, q.count, g.UNSIGNED_INT, q.start * 4); }
    }
  }
  quad(prog, to, set) { const g = this.g; g.bindFramebuffer(g.FRAMEBUFFER, to ? to.f : null); g.viewport(0, 0, to ? to.w : this.w, to ? to.h : this.h); g.useProgram(prog.p); set(prog.u); g.bindVertexArray(this.empty); g.drawArrays(g.TRIANGLES, 0, 3); }

  frame(list, s) {
    const g = this.g; this.resize();
    const view = look(s.eye, s.at), pr = persp(s.fov, this.w / this.h, .1, 80); this.vp = mul(pr, view);
    const mir = new Float32Array([1, 0, 0, 0, 0, -1, 0, 0, 0, 0, 1, 0, 0, 0, 0, 1]);
    const f = s.area[0], zc = s.area[1]; // the shadow map covers the whole formation
    this.lvp = mul(ortho(3.4 * f, 3 * f, 7 - 5 * f, 8 + 5 * f), look([KEY[0], KEY[1], KEY[2] + zc], [0, .8, zc]));
    g.enable(g.DEPTH_TEST); g.depthFunc(g.LEQUAL); g.disable(g.BLEND); g.enable(g.CULL_FACE);
    // shadow
    g.activeTexture(g.TEXTURE1); g.bindTexture(g.TEXTURE_2D, null); g.activeTexture(g.TEXTURE0);
    g.bindFramebuffer(g.FRAMEBUFFER, this.shF); g.viewport(0, 0, SHADOW, SHADOW); g.clear(g.DEPTH_BUFFER_BIT);
    g.cullFace(g.BACK); this.bodies(list, this.p.shadow, this.lvp);
    // mirrored dancers for the wet asphalt
    g.bindFramebuffer(g.FRAMEBUFFER, this.refl.f); g.viewport(0, 0, this.refl.w, this.refl.h); g.clearColor(0, 0, 0, 0); g.clear(g.COLOR_BUFFER_BIT | g.DEPTH_BUFFER_BIT);
    g.frontFace(g.CW); this.bodies(list, this.p.body, mul(this.vp, mir), [s.eye[0], -s.eye[1], s.eye[2]], true); g.frontFace(g.CCW);
    // main pass
    const fb = this.main.mf || this.main.f; g.bindFramebuffer(g.FRAMEBUFFER, fb); g.viewport(0, 0, this.w, this.h); g.clear(g.COLOR_BUFFER_BIT | g.DEPTH_BUFFER_BIT);
    this.bodies(list, this.p.body, this.vp, s.eye, false);
    const c = this.p.conf; g.disable(g.CULL_FACE); g.useProgram(c.p); g.uniformMatrix4fv(c.u.uVP, false, this.vp); g.uniform1f(c.u.uT, s.confetti); g.bindVertexArray(this.empty); g.drawArraysInstanced(g.TRIANGLE_STRIP, 0, 4, 420);
    const h = this.p.crowd; g.useProgram(h.p); g.uniformMatrix4fv(h.u.uVP, false, this.vp); g.uniform1f(h.u.uT, s.time);
    g.uniform1f(h.u.uW, Math.min(20, Math.tan(s.fov / 2) * this.w / this.h * (s.eye[2] + 16.7))); g.drawArraysInstanced(g.TRIANGLE_STRIP, 0, 4, 800); // thrown within view
    const w = this.p.world; g.useProgram(w.p); const u = w.u;
    g.uniformMatrix4fv(u.uIVP, false, inv(this.vp)); g.uniformMatrix4fv(u.uLVP, false, this.lvp); g.uniform3fv(u.uCam, s.eye); g.uniform3fv(u.uKey, KEY); g.uniform2f(u.uRes, this.w, this.h);
    g.uniform1f(u.uTime, s.time); g.uniform1f(u.uBeat, s.beat); if (s.feet.length) g.uniform4fv(u.uFeet, s.feet); g.uniform1i(u.uNF, s.feet.length / 4);
    g.uniform1i(u.uFlags, 2); g.uniform1i(u.uWho, 3); g.uniform1i(u.uNFl, this.nfl); g.activeTexture(g.TEXTURE3); g.bindTexture(g.TEXTURE_2D, this.seat || null); g.activeTexture(g.TEXTURE2); g.bindTexture(g.TEXTURE_2D_ARRAY, this.fl); g.activeTexture(g.TEXTURE0);
    g.uniform1i(u.uRefl, 0); g.uniform1i(u.uSh, 1); g.bindTexture(g.TEXTURE_2D, this.refl.t); g.activeTexture(g.TEXTURE1); g.bindTexture(g.TEXTURE_2D, this.sh); g.activeTexture(g.TEXTURE0);
    g.bindVertexArray(this.empty); g.drawArrays(g.TRIANGLES, 0, 3);
    if (this.main.mf) { g.bindFramebuffer(g.READ_FRAMEBUFFER, this.main.mf); g.bindFramebuffer(g.DRAW_FRAMEBUFFER, this.main.f); g.blitFramebuffer(0, 0, this.w, this.h, 0, 0, this.w, this.h, g.COLOR_BUFFER_BIT, g.NEAREST); }
    // bloom
    g.disable(g.DEPTH_TEST); let src = this.main;
    this.bl.forEach((b, i) => { this.quad(this.p.down, b, u => { g.bindTexture(g.TEXTURE_2D, src.t); g.uniform1i(u.uT, 0); g.uniform2f(u.uPx, 1 / src.w, 1 / src.h); g.uniform1f(u.uThr, i ? 0 : 1.1); }); src = b; });
    g.enable(g.BLEND); g.blendFunc(g.ONE, g.ONE);
    for (let i = this.bl.length - 1; i > 0; i--) this.quad(this.p.up, this.bl[i - 1], u => { g.bindTexture(g.TEXTURE_2D, this.bl[i].t); g.uniform1i(u.uT, 0); g.uniform2f(u.uPx, 1 / this.bl[i].w, 1 / this.bl[i].h); });
    g.disable(g.BLEND);
    this.quad(this.p.final, null, u => { g.uniform1i(u.uT, 0); g.uniform1i(u.uBl, 1); g.activeTexture(g.TEXTURE1); g.bindTexture(g.TEXTURE_2D, this.bl[0].t); g.activeTexture(g.TEXTURE0); g.bindTexture(g.TEXTURE_2D, this.main.t); g.uniform1f(u.uTime, s.time); g.uniform1f(u.uFlash, s.flash); });
  }
}
