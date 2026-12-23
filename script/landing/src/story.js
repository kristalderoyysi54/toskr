// 收 → 排 → 查 → 送：四张卡片从头走到尾。滚动决定走到哪，按键和拖动可以抢先。
import * as THREE from 'three';
import { U } from './env.js';
import { Slab } from './slab.js';
import { WINS, PICK, CARD, BOARD, AI, SECRET } from './ui.js';

const V = (x, y, z) => new THREE.Vector3(x, y, z), cl = (x, a = 0, b = 1) => Math.min(b, Math.max(a, x));
export const sm = (a, b, x) => { const k = cl((x - a) / (b - a)); return k * k * (3 - 2 * k); };
const back = (k) => 1 + 2.2 * (k - 1) ** 3 + 1.2 * (k - 1) ** 2; // 到位时略微冲过头
export const BOARD_AT = V(26, 7.3, 6), AI_AT = V(52, 8.4, -16);
const WW = 8.8, WH = 5.6, CW = 9.7, CH = 2.2;
// 来源窗口的站位：-1 用过的沉下去，0 当前，1 2 3 在后面排队
const SEAT = [[V(-15, -6, 3), 0.7], [V(-10.1, 5.0, 4.4), 1], [V(-9.4, 8.3, 0.4), 0.94], [V(-9.9, 11, -3), 0.88], [V(-9.6, 13.2, -6.5), 0.8], [V(-9.6, 15, -9.5), 0.7]];

export class Story {
  constructor(app, img) {
    this.app = app;
    const { sun, scene } = app;
    this.wins = WINS.map((draw) => new Slab(sun, { w: WW, h: WH, t: 0.42, r: 0.55, edge: 0.15, draw }));
    this.cards = [0, 1, 2, 3].map((i) => new Slab(sun, { w: CW, h: CH, t: 0.3, r: 0.42, edge: 0.13, draw: CARD(i), px: 140 }));
    this.board = new Slab(sun, { w: 10.9, h: 13.2, t: 0.6, r: 0.8, edge: 0.2, draw: BOARD(img), px: 100 });
    this.ai = new Slab(sun, { w: 16, h: 11.2, t: 0.5, r: 0.7, edge: 0.18, draw: AI(img), px: 105 });
    for (const s of [...this.wins, ...this.cards, this.board, this.ai]) scene.add(s.mesh);
    this.wins.forEach((s) => s.paint());
    this.board.paint();
    this.ai.paint({ t: -1 });
    this.k = [0, 0, 0, 0]; // 每条收进来的进度
    this.manual = 0;
    this.turn = 0;
    this.order = [0, 1, 2, 3];
    this.touched = false;
    this.spr = [0, 1, 2, 3].map(() => ({ p: V(0, 0, 0), v: V(0, 0, 0), r: 0, rv: 0 }));
    this.flip = [0, 0, 0];
    this.found = [false, false, false];
    this.fly = 0;
    this.sent = false;
    this.arrive = -1;
    this.drag = null;
    this.lamp = V(26, 9, 7);
    this.cards.forEach((c, i) => c.paint({ no: i + 1 }));
    this.a = V(0, 0, 0);
    this.b = V(0, 0, 0);
    this.q = new THREE.Quaternion();
  }

  get got() {
    return this.k.filter((k) => k > 0.5).length;
  }

  collect() {
    const n = this.goal || 0;
    this.manual = Math.min(4, n + 1);
    return n < 4;
  }

  sort() {
    this.touched = true;
    this.order = [1, ...this.order.filter((i) => i !== 1)];
  }

  // 卡片在面板上的位置
  slot(j, out) {
    const b = this.board.mesh;
    return out.set(0, 3.63 - j * 2.36, 0.5).applyQuaternion(b.quaternion).add(b.position);
  }

  down(ray) {
    if (this.app.S < 1.6 || this.app.S > 3.4) return false;
    for (const i of this.order) {
      const h = this.cards[i].hit(ray);
      if (h) {
        this.drag = { i, dx: h.x, dy: h.y };
        this.touched = true;
        return true;
      }
    }
    return false;
  }

  move(ray) {
    if (!this.drag) return;
    const b = this.board, n = V(0, 0, 1).applyQuaternion(b.mesh.quaternion), t = b.pos.clone().addScaledVector(n, 1.5).sub(ray.origin).dot(n) / ray.direction.dot(n);
    const p = ray.origin.clone().addScaledVector(ray.direction, t);
    this.drag.at = p.sub(V(this.drag.dx, this.drag.dy, 0).applyQuaternion(b.mesh.quaternion));
    const y = this.drag.at.y - b.pos.y, j = cl(Math.round((3.63 - y) / 2.36), 0, 3), o = this.order.filter((i) => i !== this.drag.i);
    o.splice(j, 0, this.drag.i);
    this.order = o;
  }

  up() {
    this.drag = null;
  }

  over(ray) {
    return this.app.S > 1.6 && this.app.S < 3.4 && this.cards.some((c) => c.hit(ray));
  }

  update(S, prog, dt, ptr, ray) {
    const { app, a, b } = this, t = app.t, hand = app.hand;

    // —— 收
    const on = S > 0.2 && S < 1.9;
    if (S < 0.35) this.manual = 0;
    this.goal = S > 1.3 ? 4 : S < 0.6 ? 0 : Math.max(this.manual, Math.floor(cl(prog[1] * 1.12) * 4.6));
    this.goal = Math.min(4, this.goal);
    let before = this.got;
    for (let i = 0; i < 4; i++) {
      const want = i < this.goal ? 1 : 0, free = i === 0 || this.k[i - 1] > 0.62; // 一张接一张
      if (want && free) this.k[i] = Math.min(1, this.k[i] + dt / 0.95);
      if (!want) this.k[i] = Math.max(0, this.k[i] - dt / 0.5);
    }
    if (this.got > before) app.onGot(this.got);
    if (this.got !== before) app.onCount(this.got);
    this.turn += (Math.min(this.got, 4) - this.turn) * (1 - Math.exp(-dt * 5.5));
    const come = sm(0.3, 0.86, S), gone = sm(1.15, 1.6, S);
    this.wins.forEach((w, i) => {
      const rel = cl(i - this.turn, -1, 4), f = Math.floor(rel) + 1, k = rel - Math.floor(rel), A = SEAT[f], B = SEAT[Math.min(5, f + 1)];
      w.mesh.visible = on && rel > -0.98;
      if (!w.mesh.visible) return;
      w.pos.lerpVectors(A[0], B[0], k);
      w.pos.y += Math.sin(t * 0.8 + i * 1.7) * 0.07 + (1 - come) * (16 + i * 5) - gone * 0;
      w.pos.x -= gone * (14 + i * 3);
      w.rot.set(-0.03, -0.2 + Math.sin(t * 0.6 + i) * 0.012, 0);
      w.mesh.scale.setScalar(A[1] + (B[1] - A[1]) * k);
      w.mesh.updateMatrixWorld();
    });

    // —— 排、查：面板
    const inn = sm(1.28, 1.86, S), out = sm(3.25, 3.72, S);
    this.board.mesh.visible = S > 1.25 && S < 3.75;
    this.board.pos.set(BOARD_AT.x, BOARD_AT.y + (1 - inn) * 22 + out * 26, BOARD_AT.z);
    this.board.rot.set(0, 0.05, (1 - inn) * 0.25);
    this.board.mesh.updateMatrixWorld();
    if (S < 1.5) (this.touched = false), (this.order = [0, 1, 2, 3]);
    if (!this.touched && (S > 2.2 || prog[2] > 0.5)) this.order = [1, 0, 2, 3];
    if (!this.touched && S < 2.1 && prog[2] < 0.42) this.order = [0, 1, 2, 3];

    // 查：灯照到或滚到就换掉
    const night = sm(2.55, 2.9, S) * (1 - sm(3.3, 3.6, S));
    if (S < 2.6) this.found = [false, false, false];
    const plane = this.board.pos.z + 0.7;
    if (ptr.on && ptr.moved > t - 2.5 && Math.abs(ray.direction.z) > 1e-3) {
      const d = (plane - ray.origin.z) / ray.direction.z;
      if (d > 0) a.copy(ray.direction).multiplyScalar(d).add(ray.origin);
      a.x = cl(a.x, BOARD_AT.x - 9, BOARD_AT.x + 9);
    } else a.set(BOARD_AT.x + Math.sin(t * 0.7) * 3.4, BOARD_AT.y + 4.2 - cl(prog[3] * 1.15) * 9.5 + Math.sin(t * 1.3) * 0.4, plane);
    this.lamp.lerp(a, 1 - Math.exp(-dt * 8));
    U.uLampAt.value.copy(this.lamp);
    U.uLampPos.value.set(BOARD_AT.x - 1 + (this.lamp.x - BOARD_AT.x) * 0.3, BOARD_AT.y + 6, BOARD_AT.z + 15);
    const L = night * 3.4;
    U.uLampCol.value.set(L * 1.0, L * 0.86, L * 0.66);
    let hid = 0;
    SECRET.forEach((s, j) => {
      const c = this.cards[s.card].mesh;
      a.set(s.x, s.y, 0.2).applyMatrix4(c.matrixWorld);
      if (S > 2.72 && (a.distanceTo(this.lamp) < 1.7 || prog[3] > 0.3 + j * 0.16 || S > 3.2)) this.found[j] = true;
      this.flip[j] = cl(this.flip[j] + (this.found[j] ? dt / 0.55 : -dt / 0.3));
      if (this.flip[j] > 0.5) hid++;
    });
    if (hid !== this.hid) app.onHid((this.hid = hid));

    // —— 送
    if (S < 3.55) this.sent = false;
    const go = S > 3.75 && (this.sent || prog[4] > 0.42 || S > 4.3);
    this.fly = cl(this.fly + (go ? dt / 1.2 : -dt / 0.6));
    if (go && !this.went) app.onSend();
    this.went = go;
    if (this.fly >= 1) this.arrive = this.arrive < 0 ? 0 : this.arrive + dt;
    else this.arrive = -1;
    const up = sm(3.3, 3.88, S), away = sm(4.25, 4.8, S);
    this.ai.mesh.visible = S > 3.28 && S < 4.87;
    if (this.ai.mesh.visible) {
      const hitK = this.arrive >= 0 ? Math.exp(-this.arrive * 5) * Math.sin(this.arrive * 22) : 0;
      this.ai.pos.set(AI_AT.x, AI_AT.y - 0.4 + (1 - up) * 24, AI_AT.z - hitK * 1.1);
      this.ai.rot.set(hitK * -0.05, -0.36, 0);
      const blink = Math.floor(t * 1.9) % 2, key = this.arrive < 0 ? 'i' + blink : this.arrive < 7.5 ? Math.floor(this.arrive * 24) : 'z';
      if (key !== this.aiKey) this.ai.paint({ t: this.arrive, blink }), (this.aiKey = key);
      this.ai.u.uLit.value = 0.05 + 0.3 * sm(3.5, 4, S) * (1 - away);
      if (app.fusion) app.fusion.adopt(this.ai, away);
    }
    const packed = sm(3.32, 3.86, S), pack = app.pack;

    // —— 每张卡片此刻在哪
    this.order.forEach((id, j) => (this.cards[id].slotNo = j));
    this.cards.forEach((c, i) => {
      const s = this.spr[i], j = c.slotNo, st = `${j}|${this.flip.map((f) => f.toFixed(2))}`;
      if (S > 1.2 && S < 4.6 && c.key !== st) c.paint({ no: j + 1, f0: this.flip[0], f1: this.flip[1], f2: this.flip[2] }), (c.key = st);
      if (S < 1.3) {
        // 从窗口里揭下来，飞进松鼠手里
        const k = this.k[i], w = this.wins[i].mesh;
        c.mesh.visible = k > 0.001 && k < 0.995 && on;
        if (!c.mesh.visible) return;
        const [x, y, pw, ph] = PICK[i];
        a.set((x - (WW * 100) / 2 + 15) / 100, ((WH * 100) / 2 - 15 - y) / 100, 0.3).applyMatrix4(w.matrixWorld);
        if (k < 0.45 || !c.from) (c.from = a.clone()), (c.s0 = (pw / 100 / CW) * w.scale.x);
        const pop = sm(0, 0.26, k), go = cl((k - 0.26) / 0.74), e = go * go * (3 - 2 * go);
        b.copy(c.from).add(V(-0.3 * pop, 0.7 * pop, 2.2 * pop));
        const mid = V((b.x + hand.x) / 2 - 0.6, Math.max(b.y, hand.y) + 3.4, 5.6), p = b.clone().lerp(mid, e).lerp(mid.clone().lerp(hand, e), e);
        c.pos.copy(p);
        c.rot.set(-0.03 + go * 0.5, -0.2 - e * 0.35, Math.sin(go * Math.PI) * 0.55);
        c.scale(c.s0 * (1 + pop * 0.22) * (1 - e * 0.86) * (1 - sm(0.9, 1, k)));
        s.live = false;
        return;
      }
      const e = sm(1.34 + i * 0.055, 1.76 + i * 0.055, S), d = this.drag && this.drag.i === i;
      this.slot(j, a);
      if (d && this.drag.at) a.copy(this.drag.at);
      if (!s.live) (s.p.copy(a), s.v.set(0, 0, 0), (s.live = true));
      b.copy(a).sub(s.p).multiplyScalar(d ? 420 : 150).addScaledVector(s.v, d ? -34 : -15);
      s.v.addScaledVector(b, Math.min(dt, 1 / 60));
      s.p.addScaledVector(s.v, Math.min(dt, 1 / 60));
      if (S < 2 || S > 3.25) (s.p.copy(a), s.v.set(0, 0, 0));
      c.pos.copy(s.p);
      c.rot.set(cl(-s.v.y * 0.012, -0.25, 0.25), 0.05 + cl(s.v.x * 0.012, -0.25, 0.25), cl(-s.v.x * 0.006, -0.1, 0.1));
      let k = 1;
      if (e < 1) {
        // 从松鼠那边一路飞到面板上
        const m = V((hand.x + a.x) / 2, 17 + i * 1.2, 9), p = V(0, 0, 0).copy(hand).lerp(m, e).lerp(m.clone().lerp(a, e), e);
        c.pos.copy(p);
        c.rot.set(Math.sin(e * Math.PI) * -0.5, 0.05 + (1 - e) * 2.6, Math.sin(e * Math.PI) * 0.5);
        k = 0.12 + 0.88 * back(sm(0, 0.8, e));
      }
      if (packed > 0) {
        // 合成一摞，按下 ⌘ Enter 就飞出去
        const f = this.fly, hop = Math.sin(cl(packed) * Math.PI);
        b.copy(pack).add(V(j * 0.1, -j * 0.13 + Math.sin(t * 1.4) * 0.12, -j * 0.36));
        k = 1 - packed * 0.46;
        c.pos.lerpVectors(a, b, packed);
        c.pos.y += hop * 3;
        c.rot.set(-0.1 * packed, 0.05 + (-0.42 - 0.05) * packed, hop * 0.3 + 0.05 * packed);
        if (f > 0) {
          const fk = cl(f * 1.28 - j * 0.07), w = fk < 0.22 ? -sm(0, 0.22, fk) * (1 - sm(0.16, 0.22, fk)) : 0, g = cl((fk - 0.2) / 0.8), e2 = g * g * (2.2 - 1.2 * g);
          const end = V(0, -3.6, 0.6).applyMatrix4(this.ai.mesh.matrixWorld), m = b.clone().lerp(end, 0.45).add(V(0, 5.5, 5)), p = b.clone().lerp(m, e2).lerp(m.clone().lerp(end, e2), e2);
          c.pos.copy(p).add(V(-1.6 * -w, 0.4 * w, 2.4 * -w));
          c.rot.x += -g * 0.5;
          c.rot.z += Math.sin(g * Math.PI) * 0.35;
          k = (1 - packed * 0.46) * (1 - sm(0.86, 1, fk));
        }
      }
      c.scale(k * (S > 4.7 ? 0 : 1));
      c.mesh.updateMatrixWorld();
    });
  }
}
