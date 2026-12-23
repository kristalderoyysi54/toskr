// 卡片群：每张卡都是一条还没送出去的消息。位置和速度在 GPU 里算：追队形、受风、躲开标题和鼠标。
import * as THREE from 'three';
import { makeMat, depthMat, U } from './env.js';
import { quad } from './post.js';

const HASH = /* glsl */ `
vec4 h4(float n){ vec4 p = fract(vec4(n) * vec4(.1031, .1030, .0973, .1099)); p += dot(p, p.wzxy + 33.33); return fract((p.xxyz + p.yzzw) * p.zywx); }
`;

// 五种队形。uP：0 松鼠 1 面板 2 AI 窗口 3 融合外框 4 键盘中心
const SIM = /* glsl */ `
precision highp float;
uniform sampler2D uPos, uVel;
uniform float uTime, uDt, uMix, uWind, uCalm, uSpeed;
uniform int uA, uB;
uniform vec3 uP[5], uRayO, uRayD, uRayV, uCamR, uCamU;
uniform mat4 uVP; uniform vec4 uClear; uniform float uClearK;
uniform vec4 uBurst, uSpin, uFront; uniform vec3 uPack; uniform float uFly; uniform vec3 uTilt, uHand; uniform float uFrontW, uPop;
layout(location = 0) out vec4 oPos; layout(location = 1) out vec4 oVel;
${HASH}
vec2 gauss(vec2 u){ return sqrt(-2. * log(u.x * .98 + .01)) * vec2(cos(6.2832 * u.y), sin(6.2832 * u.y)); }

vec3 swarm(vec4 r, vec4 q, float t){ // 一条螺旋长带：从天边转进来，越转越紧，最后落进松鼠手里那张卡
  float arm = r.w < .62 ? 0. : r.w < .9 ? 1. : 2.;
  float u = pow(fract(r.x + t * (.016 + .004 * arm) * uSpeed), .86), e = pow(u, .9);
  float R = mix(uSpin.x, uSpin.y, e), th = uSpin.z + (1. - u) * (uSpin.w + arm * 2.35);
  vec2 g = gauss(r.yz) * mix(1.9, .22, e) * (.45 + .55 * sin(u * 19. + arm * 2.) * sin(u * 7. - t * .1) + .35);
  if (arm > 1.5) g *= 2.6;
  vec3 c = vec3(cos(th) * (R + g.x), 0., sin(th) * (R + g.x) * .92);
  c.y = -c.z * uTilt.x + c.x * uTilt.y + g.y * .75 + sin(th * 2. + t * .2) * .5;
  vec3 end = uHand - uP[0] - vec3(0., uTilt.z, 0.);
  c = mix(c, end, smoothstep(.86, 1., u));
  return uP[0] + vec3(0., uTilt.z, 0.) + c;
}
vec3 stream(vec4 r, vec4 q, float t){ // 从四面八方流进松鼠怀里
  float k = floor(r.w * 6.), u = fract(r.x + t * .05 * uSpeed), a = k * 1.05 + 1.9;
  vec3 far = vec3(cos(a) * 34., 9. + 5. * sin(k * 2.3), sin(a) * 24. - 6.);
  vec3 mid = vec3(cos(a + .9) * 13., 11. + sin(k) * 3., sin(a + .9) * 10. + 2.);
  vec3 end = vec3(-3.6, 1.2, 1.8);
  float e = u * u * (3. - 2. * u);
  vec3 c = mix(mix(far, mid, e), mix(mid, end, e), e);
  vec2 g = gauss(r.yz) * (1.6 * (1. - e) + .12);
  return uP[0] + c + vec3(g.x, g.y, g.x * .5);
}
vec3 lattice(vec4 r, vec4 q, float id, float t){ // 排好队：一个方阵立在键盘上，一直排到天边
  float n = mod(id, 80.), m = floor(id / 80.);
  vec3 c = vec3((n - 39.5) * 1.55, 0., -7. - m * 2.7);
  c.y = 1.75 + max(0., sin(c.x * .16 + c.z * .1 - t * 1.1)) * 1.1;
  return vec3(uP[1].x, 0., uP[1].z) + c;
}
vec3 launch(vec4 r, vec4 q, float t){ // 送出去：大多数在落日前盘旋，一小串跟着消息钻进输入框
  if (q.w > .03) {
    float k = floor(r.w * 5.), th = r.x * 6.2832 + t * (.035 + .01 * k) * uSpeed, R = 30. + k * 7.; vec2 g = gauss(r.yz) * 1.3;
    return uP[2] + vec3(cos(th) * R * 1.35 - 8. + g.x, 12. + k * 2.4 + sin(th * 2. + k * 1.3 + t * .12) * 5. + g.y, -26. - sin(th) * R * .5 + g.x);
  }
  vec3 B = uP[2] + vec3(-1., -3.6, .8), M = mix(uPack, B, .45) + vec3(0., 5.5, 5.);
  float u = clamp(uFly * 1.7 - .12 - r.x * .55, 0., 1.); u = u * u * (3. - 2. * u);
  vec3 c = mix(mix(uPack, M, u), mix(M, B, u), u);
  return c + (vec3(r.y, r.z, r.w) - .5) * sin(u * 3.1416) * 3.4 - vec3(0., .3, 1.6) * (1. - u);
}
// 沿圆角方框走：l 是走过的路程，内核方块半边长 4.8
vec2 track(float l, float r){
  const float K = 4.8; float L = 2. * K, C = 1.5708 * r, k = floor(l / (L + C)), u = l - k * (L + C); vec2 p;
  if (u < L) p = vec2(K + r, u - K); else { float t = (u - L) / r; p = vec2(K, K) + vec2(cos(t), sin(t)) * r; }
  float c = cos(k * 1.5708), n = sin(k * 1.5708); return mat2(c, n, -n, c) * p;
}
vec3 sunk(vec4 r){ return uP[4] + vec3((r.x - .5) * 60., -9., (r.y - .5) * 50.); }
vec3 away(vec4 r){ return uP[4] + vec3((r.x - .5) * 170., -9., -58. - r.y * 70.); } // 功能键盘那两章：从远处沉下去，不从键盘前面穿过
vec3 halo(vec4 r, float id, float t){ // 结尾：两圈卡片绕着功能键走，里外方向相反
  if (id < 34.) { float P = 38.4 + 6.2832 * 2.2; vec2 p = track(mod(id / 34. * P + t * 1.25 * uSpeed, P), 2.2); return uP[4] + vec3(p.x, 1.9, p.y); }
  if (id < 74.) { float P = 38.4 + 6.2832 * 3.55; vec2 p = track(P - mod((id - 34.) / 40. * P + t * 1.05 * uSpeed, P) - 1e-3, 3.55); return uP[4] + vec3(p.x, 1.7, p.y); }
  return away(r);
}
vec3 around(vec4 r, vec4 q, float t){ // 融合：退到远处，像天边的鸟群
  float k = floor(r.w * 4.), th = r.x * 6.2832 + t * (.03 + .008 * k) * uSpeed;
  float R = 46. + k * 6.; vec2 g = gauss(r.yz) * 1.5;
  return uP[3] + vec3(cos(th) * R * 1.2 + g.x, 13. + sin(th * 2. + k + t * .1) * 6. + k * 2.6 + g.y, sin(th) * R * .7 - 22. + g.x);
}
vec3 form(int k, vec4 r, vec4 q, float id, float t){
  vec3 T0;
  if (k == 0) return swarm(r, q, t);
  if (k == 1) return stream(r, q, t);
  if (k == 2) return lattice(r, q, id, t);
  if (k == 3) return launch(r, q, t);
  if (k == 4) return around(r, q, t);
  if (k == 5) return halo(r, id, t);
  T0 = halo(r, id, t); if (id < 74.) T0.y = -2.6; return T0;
}
vec3 curl(vec3 p, float t){
  p *= .23;
  return vec3(sin(p.y * 1.7 + t) + cos(p.z * 1.3 - t * .7), sin(p.z * 1.9 + t * .8) + cos(p.x * 1.1 + t * .5), sin(p.x * 1.5 - t * .6) + cos(p.y * 1.4 + t));
}
void main(){
  ivec2 ij = ivec2(gl_FragCoord.xy);
  vec4 P = texelFetch(uPos, ij, 0), S = texelFetch(uVel, ij, 0);
  float id = float(ij.x + ij.y * textureSize(uPos, 0).x);
  vec4 r = h4(id + 1.7), q = h4(id * 1.37 + 91.2);
  float mk = smoothstep(q.x * .55, q.x * .55 + .45, uMix);
  vec3 a = form(uA, r, q, id, uTime), T = a;
  if (uA != uB) T = mix(a, form(uB, r, q, id, uTime), mk);
  vec3 p = P.xyz, v = S.xyz;
  float pt = uTime - uPop; bool pop = pt > 0. && pt < 4. && uB == 5 && id >= 74.;
  if (pop && pt < .06 && distance(p, uP[4]) > 40.) { p = sunk(r); v = vec3(0.); } // 喷之前先挪到键盘底下
  if (pop) T = sunk(r);
  float ordA = uA == 2 ? 1. : uA == 5 && id < 74. ? -1. : 0., ordB = uB == 2 ? 1. : uB == 5 && id < 74. ? -1. : 0., ord = mix(ordA, ordB, mk), oa = abs(ord); // 1 排队，-1 平放着转圈
  float fast = mix(uA == 3 ? 1. : 0., uB == 3 ? 1. : 0., mk);
  if (P.w < .5) { oPos = vec4(T, 1.); oVel = vec4(0., 0., 0., ord); return; }
  // 循环队形从终点跳回起点时直接搬过去，不拉一条长线
  if (distance(T, p) > 14. && uA == uB) { oPos = vec4(T, 1.); oVel = vec4(v * .2, ord); return; }
  float ks = mix(5.5, 14., max(oa, fast)), kd = mix(3.2, 6., max(oa, fast));
  vec3 acc = (T - p) * ks - v * kd + curl(p, uTime * .6) * (1. - oa) * 2.6 * uCalm;

  // 鼠标是一阵风：沿视线推开，跟着手势带走
  vec3 d = p - uRayO; float along = dot(d, uRayD); vec3 off = d - uRayD * along;
  float rad = .055 * along + .8, k = exp(-dot(off, off) / (rad * rad));
  acc += (normalize(off + 1e-4) * (14. + 10. * length(uRayV)) + uRayV * 26.) * k * uWind;
  // 结尾点下载：卡片从键盘底下一起喷上来
  if (pop) { float k2 = smoothstep(q.y * .35, q.y * .35 + .12, pt) * (1. - smoothstep(1.2 + q.y, 2.6 + q.y, pt)); T += vec3((r.x - .5) * 26., 11. + 26. * r.w, (r.y - .5) * 22.) * k2; acc = (T - p) * 16. - v * 5.; }
  // 点一下：冲击波
  float bt = uTime - uBurst.w;
  if (bt > 0. && bt < 1.4) { vec3 b = p - uBurst.xyz; float br = length(b); acc += b / (br + .3) * 210. * exp(-pow(br - bt * 22., 2.) * .06) * exp(-bt * 2.2); }

  // 标题是风里的礁石：卡片从它四周绕过去
  if (uClearK > 0. && ord > -.5) {
    vec4 c = uVP * vec4(p, 1.);
    if (c.w > 0.) {
      vec2 s = c.xy / c.w, h = uClear.zw, m = s - uClear.xy;
      vec2 e = h - abs(m);
      if (e.x > -.12 && e.y > -.12) {
        float u = smoothstep(-.12, .18, min(e.x, e.y));
        float up = m.y > 0. ? 1. : -1.;
        acc += (uCamU * up + uCamR * .25 * sign(m.x)) * u * 26. * uClearK * c.w * .09;
      }
    }
  }
  if (uFrontW > 0.) {
    vec4 c = uVP * vec4(p, 1.);
    if (c.w > 0. && c.w < uFrontW) {
      vec2 m = c.xy / c.w - uFront.xy, e = uFront.zw - abs(m);
      if (min(e.x, e.y) > -.1) acc += (e.x < e.y ? uCamR * sign(m.x) : uCamU * -1.) * smoothstep(-.1, .1, min(e.x, e.y)) * 60.;
    }
  }
  v += acc * uDt;
  float sp = length(v), lim = mix(16. + distance(T, p) * 1.1, 60., fast); if (sp > lim) v *= lim / sp;
  p += v * uDt;
  oPos = vec4(p, 1.); oVel = vec4(v, pop ? -.66 : ord); // 喷上来的多数正面朝上，从正上方看才像卡片
}`;

const CARD_FRAG = /* glsl */ `
float bar(vec2 p, vec2 c, vec2 h, float w){ vec2 q = abs(p - c) - h + h.y; float d = length(max(q, 0.)) + min(max(q.x, q.y), 0.) - h.y; return smoothstep(w, -w, d); }
float rbox(vec2 p, vec2 h, float r){ vec2 q = abs(p) - h + r; return length(max(q, 0.)) + min(max(q.x, q.y), 0.) - r; }
// p：卡面坐标（半宽 .5 × 半高 .36）
vec4 face(vec2 p, vec4 r, float w){
  float d = rbox(p, vec2(.5, .36), .1);
  float inkK = smoothstep(-w, w, d + .052);
  vec3 paper = r.x < .10 ? ORANGE : r.x < .24 ? SAGE : CREAM;
  vec3 c = paper; float det = smoothstep(.09, .03, w), t = 0.;
  if (r.y < .62) { for (int i = 0; i < 4; i++) { float f = fract(r.z * 7.31 * float(i + 2) + r.w); float hw = i == 3 ? .1 + .1 * f : .24 + .12 * f; t = max(t, bar(p, vec2(-.37 + hw, .19 - float(i) * .125), vec2(hw, .026), w)); } c = mix(c, INK, t * (r.z < .4 ? .55 : .34) * det); }
  else if (r.y < .82) { float b = smoothstep(w, -w, rbox(p - vec2(0., .02), vec2(.37, .22), .05)); vec3 im = mix(SAGE * .8, ORANGE, smoothstep(w, -w, length(p - vec2(.17, .09)) - .075)); im = mix(im, SAGE * .45, smoothstep(w, -w, p.y + .06 - .12 * sin(p.x * 9. + r.z * 6.))); c = mix(c, im, b * det); }
  else { for (int i = 0; i < 4; i++) { float f = fract(r.z * 5.17 * float(i + 3)); float x0 = -.37 + (i == 1 || i == 2 ? .1 : 0.); float hw = .08 + .15 * f; t = bar(p, vec2(x0 + hw, .19 - float(i) * .125), vec2(hw, .026), w); c = mix(c, i == 1 ? ORANGE * .9 : INK, t * .6 * det); } }
  return vec4(mix(c, INK, inkK), smoothstep(w, -w, d));
}`;

const VERT = /* glsl */ `
in vec2 aSign; in float aFace;
uniform highp sampler2D uPos, uVel; uniform float uSize, uTime, uShow, uFrontW; uniform vec4 uClear, uFront; uniform float uClearK; uniform vec3 uHand, uRing; uniform float uFly, uFlyK;
out vec3 vW, vN; out vec2 vP; flat out vec4 vR; out float vF;
${HASH}
void main(){
  int W = textureSize(uPos, 0).x; ivec2 ij = ivec2(gl_InstanceID % W, gl_InstanceID / W);
  vec4 P = texelFetch(uPos, ij, 0), S = texelFetch(uVel, ij, 0); float id = float(gl_InstanceID);
  vec4 r = h4(id + 1.7), q = h4(id * 1.37 + 91.2); vR = vec4(q.y, q.z, r.x, q.w);
  float ord = max(S.w, 0.), ring = max(-S.w, 0.);
  vec3 v = S.xyz; float sp = length(v);
  vec3 f = normalize(v + vec3(.001, 0., .001) + (r.yzw - .5) * .9), up = normalize(vec3(0., 1., 0.) + (q.xyz - .5) * 1.5);
  vec3 s = normalize(cross(up, f)), n = cross(f, s);
  float fl = sin(uTime * (2.2 + r.y * 2.6) + r.z * 6.28) * .75 + (q.x - .5) * 1.4;
  vec3 n2 = n * cos(fl) + s * sin(fl), s2 = s * cos(fl) - n * sin(fl);
  // 排队时统一朝前
  f = normalize(mix(f, vec3(1., 0., 0.), ord)); n2 = normalize(mix(n2, vec3(0., .04, 1.), ord));
  if (ring > 0.) { vec2 w = P.xz - uRing.xz, e = max(abs(w) - 4.8, 0.); e = e.x + e.y > 1e-3 ? normalize(e) * sign(w) : vec2(1., 0.); f = normalize(mix(f, vec3(e.y, 0., -e.x), ring)); n2 = normalize(mix(n2, vec3(0., 1., 0.), ring)); }
  n2 = normalize(n2 - f * dot(n2, f)); s2 = cross(n2, f);
  float size = uSize * mix(.72 + .56 * r.y, 1.9, max(ord, ring * (id < 74. ? 1. : .5))) * uShow;
  vec4 c = projectionMatrix * viewMatrix * vec4(P.xyz, 1.);
  if (uClearK > 0. && c.w > 0. && (ring < .5 || id >= 74.)) { vec2 e = uClear.zw - abs(c.xy / c.w - uClear.xy); size *= 1. - uClearK * smoothstep(-.02, .12, min(e.x, e.y)); }
  if (c.w > 0. && c.w < uFrontW) { vec2 e = uFront.zw - abs(c.xy / c.w - uFront.xy); size *= 1. - smoothstep(-.03, .05, min(e.x, e.y)); }
  if (uFlyK > 0. && q.w <= .03) size *= .62 * smoothstep(.02, .2, uFly) * smoothstep(1., .94, uFly);
  size *= smoothstep(1.2, 4., c.w) * smoothstep(.8, 5.5, distance(P.xyz, uHand));
  vec3 p = P.xyz + (f * position.x + s2 * position.y + n2 * position.z) * size;
  vP = position.xy; vF = aFace; vW = p; vN = normalize(f * normal.x + s2 * normal.y + n2 * normal.z);
  gl_Position = projectionMatrix * viewMatrix * vec4(p, 1.);
}`;

const FRAG = /* glsl */ `
in vec3 vW, vN; in vec2 vP; flat in vec4 vR; in float vF;
out vec4 o;
${CARD_FRAG}
void main(){
  vec3 N = normalize(vN), V = normalize(cameraPosition - vW);
  Mat m; m.emit = vec3(0.); m.coat = .12; m.rough = .55; m.ao = .95; m.sss = .7;
  if (vF > .5) { float w = max(fwidth(vP.x), fwidth(vP.y)) * .8 + .004; m.alb = face(vP, vR, w).rgb; } else { m.alb = INK; m.sss = 0.; }
  float sh = shadowAt(vW, N);
  vec3 c = lit(m, N, V, vW, sh);
  // 纸背着光会透亮
  c += m.alb * uSunCol * .3 * sat(-dot(N, uSun)) * sh * step(.5, vF);
  o = vec4(fogged(c, vW), 0.);
}`;

function slab() {
  // 圆角薄板：正反两面 + 一圈侧边
  const hx = 0.5, hy = 0.36, r = 0.1, t = 0.028, pts = [];
  for (let c = 0; c < 4; c++)
    for (let k = 0; k <= 3; k++) {
      const a = ((c + k / 3) * Math.PI) / 2;
      pts.push([(c === 0 || c === 3 ? 1 : -1) * (hx - r) + Math.cos(a) * r, (c < 2 ? 1 : -1) * (hy - r) + Math.sin(a) * r, Math.cos(a), Math.sin(a)]);
    }
  const pos = [], nor = [], face = [], idx = [], n = pts.length;
  for (const z of [1, -1]) {
    const b = pos.length / 3;
    pts.forEach((p) => (pos.push(p[0], p[1], z * t), nor.push(0, 0, z), face.push(1)));
    for (let i = 1; i < n - 1; i++) z > 0 ? idx.push(b, b + i, b + i + 1) : idx.push(b, b + i + 1, b + i);
  }
  const b = pos.length / 3;
  pts.forEach((p) => (pos.push(p[0], p[1], t, p[0], p[1], -t), nor.push(p[2], p[3], 0, p[2], p[3], 0), face.push(0, 0)));
  for (let i = 0; i < n; i++) {
    const a = b + i * 2, c = b + ((i + 1) % n) * 2;
    idx.push(a, a + 1, c, c, a + 1, c + 1);
  }
  const g = new THREE.InstancedBufferGeometry();
  g.setAttribute('position', new THREE.Float32BufferAttribute(pos, 3));
  g.setAttribute('normal', new THREE.Float32BufferAttribute(nor, 3));
  g.setAttribute('aFace', new THREE.Float32BufferAttribute(face, 1));
  g.setIndex(idx);
  return g;
}

export class Flock {
  constructor(w, h, sun) {
    const opt = { type: THREE.FloatType, format: THREE.RGBAFormat, minFilter: THREE.NearestFilter, magFilter: THREE.NearestFilter, depthBuffer: false, count: 2 };
    this.a = new THREE.WebGLRenderTarget(w, h, opt);
    this.b = new THREE.WebGLRenderTarget(w, h, opt);
    const v3 = () => new THREE.Vector3();
    this.sim = new THREE.ShaderMaterial({
      glslVersion: THREE.GLSL3,
      vertexShader: 'void main(){ gl_Position = vec4(position.xy, 0., 1.); }',
      fragmentShader: SIM,
      depthTest: false,
      depthWrite: false,
      blending: THREE.NoBlending,
      uniforms: {
        uPos: { value: null }, uVel: { value: null }, uTime: U.uTime, uDt: { value: 0.016 }, uMix: { value: 0 }, uWind: { value: 0 }, uCalm: { value: 1 }, uSpeed: { value: 1 },
        uA: { value: 0 }, uB: { value: 0 }, uP: { value: [v3(), v3(), v3(), v3(), v3()] },
        uRayO: { value: v3() }, uRayD: { value: new THREE.Vector3(0, 0, -1) }, uRayV: { value: v3() }, uCamR: { value: v3() }, uCamU: { value: v3() },
        uVP: { value: new THREE.Matrix4() }, uClear: { value: new THREE.Vector4() }, uClearK: { value: 0 }, uBurst: { value: new THREE.Vector4(0, 0, 0, -9) },
        uSpin: { value: new THREE.Vector4(34, 7.5, -3.3, 9.2) }, uTilt: { value: new THREE.Vector3(0.52, 0.07, 3.6) }, uHand: { value: new THREE.Vector3(-3.7, 4.9, 1.9) }, uPack: { value: new THREE.Vector3() }, uFly: { value: 0 }, uPop: { value: -9 }, uFront: { value: new THREE.Vector4() }, uFrontW: { value: 0 },
      },
    });
    const s = this.sim.uniforms;
    const uniforms = { uPos: { value: null }, uVel: { value: null }, uSize: { value: 0.62 }, uShow: { value: 1 }, uClear: s.uClear, uClearK: s.uClearK, uFront: s.uFront, uFrontW: s.uFrontW, uHand: s.uHand, uFly: s.uFly, uFlyK: { value: 0 }, uRing: { value: s.uP.value[4] } };
    this.uniforms = uniforms;
    const geo = slab();
    geo.instanceCount = w * h;
    this.mesh = new THREE.Mesh(geo, makeMat({ vertexShader: VERT, fragmentShader: FRAG, uniforms, defines: { SHADOW_TAPS: 4 } }));
    this.mesh.frustumCulled = false;
    sun.add(this.mesh, depthMat(VERT, uniforms));

    // 镜头前的几张失焦大卡：距离场直接画出景深
    const n = 9, seeds = new Float32Array(n * 4);
    let sd = 5;
    const rnd = () => ((sd = (sd * 16807) % 2147483647) / 2147483647);
    for (let i = 0; i < n * 4; i++) seeds[i] = rnd();
    const q = new THREE.InstancedBufferGeometry();
    q.setAttribute('position', new THREE.Float32BufferAttribute([-1, -1, 0, 1, -1, 0, 1, 1, 0, -1, 1, 0], 3));
    q.setIndex([0, 1, 2, 0, 2, 3]);
    q.setAttribute('aSeed', new THREE.InstancedBufferAttribute(seeds, 4));
    q.instanceCount = n;
    this.near = new THREE.Mesh(
      q,
      makeMat({
        transparent: true,
        depthWrite: false,
        side: THREE.DoubleSide,
        uniforms: { uAmount: { value: 1 }, uOff: { value: new THREE.Vector2() } },
        vertexShader: /* glsl */ `
          in vec4 aSeed; uniform float uTime, uAmount; uniform vec2 uOff; out vec2 vP; flat out vec4 vR; flat out float vB; out vec3 vN;
          void main(){
            vec4 r = aSeed; float t = uTime * (.02 + .025 * r.x) + r.y;
            float z = -mix(2.6, 6.2, r.z), asp = projectionMatrix[1][1] / projectionMatrix[0][0];
            float side = r.w < .3 ? -1. : 1.;
            vec2 s = vec2(side > 0. ? mix(.98, 1.2, fract(r.x * 5.3 + r.z)) : -mix(1.12, 1.24, fract(r.x * 5.3)), fract(t) * 2.9 - 1.45) + uOff * (1. + r.z);
            vec3 c = vec3((s.x + projectionMatrix[2][0]) * -z / projectionMatrix[0][0], (s.y + projectionMatrix[2][1]) * -z / projectionMatrix[1][1], z);
            float a = uTime * (.35 + .4 * r.y) + r.x * 6.28, b = uTime * (.25 + .3 * r.w) + r.z * 6.28;
            mat3 M = mat3(cos(a), sin(a), 0., -sin(a), cos(a), 0., 0., 0., 1.) * mat3(1., 0., 0., 0., cos(b), sin(b), 0., -sin(b), cos(b));
            vB = mix(.17, .045, r.z); vP = position.xy * (vec2(.5, .36) + vB); vR = r.zwxy;
            vec3 p = c + M * vec3(vP, 0.) * .5 * uAmount; vN = mat3(inverse(viewMatrix)) * (M * vec3(0., 0., 1.));
            gl_Position = projectionMatrix * vec4(p, 1.);
          }`,
        fragmentShader: CARD_FRAG + /* glsl */ `
          in vec2 vP; flat in vec4 vR; flat in float vB; in vec3 vN; out vec4 o;
          void main(){
            vec4 f = face(vP, vR, vB); vec3 N = normalize(vN); if (!gl_FrontFacing) N = -N;
            Mat m; m.alb = f.rgb; m.rough = .6; m.coat = 0.; m.ao = 1.; m.sss = .8; m.emit = vec3(0.);
            vec3 c = lit(m, N, vec3(0., 0., 1.), cameraPosition, 1.);
            o = vec4(c, f.a * .96);
          }`,
      }),
    );
    this.near.frustumCulled = false;
    this.near.renderOrder = 50;
    this.fresh = true;
  }

  step(renderer, dt) {
    const s = this.sim.uniforms;
    s.uPos.value = this.a.textures[0];
    s.uVel.value = this.a.textures[1];
    s.uDt.value = Math.min(dt, 1 / 30);
    quad(renderer, this.sim, this.b);
    [this.a, this.b] = [this.b, this.a];
    this.uniforms.uPos.value = this.a.textures[0];
    this.uniforms.uVel.value = this.a.textures[1];
  }

  reset(renderer) {
    renderer.setRenderTarget(this.a);
    renderer.clear();
    renderer.setRenderTarget(null);
  }
}
