// 八个功能各一张小演示图：按下功能键时弹出来。画布 848 × 538。
import { C, T, R, GLYPH } from './ui.js';

const M = 'ui-monospace,"SF Mono",Menlo,Consolas,"PingFang SC",monospace';
const bg = (g, w, h, c = C.paper) => ((g.fillStyle = c), g.fillRect(0, 0, w, h));
const line = (g, x, y, w, c = C.line) => R(g, x, y, w, 15, 8, c);
const pill = (g, s, x, y, c = C.sage, size = 28) => { g.font = `600 ${size}px sans-serif`; const w = [...s].reduce((a, q) => a + size * (q.charCodeAt(0) > 255 ? 1.02 : 0.58), 0) + 34; R(g, x, y - size * 0.82, w, size * 1.64, size * 0.6, c, C.ink, 4); T(g, s, x + w / 2, y + 1, size, { w: 600, a: 'center' }); return w; };
const stroke = (g, w, c, pts, close) => { g.lineWidth = w; g.strokeStyle = c; g.lineCap = g.lineJoin = 'round'; g.beginPath(); pts.forEach(([x, y], i) => (i ? g.lineTo(x, y) : g.moveTo(x, y))); if (close) g.closePath(); g.stroke(); };
const tick = (g, x, y, on) => { R(g, x, y - 20, 40, 40, 11, on ? C.orange : '#fff', C.ink, 5); if (on) stroke(g, 6, C.ink, [[x + 10, y + 1], [x + 17, y + 9], [x + 30, y - 9]]); };
const lens = (g, x, y) => { g.lineWidth = 6; g.strokeStyle = C.ink; g.beginPath(); g.arc(x, y, 13, 0, 7); g.stroke(); stroke(g, 6, C.ink, [[x + 10, y + 10], [x + 20, y + 20]]); };
const padlock = (g, x, y, s, c = C.orange) => { g.lineWidth = s * 0.13; g.strokeStyle = C.ink; g.lineCap = 'round'; g.beginPath(); g.arc(x, y - s * 0.12, s * 0.27, Math.PI, 0); g.lineTo(x + s * 0.27, y + s * 0.1); g.moveTo(x - s * 0.27, y - s * 0.12); g.lineTo(x - s * 0.27, y + s * 0.1); g.stroke(); R(g, x - s * 0.44, y, s * 0.88, s * 0.62, s * 0.17, c, C.ink, s * 0.1); g.fillStyle = C.ink; g.beginPath(); g.arc(x, y + s * 0.29, s * 0.09, 0, 7); g.fill(); };

export const FEAT = [
  // 剪贴板历史：图片里的字也能搜到
  (g, w, h) => {
    bg(g, w, h);
    R(g, 34, 30, w - 68, 80, 24, '#fff', C.ink, 5); lens(g, 74, 66); T(g, 'range', 112, 71, 36, { w: 600 }); g.fillStyle = C.orange; g.fillRect(212, 50, 5, 42); T(g, '1 条', w - 66, 71, 30, { a: 'right', c: C.soft });
    R(g, 34, 134, w - 68, 178, 22, C.cream); R(g, 54, 154, 470, 138, 14, C.ink); T(g, '$ go run .', 76, 188, 28, { f: M, c: C.cream }); R(g, 292, 214, 98, 40, 7, C.orange); T(g, 'panic: index', 76, 234, 28, { f: M, c: '#ffb36e' }); T(g, 'range', 300, 235, 28, { f: M, w: 700 }); T(g, '[3]', 402, 234, 28, { f: M, c: '#ffb36e' });
    T(g, '截图里的字', 552, 198, 32, { w: 700 }); T(g, '昨天 18:20', 552, 246, 28, { c: C.soft });
    R(g, 34, 330, w - 68, 174, 22, C.cream); T(g, 'sk-9f3a7c21e8', 66, 384, 36, { f: M }); T(g, '含密钥，到时间自动删掉', 66, 446, 30, { c: C.soft }); pill(g, '10 分钟后删除', w - 306, 384, C.orange);
  },
  // 区域截图
  (g, w, h) => {
    bg(g, w, h, '#8f9c84'); g.fillStyle = '#7e8c74'; g.beginPath(); g.moveTo(0, 330); g.bezierCurveTo(220, 210, 420, 380, w, 240); g.lineTo(w, h); g.lineTo(0, h); g.fill();
    R(g, 96, 44, w - 192, 340, 6, C.paper); R(g, 96, 44, w - 192, 340, 6, null, C.orange, 7);
    T(g, '导出失败', 140, 104, 42, { w: 700 }); T(g, '联系', 140, 176, 32); for (let i = 0; i < 9; i++) for (let j = 0; j < 2; j++) R(g, 214 + i * 24, 156 + j * 22, 24, 22, 0, ['#fd8c2c', '#f7a65e', '#e67a1f'][(i * 2 + j * 5) % 3]);
    line(g, 140, 232, 420); line(g, 140, 266, 340); R(g, 140, 306, 190, 52, 16, C.sage, C.ink, 4); T(g, '重试', 235, 333, 29, { a: 'center', w: 600 });
    stroke(g, 9, C.ear, [[560, 330], [470, 336], [360, 333]]); stroke(g, 9, C.ear, [[388, 312], [358, 333], [390, 352]]); T(g, '点了没反应', 574, 326, 30, { w: 700, c: C.ear });
    for (const [x, y] of [[96, 44], [w - 96, 44], [96, 384], [w - 96, 384]]) { g.beginPath(); g.arc(x, y, 14, 0, 7); g.fillStyle = '#fff'; g.fill(); g.lineWidth = 6; g.strokeStyle = C.orange; g.stroke(); }
    R(g, 96, 412, w - 192, 88, 26, C.paper, C.ink, 5); ['长图', '标注', '钉住', '识字', '打码'].forEach((s, i) => { const x = 164 + i * 130; if (i === 4) R(g, x - 54, 424, 108, 64, 18, C.orange); T(g, s, x, 457, 32, { a: 'center', w: 600 }); });
  },
  // 笔记和任务
  (g, w, h) => {
    bg(g, w, h); T(g, '今天', 44, 66, 46, { w: 800 }); T(g, '3 件，做完 1 件', 154, 70, 30, { c: C.soft });
    [['跑全量测试', 1], ['写更新说明', 0, '16:00'], ['回复设计评审', 0, '5 分钟后提醒']].forEach(([s, on, p], i) => { const y = 154 + i * 94; R(g, 34, y - 40, w - 68, 80, 20, C.cream); tick(g, 60, y, on); T(g, s, 122, y + 1, 36, { w: 600, c: on ? C.soft : C.ink }); if (on) stroke(g, 4, C.soft, [[122, y + 2], [302, y + 2]]); if (p) pill(g, p, w - (i === 2 ? 292 : 170), y, i === 2 ? C.orange : C.sage); });
    R(g, 34, 414, w - 68, 90, 24, C.sage); stroke(g, 7, C.ink, [[76, 446], [122, 446]]); stroke(g, 7, C.ink, [[110, 434], [124, 446], [110, 458]]); stroke(g, 7, C.ink, [[122, 474], [76, 474]]); stroke(g, 7, C.ink, [[88, 462], [74, 474], [88, 486]]); T(g, '和「提醒事项」双向同步', 156, 460, 34, { w: 600 });
  },
  // 提示词模板
  (g, w, h, img) => {
    bg(g, w, h, C.sage); T(g, '用模板发送', 40, 60, 40, { w: 800 }); if (img.cursor.naturalWidth) g.drawImage(img.cursor, w - 296, 36, 46, 46); T(g, 'Cursor 常用', w - 238, 60, 30, { w: 600 });
    ['代码审查', '翻译成英文', '总结成三点'].forEach((s, i) => { const y = 142 + i * 88; R(g, 34, y - 36, 292, 74, 20, i ? 'rgba(255,246,234,.55)' : C.orange, i ? null : C.ink, 5); T(g, s, 62, y + 1, 34, { w: i ? 500 : 700 }); });
    R(g, 352, 106, w - 386, 398, 24, C.paper, C.ink, 5); T(g, '先指出会越界的地方，', 384, 154, 34); T(g, '再给出最小改动的修复。', 384, 202, 34);
    [[246, 'code', 'func (q *Queue) pick('], [332, 'term', 'panic: index out of']].forEach(([y, k, s]) => { R(g, 384, y, w - 450, 72, 16, C.cream, C.ink, 4); GLYPH[k](g, 402, y + 18, 36); T(g, s, 452, y + 37, 26, { f: M }); }); line(g, 384, 432, 300); line(g, 384, 462, 210);
    R(g, 34, 420, 292, 84, 22, C.paper, C.ink, 5); T(g, '发送', 180, 463, 35, { w: 700, a: 'center' });
  },
  // 命令面板
  (g, w, h) => {
    bg(g, w, h, C.sage2); R(g, 34, 32, w - 68, 94, 28, '#fff', C.ink, 6); lens(g, 80, 76); T(g, '合并', 124, 81, 42, { w: 600 }); g.fillStyle = C.orange; g.fillRect(218, 56, 6, 50); T(g, '⌘ K', w - 68, 81, 34, { a: 'right', w: 600, c: C.soft });
    R(g, 34, 148, w - 68, 356, 28, C.paper, C.ink, 5);
    [['动作', '合并选中的卡片', '⌘ M'], ['卡片', '合并前先跑一遍回归', ''], ['任务', '合并账单页的改动', '周五']].forEach(([k, s, e], i) => { const y = 210 + i * 114; if (!i) R(g, 50, y - 46, w - 100, 92, 20, C.orange); T(g, k, 80, y + 1, 29, { c: i ? C.soft : C.ink, w: 600 }); T(g, s, 168, y + 1, 37, { w: i ? 500 : 700 }); T(g, e, w - 80, y + 1, 31, { a: 'right', w: 600, c: i ? C.soft : C.ink }); });
  },
  // 粘贴为…
  (g, w, h) => {
    bg(g, w, h, C.sage); T(g, '粘贴为…', 42, 62, 42, { w: 800 }); T(g, '⌥ Enter', w - 44, 62, 32, { a: 'right', w: 600, c: C.soft });
    R(g, 34, 108, 300, 396, 24, C.paper, C.ink, 5); ['代码块', '引用 + 出处', '纯文本', '合成一行'].forEach((s, i) => { const y = 160 + i * 94; if (!i) R(g, 48, y - 40, 272, 80, 18, C.orange); T(g, s, 74, y + 1, 35, { w: i ? 500 : 700 }); });
    R(g, 358, 108, w - 392, 396, 24, C.ink); ['```go', 'if i >= len(q.cards) {', '    return Card{}', '}', 'return q.cards[i]', '```'].forEach((s, i) => T(g, s, 386, 160 + i * 58, 29, { f: M, c: i % 5 ? C.cream : '#ffb36e' }));
  },
  // 区域提醒
  (g, w, h) => {
    bg(g, w, h, C.sage2); R(g, 34, 34, 530, 330, 22, C.paper, C.ink, 5); g.fillStyle = C.sage; g.fillRect(37, 37, 524, 52); T(g, '发布流水线', 66, 64, 29, { w: 600 });
    ['拉取代码', '跑测试'].forEach((s, i) => { tick(g, 66, 132 + i * 56, 1); T(g, s, 124, 133 + i * 56, 32); }); line(g, 330, 124, 180); line(g, 330, 180, 130);
    const q = (x, y, a, b) => stroke(g, 10, C.orange, [[x, y + 26 * b], [x, y], [x + 26 * a, y]]); R(g, 58, 232, 482, 108, 12, 'rgba(253,140,44,.2)'); q(54, 228, 1, 1); q(544, 228, -1, 1); q(54, 344, 1, -1); q(544, 344, -1, -1); T(g, '已部署到线上', 88, 270, 38, { w: 700 }); R(g, 88, 302, 420, 20, 10, C.orange, C.ink, 4);
    R(g, 34, 392, 530, 112, 24, C.paper, C.ink, 5); T(g, '出现「已部署」时', 66, 428, 32); T(g, '提醒我，并推送到手机', 66, 472, 32, { w: 700 });
    R(g, 610, 60, 200, 420, 38, C.ink); R(g, 624, 74, 172, 392, 27, C.cream); R(g, 672, 86, 76, 18, 9, C.ink); T(g, '14:32', 710, 158, 44, { w: 700, a: 'center' }); R(g, 634, 210, 152, 122, 20, '#fff', C.ink, 4); T(g, 'Toskr', 650, 240, 24, { w: 700, c: C.ear }); T(g, '已部署', 650, 274, 30, { w: 700 }); T(g, '到线上', 650, 308, 30, { w: 700 });
  },
  // 本机加密
  (g, w, h) => {
    bg(g, w, h); R(g, 34, 40, 318, 266, 24, C.cream, C.ink, 5); T(g, '你看到的', 62, 84, 28, { c: C.soft }); ['日志发到 ops@…', '先回滚再排查', '周五前合进主干'].forEach((s, i) => T(g, s, 62, 142 + i * 54, 33));
    stroke(g, 11, C.ink, [[380, 173], [446, 173]]); stroke(g, 11, C.ink, [[424, 150], [448, 173], [424, 196]]);
    R(g, 478, 40, w - 512, 266, 24, C.ink); T(g, '硬盘上的', 506, 84, 28, { c: 'rgba(253,235,217,.7)' }); ['9f 3a 7c 21 e8 04', 'b1 5d 0e 92 6a c7', '48 fb 13 d0 85 2e'].forEach((s, i) => T(g, s, 506, 142 + i * 54, 29, { f: M, c: '#ffb36e' }));
    R(g, 34, 334, w - 68, 170, 28, C.sage); padlock(g, 118, 402, 92); T(g, 'AES-256-GCM 加密', 200, 392, 38, { w: 700 }); T(g, '密钥只放在这台 Mac 的登录钥匙串里', 200, 448, 32);
  },
];
