// 场景里所有界面的画法。单位：100 = 1 个世界单位。示意内容是同一个故事：一次线上报错。
const F = '-apple-system,BlinkMacSystemFont,"PingFang SC","Hiragino Sans GB","Microsoft YaHei",sans-serif';
const M = 'ui-monospace,"SF Mono",Menlo,Consolas,"PingFang SC",monospace';
export const C = { ink: '#2f2a27', soft: 'rgba(47,42,39,.62)', line: 'rgba(47,42,39,.16)', paper: '#fff6ea', cream: '#fdebd9', sage: '#d4dec6', sage2: '#c3d0b3', orange: '#fd8c2c', ear: '#cd5e15', pick: '#ffd2a3', night: '#2f2a27' };

export const T = (g, s, x, y, size = 34, { w = 500, c = C.ink, f = F, a = 'left' } = {}) => {
  g.font = `${w} ${size}px ${f}`;
  g.fillStyle = c;
  g.textAlign = a;
  g.textBaseline = 'middle';
  g.fillText(s, x, y);
  return g.measureText(s).width;
};
export const R = (g, x, y, w, h, r, fill, stroke, lw = 5) => {
  g.beginPath();
  g.roundRect(x, y, w, h, r);
  if (fill) (g.fillStyle = fill), g.fill();
  if (stroke) (g.strokeStyle = stroke), (g.lineWidth = lw), g.stroke();
};
const icon = (g, img, x, y, s) => img && img.complete && img.naturalWidth && g.drawImage(img, x, y, s, s);

// 通用图形：来源应用不用真实图标，画成一眼能懂的样子
export const GLYPH = {
  chat: (g, x, y, s) => { R(g, x, y, s, s, s * 0.26, C.sage, C.ink, s * 0.08); R(g, x + s * 0.22, y + s * 0.27, s * 0.56, s * 0.36, s * 0.15, C.ink); g.beginPath(); g.moveTo(x + s * 0.34, y + s * 0.6); g.lineTo(x + s * 0.34, y + s * 0.8); g.lineTo(x + s * 0.54, y + s * 0.6); g.fill(); },
  web: (g, x, y, s) => { R(g, x, y, s, s, s * 0.26, C.cream, C.ink, s * 0.08); g.lineWidth = s * 0.07; g.beginPath(); g.arc(x + s / 2, y + s / 2, s * 0.27, 0, 7); g.moveTo(x + s * 0.23, y + s / 2); g.lineTo(x + s * 0.77, y + s / 2); g.ellipse(x + s / 2, y + s / 2, s * 0.12, s * 0.27, 0, 0, 7); g.stroke(); },
  code: (g, x, y, s) => { R(g, x, y, s, s, s * 0.26, C.orange, C.ink, s * 0.08); g.lineWidth = s * 0.09; g.lineCap = g.lineJoin = 'round'; g.beginPath(); g.moveTo(x + s * 0.4, y + s * 0.32); g.lineTo(x + s * 0.24, y + s * 0.5); g.lineTo(x + s * 0.4, y + s * 0.68); g.moveTo(x + s * 0.6, y + s * 0.32); g.lineTo(x + s * 0.76, y + s * 0.5); g.lineTo(x + s * 0.6, y + s * 0.68); g.stroke(); },
  term: (g, x, y, s) => { R(g, x, y, s, s, s * 0.26, C.ink, C.ink, s * 0.08); g.strokeStyle = C.cream; g.lineWidth = s * 0.09; g.lineCap = g.lineJoin = 'round'; g.beginPath(); g.moveTo(x + s * 0.26, y + s * 0.34); g.lineTo(x + s * 0.44, y + s * 0.5); g.lineTo(x + s * 0.26, y + s * 0.66); g.moveTo(x + s * 0.54, y + s * 0.68); g.lineTo(x + s * 0.76, y + s * 0.68); g.stroke(); },
};

// 窗口外壳
function shell(g, w, h, title, glyph, dark) {
  g.fillStyle = dark ? '#3a3531' : C.paper;
  g.fillRect(0, 0, w, h);
  g.fillStyle = dark ? '#4a443f' : C.sage;
  g.fillRect(0, 0, w, 74);
  g.fillStyle = C.ink;
  g.fillRect(0, 74, w, 6);
  [C.orange, C.cream, '#9fb48c'].forEach((c, i) => { g.beginPath(); g.arc(38 + i * 34, 37, 10.5, 0, 7); g.fillStyle = c; g.fill(); g.lineWidth = 4; g.strokeStyle = C.ink; g.stroke(); });
  g.font = `600 31px ${F}`;
  const tw = g.measureText(title).width, x = (w - tw) / 2 + 22;
  if (typeof glyph === 'string') GLYPH[glyph](g, x - 50, 18, 38);
  else icon(g, glyph, x - 50, 17, 40);
  T(g, title, x, 39, 31, { w: 600, c: dark ? C.cream : C.ink });
}
const sel = (g, x, y, w, h) => R(g, x, y, w, h, 9, C.pick);

// 四个来源窗口。选中的那几行是要收走的内容；PICK 是它在窗口里的位置
export const PICK = [[440, 338, 640, 118], [430, 330, 720, 170], [430, 300, 760, 176], [430, 310, 790, 210]];
export const WINS = [
  (g, w, h) => {
    shell(g, w, h, '群聊', 'chat');
    const av = (y, c, s) => { g.beginPath(); g.arc(64, y, 30, 0, 7); g.fillStyle = c; g.fill(); g.lineWidth = 5; g.strokeStyle = C.ink; g.stroke(); T(g, s, 64, y + 2, 26, { w: 700, a: 'center' }); };
    av(150, C.sage, '林'); T(g, '小林', 112, 128, 25, { c: C.soft }); R(g, 110, 148, 440, 66, 20, C.cream); T(g, '导出接口又挂了，谁看一下', 132, 182, 33);
    av(290, C.orange, '哲'); T(g, '阿哲', 112, 264, 25, { c: C.soft }); R(g, 110, 284, 650, 118, 20, C.cream);
    sel(g, 126, 296, 616, 94); T(g, '日志发到 ops@example.com，', 132, 321, 33); T(g, '机器 10.2.3.18，先回滚再排查。', 132, 366, 33);
    R(g, 30, h - 82, w - 60, 58, 20, null, C.line, 4); T(g, '发消息', 58, h - 52, 30, { c: C.soft });
  },
  (g, w, h) => {
    shell(g, w, h, '网页', 'web');
    T(g, '代码审查提示词', 56, 144, 44, { w: 700 }); T(g, '收藏 218', 56, 200, 26, { c: C.soft });
    sel(g, 44, 236, w - 108, 142);
    ['先指出这段代码里会越界的地方，', '再给出最小改动的修复，', '不要重写整个函数。'].forEach((s, i) => T(g, s, 56, 262 + i * 46, 34));
    R(g, 56, 410, w - 190, 15, 8, C.line); R(g, 56, 442, w - 300, 15, 8, C.line);
  },
  (g, w, h) => {
    shell(g, w, h, '编辑器', 'code');
    sel(g, 78, 176, w - 110, 148);
    const L = [['// 按序号取卡片', C.soft], ['func (q *Queue) pick(i int) Card {'], ['    return q.cards[i]'], ['}'], [''], ['func (q *Queue) push(c Card) {'], ['    q.cards = append(q.cards, c)']];
    L.forEach(([s, c], i) => { T(g, String(41 + i), 56, 132 + i * 48 + (i ? 20 : 8), 27, { f: M, c: 'rgba(47,42,39,.38)', a: 'right' }); T(g, s, 88, 132 + i * 48 + (i ? 20 : 8), 31, { f: M, c: c || (i === 1 || i === 5 ? C.ear : C.ink) }); });
  },
  (g, w, h) => {
    shell(g, w, h, '终端', 'term', true);
    R(g, 30, 176, w - 60, 178, 9, 'rgba(253,140,44,.36)');
    const o = { f: M, c: C.cream };
    T(g, '$ cd queue', 48, 134, 31, o);
    T(g, '$ API_KEY=sk-9f3a7c21e8 go run .', 48, 206, 31, o); T(g, 'panic: index out of range [3]', 48, 252, 31, { f: M, c: '#ffb36e' }); T(g, 'goroutine 1 [running]:', 48, 298, 31, o); T(g, 'main.pick(0x3)', 48, 338, 31, o);
    T(g, '$', 48, 404, 31, o); g.fillStyle = C.cream; g.fillRect(80, 388, 17, 33);
  },
];

// 一行里带占位符的文字：k 是替换进度，0 原文，1 占位符
function swap(g, x, y, size, raw, tag, k, f = F) {
  g.font = `400 ${size}px ${f}`;
  const a = g.measureText(raw).width;
  g.font = `700 ${size * 0.86}px ${M}`;
  const b = g.measureText(tag).width + 26, e = k * k * (3 - 2 * k), w = a + (b - a) * e;
  if (k < 0.5) (g.globalAlpha = 1 - k * 2), T(g, raw, x, y, size, { f }), (g.globalAlpha = 1);
  if (k > 0) {
    g.save();
    g.beginPath();
    g.rect(x - 4, y - size, (w + 8) * Math.min(1, k * 1.6), size * 2);
    g.clip();
    R(g, x + 1, y - size * 0.68, w - 2, size * 1.34, 10, C.orange, C.ink, 4);
    T(g, tag, x + 14, y + 1, size * 0.86, { w: 700, f: M });
    g.restore();
  } else {
    // 还没换掉的敏感内容，底下一道波浪线
    g.strokeStyle = C.ear; g.lineWidth = 4; g.beginPath();
    for (let i = 0; i <= a; i += 4) g.lineTo(x + i, y + size * 0.66 + Math.sin(i * 0.42) * 3);
    g.stroke();
  }
  return w;
}

// 四张卡片。s：{ no 序号, f1 f2 替换进度 }。SECRET 是敏感内容在卡片里的位置（卡片中心为原点，世界单位）
export const SECRET = [{ card: 0, x: -0.9, y: 0.43 }, { card: 0, x: -2.1, y: -0.06 }, { card: 3, x: -0.6, y: 0.47 }];
const FROM = [['chat', '群聊'], ['web', '网页'], ['code', '编辑器'], ['term', '终端截图']];
const BODY = [
  (g, s) => {
    let x = 112 + T(g, '日志发到 ', 112, 54, 34);
    x += swap(g, x, 54, 34, 'ops@example.com', '[EMAIL_01]', s.f0 || 0); T(g, '，', x, 54, 34);
    x = 112 + T(g, '机器 ', 112, 103, 34);
    x += swap(g, x, 103, 34, '10.2.3.18', '[IP_ADDRESS_01]', s.f1 || 0); T(g, '，先回滚再排查。', x, 103, 34);
  },
  (g) => { T(g, '先指出这段代码里会越界的地方，再给出最小', 112, 54, 34); T(g, '改动的修复，不要重写整个函数。', 112, 103, 34); },
  (g) => { T(g, 'func (q *Queue) pick(i int) Card {', 112, 42, 29, { f: M, c: C.ear }); T(g, '    return q.cards[i]', 112, 79, 29, { f: M }); T(g, '}', 112, 116, 29, { f: M }); },
  (g, s, w) => {
    R(g, 112, 18, w - 144, 114, 16, C.ink);
    const o = { f: M, c: C.cream };
    let x = 134 + T(g, '$ API_KEY=', 134, 50, 28, o);
    const a = T(g, 'sk-9f3a7c21e8', x, 50, 28, o), k = s.f2 || 0;
    if (k > 0) R(g, x - 3, 32, (a + 6) * Math.min(1, k * 1.2), 36, 6, C.orange);
    else { g.strokeStyle = C.orange; g.lineWidth = 4; g.beginPath(); for (let i = 0; i <= a; i += 4) g.lineTo(x + i, 69 + Math.sin(i * 0.42) * 3); g.stroke(); }
    T(g, ' go run .', x + a, 50, 28, o); T(g, 'panic: index out of range [3]', 134, 99, 28, { f: M, c: '#ffb36e' });
  },
];
export const CARD = (id) => (g, w, h, s) => {
  g.fillStyle = C.paper;
  g.fillRect(0, 0, w, h);
  g.beginPath(); g.arc(58, 56, 29, 0, 7); g.fillStyle = s.no === 1 && id === 1 ? C.orange : C.sage; g.fill(); g.lineWidth = 5; g.strokeStyle = C.ink; g.stroke();
  T(g, String(s.no || id + 1), 58, 58, 34, { w: 800, a: 'center' });
  BODY[id](g, s, w);
  GLYPH[FROM[id][0]](g, 112, h - 47, 30);
  T(g, FROM[id][1], 152, h - 31, 25, { c: C.soft });
  // 拖动把手
  g.fillStyle = 'rgba(47,42,39,.3)';
  for (let i = 0; i < 6; i++) { g.beginPath(); g.arc(w - 46 + (i % 2) * 16, h - 46 + Math.floor(i / 2) * 14, 4, 0, 7); g.fill(); }
};
export const NCARD = 4;

// Toskr 面板：结构照真实面板，颜色用这个世界的
export const BOARD = (img) => (g, w, h) => {
  g.fillStyle = C.sage; g.fillRect(0, 0, w, h);
  T(g, 'Toskr', 48, 62, 40, { w: 800 });
  icon(g, img.claude, 48, 102, 46); T(g, 'Claude', 108, 127, 34, { w: 700 }); g.beginPath(); g.arc(250, 127, 9, 0, 7); g.fillStyle = '#5b8a4a'; g.fill(); T(g, '可发送', 270, 127, 30, { c: C.soft });
  R(g, w - 420, 88, 376, 74, 24, C.sage2); R(g, w - 294, 94, 122, 62, 20, C.paper);
  ['剪贴', '笔记', '任务'].forEach((s, i) => T(g, s, w - 357 + i * 124, 126, 31, { a: 'center', w: i === 1 ? 700 : 400, c: i === 1 ? C.ink : C.soft }));
  R(g, 34, h - 118, w - 68, 92, 28, C.paper);
  T(g, '已选 4', 70, h - 71, 33, { w: 600 });
  R(g, w - 330, h - 108, 280, 72, 24, C.orange, C.ink, 5);
  T(g, '发送', w - 236, h - 71, 34, { w: 700, a: 'center' }); T(g, '⌘ Enter', w - 128, h - 71, 27, { w: 600, a: 'center' });
};

// 目标应用：输入框 → 粘贴好 → 发出 → 回复。s.t：到达后过了几秒
const MSG = ['先指出这段代码里会越界的地方，再给出最小改动的修复，不要', '重写整个函数。', '日志发到 [EMAIL_01]，机器 [IP_ADDRESS_01]，先回滚再排查。', 'func (q *Queue) pick(i int) Card { return q.cards[i] }'];
const REPLY = [['pick 没有检查 i。队列里只有 3 张，i 传了 3 就越界。'], ['最小改动，在函数开头加一段：'], ['if i >= len(q.cards) {', 1], ['    return Card{}', 1], ['}', 1]];
function message(g, x, y, w) {
  MSG.forEach((s, i) => T(g, s, x, y + i * 44 + (i > 1 ? 14 : 0) + (i > 2 ? 14 : 0), i === 3 ? 27 : 31, i === 3 ? { f: M } : {}));
  R(g, x, y + 186, 330, 74, 12, C.ink); T(g, '$ API_KEY=', x + 16, y + 209, 18, { f: M, c: C.cream }); R(g, x + 128, y + 199, 128, 19, 4, C.orange); T(g, 'panic: index out of range [3]', x + 16, y + 238, 17, { f: M, c: '#ffb36e' });
}
export const AI = (img) => (g, w, h, s) => {
  shell(g, w, h, 'Claude', img.claude);
  const t = s.t ?? -1, L = 120, W = w - 240;
  if (t < 0) { icon(g, img.claude, w / 2 - 44, h * 0.3 - 44, 88); T(g, '今天要做什么？', w / 2, h * 0.3 + 92, 48, { w: 600, a: 'center' }); }
  const sent = t > 1.5;
  const bh = t < 0 || sent ? 104 : 104 + 300 * Math.min(1, t * 5), by = h - 60 - bh;
  R(g, L, by, W, bh, 34, '#fffdf8', t >= 0 && !sent ? C.orange : C.ink, t >= 0 && !sent ? 9 : 6);
  if (t < 0 || sent) { T(g, '给 Claude 发消息', L + 40, by + 53, 32, { c: C.soft }); if (t < 0 && s.blink) { g.fillStyle = C.ink; g.fillRect(L + 34, by + 32, 4, 42); } }
  else if (t > 0.12) message(g, L + 40, by + 50, W - 80);
  R(g, w - L - 88, h - 60 - 86, 68, 68, 22, t >= 0 && !sent ? C.orange : C.sage, C.ink, 5);
  g.strokeStyle = C.ink; g.lineWidth = 7; g.lineCap = g.lineJoin = 'round'; g.beginPath(); const ax = w - L - 54, ay = h - 112; g.moveTo(ax, ay + 16); g.lineTo(ax, ay - 14); g.moveTo(ax - 13, ay - 2); g.lineTo(ax, ay - 15); g.lineTo(ax + 13, ay - 2); g.stroke();
  if (sent) {
    const k = Math.min(1, (t - 1.5) * 4);
    g.globalAlpha = k; R(g, L + 130, 120, W - 130, 304, 30, C.sage); message(g, L + 168, 160, W); g.globalAlpha = 1;
    let n = Math.floor((t - 2.2) * 26), y = 486;
    icon(g, img.claude, L, 462, 52);
    if (n > 0) R(g, L + 70, y + 92, W - 190, n > 44 ? 150 : 0, 14, C.cream);
    for (const [line, code] of REPLY) { if (n <= 0) break; T(g, line.slice(0, n), L + 78 + (code ? 20 : 0), y, code ? 29 : 33, code ? { f: M } : {}); n -= line.length; y += code ? 42 : 54; if (!code && line.includes('一段')) y += 10; }
  }
};
