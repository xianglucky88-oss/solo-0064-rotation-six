import { element, labeled } from './dom.js';
import { screen } from './http.js';

const LEAN = 0.6; // 侧倾限度，与后端 maxLean 一致

function select(items) {
  const control = element('select');
  for (const [key, label] of items) {
    const choice = element('option', label);
    choice.value = key;
    control.append(choice);
  }
  return control;
}

function numberInput(value, min, max, step) {
  const control = element('input');
  Object.assign(control, { type: 'number', value, min, max, step: step ?? 0.05 });
  return control;
}

// 俯视图：x 横向，y 纵深（上方为发球方）。画出球路、标点、举手轮廓、眼位与视线。
function draw(canvas, view) {
  const W = 560, H = 420;
  canvas.width = W;
  canvas.height = H;
  const ctx = canvas.getContext('2d');
  const xMin = -5, xMax = 5, yMin = -9.5, yMax = 7.5;
  const px = x => (x - xMin) / (xMax - xMin) * W;
  const py = y => (y - yMin) / (yMax - yMin) * H;
  ctx.clearRect(0, 0, W, H);
  // 场地
  ctx.fillStyle = '#7a4636';
  ctx.fillRect(px(-4.5), py(-9), px(4.5) - px(-4.5), py(9) - py(-9));
  ctx.strokeStyle = '#eee7d0';
  ctx.lineWidth = 2;
  ctx.strokeRect(px(-4.5), py(-9), px(4.5) - px(-4.5), py(9) - py(-9));
  // 网
  ctx.beginPath();
  ctx.moveTo(px(-4.5), py(0));
  ctx.lineTo(px(4.5), py(0));
  ctx.lineWidth = 3;
  ctx.stroke();
  // 可用眼位区间（绿色带）
  ctx.fillStyle = 'rgba(195,237,114,.35)';
  for (const [lo, hi] of view.valid ?? []) {
    ctx.fillRect(px(lo), py(view.eyeY) - 5, px(hi) - px(lo), 10);
  }
  // 标点
  ctx.fillStyle = '#c6d0cc';
  for (const mx of view.markers ?? []) {
    ctx.beginPath();
    ctx.arc(px(mx), py(-0.7), 3, 0, 7);
    ctx.fill();
  }
  // 举手轮廓（按手实际够到的位置）
  for (const h of view.hands ?? []) {
    ctx.strokeStyle = '#ffd27d';
    ctx.lineWidth = 5;
    ctx.beginPath();
    ctx.moveTo(px(h.cx - h.halfW), py(h.cy));
    ctx.lineTo(px(h.cx + h.halfW), py(h.cy));
    ctx.stroke();
  }
  // 球路：击球 → 过网 → 接球点
  const [hx, hy] = view.ball.hit, [nx, ny] = view.ball.net, [lx, ly] = view.ball.land;
  ctx.strokeStyle = '#f0f3ed';
  ctx.lineWidth = 1.5;
  ctx.setLineDash([5, 4]);
  ctx.beginPath();
  ctx.moveTo(px(hx), py(hy));
  ctx.lineTo(px(nx), py(ny));
  ctx.lineTo(px(lx), py(ly));
  ctx.stroke();
  ctx.setLineDash([]);
  ctx.fillStyle = '#fff';
  for (const [x, y] of [[hx, hy], [nx, ny], [lx, ly]]) {
    ctx.beginPath();
    ctx.arc(px(x), py(y), 4, 0, 7);
    ctx.fill();
  }
  // 接球人脚与眼位
  ctx.fillStyle = '#8ecae6';
  ctx.fillRect(px(view.feetX) - 4, py(view.eyeY) - 4, 8, 8);
  ctx.fillStyle = '#c3ed72';
  ctx.beginPath();
  ctx.arc(px(view.eye), py(view.eyeY), 5, 0, 7);
  ctx.fill();
  // 视线：击球刻与过网刻，被挡为红，否则为绿
  const sight = (tx, ty, blocked) => {
    ctx.strokeStyle = blocked ? '#ff8a7a' : '#9dff9d';
    ctx.lineWidth = 1.5;
    ctx.beginPath();
    ctx.moveTo(px(view.eye), py(view.eyeY));
    ctx.lineTo(px(tx), py(ty));
    ctx.stroke();
  };
  sight(hx, hy, (view.hitBlock ?? []).length > 0);
  sight(nx, ny, (view.netBlock ?? []).length > 0);
}

// screenPanel 构建发球掩护的查看与试选面板。collect 返回要并入指令的掩护设置（未启用为 null）。
export function screenPanel(data, input) {
  const root = element('div');
  root.className = 'screen';
  const homeRecv = data.server === 'away';
  const enable = element('input');
  enable.type = 'checkbox';
  const body = element('div');
  body.className = 'screen-body';
  body.hidden = true;
  enable.addEventListener('change', () => {
    body.hidden = !enable.checked;
  });
  root.append(labeled('发球掩护', enable), body);

  const canvas = element('canvas');
  const outcome = element('p');
  outcome.className = 'screen-outcome';
  const detail = element('p');
  detail.className = 'screen-detail';

  // 接发侧控件：接球人、眼位范围、手选或自动
  const receiver = select(data.lineup.map(s => [s.slot, `${s.slot} ${s.name}`]));
  receiver.value = '4';
  const eyeLo = numberInput(-LEAN, -LEAN, LEAN);
  const eyeHi = numberInput(LEAN, -LEAN, LEAN);
  const eyeMode = select([['auto', '工作台找'], ['manual', '手选']]);
  const eyeSlider = numberInput(0, -LEAN, LEAN, 0.01);
  eyeSlider.type = 'range';
  eyeSlider.step = 0.01;
  // 滑块范围跟随眼位上下限
  const syncSlider = () => {
    eyeSlider.min = eyeLo.value;
    eyeSlider.max = eyeHi.value;
  };
  eyeLo.addEventListener('change', syncSlider);
  eyeHi.addEventListener('change', syncSlider);

  // 发球侧控件：最多两名网前队员各站一个标点
  const count = select([['0', '不掩护'], ['1', '1 人'], ['2', '2 人']]);
  count.value = '2';
  const frontRow = data.lineup.filter(s => s.slot >= 2 && s.slot <= 4);
  const markerOptions = [0, 1, 2, 3, 4, 5, 6, 7, 8].map(i => [i, `标点 ${i}`]); // 与后端 9 个标点一致
  const scr1Slot = select(frontRow.map(s => [s.slot, `${s.slot} ${s.name}`]));
  const scr1Marker = select(markerOptions);
  const scr2Slot = select(frontRow.map(s => [s.slot, `${s.slot} ${s.name}`]));
  const scr2Marker = select(markerOptions);
  scr2Slot.value = scr2Slot.options[1]?.value ?? scr2Slot.value;
  scr2Marker.value = '1';
  // 按掩护人数启停对应控件
  const syncScreeners = () => {
    const n = Number(count.value);
    for (const c of [scr1Slot, scr1Marker]) c.disabled = n < 1;
    for (const c of [scr2Slot, scr2Marker]) c.disabled = n < 2;
  };
  count.addEventListener('change', syncScreeners);
  syncScreeners();

  const recvBox = element('div');
  recvBox.append(
    labeled('接球人', receiver),
    labeled('眼位下限', eyeLo),
    labeled('眼位上限', eyeHi),
    labeled('眼位', eyeMode),
    labeled('侧倾量', eyeSlider)
  );
  const serveBox = element('div');
  serveBox.append(
    labeled('掩护人数', count),
    labeled('队员一', scr1Slot),
    labeled('标点一', scr1Marker),
    labeled('队员二', scr2Slot),
    labeled('标点二', scr2Marker)
  );
  const preview = element('button', '查看 / 试选');
  preview.type = 'button';
  body.append(homeRecv ? recvBox : serveBox, preview, outcome, detail, canvas);
  body.hidden = true;

  // 收集当前掩护设置
  const collect = () => {
    if (!enable.checked) return null;
    if (homeRecv) {
      const s = {
        receiver: Number(receiver.value),
        eyeLo: Number(eyeLo.value),
        eyeHi: Number(eyeHi.value),
        eye: null,
        screeners: []
      };
      if (eyeMode.value === 'manual') s.eye = Number(eyeSlider.value);
      return s;
    }
    const screeners = [{ slot: Number(scr1Slot.value), marker: Number(scr1Marker.value) }];
    if (count.value === '2') screeners.push({ slot: Number(scr2Slot.value), marker: Number(scr2Marker.value) });
    if (count.value === '0') screeners.length = 0;
    return { receiver: 0, eyeLo: 0, eyeHi: 0, eye: null, screeners };
  };

  // 查看与试选：调用预览接口，不打球
  const showPreview = async () => {
    const setup = collect();
    if (!setup) return;
    preview.disabled = true;
    outcome.textContent = '评估中…';
    try {
      const view = await screen({ ...input, screen: setup });
      draw(canvas, view);
      const verdict = view.foul ? '掩护犯规（接发方得分）' : view.late ? '接球迟到（发球方得分）' : '可正常接球';
      outcome.textContent = `${view.receiver} 眼位 ${view.eye.toFixed(2)}：${verdict}`;
      const blocks = `击球刻遮挡 ${(view.hitBlock ?? []).join('、') || '无'}，过网刻遮挡 ${(view.netBlock ?? []).join('、') || '无'}`;
      const timing = `起跑 ${view.start.toFixed(3)}s，最迟 ${view.deadline.toFixed(3)}s`;
      const valid = (view.valid ?? []).map(([a, b]) => `[${a.toFixed(2)}, ${b.toFixed(2)}]`).join(' ∪ ');
      detail.textContent = `${blocks}；${timing}；可用眼位 ${valid || '无'}`;
      if (homeRecv) eyeSlider.value = (view.eye - view.feetX).toFixed(2); // 回填锁定/找到的侧倾量
      outcome.classList.remove('error');
    } catch (error) {
      outcome.textContent = error.message;
      outcome.classList.add('error');
      detail.textContent = '';
      const ctx = canvas.getContext('2d');
      ctx.clearRect(0, 0, canvas.width, canvas.height);
    } finally {
      preview.disabled = false;
    }
  };
  preview.addEventListener('click', showPreview);
  return { el: root, collect };
}
