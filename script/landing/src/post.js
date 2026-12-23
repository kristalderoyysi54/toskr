// 后期：HDR 场景 → 辉光 + 太阳光束 → 保色的色调映射 → 暗角和颗粒
import * as THREE from 'three';

const cam = new THREE.OrthographicCamera(-1, 1, 1, -1, 0, 1);
const scene = new THREE.Scene();
const tri = new THREE.BufferGeometry();
tri.setAttribute('position', new THREE.Float32BufferAttribute([-1, -1, 0, 3, -1, 0, -1, 3, 0], 3));
const mesh = new THREE.Mesh(tri);
mesh.frustumCulled = false;
scene.add(mesh);

export function quad(renderer, material, target) {
  mesh.material = material;
  renderer.setRenderTarget(target);
  renderer.render(scene, cam);
  renderer.setRenderTarget(null);
}

const VS = 'out vec2 vUv; void main(){ vUv = position.xy * .5 + .5; gl_Position = vec4(position.xy, 0., 1.); }';
const pass = (fragmentShader, uniforms, extra = {}) =>
  new THREE.ShaderMaterial({ glslVersion: THREE.GLSL3, vertexShader: VS, fragmentShader: 'precision highp float; in vec2 vUv; out vec4 o;\n' + fragmentShader, uniforms, depthTest: false, depthWrite: false, blending: THREE.NoBlending, ...extra });

export class Post {
  constructor(samples) {
    const hdr = { type: THREE.HalfFloatType, minFilter: THREE.LinearFilter, magFilter: THREE.LinearFilter };
    this.main = new THREE.WebGLRenderTarget(4, 4, { ...hdr, samples });
    this.down = Array.from({ length: 4 }, () => new THREE.WebGLRenderTarget(4, 4, { ...hdr, depthBuffer: false }));
    this.up = Array.from({ length: 3 }, () => new THREE.WebGLRenderTarget(4, 4, { ...hdr, depthBuffer: false }));
    this.shaft = [0, 1].map(() => new THREE.WebGLRenderTarget(4, 4, { ...hdr, depthBuffer: false }));
    this.bright = pass(
      `uniform sampler2D t; uniform vec2 px; void main(){ vec3 c = vec3(0.); for (int i = 0; i < 4; i++) { vec2 d = vec2(float(i & 1), float(i >> 1)) * 2. - 1.; vec3 s = texture(t, vUv + d * px).rgb; s = min(s, 12.); c += s / (1. + max(s.r, max(s.g, s.b)) * .25); } c *= .25; float l = max(c.r, max(c.g, c.b)); o = vec4(c * smoothstep(.82, 1.5, l), 1.); }`,
      { t: { value: null }, px: { value: new THREE.Vector2() } },
    );
    this.dn = pass(
      `uniform sampler2D t; uniform vec2 px; void main(){ vec3 c = texture(t, vUv).rgb * .25; for (int i = 0; i < 4; i++) { vec2 d = vec2(float(i & 1), float(i >> 1)) * 2. - 1.; c += texture(t, vUv + d * px * 1.5).rgb * .1875; } o = vec4(c, 1.); }`,
      { t: { value: null }, px: { value: new THREE.Vector2() } },
    );
    this.upm = pass(
      `uniform sampler2D t, b; uniform vec2 px; void main(){ vec3 c = vec3(0.); for (int y = -1; y <= 1; y++) for (int x = -1; x <= 1; x++) { float w = (2. - abs(float(x))) * (2. - abs(float(y))) / 16.; c += texture(t, vUv + vec2(x, y) * px).rgb * w; } o = vec4(texture(b, vUv).rgb + c * .85, 1.); }`,
      { t: { value: null }, b: { value: null }, px: { value: new THREE.Vector2() } },
    );
    this.sh = pass(
      `uniform sampler2D t; uniform vec2 sun; uniform float len; float ign(vec2 p){ return fract(52.9829189 * fract(dot(p, vec2(.06711056, .00583715)))); }
       void main(){ vec2 d = (sun - vUv) * len / 20.; vec2 p = vUv + d * ign(gl_FragCoord.xy); vec3 c = vec3(0.); float w = 1., tw = 0.; for (int i = 0; i < 20; i++) { vec4 s = texture(t, clamp(p, .001, .999)); c += min(max(s.rgb - vec3(.85), 0.), 2.5) * s.a * w; tw += w; w *= .94; p += d; } o = vec4(c / tw, 1.); }`,
      { t: { value: null }, sun: { value: new THREE.Vector2() }, len: { value: 0.7 } },
    );
    this.final = pass(
      `uniform sampler2D t, bl, sf; uniform float bloom, shaft, expo, vig, grain, time, sat, dim; uniform vec3 lift, gain, sunc; uniform vec2 res;
       vec3 neutral(vec3 c){ const float S = .8 - .04, D = .15; float x = min(c.r, min(c.g, c.b)); float f = x < .08 ? x - 6.25 * x * x : .04; c -= f; float p = max(c.r, max(c.g, c.b)); if (p < S) return c; float d = 1. - S; float n = 1. - d * d / (p + d - S); c *= n / p; float g = 1. - 1. / (D * (p - n) + 1.); return mix(c, vec3(n), g); }
       float h(vec2 p){ vec3 q = fract(vec3(p.xyx) * .1031); q += dot(q, q.yzx + 33.33); return fract((q.x + q.y) * q.z); }
       void main(){
         vec2 c2 = vUv - .5; float r2 = dot(c2, c2);
         vec2 ca = c2 * r2 * .0022;
         vec3 c = vec3(texture(t, vUv - ca).r, texture(t, vUv).g, texture(t, vUv + ca).b);
         c += texture(bl, vUv).rgb * bloom + texture(sf, vUv).rgb * sunc * shaft;
         c *= expo; c = c * gain + lift;
         float l = dot(c, vec3(.2126, .7152, .0722)); c = max(mix(vec3(l), c, sat), 0.);
         c = neutral(c);
         c *= 1. - vig * smoothstep(.12, .75, r2 * 1.7);
         c *= dim;
         c = mix(c * 12.92, 1.055 * pow(max(c, 1e-5), vec3(1. / 2.4)) - .055, step(.0031308, c));
         float g = h(gl_FragCoord.xy + fract(time) * 517.) + h(gl_FragCoord.xy * 1.3 - fract(time * 1.7) * 311.) - 1.;
         c += g * grain * (.35 + .65 * (1. - l));
         o = vec4(c, 1.);
       }`,
      { t: { value: null }, bl: { value: null }, sf: { value: null }, bloom: { value: 0.3 }, shaft: { value: 0 }, expo: { value: 1 }, vig: { value: 0.18 }, grain: { value: 0.022 }, time: { value: 0 }, sat: { value: 1.14 }, dim: { value: 1 }, lift: { value: new THREE.Vector3() }, gain: { value: new THREE.Vector3(1, 1, 1) }, sunc: { value: new THREE.Vector3(1, 1, 1) }, res: { value: new THREE.Vector2() } },
    );
  }

  resize(w, h) {
    this.main.setSize(w, h);
    let a = w / 2, b = h / 2; // 辉光从四分之一分辨率开始，省一半后期
    this.down.forEach((r, i) => {
      a = Math.max(2, Math.ceil(a / 2));
      b = Math.max(2, Math.ceil(b / 2));
      r.setSize(a, b);
      if (i < 3) this.up[i].setSize(a, b);
    });
    this.shaft.forEach((r) => r.setSize(Math.ceil(w / 4), Math.ceil(h / 4)));
    this.final.uniforms.res.value.set(w, h);
  }

  render(renderer, sunUv) {
    const set = (m, t, r) => ((m.uniforms.t.value = t.texture), m.uniforms.px && m.uniforms.px.value.set(1 / t.width, 1 / t.height), quad(renderer, m, r));
    set(this.bright, this.main, this.down[0]);
    for (let i = 1; i < 4; i++) set(this.dn, this.down[i - 1], this.down[i]);
    let last = this.down[3];
    for (let i = 2; i >= 0; i--) {
      this.upm.uniforms.b.value = this.down[i].texture;
      set(this.upm, last, this.up[i]);
      last = this.up[i];
    }
    const f = this.final.uniforms;
    if (f.shaft.value > 0.002 && sunUv) {
      this.sh.uniforms.sun.value.copy(sunUv);
      this.sh.uniforms.len.value = 0.75;
      set(this.sh, this.main, this.shaft[0]);
      f.sf.value = this.shaft[0].texture;
    } else f.shaft.value = 0;
    f.t.value = this.main.texture;
    f.bl.value = last.texture;
    f.sf.value = this.shaft[0].texture;
    quad(renderer, this.final, null);
  }
}
