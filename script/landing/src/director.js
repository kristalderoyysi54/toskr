// 镜头和光：每一章一个机位、一套光。滚动位置是唯一的时间轴，章与章之间插值。
import * as THREE from 'three';
import { U } from './env.js';

// c：要拍的盒子中心，w/h：盒子大小，l/p：横屏 / 竖屏时盒子放在画面的哪一块（左上右下，0..1）
export const POSES = [
  { id: 'hero', c: [0.4, 4.9, 0], w: 11.6, h: 10.6, az: -9, el: -3.5, fov: 34, l: [0.5, 0.1, 0.97, 0.83], p: [0.04, 0.27, 0.96, 0.625], look: 'day' },
  { id: 'collect', c: [-4.7, 6.4, 1], w: 20.6, h: 13.4, az: -13, el: 1.5, fov: 30, l: [0.405, 0.08, 0.99, 0.93], p: [0.02, 0.28, 0.98, 0.66], look: 'day' },
  { id: 'arrange', c: [26, 7.2, 6], w: 11.6, h: 13.6, az: 12, el: 5, fov: 30, l: [0.06, 0.115, 0.56, 0.95], p: [0.06, 0.24, 0.94, 0.68], look: 'warm' },
  { id: 'check', c: [26, 7.4, 6], w: 11, h: 12.6, az: -8, el: 2, fov: 28, l: [0.05, 0.1, 0.57, 0.97], p: [0.05, 0.24, 0.95, 0.7], look: 'night' },
  { id: 'send', c: [49.6, 7.2, -14.6], w: 20.5, h: 14.4, az: -22, el: 3, fov: 30, l: [0.41, 0.06, 1, 0.95], p: [0.02, 0.24, 1, 0.68], look: 'dusk' },
  { id: 'fusion', c: [52, 8.2, -16], w: 27, h: 15.4, az: -20, el: 1.5, fov: 28, l: [0.1, 0.25, 0.9, 0.835], p: [0.02, 0.24, 0.98, 0.58], look: 'cool' },
  { id: 'more', c: [40, 2.3, 12.2], w: 13.4, h: 15.2, az: 13, el: 42, fov: 26, l: [0.5, 0.09, 0.985, 0.965], p: [0.03, 0.17, 0.97, 0.66], look: 'cool' },
  { id: 'download', c: [40, 1.2, 14], w: 18.7, h: 18.7, az: 0, el: 89.2, fov: 22, l: [0.42, 0.02, 0.985, 0.985], p: [0.02, 0.17, 0.98, 0.79], pk: 0.8, look: 'last' },
];

const c3 = (...a) => a;
export const LOOKS = {
  day: { sun: c3(0.7, 0.42, 0.58), col: c3(1.88, 1.62, 1.28), a: c3(0.1, 0.27, 0.275), b: c3(0.34, 0.5, 0.42), c: c3(0.98, 0.84, 0.62), g: c3(0.5, 0.3, 0.12), bo: c3(0.17, 0.2, 0.15), amb: 1, fog: 0.017, disc: 0, shaft: 0, shaftCol: c3(1, 0.7, 0.4), box: 0.8, back: c3(0, 0, 0), lamp: 0, lit: 0.16, bloom: 0.22, vig: 0.2, gain: c3(1.13, 1.12, 1.1), lift: c3(-0.012, -0.011, -0.009), dark: 0 },
};
LOOKS.warm = { ...LOOKS.day, sun: c3(-0.62, 0.46, 0.6), col: c3(1.72, 1.46, 1.16), a: c3(0.3, 0.25, 0.19), b: c3(0.74, 0.37, 0.165), c: c3(1.0, 0.63, 0.34), g: c3(0.4, 0.22, 0.08), bo: c3(0.24, 0.18, 0.12), fog: 0.014, lit: 0.42 };
LOOKS.night = { ...LOOKS.day, sun: c3(0.3, 0.7, -0.5), col: c3(0.05, 0.07, 0.09), a: c3(0.006, 0.011, 0.014), b: c3(0.012, 0.022, 0.026), c: c3(0.05, 0.04, 0.03), g: c3(0.02, 0.02, 0.02), bo: c3(0.02, 0.014, 0.008), amb: 1, fog: 0.02, box: 0.05, back: c3(1.35, 0.42, 0.06), lamp: 1, lit: 0.66, bloom: 0.55, vig: 0.42, dark: 1 };
LOOKS.dusk = { ...LOOKS.day, sun: c3(0.225, 0.1, -0.97), col: c3(2.6, 1.15, 0.4), a: c3(0.045, 0.1, 0.12), b: c3(0.12, 0.2, 0.21), c: c3(0.5, 0.3, 0.17), g: c3(1.05, 0.36, 0.075), bo: c3(0.12, 0.14, 0.13), amb: 1.9, fog: 0.012, disc: 1, shaft: 0.32, shaftCol: c3(1, 0.62, 0.34), lit: 0.42, bloom: 0.3, vig: 0.26 };
LOOKS.cool = { ...LOOKS.day, sun: c3(-0.55, 0.62, 0.55), col: c3(1.5, 1.4, 1.18), a: c3(0.22, 0.42, 0.4), b: c3(0.5, 0.66, 0.55), c: c3(0.94, 0.92, 0.76) };
LOOKS.last = { ...LOOKS.day, sun: c3(-0.66, 0.46, -0.52), col: c3(2.05, 1.72, 1.26), a: c3(0.3, 0.42, 0.37), b: c3(0.5, 0.6, 0.48), c: c3(0.95, 0.86, 0.66), amb: 0.92 };

const D2R = Math.PI / 180, mix = (a, b, k) => a + (b - a) * k;
const ease = (x) => x * x * x * (x * (x * 6 - 15) + 10);

export class Director {
  constructor(cam) {
    this.cam = cam;
    this.o = { az: 0, el: 0, vaz: 0, vel: 0 }; // 拖动
    this.p = { x: 0, y: 0 }; // 鼠标视差
    this.v = new THREE.Vector3();
  }

  // rooms：每章的标题和卡片占到哪里，画面给它们让位
  resize(W, H, rooms) {
    this.W = W;
    this.H = H;
    this.tall = W / H <= 1; // 和样式表里的竖屏条件一致
    const A = W / H;
    this.fit = POSES.map((p, i) => {
      let [x0, y0, x1, y1] = this.tall ? p.p : p.l;
      const r = rooms[i];
      if (this.tall || r.mid) (y0 = Math.max(y0, r.top + 0.012)), (y1 = Math.max(y0 + 0.3, Math.min(y1, r.bottom + (r.mid ? -0.01 : 0.02))));
      else if (r.right) x1 = Math.min(x1, r.left - 0.004);
      else x0 = Math.max(x0, r.end + 0.004);
      // 竖屏用更宽的镜头，机位才不会退到键盘外面去
      const fov = p.fov * (this.tall ? 1.55 : 1), t = Math.tan((fov * D2R) / 2);
      const k = (this.tall && p.pk) || 1, dist = Math.max((p.h * k) / (2 * t * (y1 - y0)), (p.w * k) / (2 * t * A * (x1 - x0)));
      return { c: p.c, az: p.az, el: this.tall ? Math.max(p.el, 2.5) : p.el, fov, dist, sx: x0 + x1 - 1, sy: 1 - y0 - y1 };
    });
  }

  // 把相机摆到一个机位；o 是临时偏移
  pose(cam, f, o) {
    const az = (f.az + o.az) * D2R, el = Math.min(89.4, f.el + o.el) * D2R;
    cam.position.set(f.c[0] + Math.sin(az) * Math.cos(el) * f.dist, Math.max(f.c[1] + Math.sin(el) * f.dist, 1.25), f.c[2] + Math.cos(az) * Math.cos(el) * f.dist);
    cam.up.set(0, 1, 0);
    cam.fov = f.fov;
    cam.aspect = this.W / this.H;
    cam.lookAt(...f.c);
    cam.updateProjectionMatrix();
    cam.projectionMatrix.elements[8] = -f.sx;
    cam.projectionMatrix.elements[9] = -f.sy;
    cam.projectionMatrixInverse.copy(cam.projectionMatrix).invert();
    cam.updateMatrixWorld();
    cam.userData.shift = [f.sx, f.sy];
  }

  // 停稳时的机位，标题按它排
  still(i, cam) {
    this.pose(cam, this.fit[i], { az: 0, el: 0 });
  }

  update(S, dt, calm) {
    const n = POSES.length - 1, i = Math.min(n - 1, Math.max(0, Math.floor(S))), k = ease(Math.min(1, Math.max(0, S - i)));
    const a = this.fit[i], b = this.fit[i + 1], f = {};
    for (const key of ['az', 'el', 'fov', 'sx', 'sy']) f[key] = mix(a[key], b[key], k);
    f.dist = Math.exp(mix(Math.log(a.dist), Math.log(b.dist), k));
    f.c = a.c.map((x, j) => mix(x, b.c[j], k));
    // 换场时抬高一点，像从键盘上空掠过去
    const far = Math.hypot(a.c[0] - b.c[0], a.c[2] - b.c[2]), arc = Math.sin(k * Math.PI);
    f.el += arc * Math.min(9, far * 0.35);
    f.dist *= 1 + arc * Math.min(0.35, far * 0.012);
    const o = this.o;
    if (!o.held) {
      o.vaz += (-o.az * 5 - o.vaz * 4.2) * dt;
      o.vel += (-o.el * 5 - o.vel * 4.2) * dt;
      o.az += o.vaz * dt;
      o.el += o.vel * dt;
    }
    const q = calm ? 0 : 1, top = S > n - 0.5 ? 0.25 : 1;
    this.pose(this.cam, f, { az: o.az + this.p.x * 2.6 * q * top, el: o.el + this.p.y * -1.3 * q * top });
    this.now = f;

    // 光
    const A = LOOKS[POSES[i].look], B = LOOKS[POSES[i + 1].look], L = {};
    for (const key in A) L[key] = Array.isArray(A[key]) ? A[key].map((x, j) => mix(x, B[key][j], k)) : mix(A[key], B[key], k);
    U.uSun.value.set(...L.sun).normalize();
    U.uSunCol.value.set(...L.col);
    U.uSkyA.value.set(...L.a);
    U.uSkyB.value.set(...L.b);
    U.uSkyC.value.set(...L.c);
    U.uGlow.value.set(...L.g);
    U.uBounce.value.set(...L.bo);
    U.uAmb.value = L.amb;
    U.uFog.value = L.fog;
    U.uFogNear.value = f.dist * 0.92;
    U.uDisc.value = L.disc;
    U.uBox.value = L.box;
    U.uBack.value.set(...L.back);
    this.look = L;
    return L;
  }
}
