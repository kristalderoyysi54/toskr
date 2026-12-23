// 全场共用的光、天空、雾、阴影：所有材质引用同一批 uniform，换一幕的光只改这里。
import * as THREE from 'three';

const v3 = (x = 0, y = 0, z = 0) => ({ value: new THREE.Vector3(x, y, z) });
const f = (x = 0) => ({ value: x });

export const U = {
  uTime: f(),
  uSun: v3(0.4, 0.5, 0.6), // 指向太阳
  uSunCol: v3(),
  uSkyA: v3(), // 天顶
  uSkyB: v3(), // 中段
  uSkyC: v3(), // 地平线
  uGlow: v3(), // 太阳周围的光晕
  uBounce: v3(), // 地面反光
  uAmb: f(1),
  uFog: f(0.012),
  uFogNear: f(0), // 主体之前不起雾
  uDisc: f(0), // 天上那轮太阳
  uBox: f(1), // 柔光箱高光的强度
  uBack: v3(), // 键盘背光
  uLampPos: v3(0, 6, 10),
  uLampAt: v3(),
  uLampCol: v3(),
  uShadow: { value: null },
  uShadowM: { value: new THREE.Matrix4() },
  uShadowR: f(0.0016),
  uShadowBias: f(0.05),
  uShadowOn: f(1),
};

// 图标里取的四种颜色（线性空间）
const hex = (h) => new THREE.Color(h);
export const INK = hex('#2f2a27');
export const SAGE = hex('#d4dec6');
export const CREAM = hex('#fdebd9');
export const ORANGE = hex('#fd8c2c');
export const EAR = hex('#cd5e15');

const glsl3 = (c) => `vec3(${c.r.toFixed(4)},${c.g.toFixed(4)},${c.b.toFixed(4)})`;

export const LIGHT = /* glsl */ `
precision highp float;
precision highp int;
precision highp sampler2DShadow;
#define INK ${glsl3(INK)}
#define SAGE ${glsl3(SAGE)}
#define CREAM ${glsl3(CREAM)}
#define ORANGE ${glsl3(ORANGE)}
#define EARC ${glsl3(EAR)}
uniform float uTime, uAmb, uFog, uFogNear, uDisc, uBox, uShadowR, uShadowBias, uShadowOn;
uniform vec3 uSun, uSunCol, uSkyA, uSkyB, uSkyC, uGlow, uBounce, uBack, uLampPos, uLampAt, uLampCol;
uniform sampler2DShadow uShadow;
uniform mat4 uShadowM;

float sat(float x){ return clamp(x, 0., 1.); }
float ign(vec2 p){ return fract(52.9829189 * fract(dot(p, vec2(.06711056, .00583715)))); }

vec3 skyCol(vec3 d, float r){
  float h = d.y;
  vec3 c = mix(uSkyC, uSkyB, smoothstep(-.03 - .5*r, .20 + .45*r, h));
  c = mix(c, uSkyA, smoothstep(.10 - .35*r, .72 + .45*r, h));
  c = mix(c, uBounce, smoothstep(.02 + .35*r, -.22 - .55*r, h));
  float s = max(dot(d, uSun), 0.);
  c += uGlow * (pow(s, mix(42., 3., sqrt(r))) * mix(1., .3, r) + .22 * pow(s, 5.) + .3 * pow(s, 2.2));
  return c;
}

// 摄影棚的两块柔光箱：搪胶表面上那道长高光来自这里
float softbox(vec3 d, float r){
  const vec3 c1 = vec3(-.50, .62, .604), u1 = vec3(.770, 0., .637), v1 = vec3(-.395, -.783, .478);
  float b = .04 + r * .9, k = 0.;
  float t = dot(d, c1);
  if (t > 0.) { vec2 q = abs(vec2(dot(d, u1), dot(d, v1)) / t) - vec2(.34, .20); k += smoothstep(b, -b, length(max(q, 0.)) + min(max(q.x, q.y), 0.) - .05); }
  const vec3 c2 = vec3(.80, .34, .494), u2 = vec3(.525, 0., -.851), v2 = vec3(.289, -.94, .178);
  t = dot(d, c2);
  if (t > 0.) { vec2 q = abs(vec2(dot(d, u2), dot(d, v2)) / t) - vec2(.07, .42); k += .55 * smoothstep(b, -b, length(max(q, 0.)) + min(max(q.x, q.y), 0.) - .03); }
  return k;
}

float shadowAt(vec3 wp, vec3 n){
  if (uShadowOn < .5) return 1.;
  vec3 q = (uShadowM * vec4(wp + n * uShadowBias, 1.)).xyz;
  vec2 e = smoothstep(vec2(0.), vec2(.07), q.xy) * smoothstep(vec2(1.), vec2(.93), q.xy);
  float fade = e.x * e.y;
  if (fade <= 0. || q.z >= 1.) return 1.;
  float a = ign(gl_FragCoord.xy) * 6.2832, s = 0.;
  for (int i = 0; i < SHADOW_TAPS; i++) {
    float r = sqrt((float(i) + .5) / float(SHADOW_TAPS)), t = float(i) * 2.399963 + a;
    s += texture(uShadow, vec3(q.xy + vec2(cos(t), sin(t)) * r * uShadowR, q.z));
  }
  return mix(1., s / float(SHADOW_TAPS), fade);
}

float ggx(float ndh, float r){ float a = r * r, a2 = a * a, d = ndh * ndh * (a2 - 1.) + 1.; return a2 / (3.14159 * d * d + 1e-5); }

struct Mat { vec3 alb; float rough; float coat; float ao; float sss; vec3 emit; };

// 搪胶：漫反射带一点透光（明暗交界偏暖）+ 哑光底层 + 清漆层
vec3 lit(Mat m, vec3 N, vec3 V, vec3 wp, float sh){
  // 法线在一个像素里变化太快时把高光抹宽，边缘不闪
  vec3 nx = dFdx(N), ny = dFdy(N); float nv = min((dot(nx, nx) + dot(ny, ny)) * .5, .3), coatR = min(sqrt(.0256 + nv), .7);
  m.rough = min(sqrt(m.rough * m.rough + nv), 1.);
  float ndv = sat(dot(N, V)), ndl = dot(N, uSun);
  vec3 sc = m.sss * m.alb;
  vec3 wrap = clamp((ndl + sc) / ((1. + sc) * (1. + sc)), 0., 1.);
  vec3 amb = skyCol(N, 1.) * uAmb;
  vec3 c = m.alb * (uSunCol * wrap * sh + amb * m.ao);
  // 逆光时边缘透出来的颜色
  c += m.alb * m.alb * uSunCol * m.sss * .5 * pow(sat(dot(V, -normalize(uSun - N * .35))), 3.) * mix(.35, 1., sh);

  vec3 H = normalize(uSun + V), R = reflect(-V, N);
  float ndh = sat(dot(N, H)), fr = pow(1. - ndv, 5.), nl = sat(ndl);
  float occ = m.ao * mix(.55, 1., sh);
  c += (skyCol(R, m.rough) * uAmb + uBox * softbox(R, m.rough) * .8) * (.035 + .5 * fr * (1. - m.rough)) * occ;
  c += uSunCol * ggx(ndh, m.rough) * .04 * nl * sh;
  if (m.coat > 0.) {
    float F = (.04 + .96 * fr) * m.coat;
    c = mix(c, (skyCol(R, .06 + nv) * uAmb + uBox * softbox(R, .05 + nv) * 2.2) * occ, F * .85);
    c += uSunCol * ggx(ndh, coatR) * F * nl * sh;
  }

  // 查隐私那一幕的手电
  if (uLampCol.x + uLampCol.y > .001) {
    vec3 l = uLampPos - wp; float d2 = dot(l, l); l /= sqrt(d2);
    float cone = smoothstep(.955, .992, dot(-l, normalize(uLampAt - uLampPos)));
    c += m.alb * uLampCol * cone * sat(dot(N, l) * .85 + .15) * (90. / (d2 + 6.));
    vec3 h2 = normalize(l + V);
    c += uLampCol * cone * ggx(sat(dot(N, h2)), max(m.rough, .25)) * .012 * (90. / (d2 + 6.));
  }
  return c + m.emit;
}

vec3 fogged(vec3 c, vec3 wp){
  vec3 d = wp - cameraPosition; float L = length(d); d /= L;
  float k = 1. - exp(-pow(max(L - uFogNear, 0.) * uFog, 1.5));
  return mix(c, skyCol(normalize(vec3(d.x, max(d.y, 0.) * .6 + .015, d.z)), .25), k);
}
`;

export const makeMat = (o) =>
  new THREE.ShaderMaterial({
    glslVersion: THREE.GLSL3,
    ...o,
    defines: { SHADOW_TAPS: 8, ...(o.defines || {}) },
    uniforms: { ...U, ...(o.uniforms || {}) },
    vertexShader: 'precision highp float;\n' + o.vertexShader,
    fragmentShader: LIGHT + o.fragmentShader,
  });

// 平行光阴影：自己渲一张深度图，硬件比较采样
export class Sun {
  constructor(size) {
    this.cam = new THREE.OrthographicCamera(-1, 1, 1, -1, 1, 160);
    const depth = new THREE.DepthTexture(size, size, THREE.UnsignedIntType);
    depth.compareFunction = THREE.LessEqualCompare;
    depth.minFilter = depth.magFilter = THREE.LinearFilter;
    this.rt = new THREE.WebGLRenderTarget(size, size, { depthTexture: depth, colorSpace: THREE.NoColorSpace });
    this.size = size;
    U.uShadow.value = depth;
    this.bias = new THREE.Matrix4().set(0.5, 0, 0, 0.5, 0, 0.5, 0, 0.5, 0, 0, 0.5, 0.5, 0, 0, 0, 1);
    this.casters = [];
  }

  add(mesh, material) {
    this.casters.push([mesh, material]);
  }

  render(renderer, scene, center, half) {
    const c = this.cam;
    c.left = c.bottom = -half;
    c.right = c.top = half;
    c.updateProjectionMatrix();
    // 对齐到阴影贴图的像素，镜头移动时边缘不抖
    const dir = U.uSun.value;
    c.up.set(0, 1, 0);
    c.position.copy(center).addScaledVector(dir, 80);
    c.lookAt(center);
    c.updateMatrixWorld();
    const texel = (2 * half) / this.size;
    const p = center.clone().applyMatrix4(c.matrixWorldInverse);
    const dx = p.x - Math.round(p.x / texel) * texel;
    const right = new THREE.Vector3().setFromMatrixColumn(c.matrixWorld, 0);
    c.position.addScaledVector(right, dx);
    c.updateMatrixWorld();
    U.uShadowM.value.copy(this.bias).multiply(c.projectionMatrix).multiply(c.matrixWorldInverse);

    const swap = [];
    const hidden = [];
    const casts = new Set(this.casters.map((x) => x[0]));
    scene.traverseVisible((o) => {
      if ((o.isMesh || o.isPoints || o.isLine) && !casts.has(o)) hidden.push(o);
    });
    for (const o of hidden) o.visible = false;
    for (const [mesh, mat] of this.casters) {
      swap.push([mesh, mesh.material]);
      mesh.material = mat;
    }
    U.uShadow.value = null;
    renderer.setRenderTarget(this.rt);
    renderer.clear();
    renderer.render(scene, c);
    renderer.setRenderTarget(null);
    U.uShadow.value = this.rt.depthTexture;
    for (const [mesh, mat] of swap) mesh.material = mat;
    for (const o of hidden) o.visible = true;
  }
}

export const depthMat = (vertexShader, uniforms = {}, extra = {}) =>
  new THREE.ShaderMaterial({
    glslVersion: THREE.GLSL3,
    uniforms: { uTime: U.uTime, ...uniforms },
    vertexShader: 'precision highp float;\n' + vertexShader,
    fragmentShader: extra.fragmentShader || 'precision mediump float; out vec4 o; void main(){ o = vec4(1.); }',
    side: extra.side ?? THREE.DoubleSide,
    defines: extra.defines || {},
  });
