import * as THREE from 'three';
import { U, Sun, makeMat } from './env.js';
import { Keys } from './keys.js';
import { Mark } from './mark.js';
import { Flock } from './flock.js';
import { Post } from './post.js';
import { Letters } from './letters.js';
import { Director, LOOKS } from './director.js';
import { SAY } from './say.js';
import { pacer } from './pace.js';
import { Story, BOARD_AT, AI_AT, sm } from './story.js';
import { Fusion } from './fusion.js';
import { Pad, PAD, FEATS, padKeys } from './pad.js';

const Q = new URLSearchParams(location.search), $ = (s) => document.querySelector(s), $$ = (s) => [...document.querySelectorAll(s)];
const root = document.documentElement;
if (Q.has('debug')) {
  window.__log = [];
  addEventListener('error', (e) => window.__log.push(String(e.message)));
  addEventListener('unhandledrejection', (e) => window.__log.push(String((e.reason && e.reason.stack) || e.reason)));
  const ce = console.error;
  console.error = (...a) => (window.__log.push(a.map(String).join(' ').slice(0, 1500)), ce(...a));
}

const calmQ = matchMedia('(prefers-reduced-motion: reduce)');
// 矮到标题和卡片放不下（比如放大到 300%）：用普通网页
const tiny = matchMedia('(max-height:320px),(max-width:560px) and (max-height:520px)');
const app = { calm: calmQ.matches, S: 0, goal: 0, W: innerWidth, H: innerHeight, t: 0 };

async function start() {
  const canvas = $('#gl'), TOUCH = matchMedia('(hover: none)').matches, foot = $('.foot');
  const renderer = new THREE.WebGLRenderer({ canvas, antialias: false, alpha: false, powerPreference: 'high-performance', stencil: false });
  renderer.outputColorSpace = THREE.LinearSRGBColorSpace;
  renderer.toneMapping = THREE.NoToneMapping;
  renderer.info.autoReset = false;

  const scene = new THREE.Scene(), cam = new THREE.PerspectiveCamera(30, 1, 0.5, 420);
  scene.add(cam);
  const sun = new Sun(2048), post = new Post(4);

  const v = new URL(import.meta.url).search; // 自己地址上的版本号（version.py 加的）
  const [buf, tex] = await Promise.all([fetch('assets/mark.bin' + v).then((r) => r.arrayBuffer()), new THREE.TextureLoader().loadAsync('assets/mark.webp' + v), document.fonts.load('900 40px Rounded', '攒 A')]);
  const img = {};
  await Promise.all(['claude', 'chatgpt', 'deepseek', 'cursor', 'gemini'].map((n) => new Promise((ok) => { const i = (img[n] = new Image()); i.onload = i.onerror = ok; i.src = `assets/i/${n}.webp${v}`; })));
  const mark = new Mark(buf, tex, sun);
  scene.add(mark.group);

  const keys = new Keys({
    font: 'Rounded',
    holes: [[-4.75, -1.5, 4.75, 1.5], [-8, 10, -3, 13], [37.9, -9.6, 47.1, -6.6], [PAD[0] - 6, PAD[1] - 6, PAD[0] + 6, PAD[1] + 6]],
    special: [{ id: 'shift', x: -5.5, z: 11.5, w: 5, d: 3, color: 2, big: 0.8 }, { id: 'cmd', x: 39.9, z: -8.1, w: 4, d: 3, color: 1, big: 0.8 }, { id: 'ret', x: 44.5, z: -8.1, w: 5, d: 3, color: 2, big: 0.8 }, ...padKeys()],
    area: [-64, -84, 120, 44],
  });
  scene.add(keys.group);
  for (const c of keys.chunks) sun.add(c.mesh, keys.depth);

  const flock = new Flock(+(Q.get('fw') || 80), +(Q.get('fh') || 56), sun);
  scene.add(flock.mesh);
  cam.add(flock.near);

  const sky = new THREE.Mesh(
    new THREE.SphereGeometry(300, 32, 16),
    makeMat({ side: THREE.BackSide, depthWrite: false, vertexShader: 'out vec3 vD; void main(){ vD = position; gl_Position = projectionMatrix * viewMatrix * vec4(position + cameraPosition, 1.); }', fragmentShader: 'in vec3 vD; out vec4 o; void main(){ vec3 d = normalize(vD); vec3 c = skyCol(d, 0.); float s = dot(d, uSun); c = mix(c, uGlow * 1.6 + .5, uDisc * smoothstep(.9952, .9956, s)); o = vec4(c, 1.); }' }),
  );
  sky.renderOrder = -1;
  sky.frustumCulled = false;
  scene.add(sky);

  Object.assign(app, { scene, sun, keys, dir: new Director(cam) });
  const story = (app.story = new Story(app, img));
  app.fusion = new Fusion(app, img);
  const pad = (app.pad = new Pad(app, mark, img));
  const dir = app.dir, probe = new THREE.PerspectiveCamera();
  const letters = new Letters('Rounded', sun);
  const secs = $$('.ch'), titles = secs.map((s, i) => letters.title(s.querySelector('[data-t]'), { dist: [15, 15, 13, 13, 16, 22, 18, 20][i] }));
  titles.forEach((t) => scene.add(t.group));

  const K = Object.fromEntries(keys.special.map((k) => [k.id, k]));
  const stamps = [letters.stamp('⇧', K.shift, 2.7, keys.rip), letters.stamp('⌘', K.cmd, 2.5, keys.rip), letters.stamp('⏎', K.ret, 2.6, keys.rip), ...FEATS.map((f, i) => letters.stamp(f, K['f' + i], 2.5, keys.rip))];
  stamps.forEach((m) => scene.add(m));

  // 松鼠手里那张卡的中心
  mark.meshes.held.geometry.computeBoundingBox();
  const heldC = mark.meshes.held.geometry.boundingBox.getCenter(new THREE.Vector3());
  app.hand = new THREE.Vector3(-3.7, 4.9, 1.9);

  // 按键：大键按下去、一圈波纹推开
  const press = (k, sec = 0.13) => {
    k.hold = 0.42;
    k.chunk.list.held = true;
    setTimeout(() => (k.hold = 0), sec * 1000);
    setTimeout(() => (k.chunk.list.held = false), sec * 1000 + 900);
  };
  const wave = (k, amp = 0.55) => keys.ripple(k.x, k.z, amp, app.t);
  const go = (id) => $(id).scrollIntoView({ behavior: app.calm ? 'auto' : 'smooth' });
  Object.assign(app, {
    onGot(n) { speak(SAY.got[n - 1], n === 4 ? 4 : 1.3); mark.boop(); mark.wave = 1; },
    onCount(n) { $('#got').textContent = n === 4 ? '4 条都收齐了，往下滚' : `已收 ${n} 条，共 4 条`; },
    onHid(n) { $('#hid').textContent = n === 0 ? '移动鼠标，照一照卡片' : n < 3 ? `换掉了 ${n} 处` : '3 处都换掉了，原卡片没动'; },
    onMode(m) { $$('[data-mode]').forEach((b) => b.setAttribute('aria-pressed', String(+b.dataset.mode === m))); },
    onSend() { press(K.cmd, 0.22); press(K.ret, 0.16); wave(K.ret, 0.8); },
  });
  // 暂停：没人动的时候画面停住；一有操作就跑一小会儿
  let paused = app.calm, awake = 3, veil = 0, seen = 0;
  const wake = (sec) => (awake = Math.max(awake, sec)), still = $('#still');
  const pause = (v) => { paused = v; still.textContent = v ? '播放动画' : '暂停动画'; awake = 0.3; };
  still.addEventListener('click', () => pause(!paused));
  pause(paused);
  calmQ.addEventListener('change', () => { app.calm = calmQ.matches; pause(app.calm); });
  const act = {
    collect() {
      wake(3);
      press(K.shift);
      wave(K.shift, 0.6);
      if (app.S < 0.5) (mark.boop(), speak(SAY.got[0], 1.6), setTimeout(() => go('#collect'), 620));
      else if (!story.collect()) mark.boop();
    },
    sort: () => (wake(2), story.sort()),
    send() { wake(9); story.sent = true; },
  };
  $$('[data-mode]').forEach((b) => b.addEventListener('click', () => (wake(2.5), app.fusion.set(+b.dataset.mode, true))));
  // 功能清单和场景里的八颗键互相对应
  const feats = $$('[data-f]');
  let feat = -1, touched = -9;
  const light = (i, hit) => {
    if (i === feat && !hit) return;
    feat = i;
    feats.forEach((b, j) => b.classList.toggle('on', j === i));
    wake(1.6);
    pad.pick(i);
    if (i >= 0) (press(K['f' + i], 0.16), wave(K['f' + i], 0.4));
  };
  feats.forEach((b, i) => { b.addEventListener('pointerenter', (e) => { if (e.pointerType === 'mouse') (touched = app.t), light(i); }); b.addEventListener('focus', () => { if (b.matches(':focus-visible')) (touched = app.t + 9), light(i); }); b.addEventListener('click', () => { touched = app.t + 6; light(i, true); }); });
  $$('[data-do]').forEach((b) => b.addEventListener('click', () => act[b.dataset.do]()));

  // 松鼠的气泡：文字是 DOM，跟着气泡走
  const say = $('#say'), said = say.firstElementChild;
  let sayUntil = 0, sayNow = '';
  const UP = '<svg viewBox="0 0 24 24" aria-hidden="true"><path d="M12 3 3.5 12H8v8h8v-8h4.5z"/></svg>';
  const show = (text) => text !== sayNow && (said.innerHTML = (sayNow = text).replace('⇧', UP));
  const speak = (text, sec = 1.6) => (show(text), (sayUntil = app.t + sec));
  mark.meshes.bubble.geometry.computeBoundingBox();
  const bubC = mark.meshes.bubble.geometry.boundingBox.getCenter(new THREE.Vector3());
  bubC.y += 0.22;

  // 屏幕上某一点、离相机 d 处的世界坐标
  const place = (c, x, y, d) => { const q = new THREE.Vector3(x * 2 - 1, 1 - y * 2, 0.5).unproject(c).sub(c.position).normalize(); return q.multiplyScalar(d).add(c.position); };

  let dpr = 1, tops = [], scale = 1, footTop = 1e9; // scale：跑不动时往下调的清晰度
  function size() {
    const W = (app.W = innerWidth), H = (app.H = innerHeight);
    dpr = Q.has('dpr') ? +Q.get('dpr') : Math.min(Math.min(devicePixelRatio, 2) * scale, Math.sqrt(6.2e6 / (W * H)));
    wake(0.5);
    renderer.setPixelRatio(dpr);
    renderer.setSize(W, H, false);
    post.resize(Math.round(W * dpr), Math.round(H * dpr));
    dir.resize(W, H, secs.map((s) => {
      // 用 offset 量，不受卡片出入场位移的影响
      const h = s.querySelector('[data-t]'), c = s.querySelector('.card'), has = (n) => s.classList.contains(n);
      return { mid: has('mid'), right: has('right'), top: (h.offsetTop + h.offsetHeight) / H, bottom: c.offsetTop / H, left: Math.min(h.offsetLeft, c.offsetLeft) / W, end: Math.max(h.offsetLeft + h.offsetWidth, c.offsetLeft + c.offsetWidth) / W };
    }));
    tops = secs.map((s) => [s.offsetTop, s.offsetHeight]);
    footTop = foot.offsetTop;
    titles.forEach((t, i) => {
      dir.still(i, probe);
      letters.layout(t, probe, W, H);
      if (i === 6) pad.aim(probe, (13 * Math.PI) / 180);
      if (i === 4) app.pack = place(probe, dir.tall ? 0.5 : 0.545, dir.tall ? 0.61 : 0.72, dir.tall ? 19 : 23);
      t.rect = t.el.getBoundingClientRect();
      const pin = t.el.closest('.pin').getBoundingClientRect(), card = t.el.parentElement.querySelector('.card').getBoundingClientRect();
      t.box = [t.rect.left, t.rect.top - pin.top, t.rect.right, t.rect.bottom - pin.top];
      t.card = [card.left, card.top - pin.top, card.right, card.bottom - pin.top];
    });
  }
  size();
  addEventListener('resize', size);

  const v3 = new THREE.Vector3(), ray = new THREE.Raycaster(), ground = new THREE.Plane(new THREE.Vector3(0, 1, 0), -0.6), sunUv = new THREE.Vector2(), hit = new THREE.Vector3(), hit2 = new THREE.Vector3();
  const ptr = { x: 0, y: 0, px: -1e4, py: -1e4, on: false };
  addEventListener('pointermove', (e) => { if (app.S > 1.5 && app.S < 3.5) wake(0.7); ptr.px = e.clientX; ptr.py = e.clientY; ptr.x = (e.clientX / app.W) * 2 - 1; ptr.y = 1 - (e.clientY / app.H) * 2; ptr.on = e.pointerType === 'mouse' || ptr.down; ptr.moved = app.t; });

  // 按住画面拖动：先看有没有抓到卡片，没有就转动镜头
  const aim = (e) => (ray.setFromCamera(v3.set((e.clientX / app.W) * 2 - 1, 1 - (e.clientY / app.H) * 2, 0), cam), ray.ray);
  // 触屏：按在卡片上才接管手势，别处照常滚动
  canvas.addEventListener('touchstart', (e) => { const q = e.touches[0]; if (q && story.over(aim(q))) e.preventDefault(); }, { passive: false });
  canvas.addEventListener('pointerdown', (e) => {
    if (e.button) return;
    ptr.down = { x: e.clientX, y: e.clientY, at: app.t };
    const got = story.down(aim(e));
    if (!got && e.pointerType === 'mouse') dir.o.held = true;
    if (e.pointerType === 'mouse' || got) canvas.setPointerCapture(e.pointerId);
  });
  canvas.addEventListener('pointermove', (e) => {
    if (!ptr.down) return;
    if (story.drag) return story.move(aim(e));
    if (!dir.o.held) return;
    dir.o.vaz = -e.movementX * 4;
    dir.o.vel = e.movementY * 3;
    dir.o.az = THREE.MathUtils.clamp(dir.o.az - e.movementX * 0.16, -75, 75);
    dir.o.el = THREE.MathUtils.clamp(dir.o.el + e.movementY * 0.1, -8, 46);
  });
  const boom = () => (wake(5), pad.boop(), keys.ripple(PAD[0], PAD[1], 1.1, app.t), (flock.sim.uniforms.uPop.value = app.t));
  $$('[data-arch]').forEach((b) => b.addEventListener('click', (e) => e.isTrusted && boom()));
  const click = (e) => {
    wake(4);
    const r = aim(e);
    if (app.fusion.click(r)) return;
    const h = r.intersectPlane(ground, new THREE.Vector3());
    if (h && pad.overIcon(h)) return boom(), setTimeout(() => $('[data-arch].hot').click(), 420);
    const f = h ? pad.over(h) : -1;
    if (f >= 0) return (touched = app.t + 6), light(f, true);
    // 点到松鼠：痒；点到大键：等于按下它；别处：一圈波纹加一阵风
    const hits = app.S < 1.6 ? ray.intersectObjects([mark.meshes.body, mark.meshes.arm, mark.meshes.tail, mark.meshes.bubble, mark.meshes.held], false) : [];
    if (hits.length) return mark.boop(), speak(SAY.boop[(Math.random() * SAY.boop.length) | 0], 1.1);
    if (!h || h.distanceTo(cam.position) > 90) return;
    const on = (k, m = 0) => Math.abs(h.x - k.x) < k.w / 2 + m && Math.abs(h.z - k.z) < k.d / 2 + m;
    if (on(K.shift)) return act.collect();
    if (on(K.ret) || on(K.cmd)) return act.send();
    keys.ripple(h.x, h.z, 0.5, app.t);
    flock.sim.uniforms.uBurst.value.set(h.x, h.y + 2, h.z, app.t);
  };
  const drop = (e) => {
    if (ptr.down && e.type === 'pointerup' && Math.hypot(e.clientX - ptr.down.x, e.clientY - ptr.down.y) < 6 && app.t - ptr.down.at < 0.5) click(e); ptr.down = null; dir.o.held = false; story.up(); };
  const lift = (e) => { if (e.pointerType !== 'mouse') Object.assign(ptr, { x: 0, y: 0, px: -1e4, py: -1e4, on: false }); };
  addEventListener('pointerup', lift);
  addEventListener('pointercancel', lift);
  canvas.addEventListener('pointerup', drop);
  canvas.addEventListener('pointercancel', drop);

  // 真的按键盘
  let lastShift = -9;
  addEventListener('keydown', (e) => {
    if (e.repeat) return;
    if (e.key === 'Shift') {
      if (app.t - lastShift < 0.42) (act.collect(), (lastShift = -9));
      else (lastShift = app.t), app.S < 1.5 && press(K.shift, 0.08);
    } else lastShift = -9;
    if (e.key === 'Enter' && (e.metaKey || e.ctrlKey)) app.S > 3.4 ? act.send() : go('#send');
  });

  // 滚动 → S：钉住的那段停在整数，离开的那一屏走到下一章
  const progress = secs.map(() => 0), wv = new THREE.Vector3(), wd = new THREE.Vector3();
  function read() {
    const y = scrollY, H = app.H;
    let S = 0;
    tops.forEach(([top, h], i) => {
      progress[i] = Math.min(1, Math.max(0, (y - top) / Math.max(1, h - H)));
      if (y >= top + h - H) S = i + Math.min(1, (y - top - h + H) / H);
      else if (y >= top) S = i;
    });
    return Math.min(S, secs.length - 1);
  }

  const tune = pacer(!Q.has('dpr'), (k) => { scale = k; size(); });

  let last = performance.now(), look;
  function frame(now) {
    const ms = now - last, dt = Math.min(ms / 1000, 0.05);
    last = now;
    if ((app.end = scrollY > footTop) || (app.hold && ++app.hold % 5)) return; // 页尾盖住了整屏，不用画
    app.goal = read();
    if (Math.abs(app.goal - app.S) > 1e-3 || ptr.down) wake(1.2);
    awake -= dt;
    if (paused && awake <= 0) return;
    tune(ms);
    renderer.info.reset();
    app.t += dt;
    const t = (U.uTime.value = app.t);
    if (app.calm) {
      // 减弱动态：不飞镜头，淡出、换一章、再淡入
      const n = Math.round(app.goal);
      if (n !== seen) {
        veil = Math.min(1, veil + dt * 7);
        if (veil >= 1) seen = app.S = n;
      } else if (veil > 0) veil = Math.max(0, veil - dt * 5);
      canvas.style.opacity = 1 - veil;
      if (veil > 0) wake(1);
    } else {
      app.S += (app.goal - app.S) * (1 - Math.exp(-dt * 7));
      if (Math.abs(app.goal - app.S) < 1e-4) app.S = app.goal;
    }
    const S = app.S, near = Math.round(S);
    secs.forEach((s, i) => s.classList.toggle('on', Math.abs(S - i) < 0.3));
    dir.p.x += (ptr.x - dir.p.x) * (1 - Math.exp(-dt * 4));
    dir.p.y += (ptr.y - dir.p.y) * (1 - Math.exp(-dt * 4));
    look = dir.update(S, dt, app.calm);
    root.classList.toggle('dark', look.dark > 0.5);

    ray.setFromCamera(v3.set(ptr.x, ptr.y, 0), cam);
    const g = ptr.on && ray.ray.intersectPlane(ground, hit) && hit.distanceTo(cam.position) < 60 ? { x: hit.x, z: hit.z, force: 1 } : null;
    keys.update(dt, cam.position, g, 46 * Math.max(0.5, scale));
    const m = v3.set(0, 5.4, 2).project(cam);
    mark.update(t, dt, { x: THREE.MathUtils.clamp((ptr.x - m.x) * 1.1, -1, 1), y: THREE.MathUtils.clamp((ptr.y - m.y) * 1.1, -1, 1) }, app.calm);
    stamps.forEach((m, i) => { m.visible = i < 3 ? S < 5.4 : S > 4.4; m.material.uniforms.uPress.value = keys.pressOf(m.key); });
    const bub = mark.meshes.bubble, o3 = bub.localToWorld(v3.copy(bubC)).project(cam), wpx = (app.H / 2) * cam.projectionMatrix.elements[5] / cam.position.distanceTo(bub.getWorldPosition(hit2));
    const showSay = S < 1.45 && o3.z < 1;
    say.style.visibility = showSay ? 'visible' : 'hidden';
    if (showSay) {
      if (app.t > sayUntil) show(S < 0.5 ? (TOUCH ? SAY.touch : SAY).hero : (TOUCH ? SAY.touch : SAY).collect);
      say.style.transform = `translate(${((o3.x + 1) / 2) * app.W}px,${((1 - o3.y) / 2) * app.H}px) translate(-50%,-50%) scale(${(wpx * 0.55) / 20})`;
    }
    titles.forEach((T, i) => {
      letters.update(T, dt, ptr.px, ptr.py, ptr.on && near === i, !Q.has('plain') && Math.abs(S - i) < 0.3, app.calm);
    });

    app.hand.copy(mark.meshes.held.localToWorld(v3.copy(heldC)));
    story.update(S, progress, dt, ptr, ray.ray);
    canvas.style.cursor = story.drag ? 'grabbing' : ptr.on && story.over(ray.ray) ? 'grab' : '';

    app.fusion.update(S, progress[5], dt, ray.ray, ptr.on);
    pad.update(S, dt);
    const gp = g && ray.ray.intersectPlane(ground, hit) ? hit : null, pf = gp ? pad.over(gp) : -1;
    if (pf >= 0 && ptr.moved > t - 0.1) (touched = t), light(pf);
    // 没人碰的时候，滚到哪就演示到哪
    if (S > 5.8 && S < 6.3 && t - touched > 3) light(Math.min(7, Math.floor(progress[6] * 8.6)));
    if (S < 5.5 || S > 6.6) feat = -1;
    if (story.drag) canvas.style.cursor = 'grabbing';
    else if (app.fusion.hot >= 0 || pf >= 0 || (gp && pad.overIcon(gp))) canvas.style.cursor = 'pointer';
    flock.near.visible = S < 0.7 && !app.calm;

    const s = flock.sim.uniforms;
    s.uHand.value.copy(app.hand);
    s.uCalm.value = app.calm ? 0 : 1;
    const FORM = [0, 0, 2, 2, 3, 4, 6, 5], fi = Math.min(6, Math.floor(S));
    s.uA.value = FORM[fi];
    s.uB.value = FORM[fi + 1];
    s.uMix.value = sm(0.1, 0.9, S - fi);
    s.uVP.value.multiplyMatrices(cam.projectionMatrix, cam.matrixWorldInverse);
    s.uCamR.value.setFromMatrixColumn(cam.matrixWorld, 0);
    s.uCamU.value.setFromMatrixColumn(cam.matrixWorld, 1);
    s.uP.value[0].set(0, 4.6, 0);
    s.uP.value[1].copy(BOARD_AT);
    s.uP.value[2].copy(AI_AT);
    s.uP.value[3].copy(AI_AT);
    s.uPack.value.copy(app.pack);
    s.uFly.value = story.fly;
    keys.uniforms.uFocus.value.set(PAD[0], PAD[1], 6);
    keys.uniforms.uFocusK.value = sm(5.35, 5.95, S);
    // 鼠标是一阵风
    wv.copy(ray.ray.direction).sub(wd).multiplyScalar(0.35 / Math.max(dt, 1e-3)).clampLength(0, 1.5);
    wd.copy(ray.ray.direction);
    s.uRayV.value.lerp(wv, 0.25);
    s.uRayO.value.copy(cam.position);
    s.uRayD.value.copy(wd);
    s.uWind.value += ((ptr.on && ptr.moved > t - 0.25 ? 1 : 0) - s.uWind.value) * (1 - Math.exp(-dt * 6));
    flock.uniforms.uFlyK.value = S > 3.5 && S < 4.6 ? 1 : 0;
    s.uP.value[4].set(PAD[0], 0, PAD[1]);
    const wide = sm(0.45, 0.9, S), a = v3.set(-4.4 - wide * 11, 0.4, 1.6).project(cam).clone(), b = v3.set(5.2, 9.2 + wide * 4.5, 1.6).project(cam);
    s.uFront.value.set((a.x + b.x) / 2, (a.y + b.y) / 2, Math.abs(b.x - a.x) / 2, Math.abs(b.y - a.y) / 2);
    s.uFrontW.value = Math.max(0, cam.position.distanceTo(v3.set(0, 4.6, 0)) - 0.5);
    const T = titles[near], gap = 26, bx = T.box, cd = T.card;
    const x0 = Math.min(bx[0], cd[0]) - gap, x1 = Math.max(bx[2], cd[2]) + gap, y0 = bx[1] - gap * 0.6, y1 = Math.max(bx[3], cd[3]) + gap;
    s.uClear.value.set((x0 + x1) / app.W - 1, 1 - (y0 + y1) / app.H, (x1 - x0) / app.W, (y1 - y0) / app.H);
    s.uClearK.value = 1 - Math.min(1, Math.abs(S - near) * 3.4);
    flock.step(renderer, dt);

    const f = dir.now;
    titles.forEach((T) => (T.mat.uniforms.uLit.value = look.lit));
    keys.shadowPass(true);
    sun.render(renderer, scene, v3.set(f.c[0], 3, f.c[2]), Math.min(34, 12 + f.dist * 0.5));
    keys.shadowPass(false);
    renderer.setRenderTarget(post.main);
    renderer.clear();
    renderer.render(scene, cam);
    const u = post.final.uniforms;
    u.time.value = t;
    u.bloom.value = look.bloom;
    u.vig.value = look.vig;
    u.gain.value.set(...look.gain);
    u.lift.value.set(...look.lift);
    // 太阳在画面里时才有光束
    const sp = v3.copy(cam.position).addScaledVector(U.uSun.value, 200).project(cam);
    u.shaft.value = sp.z < 1 ? look.shaft * Math.max(0, 1 - Math.max(Math.abs(sp.x), Math.abs(sp.y)) * 0.55) : 0;
    u.sunc.value.set(...look.shaftCol);
    post.render(renderer, sunUv.set(sp.x * 0.5 + 0.5, sp.y * 0.5 + 0.5));
    app.frames = (app.frames || 0) + 1;
  }
  Object.assign(app, { frame, LOOKS, probe, boom, place, press, light, act, K, THREE, U, cam, scene, mark, keys, flock, post, sun, renderer, dir, letters, titles, size });
  if (Q.has('debug')) window.__t = app;
  // 着色器在后台编好再露面；标题先是平的字，画面出来时变成立体字，逐字弹一下
  titles[0].items.forEach((it) => Object.assign(it, { k: 1, kick: true }));
  await renderer.compileAsync(scene, cam);
  frame((last = performance.now()));
  root.classList.add('gl');
  root.classList.remove('wait');
  renderer.setAnimationLoop((now) => now - last > 9.5 && frame(now)); // 高刷屏也只画 60 帧，省一半显卡
  // 显卡掉线、窗口小到放不下：停掉 3D，换成普通网页，停在当前这一章，不再自动换回来
  const leave = () => { renderer.setAnimationLoop(null); flat(); (app.end ? foot : secs[Math.round(app.S)]).scrollIntoView({ behavior: 'instant' }); };
  canvas.addEventListener('webglcontextlost', (e) => { e.preventDefault(); leave(); }, { once: true });
  // 显卡回来了就刷新一次；刚打开就掉线的机器不刷，免得反复刷新
  canvas.addEventListener('webglcontextrestored', () => performance.now() > 2e4 && location.reload());
  tiny.addEventListener('change', leave, { once: true });
  window.__ready = true;
}

// 键盘焦点走到哪一章，页面就跟到哪一章
$$('.ch').forEach((s) => s.addEventListener('focusin', () => !s.classList.contains('on') && root.classList.contains('gl') && s.scrollIntoView({ behavior: app.calm ? 'auto' : 'smooth' })));

// 看页尾时顶栏收起，不压着文字
new IntersectionObserver(([e]) => $('.top').classList.toggle('away', e.isIntersecting), { rootMargin: '0px 0px -88% 0px' }).observe($('.foot'));

// 下载：默认去发布页；快用到时问一次 GitHub，拿到安装包直链就换上，拿不到就算了
const links = $$('[data-arch]');
let asked = false;
async function ask() {
  if (asked) return;
  asked = true;
  try {
    const r = await (await fetch('https://api.github.com/repos/kristalderoyysi54/toskr/releases/latest', { signal: AbortSignal.timeout(6000) })).json();
    let n = 0;
    links.forEach((a) => { const f = r.assets.find((x) => x.name.endsWith(`-${a.dataset.arch}.dmg`)); if (f) (a.href = f.browser_download_url), n++; });
    if (n === links.length) $('#ver').textContent = r.tag_name;
  } catch {}
}
new IntersectionObserver((e) => e.some((x) => x.isIntersecting) && ask()).observe($('#download .card'));
const ua = navigator.userAgentData;
if (ua && ua.getHighEntropyValues) ua.getHighEntropyValues(['architecture']).then((v) => v.architecture === 'x86' && ua.platform === 'macOS' && links.forEach((a) => a.classList.toggle('hot', a.dataset.arch === 'amd64'))).catch(() => {});

// 没有 WebGL（或显卡中途掉线）：换成普通网页，每章配一张同一场景的静图
function flat() {
  root.classList.remove('gl', 'wait', 'dark');
  root.classList.add('flat');
  $('#still').hidden = true;
}
if (Q.has('flat') || tiny.matches) flat();
else start().catch((e) => (console.error(e), flat()));
