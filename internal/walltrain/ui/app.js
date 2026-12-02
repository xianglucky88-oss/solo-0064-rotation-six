import { get, post } from './http.js';
import { renderCourt } from './court.js';
import { renderSettings } from './settings.js';
import { view } from './view.js';

const $ = id => document.getElementById(id);
const statusEl = $('status');
// 页面挂在 /trainer/ 下，API 用相对路径以便同源部署。
const api = path => `${location.pathname.replace(/\/$/, '')}${path}`;

let session = null;
let drafting = null; // 正在画的落区顶点
let lastRoute = null;

function setStatus(text, bad = false) {
  statusEl.textContent = text;
  statusEl.className = bad ? 'error' : '';
}

function setPath(target, path, value) {
  let node = target;
  for (let i = 0; i < path.length - 1; i++) {
    const key = path[i];
    if (node[key] === undefined || node[key] === null) node[key] = {};
    node = node[key];
  }
  node[path[path.length - 1]] = value;
}

function applyChange(path, value) {
  if (path[0] === 'addBlocker') {
    const n = session.scenario.blockers.length + 1;
    session.scenario.blockers.push({ name: `拦网${toChinese(n)}`, low: 1.5, high: 2 });
  } else if (path[0] === 'removeBlocker') {
    session.scenario.blockers.splice(value, 1);
  } else {
    setPath(session, path, value);
  }
  renderAll();
}

function toChinese(n) {
  return ['', '甲', '乙', '丙', '丁', '戊', '己', '庚', '辛', '壬', '癸'][n] || n;
}

function renderAll() {
  renderSettings($('settings'), session, applyChange);
  renderCourt($('court'), session, lastRoute);
  renderScore();
  renderRallies();
  renderVerdict(null);
  $('json').value = JSON.stringify({ ...session, actions: [] }, null, 2);
}

function renderScore() {
  const box = $('scoreboard');
  box.replaceChildren();
  const score = document.createElement('div');
  score.innerHTML = `<strong>${session.home} : ${session.away}</strong> 训练方 : 对面`;
  const server = document.createElement('div');
  server.textContent = `下一球发球：${session.server === 'home' ? '训练方' : '对面'}`;
  box.append(score, server);
}

function renderRallies() {
  const tbody = $('rallies').querySelector('tbody');
  tbody.replaceChildren();
  for (const r of session.rallies) {
    const tr = document.createElement('tr');
    const routeText = r.route
      ? `${modeName(r.route.mode)} · 过网 x=${r.route.crossX.toFixed(2)} · 落点 (${r.route.landing.x.toFixed(2)}, ${r.route.landing.y.toFixed(2)})`
      : '无可用线路';
    const cells = [
      r.number,
      r.server === 'home' ? '训练方' : '对面',
      r.action === 'search' ? '搜索' : '锁定',
      routeText,
      (r.blockers || []).join('、') || '—',
      r.reason,
      `${r.home}:${r.away}`
    ];
    for (const c of cells) {
      const td = document.createElement('td');
      td.textContent = c;
      tr.append(td);
    }
    tbody.append(tr);
  }
}

function modeName(m) {
  return m === 'direct' ? '直攻' : m === 'left' ? '借左墙' : '借右墙';
}

function renderVerdict(data) {
  const host = $('verdict');
  host.replaceChildren();
  if (!data) return;
  const box = document.createElement('div');
  box.className = `verdict-box ${data.noRoute || !isGood(data) ? 'bad' : 'good'}`;
  const title = document.createElement('strong');
  title.textContent = data.noRoute ? '无路可避' : (isGood(data) ? '线路成立' : '进攻失误');
  const p = document.createElement('p');
  p.textContent = data.message || '';
  box.append(title, p);
  if (data.lastRoute) {
    const r = data.lastRoute;
    const detail = document.createElement('p');
    const hit = r.wallHit ? `，碰墙 (${r.wallHit.x.toFixed(2)}, ${r.wallHit.y.toFixed(2)})` : '';
    detail.textContent = `${modeName(r.mode)}，落点 (${r.landing.x.toFixed(2)}, ${r.landing.y.toFixed(2)})，过网 x=${r.crossX.toFixed(2)}${hit}，参与拦网：${(r.blockedBy || []).join('、') || '无'}`;
    box.append(detail);
  }
  host.append(box);
}

function isGood(data) {
  return data.lastRoute && data.lastRoute.legal && (data.lastRoute.blockedBy || []).length === 0;
}

async function submit(action) {
  const body = { ...session, actions: [action] };
  try {
    setStatus('处理中…');
    const data = await post(api('/api/trainer/run'), body);
    // 合并服务端结果：比分、发球、回合以服务端为准。
    session.home = data.home;
    session.away = data.away;
    session.server = data.server;
    session.rallies = data.rallies;
    lastRoute = data.lastRoute || null;
    renderCourt($('court'), session, lastRoute);
    renderScore();
    renderRallies();
    renderVerdict(data);
    setStatus(data.noRoute ? '本球判进攻失误' : '结算完成');
  } catch (err) {
    setStatus(err.message, true);
  }
}

function selectedModes() {
  return [...$('mode-pick').querySelectorAll('input:checked')].map(i => i.value);
}

// ---- 落区绘制 ----
function courtClick(evt) {
  const kind = $('zone-kind').value;
  const p = view($('court')).fromXY(session.scenario, evt);
  if (kind === 'point') {
    session.scenario.targets.push({ kind: 'point', points: [p] });
    drafting = null;
  } else if (kind === 'segment') {
    if (!drafting) {
      drafting = { kind: 'segment', points: [p] };
    } else {
      drafting.points.push(p);
      session.scenario.targets.push(drafting);
      drafting = null;
    }
  } else {
    if (!drafting) drafting = { kind: 'polygon', points: [p] };
    else drafting.points.push(p);
  }
  renderCourt($('court'), session, lastRoute, drafting);
  renderDraftHint();
}

function courtDblClick() {
  if (drafting && drafting.kind === 'polygon' && drafting.points.length >= 3) {
    session.scenario.targets.push(drafting);
    drafting = null;
    renderCourt($('court'), session, lastRoute, drafting);
    renderDraftHint();
  }
}

function renderDraftHint() {
  setStatus(drafting ? `已取 ${drafting.points.length} 个点，继续单击或双击闭合` : '');
}

// ---- 初始化与事件 ----
async function load(s) {
  session = s;
  lastRoute = null;
  drafting = null;
  renderAll();
  setStatus('已载入');
}

$('demo').addEventListener('click', async () => load(await get(api('/api/trainer/demo'))));
$('slanted').addEventListener('click', async () => load(await get(api('/api/trainer/demo-slanted'))));
$('court').addEventListener('click', courtClick);
$('court').addEventListener('dblclick', courtDblClick);
$('clear-zones').addEventListener('click', () => {
  session.scenario.targets = [];
  drafting = null;
  renderAll();
});
$('search').addEventListener('click', () => submit({ kind: 'search', modes: selectedModes() }));
$('run').addEventListener('click', () => submit({ kind: 'search', modes: selectedModes() }));
$('lock').addEventListener('click', () => {
  const x = Number($('lock-x').value);
  const y = Number($('lock-y').value);
  if (!Number.isFinite(x) || !Number.isFinite(y)) {
    setStatus('锁定线路需要有效的落点坐标', true);
    return;
  }
  submit({ kind: 'lock', mode: $('lock-mode').value, landing: { x, y } });
});
$('save').addEventListener('click', () => {
  const blob = new Blob([JSON.stringify(session, null, 2)], { type: 'application/json' });
  const a = document.createElement('a');
  a.href = URL.createObjectURL(blob);
  a.download = 'wall-trainer-session.json';
  a.click();
  URL.revokeObjectURL(a.href);
});
$('load').addEventListener('change', async evt => {
  const file = evt.target.files[0];
  if (!file) return;
  try {
    const data = JSON.parse(await file.text());
    await load(data);
  } catch (err) {
    setStatus('存档解析失败：' + err.message, true);
  }
});
$('apply-json').addEventListener('click', async () => {
  try {
    await load(JSON.parse($('json').value));
  } catch (err) {
    setStatus('JSON 无效：' + err.message, true);
  }
});

get(api('/api/trainer/demo')).then(load).catch(err => setStatus(err.message, true));
