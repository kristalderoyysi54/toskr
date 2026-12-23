// 键盘地形：真实键位排列铺满大地，远处起伏成山。每颗键单独有弹簧，会被鼠标压下去、被波纹推起来。
import * as THREE from 'three';
import { makeMat, depthMat } from './env.js';

const R = 0.2; // 键底圆角
const GAP = 0.018;

// 剖面：[内缩, 高度]，每组内部平滑，组与组之间是硬边（黑胶边框 → 键面）
const INK_RING = [[0, -1.6], [0, 0.26], [0.012, 0.325], [0.042, 0.365], [0.074, 0.368]];
const FACE_RING = [[0.076, 0.32], [0.082, 0.47], [0.098, 0.545], [0.135, 0.592], [0.19, 0.612], [0.27, 0.612], [0.38, 0.6], [null, 0.594]];
const INK_LOW = [[0, -1.6], [0.01, 0.33], [0.07, 0.36]];
const FACE_LOW = [[0.076, 0.33], [0.11, 0.57], [0.2, 0.606], [null, 0.6]];
const FAR_RING = [[0.03, -0.5], [0.06, 0.4], [0.17, 0.6], [null, 0.6]]; // 远处和投影用

function capGeometry(groups, seg) {
  const pos = [], nor = [], sign = [], ink = [], idx = [];
  groups.forEach((ring, g) => {
    const base = pos.length / 3;
    const n = 4 * (seg + 1);
    ring.forEach(([inset, y], i) => {
      // 剖面法线：相邻两段的平均
      let nx = 0, ny = 0;
      for (const [a, b] of [[i - 1, i], [i, i + 1]]) {
        if (!ring[a] || !ring[b] || ring[a][0] === null || ring[b][0] === null) continue;
        const di = ring[b][0] - ring[a][0], dy = ring[b][1] - ring[a][1], l = Math.hypot(di, dy) || 1;
        nx += dy / l;
        ny += di / l;
      }
      const l = Math.hypot(nx, ny) || 1;
      nx /= l;
      ny /= l;
      const mid = inset === null; // 收到键面中心的那一圈
      if (mid || inset > 0.25) (nx = 0), (ny = 1); // 大键的键面要平，不然能看见三角折痕
      const r = mid ? 0 : Math.max(R - inset, 0.02), shift = mid ? 0 : inset - (R - r);
      for (let c = 0; c < 4; c++) {
        const sx = c === 0 || c === 3 ? 1 : -1, sz = c < 2 ? 1 : -1;
        for (let k = 0; k <= seg; k++) {
          const a = (c + (seg ? k / seg : 0.5)) * (Math.PI / 2), ca = Math.cos(a), sa = Math.sin(a);
          pos.push(ca * r - sx * shift, y, sa * r - sz * shift);
          nor.push(ca * nx, ny, sa * nx);
          sign.push(mid ? 0 : sx, mid ? 0 : sz);
          ink.push(groups.length > 1 && g === 0 ? 1 : 0);
        }
      }
      if (i) {
        const a0 = base + (i - 1) * n, b0 = base + i * n;
        for (let k = 0; k < n; k++) {
          const k2 = (k + 1) % n;
          idx.push(a0 + k, b0 + k, a0 + k2, b0 + k, b0 + k2, a0 + k2);
        }
      }
    });
  });
  const geo = new THREE.InstancedBufferGeometry();
  geo.setAttribute('position', new THREE.Float32BufferAttribute(pos, 3));
  geo.setAttribute('normal', new THREE.Float32BufferAttribute(nor, 3));
  geo.setAttribute('aSign', new THREE.Float32BufferAttribute(sign, 2));
  geo.setAttribute('aInk', new THREE.Float32BufferAttribute(ink, 1));
  geo.setIndex(idx);
  return geo;
}

// 一块真实键盘：每排 15u
const ROWS = [
  '` 1 2 3 4 5 6 7 8 9 0 - =|2:delete',
  '1.5:tab|Q W E R T Y U I O P [ ]|1.5:\\',
  "1.75:caps|A S D F G H J K L ; '|2.25:return",
  '2.25:shift|Z X C V B N M , . /|2.75:shift',
  '1.25:ctrl|1.25:opt|1.25:cmd|6.25:|1.25:cmd|1.25:opt|1.25:fn|1.25:ctrl',
].map((r) =>
  r.split('|').flatMap((s) => (/^\d/.test(s) && s.includes(':') ? [[+s.split(':')[0], s.split(':')[1]]] : s.split(' ').map((c) => [1, c]))),
);
const GLYPHS = [...new Set(ROWS.flat().map((k) => k[1]).filter(Boolean))];

export const TERRAIN = /* glsl */ `
uniform vec4 uRip[8];
float h21(vec2 p){ p = fract(p * vec2(123.34, 456.21)); p += dot(p, p + 45.32); return fract(p.x * p.y); }
float vn(vec2 p){ vec2 i = floor(p), f = fract(p); f = f*f*(3.-2.*f);
  return mix(mix(h21(i), h21(i+vec2(1,0)), f.x), mix(h21(i+vec2(0,1)), h21(i+vec2(1,1)), f.x), f.y); }
// 主场景沿 A→B 是平地，离开这条线才起伏成山
float hills(vec2 p){
  const vec2 A = vec2(-2., 5.), B = vec2(50., 4.);
  vec2 pa = p - A, ba = B - A;
  float d = length(pa - ba * clamp(dot(pa, ba) / dot(ba, ba), 0., 1.));
  float k = smoothstep(23., 66., d);
  float h = vn(p * .045 + 7.3) * .62 + vn(p * .11 + 1.7) * .2 + pow(vn(p * .021 + 3.1), 1.6) * 1.1;
  return k * h * 13. - k * 2.2;
}
float swell(vec2 p){ return (sin(p.x * .33 + uTime * .55) * sin(p.y * .27 - uTime * .42)) * .055 + sin(p.x * .11 - p.y * .13 + uTime * .3) * .045; }
float ripple(vec2 p){
  float y = 0.;
  for (int i = 0; i < 8; i++) {
    float a = uTime - uRip[i].z; if (a < 0. || a > 6. || uRip[i].w == 0.) continue;
    float r = length(p - uRip[i].xy), front = a * 11.;
    float x = r - front;
    y += uRip[i].w * exp(-x * x * .09) * cos(x * 1.05) * exp(-a * .85) * smoothstep(0., 1.5, r + a * 6.) / (1. + r * .035);
  }
  return y;
}
float ground(vec2 p){ return hills(p) + swell(p) + ripple(p); }
`;

const VERT = /* glsl */ `
in vec2 aSign; in float aInk;
in vec4 iPos; in vec4 iDat; in float iPress;
uniform float uTime;
out vec3 vW, vN, vL; out vec2 vUv; out float vInk; flat out vec4 vDat; flat out vec2 vHalf; out float vPress;
${TERRAIN}
void main(){
  float bs = 1. + iDat.w; vec2 c = iPos.xy, h = iPos.zw - ${GAP.toFixed(3)} - ${R.toFixed(3)} * bs;
  vec3 p = vec3(aSign.x * h.x + position.x * bs, position.y, aSign.y * h.y + position.z * bs);
  float y = ground(c), e = .6;
  vec2 g = vec2(ground(c + vec2(e, 0.)) - y, ground(c + vec2(0., e)) - y) / e * .8;
  vL = p; vInk = aInk; vDat = iDat; vHalf = iPos.zw; vPress = iPress;
  vec3 n = normalize(vec3(normal.x - g.x * normal.y, normal.y, normal.z - g.y * normal.y));
  p.y += y + dot(g, p.xz) - iPress;
  p.xz += c;
  vUv = p.xz - c;
  vW = p; vN = n;
  gl_Position = projectionMatrix * viewMatrix * vec4(p, 1.);
}`;

const FRAG = /* glsl */ `
centroid in vec3 vW, vN, vL; centroid in vec2 vUv; centroid in float vInk; flat in vec4 vDat; flat in vec2 vHalf; centroid in float vPress;
uniform sampler2D uAtlas; uniform float uLegend, uFar, uFocusK; uniform vec3 uFocus;
out vec4 o;
void main(){
  vec3 N = normalize(vN), V = normalize(cameraPosition - vW);
  Mat m; m.emit = vec3(0.); m.sss = .3; m.coat = .35; m.rough = .46;
  float id = vDat.x;
  vec3 face = id < .5 ? SAGE : id < 1.5 ? CREAM : id < 2.5 ? ORANGE : SAGE * vec3(.86, .93, .86);
  face *= .93 + .12 * vDat.z;
  float dist = length(cameraPosition - vW);
  // 俯看时只让功能键那一块清楚，四周退成一片安静的底
  float quiet = uFocusK * smoothstep(uFocus.z, uFocus.z + 1.6, max(abs(vW.x - uFocus.x), abs(vW.z - uFocus.y)));
  face = mix(face, SAGE * .97, quiet);
  if (vInk > .5) {
    m.alb = mix(INK * 1.15, SAGE * .5, quiet * .86); m.rough = .38; m.coat = .5; m.sss = 0.;
    m.ao = smoothstep(-.55, .36, vL.y);
    m.emit = uBack * exp(-max(vL.y + .05, 0.) * 5.2) * 1.5;
  } else {
    m.alb = face;
    m.ao = mix(.35, 1., smoothstep(.30, .58, vL.y)) * (1. - .45 * sat(vPress * 2.2));
    if (vL.y < .4) m.alb = mix(mix(INK, SAGE * .5, quiet * .86), m.alb, smoothstep(.34, .42, vL.y));
    #ifdef LEGEND
    if (vDat.y >= 0. && vL.y > .55) {
      float col = mod(vDat.y, 8.), row = floor(vDat.y / 8.);
      float s = .92; vec2 q = vec2(vUv.x, vUv.y) / s + .5;
      if (q.x > 0. && q.x < 1. && q.y > 0. && q.y < 1.) {
        float a = texture(uAtlas, (vec2(col, row) + q) / 8.).r;
        a *= uLegend * (1. - .86 * quiet);
        m.alb = mix(m.alb, INK, a * .92);
        m.emit += uBack * a * 1.1;
      }
    }
    #endif
    m.emit += uBack * face * .05 * smoothstep(.58, .3, vL.y);
  }
  m.rough = mix(m.rough, .75, smoothstep(14., 60., dist)); m.coat *= 1. - smoothstep(16., 50., dist);
  float sh = shadowAt(vW, N);
  vec3 c = lit(m, N, V, vW, sh);
  o = vec4(fogged(c, vW), 0.);
}`;

const DEPTH = /* glsl */ `
in vec2 aSign; in vec4 iPos, iDat; in float iPress; uniform float uTime;
${TERRAIN}
void main(){
  float bs = 1. + iDat.w; vec2 c = iPos.xy, h = iPos.zw - ${GAP.toFixed(3)} - ${R.toFixed(3)} * bs;
  vec3 p = vec3(aSign.x * h.x + position.x * bs, position.y, aSign.y * h.y + position.z * bs);
  p.y += ground(c) - iPress; p.xz += c;
  gl_Position = projectionMatrix * viewMatrix * vec4(p, 1.);
}`;

function atlas(font) {
  const c = document.createElement('canvas');
  c.width = c.height = 2048;
  const g = c.getContext('2d');
  g.fillStyle = '#fff';
  g.textAlign = 'center';
  g.textBaseline = 'middle';
  GLYPHS.forEach((s, i) => {
    const x = (i % 8) * 256 + 128, y = Math.floor(i / 8) * 256 + 132;
    g.font = `900 ${s.length > 1 ? 58 : 112}px ${font}`;
    g.fillText(s, x, y);
  });
  const t = new THREE.CanvasTexture(c);
  t.anisotropy = 8;
  t.flipY = false;
  return t;
}

export class Keys {
  // holes：[x0, z0, x1, z1] 不铺键的地方；special：单独摆的大键 {x, z, w, d, color}
  constructor({ font, holes, special, area, far = 1 }) {
    this.group = new THREE.Group();
    this.rip = Array.from({ length: 8 }, () => new THREE.Vector4(0, 0, -99, 0));
    this.ripAt = 0;
    const keys = [];
    let seed = 7;
    const rnd = () => ((seed = (seed * 16807) % 2147483647) / 2147483647);
    const [X0, Z0, X1, Z1] = area;
    for (let z = Z0; z < Z1; z++) {
      const row = ((z % 5) + 5 + 3) % 5; // z=0 那排是空格排的上一排，别的都顺着来
      const block = Math.floor((z + 3) / 5);
      let x = X0 - 15 + ((block * 37) % 15);
      while (x < X1) {
        for (const [w, s] of ROWS[row]) {
          const parts = [[x, x + w]];
          for (const [hx0, hz0, hx1, hz1] of holes) {
            if (z + 0.5 <= hz0 || z + 0.5 >= hz1) continue;
            for (let i = parts.length - 1; i >= 0; i--) {
              const [a, b] = parts[i];
              if (b <= hx0 || a >= hx1) continue;
              parts.splice(i, 1);
              if (a < hx0) parts.push([a, hx0]);
              if (b > hx1) parts.push([hx1, b]);
            }
          }
          for (const [a, b] of parts) {
            if (b - a < 0.5 || b < X0 || a > X1) continue;
            const r = rnd();
            keys.push({ x: (a + b) / 2, z: z + 0.5, w: b - a, d: 1, color: r < 0.035 ? 1 : r < 0.05 ? 2 : r < 0.2 ? 3 : 0, glyph: b - a > 0.95 ? GLYPHS.indexOf(s) : -1 });
          }
          x += w;
        }
      }
    }
    this.special = special.map((s) => {
      const k = { glyph: -1, color: 2, ...s };
      keys.push(k);
      return k;
    });

    // 分块：视锥剔除 + 按距离换精度
    const CX = 16, CZ = 10, chunks = new Map();
    keys.forEach((k) => {
      const id = Math.floor(k.x / CX) + ',' + Math.floor(k.z / CZ);
      if (!chunks.has(id)) chunks.set(id, []);
      chunks.get(id).push(k);
    });
    const hi = capGeometry([INK_RING, FACE_RING], 5), lo = capGeometry([INK_LOW, FACE_LOW], 2), far0 = capGeometry([FAR_RING], 0);
    const uniforms = { uAtlas: { value: atlas(font) }, uLegend: { value: 1 }, uFar: { value: far }, uRip: { value: this.rip }, uFocus: { value: new THREE.Vector3() }, uFocusK: { value: 0 } };
    this.uniforms = uniforms;
    this.matHi = makeMat({ vertexShader: VERT, fragmentShader: FRAG, uniforms, defines: { LEGEND: 1 } });
    this.matLo = makeMat({ vertexShader: VERT, fragmentShader: FRAG, uniforms, defines: { SHADOW_TAPS: 4 } });
    this.depth = depthMat(DEPTH, { uRip: uniforms.uRip });
    this.chunks = [];
    for (const list of chunks.values()) {
      const n = list.length, iPos = new Float32Array(n * 4), iDat = new Float32Array(n * 4), press = new Float32Array(n);
      let cx = 0, cz = 0;
      list.forEach((k, i) => {
        iPos.set([k.x, k.z, k.w / 2, k.d / 2], i * 4);
        iDat.set([k.color, k.glyph, rnd(), k.big || 0], i * 4);
        cx += k.x / n;
        cz += k.z / n;
      });
      const attrs = {
        iPos: new THREE.InstancedBufferAttribute(iPos, 4),
        iDat: new THREE.InstancedBufferAttribute(iDat, 4),
        iPress: new THREE.InstancedBufferAttribute(press, 1).setUsage(THREE.DynamicDrawUsage),
      };
      const geos = [hi, lo, far0].map((g) => {
        const geo = new THREE.InstancedBufferGeometry();
        for (const a of ['position', 'normal', 'aSign', 'aInk']) geo.setAttribute(a, g.attributes[a]);
        geo.setIndex(g.index);
        for (const a in attrs) geo.setAttribute(a, attrs[a]);
        geo.instanceCount = n;
        geo.boundingSphere = new THREE.Sphere(new THREE.Vector3(cx, 4, cz), 15);
        return geo;
      });
      const mesh = new THREE.Mesh(geos[0], this.matHi);
      this.group.add(mesh);
      const c = { mesh, geos, list, press, vel: new Float32Array(n), attr: attrs.iPress, cx, cz, live: false };
      list.forEach((k, i) => ((k.chunk = c), (k.i = i)));
      this.chunks.push(c);
    }
  }

  ripple(x, z, amp, time) {
    this.rip[this.ripAt].set(x, z, time, amp);
    this.ripAt = (this.ripAt + 1) % 8;
  }

  // 指针把附近的键压下去；held 是正被按住的大键
  update(dt, cam, pointer, detail) {
    const k = 260, damp = 17;
    dt = Math.min(dt, 1 / 40);
    for (const c of this.chunks) {
      const d = Math.hypot(c.cx - cam.x, c.cz - cam.z, cam.y * 0.6);
      const near = d < detail;
      c.mesh.geometry = c.geos[near ? 0 : d < detail * 1.5 ? 1 : 2];
      c.mesh.material = near ? this.matHi : this.matLo;
      c.near = near;
      const touch = pointer && Math.hypot(c.cx - pointer.x, c.cz - pointer.z) < 16;
      if (!touch && !c.live && !c.list.held) continue;
      let live = false;
      for (let i = 0; i < c.list.length; i++) {
        const key = c.list[i];
        let target = key.hold || 0;
        if (touch && !key.fixed) {
          const dx = Math.max(Math.abs(key.x - pointer.x) - key.w / 2 + 0.5, 0), dz = Math.max(Math.abs(key.z - pointer.z) - key.d / 2 + 0.5, 0);
          target = Math.max(target, 0.34 * Math.exp(-(dx * dx + dz * dz) * 0.62) * pointer.force);
        }
        const a = (target - c.press[i]) * k - c.vel[i] * damp;
        c.vel[i] += a * dt;
        c.press[i] += c.vel[i] * dt;
        if (Math.abs(c.vel[i]) > 1e-3 || Math.abs(target - c.press[i]) > 1e-3) live = true;
      }
      c.live = live || touch;
      c.attr.needsUpdate = true;
    }
  }

  // 投影时换成最省的那档
  shadowPass(on) {
    for (const c of this.chunks) {
      if (on) (c.g = c.mesh.geometry), (c.mesh.geometry = c.geos[c.near ? 1 : 2]);
      else c.mesh.geometry = c.g;
    }
  }

  pressOf(key) {
    return key.chunk.press[key.i];
  }
}
