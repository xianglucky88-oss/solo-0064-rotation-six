import { element } from './dom.js';
import { table } from './table.js';
import { download } from './download.js';

const SVG_NS = 'http://www.w3.org/2000/svg';

function svgEl(tag, attrs = {}, text) {
  const node = document.createElementNS(SVG_NS, tag);
  for (const [key, value] of Object.entries(attrs)) {
    node.setAttribute(key, value);
  }
  if (text !== undefined) node.textContent = text;
  return node;
}

function fmt(v) {
  if (typeof v !== 'number' || !Number.isFinite(v)) return '—';
  const r = Math.round(v * 1000) / 1000;
  return Object.is(r, -0) ? '0' : String(r);
}

const OUTCOME_LABEL = {
  out: '出界 · 接发方得分',
  missed: '漏接 · 发球方得分',
  attack: '接起 · 进入一攻'
};

const OUTCOME_COLOR = {
  out: '#ff7a6b',
  missed: '#ff4d6d',
  attack: '#5ee08a'
};

function sideLabel(side) {
  return side === 'home' ? '主队' : side === 'away' ? '客队' : side;
}

// sceneSVG draws the court, the two receivers' reach rectangles, the coach's
// aim area, the chosen aim and the settled landings. Coordinates are metres;
// the view auto-fits whatever coordinate range the request uses.
export function sceneSVG({ court, receivers = [], aimArea, aim, balls = [], caption }) {
  const W = 680;
  const H = 470;
  const P = 52;
  const xs = [court.minX, court.maxX];
  const ys = [court.minY, court.maxY];
  for (const zone of receivers) {
    for (const rect of zone.rects || []) {
      xs.push(rect.minX, rect.maxX);
      ys.push(rect.minY, rect.maxY);
    }
  }
  const includePoint = p => {
    if (p) { xs.push(p.x); ys.push(p.y); }
  };
  if (aimArea) {
    includePoint(aimArea.point);
    includePoint(aimArea.from);
    includePoint(aimArea.to);
    if (aimArea.rect) {
      xs.push(aimArea.rect.minX, aimArea.rect.maxX);
      ys.push(aimArea.rect.minY, aimArea.rect.maxY);
    }
  }
  includePoint(aim);
  for (const ball of balls) includePoint(ball.landing);

  let minX = Math.min(...xs);
  let maxX = Math.max(...xs);
  let minY = Math.min(...ys);
  let maxY = Math.max(...ys);
  if (maxX - minX < 1e-6) { minX -= 1; maxX += 1; }
  if (maxY - minY < 1e-6) { minY -= 1; maxY += 1; }
  const scale = Math.min((W - 2 * P) / (maxX - minX), (H - 2 * P) / (maxY - minY));
  const drawW = (maxX - minX) * scale;
  const drawH = (maxY - minY) * scale;
  const originX = (W - drawW) / 2 - minX * scale;
  const originY = (H - drawH) / 2 + maxY * scale;
  const X = x => originX + x * scale;
  const Y = y => originY - y * scale;

  const svg = svgEl('svg', { viewBox: `0 0 ${W} ${H}`, role: 'img', class: 'serve-scene' });
  svg.append(svgEl('rect', { x: 0, y: 0, width: W, height: H, fill: '#10191d' }));

  // Court.
  svg.append(svgEl('rect', {
    x: X(court.minX), y: Y(court.maxY),
    width: (court.maxX - court.minX) * scale, height: (court.maxY - court.minY) * scale,
    fill: '#22383f', stroke: '#f0ead6', 'stroke-width': 3, rx: 2
  }));
  svg.append(svgEl('text', {
    x: X(court.minX) + 8, y: Y(court.maxY) + 20, fill: '#c9d4cf', 'font-size': 13
  }, '界内场地（碰线算界内）'));

  // Receiver reach rectangles.
  const palette = ['#6db8ff', '#ffc857'];
  receivers.forEach((zone, zi) => {
    const color = palette[zi % palette.length];
    for (const rect of zone.rects || []) {
      svg.append(svgEl('rect', {
        x: X(rect.minX), y: Y(rect.maxY),
        width: Math.max(2, (rect.maxX - rect.minX) * scale),
        height: Math.max(2, (rect.maxY - rect.minY) * scale),
        fill: color, 'fill-opacity': 0.14, stroke: color, 'stroke-width': 2
      }));
      svg.append(svgEl('text', {
        x: X(rect.minX) + 5, y: Y(rect.maxY) + 16, fill: color,
        'font-size': 13, 'font-weight': 700
      }, `${zone.name || `接发人${zi + 1}`}${zone.primary ? ' · 主接' : ' · 邻接'}`));
    }
  });

  // Aim area.
  if (aimArea) {
    const accent = '#c3ed72';
    if (aimArea.kind === 'rect' && aimArea.rect) {
      const r = aimArea.rect;
      svg.append(svgEl('rect', {
        x: X(r.minX), y: Y(r.maxY), width: (r.maxX - r.minX) * scale, height: (r.maxY - r.minY) * scale,
        fill: accent, 'fill-opacity': 0.07, stroke: accent, 'stroke-width': 2.5,
        'stroke-dasharray': '9 6'
      }));
    } else if (aimArea.kind === 'segment' && aimArea.from && aimArea.to) {
      svg.append(svgEl('line', {
        x1: X(aimArea.from.x), y1: Y(aimArea.from.y), x2: X(aimArea.to.x), y2: Y(aimArea.to.y),
        stroke: accent, 'stroke-width': 3.5, 'stroke-dasharray': '10 7', 'stroke-linecap': 'round'
      }));
      for (const p of [aimArea.from, aimArea.to]) {
        svg.append(svgEl('circle', { cx: X(p.x), cy: Y(p.y), r: 5, fill: accent }));
      }
    } else if (aimArea.kind === 'point' && aimArea.point) {
      svg.append(svgEl('circle', { cx: X(aimArea.point.x), cy: Y(aimArea.point.y), r: 7, fill: 'none', stroke: accent, 'stroke-width': 2.5 }));
    }
  }

  // Chosen aim marker.
  if (aim) {
    const cx = X(aim.x);
    const cy = Y(aim.y);
    svg.append(svgEl('circle', { cx, cy, r: 9, fill: 'none', stroke: '#c3ed72', 'stroke-width': 2.5 }));
    svg.append(svgEl('line', { x1: cx - 14, y1: cy, x2: cx + 14, y2: cy, stroke: '#c3ed72', 'stroke-width': 2 }));
    svg.append(svgEl('line', { x1: cx, y1: cy - 14, x2: cx, y2: cy + 14, stroke: '#c3ed72', 'stroke-width': 2 }));
    svg.append(svgEl('text', { x: cx + 12, y: cy - 12, fill: '#c3ed72', 'font-size': 14, 'font-weight': 700 }, `瞄 ${fmt(aim.x)}, ${fmt(aim.y)}`));
  }

  // Settled landings.
  balls.forEach((ball, i) => {
    const p = ball.landing || ball;
    const color = OUTCOME_COLOR[ball.outcome] || '#ffffff';
    const g = svgEl('g');
    const circle = svgEl('circle', { cx: X(p.x), cy: Y(p.y), r: 9, fill: color, stroke: '#0e171a', 'stroke-width': 2 });
    circle.append(svgEl('title', {}, `第 ${i + 1} 颗：落点 (${fmt(p.x)}, ${fmt(p.y)}) — ${OUTCOME_LABEL[ball.outcome] || ball.outcome}`));
    g.append(circle);
    g.append(svgEl('text', {
      x: X(p.x), y: Y(p.y) + 4, 'text-anchor': 'middle', fill: '#0e171a',
      'font-size': 12, 'font-weight': 700
    }, String(i + 1)));
    svg.append(g);
  });

  if (caption) {
    svg.append(svgEl('text', { x: W / 2, y: H - 10, 'text-anchor': 'middle', fill: '#c6d0cc', 'font-size': 13 }, caption));
  }
  return svg;
}

function receiverText(r) {
  if (!r) return '—';
  const role = r.role === 'primary' ? '原主接' : '邻近队友';
  const tags = [];
  if (r.backupCover) tags.push('补位接起');
  if (r.onEdge) tags.push('接区边');
  if (r.bothCovered) tags.push('两人均覆盖');
  return `${r.name}（${role}${tags.length ? '·' + tags.join('·') : ''}）`;
}

function ballsTable(balls) {
  const rows = balls.map(b => [
    b.index + 1,
    `(${fmt(b.offset?.dx)}, ${fmt(b.offset?.dy)})${b.count > 1 ? ` ×${b.count}` : ''}`,
    `(${fmt(b.landing?.x)}, ${fmt(b.landing?.y)})`,
    b.onCourtLine ? '压线·界内' : (b.inBounds ? '界内' : '界外'),
    OUTCOME_LABEL[b.outcome] || b.outcome,
    receiverText(b.receiver)
  ]);
  return table(['偏移球', '偏移 (dx,dy)', '实际落点', '场线', '结算', '实际接球人'], rows);
}

function countChips(counts) {
  const wrap = element('div');
  wrap.className = 'serve-chips';
  const items = [
    ['漏接', counts?.missed ?? 0, 'miss'],
    ['出界', counts?.out ?? 0, 'out'],
    ['接起', counts?.received ?? 0, 'recv'],
    ['总偏移球', counts?.total ?? 0, 'total']
  ];
  for (const [label, value, kind] of items) {
    const chip = element('span');
    chip.className = `serve-chip ${kind}`;
    chip.append(element('strong', String(value)), document.createTextNode(label));
    wrap.append(chip);
  }
  return wrap;
}

function renderPlanResult(target, req, result) {
  target.replaceChildren();
  const head = element('h3', result.feasible ? '建议瞄点（符合出界限制）' : '没有合格瞄点');
  target.append(head);
  const message = element('p', result.message);
  message.className = result.feasible ? 'serve-message ok' : 'serve-message bad';
  target.append(message);

  const save = element('button', '下载本次瞄点分析 JSON');
  save.type = 'button';
  save.addEventListener('click', () => download('serve-plan.json', JSON.stringify({ request: req, result }, null, 2)));
  target.append(save);

  const evaluation = result.best || result.manual || result.closest;
  if (evaluation) {
    target.append(countChips(evaluation.counts));
    const figure = element('figure');
    figure.append(sceneSVG({
      court: req.court, receivers: req.receivers, aimArea: req.aim,
      aim: evaluation.aim, balls: evaluation.balls,
      caption: result.feasible ? '绿十字为选中瞄点；圆点编号对应下表偏移球' : '最接近限制的评估瞄点'
    }));
    target.append(figure);
    target.append(element('h4', '逐球结算（瞄点 + 偏移 → 实际落点）'));
    target.append(ballsTable(evaluation.balls));
  }
  if (!result.feasible && result.closest && result.manual) {
    target.append(element('p', '上方展示手动点评估；连续瞄区的最接近候选见其消息。'));
  }
}

function renderVerify(target, report) {
  target.replaceChildren();
  target.append(element('h3', '双方各发一球 · 实际结算核对'));
  target.append(element('p', report.message));
  const save = element('button', '下载双方核对回放 JSON');
  save.type = 'button';
  save.addEventListener('click', () => download('serve-verify-replay.json', JSON.stringify(report, null, 2)));
  target.append(save);
  for (const c of report.cases) {
    const card = element('article');
    card.className = 'serve-case';
    card.append(element('h4', `第 ${c.number} 球：${sideLabel(c.serverSide)}发球 → ${sideLabel(c.receiveSide)}接发（发球人 ${c.serverName}）`));
    const grid = element('div');
    grid.className = 'serve-case-grid';
    const figure = element('figure');
    figure.append(sceneSVG({
      court: c.court, receivers: c.receivers,
      aimArea: { kind: 'point', point: c.aim }, aim: c.aim, balls: [c.ball],
      caption: `实际落点 (${fmt(c.ball.landing.x)}, ${fmt(c.ball.landing.y)})`
    }));
    grid.append(figure);
    const details = element('div');
    const rows = [
      ['教练瞄点', `(${fmt(c.aim.x)}, ${fmt(c.aim.y)})`],
      ['本球抽到偏移', `(${fmt(c.offset.dx)}, ${fmt(c.offset.dy)})`],
      ['实际落点', `(${fmt(c.ball.landing.x)}, ${fmt(c.ball.landing.y)})`],
      ['场线判定', c.ball.onCourtLine ? '碰场线，算界内' : (c.ball.inBounds ? '界内' : '界外')],
      ['结算结果', OUTCOME_LABEL[c.ball.outcome] || c.ball.outcome],
      ['实际接球人', receiverText(c.ball.receiver)],
      ['本球胜者', sideLabel(c.winner)],
      ['结算原因', c.reason]
    ];
    if (c.pass) {
      rows.push(['实际一传', `${c.pass.playerName}（${c.pass.playerName} 的接发 ${c.pass.receive}，体力 ${c.pass.fatigue}）质量 ${c.pass.pass.toFixed(3)}`]);
      rows.push(['一攻链路', `二传质量 ${c.pass.setQuality?.toFixed(3) ?? '—'}；${c.pass.attackStyle} 进攻机会 ${c.pass.attackChance?.toFixed(3) ?? '—'}，拦网 ${c.pass.blockChance?.toFixed(3) ?? '—'}，抽样 ${c.pass.roll?.toFixed(3) ?? '—'}`]);
    }
    details.append(table(['核对项', '内容'], rows));
    grid.append(details);
    card.append(grid);
    target.append(card);
  }
}

export function mountServeLab(root) {
  if (!root || root.dataset.serveMounted) return;
  root.dataset.serveMounted = '1';

  const controls = element('div');
  controls.className = 'serve-controls inline';
  const jsonArea = element('textarea');
  jsonArea.id = 'serve-plan-json';
  jsonArea.rows = 14;
  jsonArea.spellcheck = false;
  jsonArea.setAttribute('aria-label', '发球瞄点分析请求 JSON');

  const result = element('div');
  result.className = 'serve-result';
  result.append(element('p', '载入教材示例或粘贴请求后分析。建议只做确定性几何枚举，不消耗正式比赛抽样。'));

  const verifyBox = element('div');
  verifyBox.className = 'serve-verify';

  const status = element('span');
  status.className = 'serve-status';

  async function postPlan(input) {
    const response = await fetch('/api/serve-plan', {
      method: 'POST', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify(input)
    });
    const data = await response.json();
    if (!response.ok) throw new Error(data.error || `HTTP ${response.status}`);
    return data;
  }

  async function runAnalysis() {
    status.textContent = '分析中…';
    try {
      const input = JSON.parse(jsonArea.value);
      const plan = await postPlan(input);
      renderPlanResult(result, input, plan);
      status.textContent = '分析完成';
    } catch (error) {
      result.replaceChildren();
      const p = element('p', error.message || String(error));
      p.className = 'serve-message bad';
      result.append(p);
      status.textContent = '分析失败';
    }
  }

  async function loadExample(variant, mutate) {
    const response = await fetch(`/api/serve-plan/example${variant ? `?variant=${encodeURIComponent(variant)}` : ''}`);
    const input = await response.json();
    if (mutate) mutate(input);
    jsonArea.value = JSON.stringify(input, null, 2);
    await runAnalysis();
  }

  const mkButton = (label, onClick, primary = false) => {
    const button = element('button', label);
    button.type = 'button';
    if (primary) button.className = 'serve-primary';
    button.addEventListener('click', () => {
      button.disabled = true;
      Promise.resolve(onClick()).catch(error => {
        status.textContent = error.message || String(error);
      }).finally(() => { button.disabled = false; });
    });
    controls.append(button);
    return button;
  };

  mkButton('示例：主线段 1–5 · 零出界（应得 2 颗漏接）', () => loadExample('main'));
  mkButton('示例：只可瞄左边线 · 零出界（应无合格瞄点）', () => loadExample('sideline'));
  mkButton('示例：左边线 · 容许 1 颗出界', () => loadExample('sideline', input => { input.maxOutOfBounds = 1; }));
  mkButton('分析当前 JSON', runAnalysis, true);
  mkButton('双方各发一球核对（含压线·邻接补位）', async () => {
    status.textContent = '核对中…';
    const response = await fetch('/api/serve-verify');
    const report = await response.json();
    if (!response.ok) throw new Error(report.error || `HTTP ${response.status}`);
    renderVerify(verifyBox, report);
    status.textContent = '核对完成';
  });

  root.append(
    element('h2', '发球瞄点分析 · 短区 / 深区 / 两人交界'),
    element('p', '为当前发球人枚举一组等可能二维落点偏移：实际落点 = 教练瞄点 + 本球偏移，相同偏移按出现次数计。碰线算界内；界内无人能接记漏接；出界直接给接发方一分。两名接发队员各有若干边沿平行于场线的可接矩形，区边也算；两人都覆盖时按阵形只派主接，主接够不着而邻队友够得着时由队友接起并打一攻。'),
    controls,
    status,
    jsonArea,
    result,
    verifyBox
  );

  // Prime the textarea with the canonical main example and run it once.
  loadExample('main').catch(error => { status.textContent = error.message || String(error); });
}
