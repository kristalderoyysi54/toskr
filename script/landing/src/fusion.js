// 融合：一个外框装八扇窗口，三种排法之间切换
import * as THREE from 'three';
import { Slab } from './slab.js';
import { C, T, R, GLYPH } from './ui.js';
import { AI_AT, sm } from './story.js';

const M = 'ui-monospace,"SF Mono",Menlo,Consolas,"PingFang SC",monospace';
const W = 27, H = 15.4, X0 = -11.45, X1 = 10.95, Y0 = -6.9, Y1 = 5.6, GAP = 0.5, TW = 8, TH = 12.8;
export const NAMES = ['Claude', 'ChatGPT', '终端', 'Cursor', 'DeepSeek', 'Gemini', '笔记', '网页'];
const IMG = ['claude', 'chatgpt', null, 'cursor', 'deepseek', 'gemini', null, null], GL = [null, null, 'term', 'code', null, null, 'note', 'web'];
GLYPH.note = (g, x, y, s) => { R(g, x, y, s, s, s * 0.26, C.orange, C.ink, s * 0.08); g.fillStyle = C.ink; [0.3, 0.47, 0.64].forEach((k, i) => g.fillRect(x + s * 0.26, y + s * k, s * (i === 2 ? 0.28 : 0.48), s * 0.08)); };
// 0 没有状态 1 运行中 2 已完成 3 需要你处理
const TAG = [null, ['运行中', C.sage], ['已完成', '#b9d3a2'], ['需要你处理', C.orange]];
const mark = (g, i, img, x, y, s) => (IMG[i] && img[IMG[i]].naturalWidth ? g.drawImage(img[IMG[i]], x, y, s, s) : GLYPH[GL[i]](g, x, y, s));

const line = (g, y, w, c = C.line, x = 40) => R(g, x, y, w, 15, 8, c);
const say = (g, s, y, o) => T(g, s, 40, y, 33, o);
const BODY = [
  (g) => { say(g, 'pick 没有检查 i，传 3 就越界。', 150); say(g, '在函数开头加一段：', 202); R(g, 40, 236, 440, 156, 16, C.cream); ['if i >= len(q.cards) {', '    return Card{}', '}'].forEach((s, i) => T(g, s, 62, 272 + i * 42, 29, { f: M })); say(g, '改完跑一遍测试就能合并。', 440); [500, 532, 564].forEach((y, i) => line(g, y, [430, 390, 260][i])); R(g, 40, 640, 440, 130, 18, C.sage); T(g, '改动 1 个文件', 64, 682, 31, { w: 700 }); T(g, 'queue.go  +3', 64, 728, 28, { f: M }); [820, 852, 884, 960, 992].forEach((y, i) => line(g, y, [420, 440, 300, 410, 350][i])); },
  (g, s) => { say(g, '给 pick 补三条单元测试', 150, { w: 600 }); ['空队列', '正好等于长度', '负数序号'].forEach((q, i) => { const on = i < s.n % 4; g.beginPath(); g.arc(58, 214 + i * 58, 16, 0, 7); g.fillStyle = on ? '#b9d3a2' : C.paper; g.fill(); g.lineWidth = 4; g.strokeStyle = C.ink; g.stroke(); T(g, q, 92, 216 + i * 58, 32, { c: on ? C.ink : C.soft }); }); [420, 452, 484, 516].forEach((y, i) => line(g, y, [440, 400, 420, 240][i])); R(g, 40, 580, 440, 190, 16, C.cream); [612, 646, 680, 714].forEach((y, i) => line(g, y, [330, 260, 380, 180][i], C.line, 64)); [830, 862, 930, 962].forEach((y, i) => line(g, y, [430, 280, 400, 330][i])); },
  (g, s) => { g.fillStyle = C.ink; g.fillRect(0, 80, TW * 100, TH * 100); const L = ['$ go test ./...', 'ok   queue/pick', 'ok   queue/push', 'ok   queue/merge', 'ok   scan/email', 'ok   scan/ip', 'ok   scan/key', 'ok   send/paste', 'ok   send/target', 'ok   store/seal', 'ok   store/open', 'ok   ui/panel', 'ok   ui/card']; L.slice(0, 4 + (s.n % 10)).forEach((q, i) => T(g, q, 40, 138 + i * 48, 30, { f: M, c: i ? '#c9d8b6' : C.cream })); },
  (g) => { say(g, '要改 queue.go', 150, { w: 600 }); R(g, 40, 190, 450, 178, 20, C.cream, C.ink, 5); T(g, '允许修改这个文件？', 66, 236, 33, { w: 600 }); R(g, 66, 280, 180, 62, 18, C.orange, C.ink, 5); T(g, '允许', 156, 312, 31, { w: 700, a: 'center' }); T(g, '先不', 304, 312, 31, { a: 'center', c: C.soft }); ['func (q *Queue) pick(', '    if i >= len(q.cards) {', '        return Card{}', '    }', '    return q.cards[i]', '}'].forEach((s, i) => { if (i > 0 && i < 4) R(g, 34, 404 + i * 46, 470, 44, 6, '#dbe8cd'); T(g, s, 44, 427 + i * 46, 28, { f: M }); }); [740, 772, 804, 870, 902].forEach((y, i) => line(g, y, [430, 300, 380, 420, 220][i])); },
  (g) => { say(g, '把报错整理成一句话', 150, { w: 600 }); say(g, '导出时队列只剩 3 张，', 212); say(g, '代码却去取第 4 张。', 262); [330, 362, 394, 470, 502, 534, 610, 642].forEach((y, i) => line(g, y, [440, 410, 260, 430, 390, 420, 300, 180][i])); },
  (g) => { say(g, '翻译这段更新说明', 150, { w: 600 }); R(g, 40, 190, 450, 130, 16, C.cream); T(g, 'Fixed a crash when', 62, 230, 30); T(g, 'exporting the queue.', 62, 276, 30); say(g, '修好了导出队列时的崩溃。', 372); [440, 472, 504, 580, 612].forEach((y, i) => line(g, y, [430, 380, 300, 410, 240][i])); },
  (g) => { say(g, '发布前检查', 150, { w: 700 }); ['跑全量测试', '更新说明写好', '两种芯片都装一遍', '回滚步骤'].forEach((q, i) => { R(g, 40, 194 + i * 60, 34, 34, 9, i < 2 ? C.orange : C.paper, C.ink, 4); T(g, q, 92, 212 + i * 60, 32); }); [470, 502, 534].forEach((y, i) => line(g, y, [420, 350, 280][i])); },
  (g) => { say(g, 'Go 切片越界的几种写法', 150, { w: 700 }); R(g, 40, 190, 450, 170, 16, C.sage); g.beginPath(); g.arc(404, 246, 24, 0, 7); g.fillStyle = C.orange; g.fill(); g.beginPath(); g.moveTo(40, 344); g.bezierCurveTo(150, 236, 230, 306, 300, 290); g.bezierCurveTo(380, 270, 430, 300, 490, 330); g.lineTo(490, 346); g.lineTo(480, 360); g.lineTo(50, 360); g.fillStyle = '#9fb48c'; g.fill(); [396, 428, 460, 530, 562, 594, 660].forEach((y, i) => line(g, y, [440, 430, 300, 420, 440, 260, 380][i])); },
];
const WIN = (i, img) => (g, w, h, s) => {
  g.fillStyle = C.paper; g.fillRect(0, 0, w, h);
  g.fillStyle = C.sage; g.fillRect(0, 0, w, 78); g.fillStyle = C.ink; g.fillRect(0, 78, w, 5);
  mark(g, i, img, 26, 17, 44);
  const x = 84 + T(g, NAMES[i], 84, 40, 33, { w: 700 }), t = TAG[s.st];
  if (t) { g.font = `600 26px sans-serif`; const tw = t[0].length * 27 + 30; R(g, x + 20, 17, tw, 45, 15, t[1] === C.sage ? C.paper : t[1], C.ink, 4); T(g, t[0], x + 20 + tw / 2, 40, 26, { w: 600, a: 'center' }); }
  BODY[i](g, s);
};
const FRAME = (img) => (g, w, h, s) => {
  g.fillStyle = C.sage2; g.fillRect(0, 0, w, h);
  R(g, 158, 34, w - 158 - 206, h - 68, 44, '#e6ecdb', C.ink, 6);
  const cx = (158 + w - 206) / 2;
  T(g, ['窗口总览', '横排', '焦点模式'][s.mode], cx, 92, 46, { w: 700, a: 'center' });
  NAMES.forEach((_, i) => {
    const y = 58 + i * 112;
    if (s.on === i) R(g, 28, y - 14, 104, 104, 30, C.paper);
    mark(g, i, img, 44, y + 2, 72);
    const st = s.st[i], x = 116, yy = y + 6;
    if (!st) return;
    g.beginPath(); g.arc(x, yy, 20, 0, 7); g.fillStyle = st === 3 ? C.orange : st === 2 ? '#b9d3a2' : C.paper; g.fill(); g.lineWidth = 5; g.strokeStyle = C.ink; g.stroke();
    if (st === 3) T(g, '!', x, yy + 1, 30, { w: 800, a: 'center' });
    if (st === 2) { g.lineCap = g.lineJoin = 'round'; g.beginPath(); g.moveTo(x - 8, yy); g.lineTo(x - 2, yy + 7); g.lineTo(x + 9, yy - 7); g.stroke(); }
    if (st === 1) { const a = s.n * 0.9; g.beginPath(); g.arc(x, yy, 9, a, a + 4.2); g.stroke(); }
  });
  ['剪贴', '笔记', '任务', '收件', '融合'].forEach((q, i) => { const y = 90 + i * 150; R(g, w - 136, y - 34, 64, 56, 16, i === 4 ? C.orange : C.paper, C.ink, 5); sign(g, i, w - 104, y - 6); T(g, q, w - 104, y + 50, 29, { a: 'center', w: 600 }); });
};

// 右栏五个小图标：剪贴、笔记、任务、收件、融合
function sign(g, i, x, y) {
  g.save();
  g.translate(x, y);
  g.fillStyle = g.strokeStyle = C.ink;
  g.lineWidth = 5;
  g.lineCap = g.lineJoin = 'round';
  g.beginPath();
  if (i === 0) g.roundRect(-13, -13, 26, 29, 4), g.fillRect(-8, -19, 16, 9);
  if (i === 1) g.moveTo(-17, -12), g.lineTo(17, -12), g.moveTo(-17, 1), g.lineTo(17, 1), g.moveTo(-17, 14), g.lineTo(4, 14);
  if (i === 2) g.moveTo(-15, 1), g.lineTo(-4, 11), g.lineTo(16, -12);
  if (i === 3) g.moveTo(-18, 2), g.lineTo(-18, 15), g.lineTo(18, 15), g.lineTo(18, 2), g.moveTo(0, -17), g.lineTo(0, 4), g.moveTo(-8, -4), g.lineTo(0, 4), g.lineTo(8, -4);
  if (i === 4) g.arc(-8, 0, 12, 0, 7), g.moveTo(20, 0), g.arc(8, 0, 12, 0, 7);
  g.stroke();
  g.restore();
}

export class Fusion {
  constructor(app, img) {
    this.app = app;
    const { sun, scene } = app;
    this.group = new THREE.Group();
    this.group.position.copy(AI_AT);
    this.group.rotation.y = -0.35;
    scene.add(this.group);
    this.frame = new Slab(sun, { w: W, h: H, t: 0.7, r: 1.1, edge: 0.24, px: 70, draw: FRAME(img) });
    this.wins = NAMES.map((_, i) => new Slab(sun, { w: 5, h: 5, t: 0.26, r: 0.36, edge: 0.11, texW: TW, texH: TH, px: 100, draw: WIN(i, img) }));
    this.group.add(this.frame.mesh, ...this.wins.map((w) => w.mesh));
    this.st = [2, 1, 1, 3, 0, 2, 0, 0];
    this.main = 0;
    this.mode = 0;
    this.manual = false;
    this.n = 0;
    this.cur = this.wins.map(() => ({ x: 0, y: 0, z: 1, w: 5, h: 5, k: 0, zoom: 1, up: 0 }));
    this.home = new THREE.Vector3();
  }

  // 每扇窗口在外框里的位置
  goal(i) {
    const m = this.mode, order = [this.main, ...NAMES.keys()].filter((v, j, a) => a.indexOf(v) === j), j = order.indexOf(i);
    const cw = (X1 - X0 - GAP * 3) / 4;
    if (m === 0) { const ch = (Y1 - Y0 - GAP) / 2, c = i % 4, r = i >> 2; return { x: X0 + cw / 2 + c * (cw + GAP), y: Y1 - ch / 2 - r * (ch + GAP), w: cw, h: ch, k: 1, zoom: 1.12 }; }
    const rail = { x: -W / 2 + 0.8, y: H / 2 - 1.2 - i * 1.12, w: cw, h: 5, k: 0, zoom: 1 };
    if (m === 1) return j < 4 ? { x: X0 + cw / 2 + j * (cw + GAP), y: (Y0 + Y1) / 2, w: cw, h: Y1 - Y0, k: 1, zoom: 1 } : rail;
    const side = 5.7, mw = X1 - X0 - side - GAP, sh = (Y1 - Y0 - GAP * 3) / 4;
    if (j === 0) return { x: X0 + mw / 2, y: (Y0 + Y1) / 2, w: mw, h: Y1 - Y0, k: 1, zoom: mw / TW };
    return j < 5 ? { x: X1 - side / 2, y: Y1 - sh / 2 - (j - 1) * (sh + GAP), w: side, h: sh, k: 1, zoom: side / 6.6 } : rail;
  }

  set(mode, manual) {
    if (manual) this.manual = true;
    if (mode === this.mode) return;
    this.mode = mode;
    this.app.onMode(mode);
    this.dirty = true;
  }

  pick(ray) {
    if (this.app.S < 4.7 || this.app.S > 5.4) return -1;
    let best = -1, z = -9;
    this.wins.forEach((w, i) => { if (this.cur[i].k > 0.5 && w.hit(ray) && this.cur[i].z > z) (best = i), (z = this.cur[i].z); });
    return best;
  }

  click(ray) {
    const i = this.pick(ray);
    if (i < 0) return false;
    this.main = i;
    if (this.st[i] === 3) this.st[i] = 1;
    this.manual = true;
    this.mode === 2 ? (this.dirty = true) : this.set(2, true);
    return true;
  }

  // 上一章的 AI 窗口飞进第一格
  adopt(ai, k) {
    if (k <= 0) return;
    const g = this.goal(0);
    this.group.updateMatrixWorld();
    this.home.set(g.x, g.y, 0.9).applyMatrix4(this.at || this.group.matrixWorld);
    ai.pos.lerp(this.home, k);
    ai.mesh.scale.setScalar(1 + (g.w / ai.w - 1) * k);
  }

  update(S, p, dt, ray, over) {
    const on = S > 4.25 && S < 5.99, inn = sm(4.32, 4.88, S), out = sm(5.2, 5.75, S), t = this.app.t;
    this.group.visible = on;
    if (!on) {
      this.manual = false;
      this.main = 0;
      return;
    }
    if (!this.manual) this.set(S < 4.9 ? 0 : p < 0.36 ? 0 : p < 0.7 ? 1 : 2);
    this.at = this.at || new THREE.Matrix4().makeRotationY(-0.35).setPosition(AI_AT);
    this.group.position.set(AI_AT.x, AI_AT.y + (1 - inn) * 26 + out * 30, AI_AT.z);
    const n = Math.floor(t * 1.6);
    if (n !== this.n) {
      this.n = n;
      if (n % 9 === 0) this.st[1] = this.st[1] === 1 ? 2 : 1;
      if (n % 13 === 0) this.st[2] = this.st[2] === 1 ? 2 : 1;
      this.dirty = true;
      this.wins[1].paint({ st: this.st[1], n: this.st[1] === 1 ? n : 3 });
      this.wins[2].paint({ st: this.st[2], n: this.st[2] === 1 ? n : 9 });
    }
    if (this.dirty) {
      this.dirty = false;
      this.frame.paint({ mode: this.mode, st: this.st, n, on: this.mode ? this.main : -1 });
      this.wins.forEach((w, i) => (!w.state || w.state.st !== this.st[i]) && w.paint({ st: this.st[i], n }));
    }
    const hot = over ? this.pick(ray) : -1;
    this.hot = hot;
    this.wins.forEach((w, i) => {
      const c = this.cur[i], g = this.goal(i), k = 1 - Math.exp(-dt * (6.5 - i * 0.25));
      for (const q of ['x', 'y', 'w', 'h', 'zoom']) c[q] += (g[q] - c[q]) * k;
      const born = i === 0 ? sm(4.76, 4.86, S) : sm(4.5 + i * 0.045, 4.78 + i * 0.03, S);
      c.k += (g.k - c.k) * k;
      c.up += ((hot === i ? 0.55 : 0) - c.up) * (1 - Math.exp(-dt * 12));
      c.z = 0.52 + c.up + (c.k < 0.9 ? -0.2 : 0) + Math.sin(t * 1.1 + i) * 0.03;
      w.resize(c.w, c.h);
      w.u.uZoom.value = c.zoom;
      const far = i === 0 ? 0 : 1 - born;
      w.pos.set(c.x + far * (i % 4 - 1.5) * 9, c.y + far * 7, c.z + far * 12);
      w.rot.set(far * 1.2, far * (i % 2 ? 1.4 : -1.4), 0);
      w.scale(c.k * (i === 0 ? born : 0.3 + 0.7 * born) * (born > 0 ? 1 : 0));
      w.mesh.updateMatrixWorld();
    });
  }
}
