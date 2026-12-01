import { get, post } from './http.js';
import { element, labeled } from './dom.js';

// 客队是项目内置自动队伍，赛前顺序固定为 opponent.go 中的 visitors。
const AWAY_PLAYERS = ['岚', '丘', '川', '望', '青', '风'];
const SIDE_LABEL = { home: '主队', away: '客队' };
const SLOT_ORDER = [4, 3, 2, 5, 6, 1]; // 与 court.js 一致的场上图示顺序

function randomSeed() {
  return 1 + Math.floor(Math.random() * 99999999);
}
function num(input, fallback = 0) {
  const n = Number(input.value);
  return Number.isFinite(n) ? n : fallback;
}

// mountRecovery 在主页挂载“纸质记分卡 · 中断接管”面板。
// deps.getPlayers() 取工作台当前 JSON 里的赛前名单；deps.onTakeover(req)
// 在站位唯一、体力与新种子录入后，把接管请求交回主工作台重算并继续。
export function mountRecovery(host, deps) {
  const state = {
    players: null,
    report: null,
    sightings: [],
    rallyClues: [],
    seed: randomSeed(),
    fatigue: {}
  };

  host.replaceChildren();
  const form = element('form');
  form.className = 'rec-form';
  form.addEventListener('submit', event => {
    event.preventDefault();
    analyze();
  });

  const targetInput = numberInput('rec-target', 5, 5, 25);
  const homeInput = numberInput('rec-home', 3, 0, 60);
  const awayInput = numberInput('rec-away', 3, 0, 60);
  const serverSelect = select([['home', '主队发球'], ['away', '客队发球']], 'rec-server', 'home');
  const firstSelect = select([['home', '主队先发'], ['away', '客队先发']], 'rec-first', 'home');

  form.append(
    labeled('盘制目标分', targetInput),
    labeled('当前主队比分', homeInput),
    labeled('当前客队比分', awayInput),
    labeled('当前发球方', serverSelect),
    labeled('开局发球方（记分卡记录）', firstSelect)
  );

  const actions = element('div');
  actions.className = 'inline rec-actions';
  const analyzeBtn = element('button', '分析可能轮位');
  analyzeBtn.type = 'submit';
  analyzeBtn.id = 'rec-analyze';
  const demoBtn = element('button', '载入 3:3 标准示例');
  demoBtn.type = 'button';
  demoBtn.addEventListener('click', loadDemo);
  const rosterNote = element('p');
  rosterNote.className = 'rec-roster-note';
  rosterNote.textContent = '名单与顺序取工作台当前载入的赛前名单（前六人为首发顺序）；客队为内置六人。';
  actions.append(analyzeBtn, demoBtn, rosterNote);
  form.append(actions);

  const errorBox = element('div');
  errorBox.className = 'rec-error error';
  errorBox.hidden = true;

  const cluePanel = buildCluePanel();
  const analysis = element('div');
  analysis.className = 'rec-analysis';
  analysis.setAttribute('aria-live', 'polite');
  analysis.append(placeholder());

  host.append(form, errorBox, cluePanel, analysis);

  const goto = document.getElementById('goto-recovery');
  if (goto) goto.addEventListener('click', () => host.scrollIntoView({ behavior: 'smooth', block: 'start' }));

  function placeholder() {
    const p = element('p', '录入盘制、当前比分与发球方后点“分析可能轮位”。系统只按原判胜与换发规则列出相容站位；信息不足时不会允许开球。');
    p.className = 'rec-placeholder';
    return p;
  }

  function numberInput(id, value, min, max) {
    const input = element('input');
    input.type = 'number';
    input.id = id;
    input.min = String(min);
    input.max = String(max);
    input.step = '1';
    input.required = true;
    input.value = String(value);
    return input;
  }

  function select(items, id, value) {
    const control = element('select');
    control.id = id;
    for (const [key, label] of items) {
      const option = element('option', label);
      option.value = key;
      if (key === value) option.selected = true;
      control.append(option);
    }
    return control;
  }

  async function ensurePlayers() {
    if (state.players && state.players.length >= 6) return state.players;
    let players = null;
    try {
      players = deps.getPlayers ? deps.getPlayers() : null;
    } catch {
      players = null;
    }
    if (!Array.isArray(players) || players.length < 6) {
      const demo = await get('/api/demo');
      players = demo.players;
    }
    state.players = players;
    return players;
  }

  async function loadDemo() {
    clearError();
    try {
      const demo = await get('/api/recover/demo');
      targetInput.value = String(demo.target);
      homeInput.value = String(demo.home);
      awayInput.value = String(demo.away);
      serverSelect.value = demo.server;
      firstSelect.value = demo.firstServer || 'home';
      state.sightings = [];
      state.rallyClues = [];
      state.players = demo.players;
      await analyze();
    } catch (e) {
      showError(e.message);
    }
  }

  function buildCluePanel() {
    const panel = element('div');
    panel.className = 'rec-clues';

    const heading = element('h3', '补录线索（两类可单独或交叉使用）');
    panel.append(heading);

    // 场边补认
    const sightRow = element('div');
    sightRow.className = 'inline rec-clue-row';
    const sideSel = select([['home', '主队'], ['away', '客队']], 'rec-sight-side', 'home');
    const slotSel = select([1, 2, 3, 4, 5, 6].map(s => [String(s), `${s} 号位${s === 1 ? '（发球位）' : ''}`]), 'rec-sight-slot', '1');
    const playerSel = element('select');
    playerSel.id = 'rec-sight-player';
    const addSight = element('button', '补认该球员');
    addSight.type = 'button';
    const refreshPlayers = () => {
      playerSel.replaceChildren();
      const side = sideSel.value;
      const names = side === 'away' ? AWAY_PLAYERS : (state.players || []).slice(0, 6).map((p, i) => `${i + 1} ${p.name}`);
      if (!names.length) {
        const option = element('option', '先分析以载入名单');
        option.value = '';
        playerSel.append(option);
        return;
      }
      names.forEach((name, i) => {
        const option = element('option', name);
        option.value = String(i);
        playerSel.append(option);
      });
    };
    sideSel.addEventListener('change', refreshPlayers);
    addSight.addEventListener('click', () => {
      if (!playerSel.value) {
        showError('请先选择要补认的球员');
        return;
      }
      state.sightings.push({ side: sideSel.value, slot: Number(slotSel.value), player: Number(playerSel.value) });
      analyze();
    });
    refreshPlayers();
    sightRow.append(labeled('所属方', sideSel), labeled('轮位', slotSel), labeled('球员', playerSel), addSight);

    // 记分台补录
    const rallyRow = element('div');
    rallyRow.className = 'inline rec-clue-row';
    const numberInput2 = numberInput('rec-rally-number', 1, 1, 60);
    numberInput2.style.maxWidth = '7rem';
    const winnerSel = select([['home', '主队得分'], ['away', '客队得分']], 'rec-rally-winner', 'home');
    const addRally = element('button', '补录这一球');
    addRally.type = 'button';
    addRally.addEventListener('click', () => {
      const number = Number(numberInput2.value);
      if (!Number.isInteger(number) || number < 1) {
        showError('请填写正确的球序号（从 1 开始）');
        return;
      }
      state.rallyClues.push({ number, winner: winnerSel.value });
      analyze();
    });
    rallyRow.append(labeled('第几球', numberInput2), labeled('得分方', winnerSel), addRally);

    const clueList = element('div');
    clueList.className = 'rec-clue-list';
    clueList.id = 'rec-clue-list';

    panel.append(sightRow, rallyRow, clueList);
    panel._refreshClueList = refreshClueList;
    return panel;

    function refreshClueList() {
      clueList.replaceChildren();
      if (!state.sightings.length && !state.rallyClues.length) {
        const p = element('p', '尚未补录线索。剩下多种站位时，下方会提示一项最值得先核对的线索。');
        p.className = 'rec-muted';
        clueList.append(p);
        return;
      }
      const chips = element('div');
      chips.className = 'rec-chips';
      state.sightings.forEach((c, i) => {
        chips.append(clueChip(
          `场边补认 · ${SIDE_LABEL[c.side]} ${c.slot} 号位 = ${playerName(c.side, c.player)}`,
          () => { state.sightings.splice(i, 1); analyze(); }
        ));
      });
      state.rallyClues.forEach((c, i) => {
        chips.append(clueChip(
          `记分台补录 · 第 ${c.number} 球 = ${SIDE_LABEL[c.winner]}得分`,
          () => { state.rallyClues.splice(i, 1); analyze(); }
        ));
      });
      clueList.append(chips);
    }
  }

  function clueChip(text, onRemove) {
    const chip = element('span');
    chip.className = 'rec-chip';
    chip.append(element('span', text));
    const x = element('button', '撤回');
    x.type = 'button';
    x.className = 'rec-chip-x';
    x.addEventListener('click', onRemove);
    chip.append(x);
    return chip;
  }

  function playerName(side, index) {
    if (side === 'away') return AWAY_PLAYERS[index] || `客队${index + 1}`;
    const p = state.players ? state.players[index] : null;
    return p ? p.name : `主队${index + 1}`;
  }

  function clearError() {
    errorBox.hidden = true;
    errorBox.textContent = '';
  }
  function showError(message) {
    errorBox.textContent = message;
    errorBox.hidden = false;
  }

  async function analyze() {
    clearError();
    const btn = document.getElementById('rec-analyze');
    if (btn) btn.disabled = true;
    try {
      const players = await ensurePlayers();
      const sideSel = document.getElementById('rec-sight-side');
      if (sideSel) sideSel.dispatchEvent(new Event('change'));
      const payload = {
        target: num(targetInput, 5),
        home: num(homeInput),
        away: num(awayInput),
        server: serverSelect.value,
        firstServer: firstSelect.value,
        players,
        sightings: state.sightings,
        rallyClues: state.rallyClues
      };
      const report = await post('/api/recover', payload);
      state.report = report;
      const numberBox = document.getElementById('rec-rally-number');
      if (numberBox) numberBox.max = String(Math.max(1, report.rallyCount));
      cluePanel._refreshClueList();
      renderReport(report);
    } catch (e) {
      state.report = null;
      renderErrorState(e.message);
      showError(e.message);
      if (deps.report) deps.report(e.message, true);
    } finally {
      if (btn) btn.disabled = false;
    }
  }

  function renderErrorState(message) {
    analysis.replaceChildren();
    const box = element('div');
    box.className = 'rec-block rec-block-error';
    box.append(element('h3', '不能开球'));
    box.append(element('p', message));
    const tip = element('p', '请核对盘制、比分与发球方；若线索冲突，可在上方撤回最近补录后重新分析。');
    tip.className = 'rec-muted';
    box.append(tip);
    analysis.append(box);
    cluePanel._refreshClueList();
  }

  function renderReport(rep) {
    analysis.replaceChildren();
    if (rep.ready) {
      analysis.append(renderReady(rep));
      return;
    }
    const summary = element('div');
    summary.className = 'rec-block rec-summary';
    const h = element('h3', `仍有 ${rep.placements.length} 组相容站位`);
    const p = element('p', `已打 ${rep.rallyCount} 球、${rep.worldCount} 种与现有资料相容的得分过程；双方轮位尚未唯一，不能接管。`);
    summary.append(h, p);
    analysis.append(summary);

    analysis.append(renderHint(rep.hint, rep));
    analysis.append(renderPlacements(rep));
    analysis.append(renderSuggestions(rep));
  }

  function renderHint(hint, rep) {
    const block = element('div');
    block.className = 'rec-block rec-hint';
    block.append(element('h3', '建议先核对一项线索'));
    block.append(element('p', hint.question));
    const row = element('div');
    row.className = 'inline rec-hint-answers';
    for (const ans of hint.answers) {
      const btn = element('button');
      btn.type = 'button';
      btn.className = 'rec-answer';
      const label = hint.kind === 'rally'
        ? SIDE_LABEL[ans.winner] + '得分'
        : `${ans.name}（下标 ${ans.player}）`;
      btn.append(element('strong', label));
      const meta = element('small', `采纳后剩 ${ans.placements} 组站位`);
      btn.append(meta);
      btn.addEventListener('click', () => recordHintAnswer(hint, ans));
      row.append(btn);
    }
    const note = element('p', '在记分卡或场边核对后，点选与事实相符的答案即可补录；两类线索也可以先用上方表单自行补录。');
    note.className = 'rec-muted';
    block.append(row, note);
    return block;
  }

  function recordHintAnswer(hint, ans) {
    if (hint.kind === 'sighting') {
      const dup = state.sightings.some(c => c.side === hint.side && c.slot === hint.slot && c.player === ans.player);
      if (!dup) state.sightings.push({ side: hint.side, slot: hint.slot, player: ans.player });
    } else {
      const dup = state.rallyClues.some(c => c.number === hint.number && c.winner === ans.winner);
      if (!dup) state.rallyClues.push({ number: hint.number, winner: ans.winner });
    }
    analyze();
  }

  function renderSuggestions(rep) {
    if (!rep.suggestions || rep.suggestions.length <= 1) return element('div');
    const block = element('details');
    block.className = 'rec-block rec-other';
    const summary = element('summary', '其他可核对线索（教练可决定先查哪一项）');
    block.append(summary);
    const list = element('div');
    list.className = 'rec-suggest-list';
    for (const h of rep.suggestions.slice(1)) {
      const row = element('div');
      row.className = 'rec-suggest-item';
      row.append(element('span', h.question));
      const go = element('button', '去补录');
      go.type = 'button';
      go.addEventListener('click', () => fillClueForm(h));
      row.append(go);
      list.append(row);
    }
    block.append(list);
    return block;
  }

  function fillClueForm(h) {
    if (h.kind === 'sighting') {
      const sideSel = document.getElementById('rec-sight-side');
      const slotSel = document.getElementById('rec-sight-slot');
      sideSel.value = h.side;
      sideSel.dispatchEvent(new Event('change'));
      slotSel.value = String(h.slot);
      document.getElementById('rec-sight-player').focus();
    } else {
      const n = document.getElementById('rec-rally-number');
      n.value = String(h.number);
      document.getElementById('rec-rally-winner').focus();
    }
    cluePanel.scrollIntoView({ behavior: 'smooth', block: 'nearest' });
  }

  function renderPlacements(rep) {
    const block = element('div');
    block.className = 'rec-block';
    block.append(element('h3', '现有资料相容的双方轮位'));
    const wrap = element('div');
    wrap.className = 'scroll';
    const table = element('table');
    const thead = table.createTHead().insertRow();
    for (const label of ['组合', '主队轮位（1→6 号位）', '客队轮位（1→6 号位）', '相容过程']) {
      const th = element('th', label);
      th.scope = 'col';
      thead.append(th);
    }
    const tbody = table.createTBody();
    rep.placements.forEach((p, i) => {
      const tr = tbody.insertRow();
      tr.insertCell().textContent = `#${i + 1}（主转 ${p.offsetHome} / 客转 ${p.offsetAway}）`;
      tr.insertCell().textContent = p.home.map(s => `${s.slot} ${s.name}`).join('　');
      tr.insertCell().textContent = p.away.map(s => `${s.slot} ${s.name}`).join('　');
      tr.insertCell().textContent = `${p.worlds} 种`;
    });
    wrap.append(table);
    block.append(wrap);
    const note = element('p', '每行都是一套与已录事实相容的完整站位；只有当所有线索下只剩同一套双方轮位时才会开放接管。');
    note.className = 'rec-muted';
    block.append(note);
    return block;
  }

  function renderReady(rep) {
    const v = rep.verified;
    const block = element('div');
    block.className = 'rec-block rec-ready';
    const head = element('h3', `双方站位已唯一 · 核实比分 主队 ${v.home} : ${v.away} 客队`);
    block.append(head);
    const serve = element('p', `当前球权：${SIDE_LABEL[v.server]}发球；接管前已打 ${v.rallyBase} 球，接管后第一球编号 ${v.rallyBase + 1}。`);
    block.append(serve);

    const courts = element('div');
    courts.className = 'rec-courts';
    courts.append(courtCard('主队轮位（可录入疲劳）', 'home', v.homeLineup, v.server, true));
    courts.append(courtCard('客队轮位（自动队伍）', 'away', v.awayLineup, v.server, false));
    block.append(courts);

    // 体力录入：与名单等长，引擎疲劳量程 0–40。
    const fatigueBlock = element('div');
    fatigueBlock.className = 'rec-fatigue';
    fatigueBlock.append(element('h4', '录入球员当前疲劳（0–40，越高越累；未上场替补通常为 0）'));
    const grid = element('div');
    grid.className = 'rec-fatigue-grid';
    state.players.forEach((p, i) => {
      if (state.fatigue[i] === undefined) state.fatigue[i] = 0;
      const label = element('label');
      label.className = 'rec-fatigue-item';
      const title = element('span', `${i < 6 ? '首发' : '替补'} · ${p.name}`);
      const input = element('input');
      input.type = 'number';
      input.min = '0';
      input.max = '40';
      input.step = '1';
      input.value = String(state.fatigue[i]);
      input.addEventListener('input', () => {
        const n = Number(input.value);
        state.fatigue[i] = Number.isFinite(n) ? Math.max(0, Math.min(40, n)) : 0;
      });
      label.append(title, input);
      grid.append(label);
    });
    fatigueBlock.append(grid);
    block.append(fatigueBlock);

    const takeoverRow = element('div');
    takeoverRow.className = 'inline rec-takeover-row';
    const seedLabel = element('label');
    seedLabel.append(document.createTextNode('接管后新种子'));
    const seedInput = element('input');
    seedInput.type = 'number';
    seedInput.min = '1';
    seedInput.max = '99999999';
    seedInput.id = 'rec-seed';
    seedInput.value = String(state.seed);
    seedInput.addEventListener('change', () => { state.seed = num(seedInput, randomSeed()); seedInput.value = String(state.seed); });
    const dice = element('button', '换一个种子');
    dice.type = 'button';
    dice.addEventListener('click', () => { state.seed = randomSeed(); seedInput.value = String(state.seed); });
    const takeBtn = element('button', '确认接管，开始打下一球');
    takeBtn.type = 'button';
    takeBtn.id = 'rec-takeover';
    takeBtn.className = 'rec-takeover-btn';
    takeBtn.addEventListener('click', doTakeover);
    seedLabel.append(seedInput);
    takeoverRow.append(seedLabel, dice, takeBtn);
    block.append(takeoverRow);
    const saveNote = element('p', '接管请求会带上核实的比分、球权、双方轮位与体力及新种子；在主工作台“下载可重放指令”保存的 JSON 含 resume 盘点，载入重开即可复现接管后打过的每一球。');
    saveNote.className = 'rec-muted';
    block.append(saveNote);
    return block;
  }

  function courtCard(title, side, spots, server, withFatigue) {
    const card = element('div');
    card.className = 'rec-court-card';
    card.append(element('h4', title));
    const court = element('div');
    court.className = 'court rec-court';
    for (const slot of SLOT_ORDER) {
      const spot = spots[slot - 1];
      const cell = element('div');
      const isServerSlot = slot === 1 && server === side;
      const strong = element('strong', `${slot} ${spot.name}`);
      cell.append(strong);
      const meta = withFatigue
        ? `疲劳 ${state.fatigue[spot.index] ?? 0}/40${isServerSlot ? ' · 发球' : ''}`
        : (isServerSlot ? '当前发球' : '自动');
      cell.append(element('small', meta));
      if (isServerSlot) cell.classList.add('rec-server-slot');
      court.append(cell);
    }
    card.append(court);
    return card;
  }

  async function doTakeover() {
    clearError();
    const btn = document.getElementById('rec-takeover');
    if (btn) btn.disabled = true;
    try {
      const players = await ensurePlayers();
      const fatigue = players.map((_, i) => {
        const v = Number(state.fatigue[i]);
        return Number.isFinite(v) ? Math.max(0, Math.min(40, v)) : 0;
      });
      const seed = num(document.getElementById('rec-seed'), state.seed);
      state.seed = seed;
      const payload = {
        target: num(targetInput, 5),
        home: num(homeInput),
        away: num(awayInput),
        server: serverSelect.value,
        firstServer: firstSelect.value,
        players,
        sightings: state.sightings,
        rallyClues: state.rallyClues,
        seed,
        fatigue
      };
      const req = await post('/api/takeover', payload);
      if (deps.onTakeover) deps.onTakeover(req);
      renderTakenOver(req);
    } catch (e) {
      showError(e.message);
      if (deps.report) deps.report(e.message, true);
    } finally {
      if (btn) btn.disabled = false;
    }
  }

  function renderTakenOver(req) {
    const banner = element('div');
    banner.className = 'rec-block rec-taken';
    const h = element('h3', '已接管');
    const p = element('p', `核实盘点与新种子 ${req.seed} 已载入下方工作台；使用“打一球”继续，回合计号从第 ${req.resume.rallyBase + 1} 球开始。保存的指令 JSON 可随时载入重开复现。`);
    banner.append(h, p);
    analysis.prepend(banner);
  }
}
