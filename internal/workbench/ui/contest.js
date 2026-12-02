// 近网争球面板：载入样例、计算推荐、实战核算、保存与重开核对。
// 纯原生 ES 模块，所有动态文本用 textContent / createElement，避免注入。

const $ = (id) => document.getElementById(id);

const input = $('contest-input');
const statusEl = $('contest-status');
const recommendBox = $('contest-recommend');
const playBox = $('contest-play');
const savesList = $('contest-saves-list');

let lastScenario = null;
let lastRecommendation = null;
let lastRecord = null;

function setStatus(message, isError = false) {
  statusEl.textContent = message || '';
  statusEl.classList.toggle('error', Boolean(isError));
}

async function api(path, options) {
  const response = await fetch(path, options);
  let data = null;
  try {
    data = await response.json();
  } catch {
    data = null;
  }
  if (!response.ok) {
    throw new Error(data?.error || `HTTP ${response.status}`);
  }
  return data;
}

const postJSON = (path, body) =>
  api(path, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify(body),
  });

function el(tag, className, text) {
  const node = document.createElement(tag);
  if (className) node.className = className;
  if (text !== undefined) node.textContent = text;
  return node;
}

function readScenario() {
  const data = JSON.parse(input.value);
  if (!data || typeof data !== 'object' || Array.isArray(data)) {
    throw new Error('请输入一个 JSON 情景对象');
  }
  return data;
}

function sideName(side) {
  return side === 'home' ? '主队' : side === 'away' ? '客队' : side || '—';
}

function outcomeText(record) {
  switch (record.outcome) {
    case 'same_reset':
      return `同触成功 · 球回到${sideName(record.returnSide)}场内，该侧重新三次触球`;
    case 'point':
      return `本球得分：${sideName(record.winner)}（${record.reason || ''}）`;
    case 'fault':
      return `触球犯规：${sideName(record.winner)}得分（${record.reason || ''}）`;
    case 'in_court_continue':
      return `球落入${sideName(record.returnSide)}场内，比赛继续`;
    case 'no_contact':
      return '双方均未接触到球';
    default:
      return record.reason || record.outcome || '核算完成';
  }
}

// ---------- 推荐结果 ----------

function renderRecommendation(resp, scenario) {
  recommendBox.replaceChildren();
  lastRecommendation = resp.recommendation || null;

  if (!resp.recommendation) {
    const warn = el('div', 'contest-empty', resp.message || '没有推荐');
    recommendBox.append(warn);
    renderPlayControls(scenario, null);
    return;
  }

  const r = resp.recommendation;
  const card = el('div', 'rec-card');
  const headline = el('p', 'rec-headline');
  headline.append(
    el('span', 'rec-player', r.playerName || r.playerId),
    document.createTextNode(' 应在 '),
    el('output', 'rec-ms', String(r.jumpMs)),
    document.createTextNode(' ms 起跳；该时刻可与客队 '),
    el('output', 'rec-count', String(r.count)),
    document.createTextNode(` 个可选起跳时刻形成首次同触（首次同触 @ ${r.contactMs} ms）。`),
  );
  card.append(headline, el('p', 'hint', r.tieBreak || ''));

  // 每名主队队员的最佳成绩表。
  const table = el('table', 'contest-table');
  const thead = el('thead');
  const hr = el('tr');
  for (const title of ['主队队员', '最佳起跳 (ms)', '最多配对数', '首次同触 (ms)']) {
    hr.append(el('th', null, title));
  }
  thead.append(hr);
  const tbody = el('tbody');
  for (const best of resp.playerBest || []) {
    const tr = el('tr');
    tr.append(
      el('td', null, best.playerName || best.playerId),
      el('td', 'num', String(best.bestJumpMs)),
      el('td', 'num', String(best.bestCount)),
      el('td', 'num', best.bestContactMs ? String(best.bestContactMs) : '—'),
    );
    if (best.playerId === r.playerId && best.bestJumpMs === r.jumpMs) {
      tr.classList.add('rec-best-row');
    }
    tbody.append(tr);
  }
  table.append(thead, tbody);
  card.append(table);
  recommendBox.append(card);

  renderPlayControls(scenario, r);
}

// 实战核算选择条：默认采用推荐的队员/时刻与第一个客队配对时刻。
function renderPlayControls(scenario, recommendation) {
  const bar = el('div', 'play-bar');
  const homeLabel = el('label', 'play-field');
  homeLabel.append(el('span', null, '主队队员'));
  const homeSelect = el('select', 'play-input');
  for (const p of scenario?.home?.players || []) {
    const opt = el('option', null, `${p.name || p.id}（${p.id}）`);
    opt.value = p.id;
    if (recommendation && p.id === recommendation.playerId) opt.selected = true;
    homeSelect.append(opt);
  }
  homeLabel.append(homeSelect);

  const homeJumpLabel = el('label', 'play-field');
  homeJumpLabel.append(el('span', null, '主队起跳 (ms)'));
  const homeJump = el('input', 'play-input');
  homeJump.type = 'number';
  homeJump.min = String(scenario?.home?.window?.start ?? 0);
  homeJump.max = String(scenario?.home?.window?.end ?? 100000);
  homeJump.step = '1';
  homeJump.value = String(recommendation ? recommendation.jumpMs : scenario?.home?.window?.start ?? 0);
  homeJump.required = true;
  homeJumpLabel.append(homeJump);

  const awayLabel = el('label', 'play-field');
  awayLabel.append(el('span', null, '客队起跳 (ms)'));
  const awayControl = document.createElement('div');
  if (recommendation && recommendation.matches?.length) {
    const awaySelect = el('select', 'play-input');
    for (const m of recommendation.matches) {
      const opt = el('option', null, `${m.awayJumpMs} ms（同触 ${m.contactMs} ms）`);
      opt.value = String(m.awayJumpMs);
      awaySelect.append(opt);
    }
    awayControl.append(awaySelect);
  } else {
    const awayJump = el('input', 'play-input');
    awayJump.type = 'number';
    awayJump.min = String(scenario?.away?.window?.start ?? 0);
    awayJump.max = String(scenario?.away?.window?.end ?? 100000);
    awayJump.step = '1';
    awayJump.value = String(scenario?.away?.window?.start ?? 0);
    awayJump.dataset.role = 'away-jump-number';
    awayControl.append(awayJump);
  }
  awayLabel.append(awayControl);

  const runBtn = el('button', 'primary', '实战核算');
  runBtn.type = 'button';
  runBtn.addEventListener('click', () => doPlay(homeSelect, homeJump, awayControl));

  bar.append(homeLabel, homeJumpLabel, awayLabel, runBtn);
  recommendBox.append(bar);
}

async function doPlay(homeSelect, homeJump, awayControl) {
  let scenario;
  try {
    scenario = readScenario();
  } catch (e) {
    setStatus(e.message, true);
    return;
  }
  const awayNode = awayControl.querySelector('select,input');
  const selection = {
    homePlayerId: homeSelect.value,
    homeJumpMs: Number(homeJump.value),
    awayJumpMs: Number(awayNode.value),
  };
  if (!Number.isInteger(selection.homeJumpMs) || !Number.isInteger(selection.awayJumpMs)) {
    setStatus('起跳时刻必须是整数毫秒', true);
    return;
  }
  setStatus('实战核算中…');
  runBtnDisabled(true);
  try {
    const record = await postJSON('/api/contest/play', { scenario, selection });
    lastRecord = record;
    renderRecord(record, { audited: false, justSaved: false });
    playBox.hidden = false;
    playBox.scrollIntoView({ behavior: 'smooth', block: 'nearest' });
    setStatus('实战核算完成，可保存为核对记录');
  } catch (e) {
    setStatus(e.message, true);
  } finally {
    runBtnDisabled(false);
  }
}

function runBtnDisabled(disabled) {
  const btn = recommendBox.querySelector('.play-bar button');
  if (btn) btn.disabled = disabled;
}

// ---------- 实战记录 ----------

function rotationGrid(title, before, after, side) {
  const wrap = el('div', 'rot-col');
  wrap.append(el('h4', null, title));
  const key = side === 'Home' ? 'homeRotation' : 'awayRotation';
  const line = (snap) => {
    const row = el('div', 'rot-slots');
    const names = snap?.[key] || [];
    if (!names.length) {
      row.append(el('span', 'hint', '未提供站位名单'));
      return row;
    }
    names.forEach((name, i) => {
      const slot = el('span', 'rot-slot', `${i + 1}. ${name}`);
      row.append(slot);
    });
    return row;
  };
  const beforeRow = el('div', 'rot-line');
  beforeRow.append(el('span', 'hint', '核算前：'), line(before));
  const afterRow = el('div', 'rot-line');
  afterRow.append(el('span', 'hint', '核算后：'), line(after));
  wrap.append(beforeRow, afterRow);
  return wrap;
}

function renderRecord(record, options = {}) {
  const { audited = false, justSaved = false } = options;
  playBox.replaceChildren();

  if (audited && record.id) {
    playBox.append(el('div', 'audit-banner', `已从保存记录重开核对：${record.id}（保存于 ${record.savedAt || '—'}）`));
  } else if (justSaved && record.id) {
    playBox.append(el('div', 'saved-banner', `记录已保存：${record.id}。重启服务后可在下方列表“核对”。`));
  }

  const head = el('div', 'record-head');
  const badgeClass = `outcome-badge outcome-${record.outcome || 'unknown'}`;
  head.append(el('span', badgeClass, outcomeText(record)));
  if (record.label) head.append(el('span', 'hint', record.label));
  playBox.append(head);
  if (record.reason) playBox.append(el('p', 'record-reason', record.reason));

  // 触球时刻时间线。
  playBox.append(el('h4', null, '实际触球时刻（整数毫秒）'));
  const table = el('table', 'contest-table contact-table');
  const thead = el('thead');
  const hr = el('tr');
  for (const title of ['#', '时刻 (ms)', '双方', '类型', '触球球员', '说明']) {
    hr.append(el('th', null, title));
  }
  thead.append(hr);
  const tbody = el('tbody');
  for (const ev of record.contacts || []) {
    const tr = el('tr');
    const players = ev.kind === 'same'
      ? `${ev.playerName || ev.playerId} × ${ev.otherPlayerName || ev.otherPlayerId}`
      : (ev.playerName || ev.playerId || '—');
    tr.append(
      el('td', 'num', String(ev.seq)),
      el('td', 'num', String(ev.ms)),
      el('td', null, ev.side === 'same' ? '双方同拍' : sideName(ev.side)),
      el('td', null, ev.kind === 'same' ? '同触' : '单独触球'),
      el('td', null, players),
      el('td', 'note-cell', ev.note || ''),
    );
    tbody.append(tr);
  }
  if (!(record.contacts || []).length) {
    const tr = el('tr');
    tr.append(el('td', 'hint', '本次核算没有触球事件'));
    tbody.append(tr);
  }
  table.append(thead, tbody);
  playBox.append(table);

  const counts = el('div', 'counts-row');
  counts.append(
    el('span', 'count-pill home', `主队连续触数：${record.homeTouches ?? 0}`),
    el('span', 'count-pill away', `客队连续触数：${record.awayTouches ?? 0}`),
  );
  playBox.append(counts);

  // 得分与轮转前后快照（照原规则换发/轮转）。
  playBox.append(el('h4', null, '得分、发球与轮转'));
  const scoreGrid = el('div', 'score-grid');
  const sb = record.scoreBefore || {};
  const sa = record.scoreAfter || {};
  const scoreCard = el('div', 'score-card');
  scoreCard.append(
    el('div', 'score-line', `比分 ${sb.homeScore ?? 0} : ${sb.awayScore ?? 0} → ${sa.homeScore ?? 0} : ${sa.awayScore ?? 0}`),
    el('div', 'score-line', `发球方 ${sideName(sb.server)} → ${sideName(sa.server)}`),
    record.matchWinner ? el('div', 'score-line match-winner', `整盘胜方：${sideName(record.matchWinner)}`) : null,
  );
  scoreGrid.append(scoreCard);
  scoreGrid.append(rotationGrid('主队轮转（slot1→6）', sb, sa, 'Home'));
  scoreGrid.append(rotationGrid('客队轮转（slot1→6）', sb, sa, 'Away'));
  playBox.append(scoreGrid);

  // 保存按钮（已保存/已核对的记录不再重复保存）。
  if (!audited && !record.id) {
    const saveBar = el('div', 'toolbar');
    const saveBtn = el('button', 'primary', '保存本球记录');
    saveBtn.type = 'button';
    saveBtn.addEventListener('click', () => saveRecord(saveBtn));
    saveBar.append(saveBtn);
    playBox.append(saveBar);
  }
}

async function saveRecord(btn) {
  if (!lastRecord) return;
  btn.disabled = true;
  setStatus('保存记录中…');
  try {
    const saved = await postJSON('/api/contest/saves', lastRecord);
    lastRecord = saved;
    renderRecord(saved, { audited: false, justSaved: true });
    await refreshSaves();
    setStatus('记录已保存');
  } catch (e) {
    setStatus(e.message, true);
    btn.disabled = false;
  }
}

// ---------- 已存记录列表（保存重开核对） ----------

async function refreshSaves() {
  try {
    const data = await api('/api/contest/saves');
    renderSaves(data.records || []);
  } catch (e) {
    savesList.replaceChildren(el('p', 'error', `记录读取失败：${e.message}`));
  }
}

function renderSaves(records) {
  savesList.replaceChildren();
  if (!records.length) {
    savesList.append(el('p', 'hint', '还没有保存的球记录。完成一次实战核算后点击“保存本球记录”。'));
    return;
  }
  const table = el('table', 'contest-table saves-table');
  const thead = el('thead');
  const hr = el('tr');
  for (const title of ['保存时间 (UTC)', '样例', '主队队员', '主跳 ms', '客跳 ms', '配对数', '结果', '比分', '操作']) {
    hr.append(el('th', null, title));
  }
  thead.append(hr);
  const tbody = el('tbody');
  for (const r of records) {
    const tr = el('tr');
    tr.append(
      el('td', 'num', (r.savedAt || '').replace('T', ' ').replace('Z', '')),
      el('td', null, r.label || r.id),
      el('td', null, r.homePlayer || '—'),
      el('td', 'num', String(r.homeJumpMs)),
      el('td', 'num', String(r.awayJumpMs)),
      el('td', 'num', r.count ? String(r.count) : '—'),
      el('td', null, r.winner ? `${r.outcome}·${sideName(r.winner)}` : r.outcome),
      el('td', 'num', `${r.homeScore ?? 0}:${r.awayScore ?? 0}`),
    );
    const ops = el('td', 'ops-cell');
    const viewBtn = el('button', 'mini', '核对');
    viewBtn.type = 'button';
    viewBtn.addEventListener('click', () => openSavedRecord(r.id));
    const delBtn = el('button', 'mini danger', '删除');
    delBtn.type = 'button';
    delBtn.addEventListener('click', () => deleteSavedRecord(r.id));
    ops.append(viewBtn, delBtn);
    tr.append(ops);
    tbody.append(tr);
  }
  table.append(thead, tbody);
  const scroll = el('div', 'scroll');
  scroll.append(table);
  savesList.append(scroll);
}

async function openSavedRecord(id) {
  setStatus(`打开记录 ${id} …`);
  try {
    const record = await api(`/api/contest/saves/${encodeURIComponent(id)}`);
    lastRecord = record;
    renderRecord(record, { audited: true });
    playBox.hidden = false;
    playBox.scrollIntoView({ behavior: 'smooth', block: 'start' });
    setStatus('已载入保存记录，可核对触球时刻、触数、得分与轮转');
  } catch (e) {
    setStatus(e.message, true);
  }
}

async function deleteSavedRecord(id) {
  try {
    await api(`/api/contest/saves/${encodeURIComponent(id)}`, { method: 'DELETE' });
    await refreshSaves();
    setStatus(`已删除记录 ${id}`);
  } catch (e) {
    setStatus(e.message, true);
  }
}

// ---------- 绑定与初始化 ----------

$('contest-demo').addEventListener('click', () => loadDemo(''));
$('contest-zero').addEventListener('click', () => loadDemo('zero'));
$('contest-run').addEventListener('click', () => {
  computeRecommend().catch((e) => setStatus(e.message, true));
});
$('contest-saves-refresh').addEventListener('click', () => refreshSaves());

async function loadDemo(caseID) {
  setStatus('载入样例中…');
  try {
    const data = await api(`/api/contest/demo${caseID ? `?case=${encodeURIComponent(caseID)}` : ''}`);
    input.value = JSON.stringify(data, null, 2);
    await computeRecommend();
    await refreshSaves();
  } catch (e) {
    setStatus(e.message, true);
    recommendBox.replaceChildren(el('p', 'error', `样例载入失败：${e.message}`));
  }
}

async function computeRecommend() {
  let scenario;
  try {
    scenario = readScenario();
  } catch (e) {
    setStatus(e.message, true);
    recommendBox.replaceChildren(el('p', 'error', e.message));
    return;
  }
  setStatus('试算中（原球路与比赛状态保持不变）…');
  try {
    const resp = await postJSON('/api/contest/recommend', scenario);
    lastScenario = scenario;
    renderRecommendation(resp, scenario);
    setStatus(resp.recommendation
      ? `推荐完成：${resp.recommendation.playerName} @ ${resp.recommendation.jumpMs}ms，最多 ${resp.recommendation.count} 个客队时刻`
      : resp.message || '暂无推荐');
  } catch (e) {
    setStatus(e.message, true);
    recommendBox.replaceChildren(el('p', 'error', `计算失败：${e.message}`));
  }
}

// 初始载入默认样例并试算，同时拉取已存记录（验证服务端持久化）。
loadDemo('').catch((e) => setStatus(e.message, true));
