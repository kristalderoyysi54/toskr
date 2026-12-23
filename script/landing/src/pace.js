// 跟不上就降清晰度。每 50 帧看一次中位间隔：
// 慢就降一档；降了也没变快，说明瓶颈不在这（限帧、别的程序占着），恢复原样不再试；
// 只是一阵卡顿的话，顺畅几秒后升回去，最多试两次，免得来回跳。
export function pacer(on, set) {
  let a = [], skip = 60, was = 0, good = 0, tries = 0, scale = 1;
  const step = (k) => { skip = 20; set((scale = Math.min(1, scale * k))); };
  return (ms) => {
    if (!on || ms > 250 || --skip > 0) return;
    a.push(ms);
    if (a.length < 50) return;
    const m = a.sort((x, y) => x - y)[25];
    a = [];
    if (was && m > was * 0.9) return (on = false), step(1.25);
    was = 0;
    if (m < 21) return void (scale < 1 && ++good > 4 && tries < 2 && (tries++, (good = 0), step(1.25)));
    good = 0;
    if (scale < 0.5) return void (on = false);
    was = m;
    step(0.8);
  };
}
