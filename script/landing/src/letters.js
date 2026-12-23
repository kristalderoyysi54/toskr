// 立体标题：DOM 里是真的文字，这里量出每个字的位置，用同一套搪胶材质做成立体字放进场景。
// 字形从网页字体现画现算：canvas 画字 → 距离场 → 取轮廓挤出厚度，距离场再负责墨线和鼓面。
import * as THREE from 'three';
import { makeMat, depthMat, INK } from './env.js';
import { TERRAIN } from './keys.js';

const PAPER = new THREE.Color('#fff0dc');

const CELL = 128, EM = 84, COLS = 10, SIZE = CELL * COLS, OUT = 0.056; // OUT：墨线宽，单位 em
const INF = 1e20;

function edt1(f, o, st, n, d, v, z) {
  v[0] = 0;
  z[0] = -INF;
  z[1] = INF;
  const g = new Float64Array(n);
  for (let q = 0; q < n; q++) g[q] = f[o + q * st];
  for (let q = 1, k = 0, s = 0; q < n; q++) {
    do {
      const r = v[k];
      s = (g[q] - g[r] + q * q - r * r) / (q - r) / 2;
    } while (s <= z[k] && --k > -1);
    k++;
    v[k] = q;
    z[k] = s;
    z[k + 1] = INF;
  }
  for (let q = 0, k = 0; q < n; q++) {
    while (z[k + 1] < q) k++;
    const r = v[k];
    f[o + q * st] = g[r] + (q - r) * (q - r);
  }
}
const edt = (g, n) => {
  const v = new Uint16Array(n), z = new Float64Array(n + 1);
  for (let x = 0; x < n; x++) edt1(g, x, n, n, 0, v, z);
  for (let y = 0; y < n; y++) edt1(g, y * n, 1, n, 0, v, z);
};

// 特殊符号自己画，字体里没有
const DRAW = {
  '⇧': (g, s) => { g.lineWidth = s * 0.13; g.lineJoin = g.lineCap = 'round'; g.beginPath(); for (const [x, y] of [[0, -0.36], [0.34, 0], [0.16, 0], [0.16, 0.32], [-0.16, 0.32], [-0.16, 0], [-0.34, 0]]) g.lineTo(x * s, y * s); g.closePath(); g.stroke(); },
  '⌘': (g, s) => { g.lineWidth = s * 0.115; g.beginPath(); const a = 0.13 * s, r = 0.115 * s; for (const [x, y, b] of [[-1, -1, 0], [1, -1, 1], [1, 1, 2], [-1, 1, 3]]) { g.moveTo(x * a, y * (a + r) - y * r); g.arc(x * (a + r), y * (a + r), r, 0, 7); } g.moveTo(-a, -a - r); g.rect(-a, -a, 2 * a, 2 * a); g.stroke(); },
  '⏎': (g, s) => { g.lineWidth = s * 0.125; g.lineJoin = g.lineCap = 'round'; g.beginPath(); g.moveTo(0.33 * s, -0.27 * s); g.lineTo(0.33 * s, 0.1 * s); g.lineTo(-0.32 * s, 0.1 * s); g.moveTo(-0.12 * s, -0.12 * s); g.lineTo(-0.34 * s, 0.1 * s); g.lineTo(-0.12 * s, 0.32 * s); g.stroke(); },
  // 八颗功能键的图标，统一粗圆线
  clip: (g, s) => pen(g, s, () => { g.arc(0.02 * s, 0.02 * s, 0.31 * s, -2.5, 2.75); }, [[-0.37, -0.32], [-0.25, -0.14], [-0.05, -0.2]], [[0.02, -0.14], [0.02, 0.05], [0.14, 0.12]]),
  crop: (g, s) => pen(g, s, null, [[-0.2, -0.38], [-0.2, 0.2], [0.38, 0.2]], [[-0.38, -0.2], [0.2, -0.2], [0.2, 0.38]]),
  task: (g, s) => pen(g, s, () => g.roundRect(-0.32 * s, -0.32 * s, 0.64 * s, 0.64 * s, 0.15 * s), [[-0.15, 0.01], [-0.03, 0.13], [0.17, -0.12]]),
  tmpl: (g, s) => pen(g, s, () => g.roundRect(-0.27 * s, -0.36 * s, 0.54 * s, 0.72 * s, 0.12 * s), [[-0.1, -0.14], [0.1, -0.14]], [[-0.1, 0.03], [0.1, 0.03]], [[-0.1, 0.19], [0.0, 0.19]]),
  paste: (g, s) => pen(g, s, () => { for (const d of [-1, 1]) { const X = (v) => d * v * s, Y = (v) => v * s; g.moveTo(X(0.14), Y(-0.34)); g.bezierCurveTo(X(0.3), Y(-0.34), X(0.22), Y(-0.06), X(0.36), Y(0)); g.bezierCurveTo(X(0.22), Y(0.06), X(0.3), Y(0.34), X(0.14), Y(0.34)); } }, [[-0.07, 0], [-0.07, 0.001]], [[0.07, 0], [0.07, 0.001]]),
  eye: (g, s) => pen(g, s, () => { g.arc(0, 0, 0.1 * s, 0, 7); }, [[-0.36, -0.17], [-0.36, -0.36], [-0.17, -0.36]], [[0.17, -0.36], [0.36, -0.36], [0.36, -0.17]], [[0.36, 0.17], [0.36, 0.36], [0.17, 0.36]], [[-0.17, 0.36], [-0.36, 0.36], [-0.36, 0.17]]),
  lock: (g, s) => pen(g, s, () => { g.roundRect(-0.3 * s, -0.08 * s, 0.6 * s, 0.44 * s, 0.12 * s); g.moveTo(-0.18 * s, -0.08 * s); g.lineTo(-0.18 * s, -0.18 * s); g.arc(0, -0.18 * s, 0.18 * s, Math.PI, 0); g.lineTo(0.18 * s, -0.08 * s); }, [[0, 0.1], [0, 0.18]]),
};
function pen(g, s, f, ...lines) {
  g.lineWidth = s * 0.075;
  g.lineJoin = g.lineCap = 'round';
  g.beginPath();
  if (f) f();
  for (const l of lines) l.forEach(([x, y], i) => (i ? g.lineTo(x * s, y * s) : g.moveTo(x * s, y * s)));
  g.stroke();
}

export class Letters {
  constructor(font, sun) {
    this.font = font;
    this.sun = sun;
    this.map = new Map();
    this.data = new Uint16Array(SIZE * SIZE).fill(THREE.DataUtils.toHalfFloat(-40));
    const t = new THREE.DataTexture(this.data, SIZE, SIZE, THREE.RedFormat, THREE.HalfFloatType);
    t.minFilter = t.magFilter = THREE.LinearFilter;
    t.needsUpdate = true;
    this.tex = t;
    const c = document.createElement('canvas');
    c.width = c.height = CELL;
    this.g = c.getContext('2d', { willReadFrequently: true });
    this.depth = depthMat('void main(){ gl_Position = projectionMatrix * viewMatrix * modelMatrix * vec4(position, 1.); }');
    this.titles = [];
  }

  glyph(ch) {
    if (this.map.has(ch)) return this.map.get(ch);
    const i = this.map.size, cx = (i % COLS) * CELL, cy = Math.floor(i / COLS) * CELL, g = this.g, n = CELL;
    g.clearRect(0, 0, n, n);
    g.fillStyle = g.strokeStyle = '#000';
    g.save();
    if (DRAW[ch]) {
      g.translate(n / 2, n / 2);
      DRAW[ch](g, EM);
    } else {
      g.font = `900 ${EM}px ${this.font}, "PingFang SC", sans-serif`;
      g.textAlign = 'center';
      g.textBaseline = 'alphabetic';
      g.fillText(ch, n / 2, n / 2 + EM * 0.38);
    }
    g.restore();
    const px = g.getImageData(0, 0, n, n).data, A = new Float64Array(n * n), B = new Float64Array(n * n), s = new Float32Array(n * n);
    for (let k = 0; k < n * n; k++) {
      const a = px[k * 4 + 3] / 255;
      if (a === 0) (A[k] = INF), (B[k] = 0);
      else if (a === 1) (A[k] = 0), (B[k] = INF);
      else {
        const d = 0.5 - a;
        A[k] = d > 0 ? d * d : 0;
        B[k] = d < 0 ? d * d : 0;
      }
    }
    edt(A, n);
    edt(B, n);
    for (let k = 0; k < n * n; k++) {
      s[k] = Math.sqrt(B[k]) - Math.sqrt(A[k]);
      this.data[(cy + Math.floor(k / n)) * SIZE + cx + (k % n)] = THREE.DataUtils.toHalfFloat(s[k]);
    }
    this.tex.needsUpdate = true;
    const e = { geo: extrude(s, n, -OUT * EM, cx, cy) };
    this.map.set(ch, e);
    return e;
  }

  // 大键上的粗墨线符号：跟着键一起起伏、一起被按下去
  stamp(ch, key, size, rip, color = INK) {
    const m = new THREE.Mesh(
      this.glyph(ch).geo,
      makeMat({
        vertexShader: `uniform vec4 uKey; uniform float uPress; uniform float uTime; ${TERRAIN}` + VERT.replace('mat3 r = mat3(modelMatrix);', 'mat3 r = mat3(1., 0., 0., 0., 0., -1., 0., 1., 0.);').replace('vec4 w = modelMatrix * vec4(position, 1.);', 'vec3 q = vec3(position.x, position.z * .18, -position.y) * uKey.w; float e = .6, y = ground(uKey.xy); vec2 g = vec2(ground(uKey.xy + vec2(e, 0.)) - y, ground(uKey.xy + vec2(0., e)) - y) / e * .8; vec4 w = vec4(q.x + uKey.x, q.y + uKey.z + y + dot(g, q.xz) - uPress, q.z + uKey.y, 1.);'),
        fragmentShader: FRAG,
        side: THREE.DoubleSide,
        uniforms: { uSdf: { value: this.tex }, uFace: { value: color }, uLit: { value: 0 }, uRelief: { value: 0.3 }, uRip: { value: rip }, uKey: { value: new THREE.Vector4(key.x + (key.dx || 0), key.z + (key.dz || 0), 0.6, size) }, uPress: { value: 0 } },
      }),
    );
    m.frustumCulled = false;
    m.key = key;
    return m;
  }

  // el：标题元素；pose：这一章停稳时的相机；dist：离相机多远
  title(el, opt = {}) {
    const t = { el, group: new THREE.Group(), items: [], opt, shown: 0 };
    const mat = makeMat({
      vertexShader: VERT,
      fragmentShader: FRAG,
      side: THREE.DoubleSide,
      uniforms: { uSdf: { value: this.tex }, uFace: { value: opt.color || PAPER }, uLit: { value: 0.16 }, uRelief: { value: 1 } },
    });
    t.mat = mat;
    const walk = document.createTreeWalker(el, NodeFilter.SHOW_TEXT);
    while (walk.nextNode()) {
      const node = walk.currentNode;
      for (let i = 0; i < node.length; i++) {
        const ch = node.data[i];
        if (!ch.trim()) continue;
        const m = new THREE.Mesh(this.glyph(ch).geo, mat);
        const pivot = new THREE.Group();
        pivot.add(m);
        t.group.add(pivot);
        this.sun.add(m, this.depth);
        t.items.push({ node, i, m: pivot, k: 0, vk: 0, rx: 0, ry: 0, z: 0, vx: 0, vy: 0, vz: 0, sx: 0, sy: 0 });
      }
    }
    this.titles.push(t);
    return t;
  }

  // 按 DOM 排版把字摆进世界坐标
  layout(t, cam, W, H) {
    const fs = parseFloat(getComputedStyle(t.el).fontSize), range = document.createRange(), D = t.opt.dist || 16;
    const top = t.el.closest('.pin').getBoundingClientRect().top; // 钉住时这一章的顶边在屏幕顶上
    const P = cam.projectionMatrix.elements, [sx, sy] = cam.userData.shift, wpp = (2 * D) / P[5] / H;
    t.fs = fs;
    t.group.position.copy(cam.position);
    t.group.quaternion.copy(cam.quaternion);
    for (const it of t.items) {
      range.setStart(it.node, it.i);
      range.setEnd(it.node, it.i + 1);
      const r = range.getBoundingClientRect();
      it.sx = r.left + r.width / 2;
      it.sy = r.top - top + r.height / 2;
      it.m.position.set((((it.sx / W) * 2 - 1 - sx) * D) / P[0], ((1 - (it.sy / H) * 2 - sy) * D) / P[5], -D);
      it.s0 = fs * wpp;
      it.z0 = -D;
    }
  }

  // show：到这一章时逐字弹出来，离开时逐字收起。鼠标经过时，字像软胶一样被按下去再弹回来
  update(t, dt, mx, my, on, show, calm) {
    if (show !== t.show) (t.show = show), (t.at = 0);
    t.at += dt;
    dt = Math.min(dt, 1 / 40);
    const fs = t.fs, gap = Math.min(0.03, 0.32 / t.items.length) * (show ? 1 : 0.5);
    let live = false;
    for (let n = 0; n < t.items.length; n++) {
      const it = t.items[n], to = show === t.at > n * gap ? 1 : 0;
      if (calm) (it.k = show ? 1 : 0), (it.vk = 0);
      else {
        if (it.kick && t.at > 0.25 + n * 0.045) (it.vk = 7), (it.kick = false);
        it.vk += ((to - it.k) * (to ? 240 : 320) - it.vk * (to ? 17 : 36)) * dt;
        it.k = Math.max(0, it.k + it.vk * dt);
      }
      if (!show && it.k < 0.004) it.k = it.vk = 0;
      live ||= it.k > 0;
      it.m.visible = it.k > 0;
      it.m.scale.setScalar(it.s0 * Math.max(it.k, 1e-4));
      const dx = (mx - it.sx) / fs, dy = (my - it.sy) / fs, k = on ? Math.exp(-(dx * dx + dy * dy) * 1.1) : 0;
      const f = (v, x, to) => (to - x) * 170 - v * 11;
      it.vx += f(it.vx, it.rx, dy * k * 1.5) * dt;
      it.vy += f(it.vy, it.ry, dx * k * 1.5) * dt;
      it.vz += f(it.vz, it.z, k * 0.42) * dt;
      it.rx += it.vx * dt;
      it.ry += it.vy * dt;
      it.z += it.vz * dt;
      it.m.rotation.set(it.rx, it.ry, 0);
      it.m.position.z = it.z0 - it.z * it.s0;
    }
    t.group.visible = live;
  }
}

const VERT = /* glsl */ `
in vec2 aUv; in float aSide; centroid out vec3 vW, vN, vT, vB; centroid out vec2 vUv; centroid out float vSide;
void main(){ mat3 r = mat3(modelMatrix); vN = normalize(r * normal); vT = normalize(r[0]); vB = -normalize(r[1]); vUv = aUv; vSide = aSide;
  vec4 w = modelMatrix * vec4(position, 1.); vW = w.xyz; gl_Position = projectionMatrix * viewMatrix * w; }`;
const FRAG = /* glsl */ `
centroid in vec3 vW, vN, vT, vB; centroid in vec2 vUv; centroid in float vSide; out vec4 o; uniform sampler2D uSdf; uniform vec3 uFace; uniform float uLit, uRelief;
void main(){
  vec3 V = normalize(cameraPosition - vW), N = normalize(vN); if (dot(N, V) < 0. && vSide > .5) N = -N;
  Mat m; m.emit = vec3(0.); m.ao = 1.; m.sss = 0.; m.alb = INK; m.rough = .34; m.coat = .7;
  if (vSide < .5) {
    const float T = 1. / ${SIZE}.;
    float s = texture(uSdf, vUv).r, w = min(fwidth(s) * .7 + .01, 2.), k = smoothstep(-w, w, s);
    vec2 g = vec2(texture(uSdf, vUv + vec2(1.5 * T, 0.)).r - texture(uSdf, vUv - vec2(1.5 * T, 0.)).r, texture(uSdf, vUv + vec2(0., 1.5 * T)).r - texture(uSdf, vUv - vec2(0., 1.5 * T)).r);
    float gl = length(g); vec2 d = gl > 1e-4 ? g / gl : vec2(0.); float live = smoothstep(.3, 2.2, gl);
    float q = clamp((s + ${((OUT * EM) / 2).toFixed(2)}) / ${((OUT * EM) / 2).toFixed(2)}, -1., 1.);
    float cord = -q / sqrt(max(1.05 - q * q, .05)) * .6, pillow = .62 * exp(-max(s, 0.) / 1.7);
    N = normalize(N - (vT * d.x + vB * d.y) * mix(cord, pillow * live, k) * uRelief);
    m.alb = mix(INK, uFace, k); m.sss = .5 * k; m.rough = mix(.32, .42, k); m.coat = mix(.75, .5, k);
    m.ao = mix(1., 1. - .3 * exp(-max(s, 0.) / 1.1), k);
    m.emit = uFace * uLit * k;
  }
  float sh = shadowAt(vW, normalize(vN));
  o = vec4(fogged(lit(m, N, V, vW, sh), vW), 0.);
}`;

// 距离场 → 轮廓线 → 正面 + 侧壁
function extrude(s, n, level, cx, cy) {
  const next = new Map(), pt = new Map();
  const key = (x, y, h) => (y * n + x) * 2 + h;
  const at = (x, y) => s[y * n + x] - level;
  const edge = (x, y, h) => {
    const k = key(x, y, h);
    if (!pt.has(k)) {
      const a = at(x, y), b = h ? at(x + 1, y) : at(x, y + 1), t = a / (a - b);
      pt.set(k, h ? [x + t, y] : [x, y + t]);
    }
    return k;
  };
  for (let y = 0; y < n - 1; y++)
    for (let x = 0; x < n - 1; x++) {
      const a = at(x, y) > 0, b = at(x + 1, y) > 0, c = at(x + 1, y + 1) > 0, d = at(x, y + 1) > 0, m = a | (b << 1) | (c << 2) | (d << 3);
      if (m === 0 || m === 15) continue;
      const T = () => edge(x, y, 1), R = () => edge(x + 1, y, 0), B = () => edge(x, y + 1, 1), L = () => edge(x, y, 0);
      const add = (p, q) => next.set(p, q); // 实心在左手边
      switch (m) {
        case 1: add(T(), L()); break;
        case 2: add(R(), T()); break;
        case 3: add(R(), L()); break;
        case 4: add(B(), R()); break;
        case 5: add(T(), R()); add(B(), L()); break;
        case 6: add(B(), T()); break;
        case 7: add(B(), L()); break;
        case 8: add(L(), B()); break;
        case 9: add(T(), B()); break;
        case 10: add(R(), B()); add(L(), T()); break;
        case 11: add(R(), B()); break;
        case 12: add(L(), R()); break;
        case 13: add(T(), R()); break;
        case 14: add(L(), T()); break;
      }
    }
  const loops = [];
  while (next.size) {
    const start = next.keys().next().value, loop = [];
    let k = start;
    while (next.has(k)) {
      loop.push(pt.get(k));
      const q = next.get(k);
      next.delete(k);
      k = q;
    }
    if (loop.length > 6) loops.push(simplify(loop, 0.12));
  }
  const area = (l) => l.reduce((a, p, i) => { const q = l[(i + 1) % l.length]; return a + p[0] * q[1] - q[0] * p[1]; }, 0) / 2;
  const L = loops.filter((l) => l.length > 2 && Math.abs(area(l)) > 3).map((l) => ({ l, a: area(l) }));
  const big = L.reduce((m, x) => (Math.abs(x.a) > Math.abs(m.a) ? x : m), L[0]);
  const outer = L.filter((x) => x.a * big.a > 0), holes = L.filter((x) => x.a * big.a < 0);
  const inside = (p, l) => { let r = false; for (let i = 0, j = l.length - 1; i < l.length; j = i++) if (l[i][1] > p[1] !== l[j][1] > p[1] && p[0] < ((l[j][0] - l[i][0]) * (p[1] - l[i][1])) / (l[j][1] - l[i][1]) + l[i][0]) r = !r; return r; };
  outer.forEach((x) => (x.h = []));
  for (const h of holes) {
    const o = outer.filter((x) => inside(h.l[0], x.l)).sort((a, b) => Math.abs(a.a) - Math.abs(b.a))[0];
    if (o) o.h.push(h.l);
  }
  const pos = [], nor = [], uv = [], side = [], idx = [], Z = 0.15, D = 0.34;
  const X = (p) => (p[0] + 0.5 - n / 2) / EM, Y = (p) => (n / 2 - p[1] - 0.5) / EM;
  const push = (p, z, nx, ny, nz, sd) => { pos.push(X(p), Y(p), z); nor.push(nx, ny, nz); uv.push((cx + p[0] + 0.5) / SIZE, (cy + p[1] + 0.5) / SIZE); side.push(sd); };
  for (const o of outer) {
    const v2 = (l) => l.map((p) => new THREE.Vector2(X(p), Y(p)));
    const c = v2(o.l), hs = o.h.map(v2), all = [o.l, ...o.h].flat(), b = pos.length / 3;
    const tri = THREE.ShapeUtils.triangulateShape(c, hs);
    all.forEach((p) => push(p, Z, 0, 0, 1, 0));
    const ccw = THREE.ShapeUtils.area(c) > 0;
    for (const [i, j, k] of tri) ccw ? idx.push(b + i, b + j, b + k) : idx.push(b + i, b + k, b + j);
    for (const l of [o.l, ...o.h]) {
      const s0 = pos.length / 3, m = l.length;
      l.forEach((p, i) => {
        const a = l[(i + m - 1) % m], q = l[(i + 1) % m], tx = q[0] - a[0], ty = q[1] - a[1], len = Math.hypot(tx, ty) || 1;
        const sg = big.a > 0 ? 1 : -1;
        push(p, Z, (ty / len) * sg, (tx / len) * sg, 0.15, 1);
        push(p, Z - D, (ty / len) * sg, (tx / len) * sg, 0, 1);
      });
      for (let i = 0; i < m; i++) { const a = s0 + i * 2, q = s0 + ((i + 1) % m) * 2; idx.push(a, a + 1, q, q, a + 1, q + 1); }
    }
  }
  const g = new THREE.BufferGeometry();
  g.setAttribute('position', new THREE.Float32BufferAttribute(pos, 3));
  g.setAttribute('normal', new THREE.Float32BufferAttribute(nor, 3));
  g.setAttribute('aUv', new THREE.Float32BufferAttribute(uv, 2));
  g.setAttribute('aSide', new THREE.Float32BufferAttribute(side, 1));
  g.setIndex(idx);
  g.computeBoundingSphere();
  return g;
}

function simplify(l, tol) {
  const keep = new Uint8Array(l.length), st = [[0, l.length - 1]];
  keep[0] = keep[l.length - 1] = 1;
  while (st.length) {
    const [a, b] = st.pop(), [ax, ay] = l[a], [bx, by] = l[b], len = Math.hypot(bx - ax, by - ay) || 1e-6;
    let m = 0, mi = -1;
    for (let i = a + 1; i < b; i++) { const d = Math.abs((l[i][0] - ax) * (by - ay) - (l[i][1] - ay) * (bx - ax)) / len; if (d > m) (m = d), (mi = i); }
    if (m > tol) (keep[mi] = 1), st.push([a, mi], [mi, b]);
  }
  return l.filter((_, i) => keep[i]);
}
