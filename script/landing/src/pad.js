// 八颗功能键围着松鼠键帽；结尾从正上方看下去，它就是应用图标
import * as THREE from 'three';
import { sm } from './story.js';
import { Slab } from './slab.js';
import { FEAT } from './feats.js';

export const PAD = [40, 14], PITCH = 4;
const SPOT = [[-1, -1], [0, -1], [1, -1], [1, 0], [1, 1], [0, 1], [-1, 1], [-1, 0]];
const COLOR = [1, 2, 1, 0, 1, 2, 1, 0];
export const FEATS = ['clip', 'crop', 'task', 'tmpl', '⌘', 'paste', 'eye', 'lock'];
export const padKeys = () => SPOT.map(([x, z], i) => ({ id: 'f' + i, x: PAD[0] + x * PITCH, z: PAD[1] + z * PITCH, w: 3.86, d: 3.86, color: COLOR[i], big: 1.1, fixed: true }));

const A = new THREE.Vector3(), B = new THREE.Quaternion(), E = new THREE.Euler(), FLAT = new THREE.Quaternion().setFromEuler(new THREE.Euler(-Math.PI / 2, 0, 0));

export class Pad {
  constructor(app, mark, img) {
    this.app = app;
    // 躺在正中的松鼠键帽：和首屏是同一份网格
    const g = (this.icon = new THREE.Group());
    this.copy = mark.group.clone(true);
    this.copy.position.y = -4.6;
    const flat = new THREE.Group();
    flat.rotation.x = -Math.PI / 2;
    flat.add(this.copy);
    g.add(flat);
    g.position.set(PAD[0], 0, PAD[1]);
    app.scene.add(g);
    this.src = [];
    this.dst = [];
    mark.group.traverse((o) => this.src.push(o));
    this.copy.traverse((o) => this.dst.push(o));
    // 柜台和气泡影子也要投
    this.dst.forEach((o, i) => { const c = app.sun.casters.find(([m]) => m === this.src[i]); if (c) app.sun.add(o, c[1]); });
    this.y = 0;
    this.v = 0;
    // 演示卡：两张轮换，一张收回键里，一张弹出来
    this.show = [0, 1].map(() => ({ s: new Slab(app.sun, { w: 8.8, h: 5.7, t: 0.36, r: 0.6, edge: 0.16, px: 130, draw: (g, w, h, st) => FEAT[st.i](g, w, h, img) }), i: -1, k: 0, v: 0, to: 0 }));
    this.show.forEach((c) => app.scene.add(c.s.mesh));
    this.sel = -1;
    this.q = new THREE.Quaternion();
    this.at = new THREE.Vector3();
  }

  // 演示卡停在键盘后上方，正对镜头
  aim(cam, az) {
    this.q.copy(cam.quaternion);
    this.at.set(PAD[0] - 6 * Math.sin(az), 4.7, PAD[1] - 6 * Math.cos(az));
  }

  pick(i) {
    if (i === this.sel) return;
    this.sel = i;
    const a = this.show.find((c) => c.to), b = this.show.find((c) => c !== a);
    if (a) a.to = 0;
    if (i < 0) return;
    b.i = i;
    b.to = 1;
    b.k = b.v = 0;
    b.s.paint({ i });
  }

  // 指针下是哪颗功能键
  over(hit) {
    if (this.app.S < 5.6 || this.app.S > 6.5) return -1;
    const x = Math.round((hit.x - PAD[0]) / PITCH), z = Math.round((hit.z - PAD[1]) / PITCH);
    return SPOT.findIndex(([a, b]) => a === x && b === z);
  }

  overIcon(hit) {
    return this.app.S > 6.6 && Math.abs(hit.x - PAD[0]) < 2.9 && Math.abs(hit.z - PAD[1]) < 2.9;
  }

  boop() {
    this.v -= 9;
  }

  update(S, dt) {
    const on = S > 4.3, last = sm(6.25, 6.95, S);
    this.icon.visible = on;
    if (S < 5.7 || S > 6.35) this.pick(-1);
    for (const c of this.show) {
      const h = Math.min(dt, 1 / 40);
      c.v += ((c.to - c.k) * (c.to ? 120 : 190) - c.v * (c.to ? 15 : 24)) * h;
      c.k = Math.max(0, c.k + c.v * h);
      c.s.scale(on ? 0.1 + 0.9 * c.k - (c.to || c.k > 0.05 ? 0 : 0.1) : 0);
      if (!c.s.mesh.visible) continue;
      const [x, z] = SPOT[c.i], e = Math.min(1, c.k), t = this.app.t;
      A.set(PAD[0] + x * PITCH, 0.7, PAD[1] + z * PITCH).lerp(this.at, c.k);
      A.y += Math.sin(e * Math.PI) * 1.6 + Math.sin(t * 1.2) * 0.09;
      c.s.pos.copy(A);
      c.s.mesh.quaternion.copy(FLAT).slerp(this.q, sm(0, 1, e)).multiply(B.setFromEuler(E.set(this.app.dir.p.y * 0.1, this.app.dir.p.x * -0.14, 0)));
      c.s.mesh.updateMatrixWorld();
    }
    if (!on) return;
    this.src.forEach((o, i) => { const d = this.dst[i]; d.position.copy(o.position); d.quaternion.copy(o.quaternion); d.scale.copy(o.scale); });
    this.copy.position.set(0, -4.6, 0);
    dt = Math.min(dt, 1 / 40);
    this.v += (-this.y * 160 - this.v * 9) * dt;
    this.y += this.v * dt;
    const k = 0.415 + last * 0.16 + this.y * 0.02;
    this.icon.scale.setScalar(k);
    this.icon.position.y = 0.32 + last * 1.5 + this.y * 0.5 + Math.sin(this.app.t * 1.3) * 0.12 * last;
  }
}
