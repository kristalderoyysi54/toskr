// 搪胶板：窗口、卡片、面板都是它。墨线胶边 + 鼓起的纸面，纸面内容用 canvas 画。
import * as THREE from 'three';
import { makeMat, depthMat } from './env.js';

const geo = (() => {
  const seg = 6, c = [], pos = [], sg = [], nor = [], ring = [], idx = [];
  for (let q = 0; q < 4; q++)
    for (let k = 0; k <= seg; k++) {
      const a = ((q + k / seg) * Math.PI) / 2;
      c.push([Math.cos(a), Math.sin(a), q === 0 || q === 3 ? 1 : -1, q < 2 ? 1 : -1]);
    }
  const n = c.length;
  // [内缩, 前后(1 前 -1 后), 离面的距离, 法线外, 法线前]
  const add = (inset, f, dz, no, nz) => (c.forEach((p) => (pos.push(p[0], p[1], f), sg.push(p[2], p[3]), nor.push(p[0] * no, p[1] * no, nz), ring.push(inset, dz))), pos.length / 3 - n);
  const front = add(0.05, 1, 0, 0, 1), back = add(0.05, -1, 0, 0, -1);
  for (let i = 1; i < n - 1; i++) idx.push(front, front + i, front + i + 1, back, back + i + 1, back + i);
  const r = [add(0.05, 1, 0, 0.35, 1), add(0, 1, 0.06, 1, 0.25), add(0, -1, 0.06, 1, -0.25), add(0.05, -1, 0, 0.35, -1)];
  for (let j = 0; j < 3; j++) for (let i = 0; i < n; i++) { const k = (i + 1) % n; idx.push(r[j] + i, r[j + 1] + i, r[j] + k, r[j] + k, r[j + 1] + i, r[j + 1] + k); }
  const g = new THREE.BufferGeometry();
  g.setAttribute('position', new THREE.Float32BufferAttribute(pos, 3));
  g.setAttribute('normal', new THREE.Float32BufferAttribute(nor, 3));
  g.setAttribute('aSign', new THREE.Float32BufferAttribute(sg, 2));
  g.setAttribute('aRing', new THREE.Float32BufferAttribute(ring, 2));
  g.setIndex(idx);
  return g;
})();

const PLACE = /* glsl */ `
in vec2 aSign, aRing; uniform vec2 uHalf; uniform float uR, uT;
vec3 place(){ return vec3(aSign * (uHalf - uR) + position.xy * (uR - aRing.x), position.z * (uT * .5 - aRing.y)); }`;
const VERT = PLACE + /* glsl */ `
centroid out vec3 vW, vN, vTx, vB; centroid out vec2 vP; centroid out float vF;
void main(){ vec3 p = place(); vP = p.xy; vF = step(.99, normal.z);
  mat3 r = mat3(modelMatrix); vN = normalize(r * normalize(normal)); vTx = normalize(r[0]); vB = normalize(r[1]);
  vec4 w = modelMatrix * vec4(p, 1.); vW = w.xyz; gl_Position = projectionMatrix * viewMatrix * w; }`;
const FRAG = /* glsl */ `
centroid in vec3 vW, vN, vTx, vB; centroid in vec2 vP; centroid in float vF; out vec4 o;
uniform sampler2D uTex; uniform vec2 uHalf, uTexSize; uniform float uR, uEdge, uLit, uZoom, uDim;
float box(vec2 p, vec2 h, float r){ vec2 q = abs(p) - h + r; return length(max(q, 0.)) + min(max(q.x, q.y), 0.) - r; }
void main(){
  vec3 V = normalize(cameraPosition - vW), N = normalize(vN);
  Mat m; m.emit = vec3(0.); m.ao = 1.; m.sss = 0.; m.alb = INK; m.rough = .34; m.coat = .7;
  if (vF > .5) {
    float s = -box(vP, uHalf, uR) - uEdge, e = .01, w = min(fwidth(s) * .7 + 1e-4, uEdge * .45), k = smoothstep(-w, w, s); // 限住：轮廓边上的像素导数不准，会把纸色漏到黑边上
    vec2 d = vec2(box(vP + vec2(e, 0.), uHalf, uR) - box(vP - vec2(e, 0.), uHalf, uR), box(vP + vec2(0., e), uHalf, uR) - box(vP - vec2(0., e), uHalf, uR));
    d = -d / max(length(d), 1e-5);
    float q = clamp((s + uEdge * .5) / (uEdge * .5), -1., 1.);
    float cord = -q / sqrt(max(1.05 - q * q, .05)) * .6, pillow = .55 * exp(-max(s, 0.) / .07);
    N = normalize(N - (vTx * d.x + vB * d.y) * mix(cord, pillow, k));
    vec2 f = uHalf - uEdge, uv = vec2(vP.x + f.x, f.y - vP.y) / uZoom / uTexSize;
    vec3 t = texture(uTex, uv, -.7).rgb; t = mix(t, t * t, .42) * uDim; // 纸面压暗一点，字才够黑
    m.alb = mix(INK, t, k); m.sss = .25 * k; m.rough = mix(.32, .5, k); m.coat = mix(.75 * smoothstep(1., .5, abs(q)), .22, k);
    m.ao = mix(1., 1. - .28 * exp(-max(s, 0.) / .05), k); m.emit = t * uLit * k;
  } else { m.rough = .7; m.coat = 0.; if (dot(N, V) < 0.) N = -N; } // 侧边斜面不到一像素宽，有反光会断成一截截亮线
  float sh = shadowAt(vW, normalize(vN));
  o = vec4(fogged(lit(m, N, V, vW, sh), vW), 0.);
}`;
const DEPTH = PLACE + 'void main(){ gl_Position = projectionMatrix * viewMatrix * modelMatrix * vec4(place(), 1.); }';

const inv = new THREE.Matrix4(), ro = new THREE.Vector3(), rd = new THREE.Vector3();

export class Slab {
  // draw(g, w, h, state)：坐标单位是百分之一世界单位
  constructor(sun, { w, h, t = 0.3, r = 0.45, edge = 0.13, px = 130, texW, texH, zoom = 1, draw, lit = 0.05 }) {
    this.w = w;
    this.h = h;
    this.draw = draw;
    this.tw = texW || w - edge * 2;
    this.th = texH || h - edge * 2;
    const c = (this.canvas = document.createElement('canvas'));
    c.width = Math.round(this.tw * px);
    c.height = Math.round(this.th * px);
    this.g = c.getContext('2d');
    this.k = px / 100;
    const tex = (this.tex = new THREE.CanvasTexture(c));
    tex.colorSpace = THREE.SRGBColorSpace;
    tex.anisotropy = 8;
    tex.flipY = false;
    this.u = { uTex: { value: tex }, uHalf: { value: new THREE.Vector2(w / 2, h / 2) }, uTexSize: { value: new THREE.Vector2(this.tw, this.th) }, uR: { value: r }, uT: { value: t }, uEdge: { value: edge }, uLit: { value: lit }, uZoom: { value: zoom }, uDim: { value: 0.86 } };
    const m = (this.mesh = new THREE.Mesh(geo, makeMat({ vertexShader: VERT, fragmentShader: FRAG, uniforms: this.u })));
    m.frustumCulled = false;
    sun.add(m, depthMat(DEPTH, { uHalf: this.u.uHalf, uR: this.u.uR, uT: this.u.uT }));
    this.pos = m.position;
    this.rot = m.rotation;
  }

  paint(state = {}) {
    const g = this.g;
    g.setTransform(this.k, 0, 0, this.k, 0, 0);
    g.clearRect(0, 0, this.tw * 100, this.th * 100);
    const r = this.draw(g, this.tw * 100, this.th * 100, state);
    this.tex.needsUpdate = true;
    this.state = state;
    return r;
  }

  resize(w, h) {
    this.w = w;
    this.h = h;
    this.u.uHalf.value.set(w / 2, h / 2);
  }

  scale(k) {
    this.mesh.scale.setScalar(Math.max(k, 1e-4));
    this.mesh.visible = k > 0.004;
  }

  // 射线打在板面上的本地坐标；不在板内返回 null
  hit(ray, slack = 0) {
    if (!this.mesh.visible) return null;
    inv.copy(this.mesh.matrixWorld).invert();
    ro.copy(ray.origin).applyMatrix4(inv);
    rd.copy(ray.direction).transformDirection(inv);
    if (Math.abs(rd.z) < 1e-5) return null;
    const t = (this.u.uT.value / 2 - ro.z) / rd.z;
    if (t < 0) return null;
    const x = ro.x + rd.x * t, y = ro.y + rd.y * t;
    return Math.abs(x) <= this.w / 2 + slack && Math.abs(y) <= this.h / 2 + slack ? { x, y } : null;
  }
}
