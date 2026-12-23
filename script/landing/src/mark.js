// 图标浮雕：tools/mark.py 从图标原图拆出来的 14 层，加上柜台，组成会动的松鼠键帽。
import * as THREE from 'three';
import { makeMat, depthMat, SAGE, CREAM, ORANGE, INK } from './env.js';

const PX = 9.2 / 715; // 图标像素 → 世界单位，键帽高 9.2u
const CX = 452, CY = 936; // 键帽底边中点
const BASE = { sage: SAGE, cream: CREAM, orange: ORANGE, ink: INK };

const VERT = /* glsl */ `
in float aAo, aSide; in vec3 aPx;
uniform vec4 uUv; uniform vec3 uBend; uniform float uJig, uTime, uTail; uniform vec2 uBlink;
centroid out vec3 vW, vN, vT, vB, vP; centroid out vec2 vUv; centroid out float vAo, vSide;
void main(){
  vec3 p = position, n = normal;
  // 尾巴：越往上摆得越多
  if (uTail != 0.) { float k = clamp((p.y - 1.2) / 6., 0., 1.); p.x += sin(k * 2.4) * uTail * k; p.z += sin(uTime * .9 + k * 2.) * .12 * k; }
  if (uJig != 0.) { float w = uJig * sin(p.y * 1.4 + uTime * 21.); p.x += w * .12 * p.y * .12; p.z += n.z * w * .22; }
  vP = aPx; vUv = aPx.xy * uUv.xy + uUv.zw; vAo = aAo; vSide = aSide;
  mat3 r = mat3(modelMatrix);
  vN = normalize(r * n); vT = normalize(r * vec3(1., 0., 0.)); vB = normalize(r * vec3(0., -1., 0.));
  vec4 w = modelMatrix * vec4(p, 1.); vW = w.xyz;
  gl_Position = projectionMatrix * viewMatrix * w;
}`;

const FRAG = /* glsl */ `
centroid in vec3 vW, vN, vT, vB, vP; centroid in vec2 vUv; centroid in float vAo, vSide;
uniform sampler2D uTex; uniform vec3 uBase; uniform float uGlowUp, uPlain; uniform vec2 uTexel;
out vec4 o;
float ds(vec2 uv, int c){ return texture(uTex, uv)[c]; }
void main(){
  vec3 N = normalize(vN), V = normalize(cameraPosition - vW);
  Mat m; m.emit = vec3(0.); m.sss = .55; m.coat = .55; m.rough = .42; m.ao = vAo;
  vec3 t = texture(uTex, vUv).rgb;
  float s = t.r * 40. - 24., c = t.g * 40. - 20., e = t.b * 40. - 20.;
  float w = min(fwidth(s) * .75 + .02, 6.), inkK = uPlain > .5 ? 1. : 1. - smoothstep(-w, w, s);
  float wc = fwidth(c) * .75 + .02, we = fwidth(e) * .75 + .02;
  float ck = smoothstep(-wc, wc, c), ek = smoothstep(-we, we, e);
  vec3 face = mix(uBase, CREAM, ck);
  face = mix(face, EARC, ek);
  if (vSide > .5) { m.alb = INK; m.rough = .36; m.coat = .6; m.sss = 0.; }
  else {
    // 墨线是一根圆胶条，色面在胶条之间鼓起来：法线由距离场的坡度决定
    float h = 1.6 * uTexel.x;
    vec2 g = vec2(ds(vUv + vec2(h, 0.), 0) - ds(vUv - vec2(h, 0.), 0), ds(vUv + vec2(0., h * uTexel.y / uTexel.x), 0) - ds(vUv - vec2(0., h * uTexel.y / uTexel.x), 0));
    vec2 gc = vec2(ds(vUv + vec2(h, 0.), 1) - ds(vUv - vec2(h, 0.), 1), ds(vUv + vec2(0., h * uTexel.y / uTexel.x), 1) - ds(vUv - vec2(0., h * uTexel.y / uTexel.x), 1));
    float gl = length(g), glc = length(gc);
    vec2 dir = gl > 1e-4 ? g / gl : vec2(0.);
    float live = smoothstep(.01, .04, gl) * (1. - uPlain);
    float q = clamp((s + 10.) / 10., -1., 1.);
    float cord = -q / sqrt(max(1.04 - q * q, .04)) * .62;     // 胶条截面
    float pillow = 1.15 * exp(-max(s, 0.) / 5.5);              // 色面边缘
    float slope = mix(pillow, cord, inkK) * live;
    N = normalize(N - (vT * dir.x + vB * dir.y) * slope);
    if (glc > .01) N = normalize(N - (vT * gc.x + vB * gc.y) / glc * .34 * exp(-c * c * .06) * (1. - inkK));
    m.alb = mix(face, INK, inkK);
    m.ao *= mix(1. - .5 * exp(-max(s, 0.) / 3.2) * live, 1., inkK);
    m.coat = mix(.42, .75, inkK); m.rough = mix(.44, .30, inkK); m.sss = mix(.55, 0., inkK);
  }
  float sh = shadowAt(vW, normalize(vN));
  vec3 col = lit(m, N, V, vW, sh);
  col += uGlowUp * ORANGE * .6 * inkK;
  o = vec4(fogged(col, vW), 0.);
}`;

const DEPTH = /* glsl */ `
uniform float uTail, uTime;
void main(){ vec3 p = position;
  if (uTail != 0.) { float k = clamp((p.y - 1.2) / 6., 0., 1.); p.x += sin(k * 2.4) * uTail * k; }
  gl_Position = projectionMatrix * viewMatrix * modelMatrix * vec4(p, 1.); }`;

const at = (x, y, z) => new THREE.Vector3((x - CX) * PX, (CY - y) * PX, z * PX);

export class Mark {
  constructor(buffer, texture, sun) {
    texture.colorSpace = THREE.NoColorSpace;
    texture.flipY = false;
    texture.anisotropy = 8;
    this.group = new THREE.Group();
    const dv = new DataView(buffer), len = dv.getUint32(0, true);
    const layers = JSON.parse(new TextDecoder().decode(new Uint8Array(buffer, 4, len)));
    let off = 4 + len;
    const shared = { uTex: { value: texture }, uTexel: { value: new THREE.Vector2(1 / 1024, 1 / texture.image.height) }, uJig: { value: 0 } };
    this.jig = shared.uJig;
    this.tail = { value: 0 };
    // 各组绕自己的支点转
    const pivots = { body: at(445, 783, 100), arm: at(262, 700, 80), tail: at(822, 800, -110), bubble: at(262, 338, 60), eyeL: at(318, 520, 66), eyeR: at(469, 556, 66), nose: at(379, 571, 66) };
    this.parts = {};
    const part = (name, parent) => {
      const g = new THREE.Group();
      g.position.copy(pivots[name]);
      g.userData.pivot = pivots[name].clone();
      if (parent) g.position.sub(parent.userData.pivot);
      (parent || this.group).add(g);
      return (this.parts[name] = g);
    };
    part('body');
    part('arm');
    part('tail');
    part('bubble');
    for (const e of ['eyeL', 'eyeR', 'nose']) part(e, this.parts.body);
    const home = { body: 'body', arm: 'arm', held: 'arm', tail: 'tail', bubble: 'bubble', eyeL: 'eyeL', eyeR: 'eyeR', nose: 'nose' };
    const depth = depthMat(DEPTH, { uTail: { value: 0 } });
    this.meshes = {};
    for (const l of layers) {
      const q = new Int16Array(buffer, off, l.nv * 8);
      off += l.nv * 16;
      const idx = new Uint16Array(buffer, off, l.nt * 3);
      off += Math.ceil((l.nt * 6) / 4) * 4;
      const pos = new Float32Array(l.nv * 3), nor = new Float32Array(l.nv * 3), px = new Float32Array(l.nv * 3), ao = new Float32Array(l.nv), side = new Float32Array(l.nv);
      const parent = home[l.name] ? this.parts[home[l.name]] : this.group, pv = parent.userData.pivot || new THREE.Vector3();
      for (let i = 0; i < l.nv; i++) {
        const x = q[i * 8] / 16, y = q[i * 8 + 1] / 16, z = q[i * 8 + 2] / 16;
        px.set([x, y, z], i * 3);
        pos.set([(x - CX) * PX - pv.x, (CY - y) * PX - pv.y, z * PX - pv.z], i * 3);
        ao[i] = q[i * 8 + 3] / 255;
        side[i] = q[i * 8 + 4];
        nor.set([q[i * 8 + 5] / 32767, q[i * 8 + 6] / 32767, q[i * 8 + 7] / 32767], i * 3);
      }
      const g = new THREE.BufferGeometry();
      g.setAttribute('position', new THREE.BufferAttribute(pos, 3));
      g.setAttribute('normal', new THREE.BufferAttribute(nor, 3));
      g.setAttribute('aPx', new THREE.BufferAttribute(px, 3));
      g.setAttribute('aAo', new THREE.BufferAttribute(ao, 1));
      g.setAttribute('aSide', new THREE.BufferAttribute(side, 1));
      g.setIndex(new THREE.BufferAttribute(idx, 1));
      g.computeBoundingSphere();
      g.boundingSphere.radius += 1;
      const tail = l.name === 'tail';
      const mat = makeMat({
        vertexShader: VERT,
        fragmentShader: FRAG,
        uniforms: { ...shared, uUv: { value: new THREE.Vector4(...l.uv) }, uBase: { value: BASE[l.base] }, uPlain: { value: l.base === 'ink' ? 1 : 0 }, uGlowUp: { value: 0 }, uTail: tail ? this.tail : { value: 0 } },
      });
      const m = new THREE.Mesh(g, mat);
      parent.add(m);
      this.meshes[l.name] = m;
      if (!/^(mark|eye|nose)/.test(l.name)) sun.add(m, tail ? depthMat(DEPTH, { uTail: this.tail }) : depth);
    }
    // 柜台：正面看就是图标里身子下面那条黑线
    const shelf = new THREE.BoxGeometry(1, 1, 1, 1, 1, 1);
    const w = 560 * PX, h = 20 * PX, d = 200 * PX;
    const round = new THREE.ExtrudeGeometry(pill(w, h), { depth: d - 0.12, bevelEnabled: true, bevelSize: 0.05, bevelThickness: 0.06, bevelSegments: 4, curveSegments: 12 });
    round.translate(0, 0, 0.06);
    shelf.dispose();
    const n = round.attributes.position.count;
    round.setAttribute('aPx', new THREE.BufferAttribute(new Float32Array(n * 3), 3));
    round.setAttribute('aAo', new THREE.BufferAttribute(new Float32Array(n).fill(0.9), 1));
    round.setAttribute('aSide', new THREE.BufferAttribute(new Float32Array(n).fill(1), 1));
    const sm = new THREE.Mesh(round, this.meshes.markA.material);
    sm.position.copy(at(483, 783, 0));
    this.group.add(sm);
    sun.add(sm, depth);
    this.look = new THREE.Vector2();
    this.lookV = new THREE.Vector2();
    this.jigV = 0;
    this.jigX = 0;
    this.blinkAt = 2;
    this.wave = 0;
    this.happy = 0;
  }

  boop() {
    this.jigV += 9;
    this.happy = 1.1;
  }

  // to：鼠标相对松鼠的方向 -1..1
  update(t, dt, to, calm) {
    dt = Math.min(dt, 1 / 30);
    for (const k of ['x', 'y']) {
      const a = (to[k] - this.look[k]) * 46 - this.lookV[k] * 10;
      this.lookV[k] += a * dt;
      this.look[k] += this.lookV[k] * dt;
    }
    this.jigV += (-this.jigX * 190 - this.jigV * 7.5) * dt;
    this.jigX += this.jigV * dt;
    this.wave = Math.max(0, this.wave - dt * 0.9);
    this.happy = Math.max(0, this.happy - dt);
    const { body, arm, bubble, eyeL, eyeR, nose } = this.parts, lx = this.look.x, ly = this.look.y, idle = calm ? 0 : 1;
    const breath = Math.sin(t * 1.7) * 0.011 * idle;
    body.rotation.set(-ly * 0.1, lx * 0.2, -lx * 0.045 + Math.sin(t * 0.8) * 0.008 * idle);
    body.scale.set(1 - breath * 0.6 - this.jigX * 0.05, 1 + breath + this.jigX * 0.09, 1 + breath + this.jigX * 0.02);
    arm.rotation.set(0, lx * 0.1, Math.sin(t * 1.3) * 0.03 * idle + Math.sin(t * 9) * 0.16 * this.wave + ly * 0.03);
    this.tail.value = (Math.sin(t * 1.15) * 0.2 + Math.sin(t * 2.7 + 1) * 0.05) * idle + lx * -0.12 + this.jigX * 0.3;
    bubble.rotation.set(Math.sin(t * 0.9) * 0.03 * idle, lx * 0.12, Math.sin(t * 1.1) * 0.025 * idle);
    bubble.position.y = bubble.userData.pivot.y + Math.sin(t * 1.4) * 0.05 * idle;
    // 五官比头动得多一点，转头就有了
    for (const [g, k] of [[eyeL, 1], [eyeR, 1], [nose, 1.5]]) {
      const p = g.userData.pivot, b = body.userData.pivot;
      g.position.set(p.x - b.x + lx * 0.13 * k, p.y - b.y + ly * 0.1 * k, p.z - b.z - Math.abs(lx) * 0.05);
    }
    if (t > this.blinkAt) this.blinkAt = t + 2.2 + Math.random() * 3.4;
    const left = this.blinkAt - t, blink = left < 0.16 ? Math.abs(left - 0.08) / 0.08 : 1, shut = this.happy > 0 ? 0.16 : 1;
    const sy = Math.max(0.1, Math.min(blink, shut));
    eyeL.scale.y = eyeR.scale.y = sy;
    this.jig.value = this.jigX * 0.6;
  }
}

function pill(w, h) {
  const s = new THREE.Shape(), r = h / 2 - 0.05, x = w / 2 - h / 2;
  s.absarc(x, 0, r, -Math.PI / 2, Math.PI / 2);
  s.absarc(-x, 0, r, Math.PI / 2, (3 * Math.PI) / 2);
  s.closePath();
  return s;
}
