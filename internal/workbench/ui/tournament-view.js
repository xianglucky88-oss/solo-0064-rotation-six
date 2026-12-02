import { element } from './dom.js';
import { table } from './table.js';
import { court } from './court.js';
import { actions } from './rally-actions.js';
import { replay } from './replay.js';

const ATTACK_NAMES = { quick: '快攻', wing: '边攻', tip: '吊球' };
const STATUS_TEXT = { clinched: '已确定第一', possible: '仍有可能第一', eliminated: '已无缘' };

function nameOf(doc, id) {
  const team = doc.teams.find(t => t.id === id);
  return team ? team.name : id;
}

function signed(n) {
  return n > 0 ? `+${n}` : String(n);
}

function scoreline(doc, fs) {
  const chip = element('span');
  chip.className = 'score-chip';
  chip.textContent = `${nameOf(doc, fs.aId)} ${fs.scoreA}:${fs.scoreB} ${nameOf(doc, fs.bId)}`;
  return chip;
}

function orderLine(sc) {
  const line = element('p');
  line.className = 'order-line';
  line.textContent = '终场排名：' + sc.standings.map(r => `${r.rank}.${r.name}${r.tied ? '（并列）' : ''}`).join('　');
  return line;
}

function scenarioItem(doc, sc, note) {
  const li = element('li');
  if (note) li.append(element('span', note));
  const chips = element('div');
  chips.className = 'score-chips';
  for (const fs of sc.finals) chips.append(scoreline(doc, fs));
  li.append(chips, orderLine(sc));
  return li;
}

export function renderStandings(target, analysis) {
  target.replaceChildren();
  target.append(element('h2', '正式积分榜（只计已经完赛的对阵）'));
  const rows = analysis.standings.map(r => [
    r.tied ? `${r.rank} 并列` : String(r.rank),
    r.name,
    r.played,
    r.wins,
    r.losses,
    r.pointsFor,
    r.pointsAgainst,
    signed(r.net),
    signed(r.headNet)
  ]);
  target.append(table(
    ['名次', '队伍', '已赛', '胜场', '负场', '得分', '失分', '全赛净胜分', '并列队间净胜分'],
    rows
  ));
  target.append(element('p', '规则顺序：胜场 → 胜场并列队伍之间的相互净胜分 → 全赛净胜分；三项全部相同则并列。未打完的对阵不计入本表。'));
}

export function renderContention(target, doc, analysis) {
  target.replaceChildren();
  target.append(element('h2', '争位判断（每个结论都对应合法终场比分）'));

  const summary = element('p');
  summary.className = 'contention-summary';
  if (analysis.allComplete) {
    const first = analysis.standings.filter(r => r.rank === 1).map(r => r.name);
    summary.textContent = `三场对阵均已完赛，赛事收敛：${first.join('、')}${first.length > 1 ? '并列第一' : '确定第一'}。`;
  } else {
    const possible = analysis.contention.filter(c => c.status === 'possible').map(c => c.name);
    const clinched = analysis.contention.filter(c => c.status === 'clinched').map(c => c.name);
    summary.textContent = `当前未赛场次的当前比分可到达 ${analysis.scenarioCount} 种合法终场组合。` +
      (clinched.length ? ` 已确定第一：${clinched.join('、')}。` : '') +
      (possible.length ? ` 仍有可能第一：${possible.join('、')}。` : ' 目前没有队伍还能拿第一。');
  }
  target.append(summary);

  const grid = element('div');
  grid.className = 'contention-grid';
  for (const c of analysis.contention) {
    const card = element('article');
    card.className = `contention-card ${c.status}`;
    const head = element('h3');
    head.append(element('span', c.name));
    const badge = element('span', STATUS_TEXT[c.status] || c.status);
    badge.className = `badge badge-${c.status}`;
    head.append(badge);
    card.append(head);

    const basis = element('p');
    basis.className = 'basis';
    if (c.status === 'clinched') {
      basis.textContent = `枚举的 ${c.totalScenarios} 种合法终场组合中，${c.firstScenarios} 种都让${c.name}位列第一，因此已确定第一。`;
    } else if (c.status === 'possible') {
      basis.textContent = `${c.totalScenarios} 种合法终场组合里有 ${c.firstScenarios} 种让${c.name}拿到第一；下面是可依据的终场比分示例。`;
    } else {
      basis.textContent = `全部 ${c.totalScenarios} 种合法终场组合中，${c.name}都无法位列第一。下面给出对${c.name}最有利的合法终场，仍不足以翻到第一。`;
    }
    card.append(basis);

    const list = element('ul');
    list.className = 'evidence';
    if (c.status === 'eliminated' && c.bestScenario) {
      list.append(scenarioItem(doc, c.bestScenario, '最有利的合法终场：'));
    } else {
      for (const sc of c.evidence) list.append(scenarioItem(doc, sc));
      if (!c.evidence.length && c.bestScenario) list.append(scenarioItem(doc, c.bestScenario));
    }
    card.append(list);
    grid.append(card);
  }
  target.append(grid);
}

export function renderFixtureTabs(container, doc, analysis, activeId, onSelect) {
  container.replaceChildren();
  for (const view of analysis.fixtures) {
    const home = nameOf(doc, view.homeId);
    const away = nameOf(doc, view.awayId);
    const btn = element('button');
    btn.type = 'button';
    btn.className = 'fixture-tab' + (view.id === activeId ? ' active' : '') + (view.finished ? ' done' : '');
    btn.setAttribute('role', 'tab');
    btn.setAttribute('aria-selected', String(view.id === activeId));
    const pair = element('span', `${home} vs ${away}`);
    const score = element('strong', `${view.homeScore}:${view.awayScore}`);
    const meta = element('small');
    if (view.finished) {
      meta.textContent = `已完赛 · ${nameOf(doc, view.winnerId)}胜`;
    } else if (view.homeScore + view.awayScore === 0) {
      meta.textContent = '未开始 · 0:0';
    } else {
      meta.textContent = `进行中 · 已打 ${view.run.rallies.length} 球`;
    }
    btn.append(pair, score, meta);
    btn.addEventListener('click', () => onSelect(view.id));
    container.append(btn);
  }
}

export function renderWorkbench(container, doc, analysis, activeId, replaceAction) {
  const view = analysis.fixtures.find(f => f.id === activeId);
  container.replaceChildren();
  if (!view) {
    container.append(element('p', '请选择一场对阵。'));
    return;
  }
  const fixture = doc.fixtures.find(f => f.id === activeId);
  const homeName = nameOf(doc, view.homeId);
  const awayName = nameOf(doc, view.awayId);
  const data = view.run;

  container.append(element('h3', `${homeName} ${data.home} : ${data.away} ${awayName}`));
  const statusLine = view.finished
    ? element('p', `终场：${nameOf(doc, view.winnerId)}获胜（${data.home}:${data.away}）。本场已结算，不能再追加球。`)
    : element('p', `${data.server === 'home' ? homeName : awayName}发球 · 已换人 ${data.swaps} 次 · 比分随每球即时重算`);
  statusLine.className = 'workbench-status';
  container.append(statusLine);

  const reset = element('button', '清空本场指令并重新开赛');
  reset.type = 'button';
  reset.className = 'secondary-button';
  reset.addEventListener('click', () => {
    replaceAction({ seed: fixture.seed, target: doc.target, actions: [] });
  });
  container.append(reset);

  container.append(court(data.lineup));

  const workInput = { seed: fixture.seed, target: doc.target, actions: fixture.actions ?? [] };
  container.append(actions(data, workInput, next => replaceAction(next)));

  if (data.rallies.length) {
    container.append(element('h4', '回合记录'));
    container.append(table(
      ['球', '发球方', '一传质量', '进攻', '得分原因', '比分'],
      data.rallies.map(r => [
        r.number,
        r.server === 'home' ? homeName : awayName,
        r.pass.toFixed(2),
        ATTACK_NAMES[r.attack] || r.attack,
        r.reason,
        `${r.home}:${r.away}`
      ])
    ));
    const fullRequest = {
      seed: fixture.seed,
      target: doc.target,
      players: doc.teams.find(t => t.id === view.homeId).players,
      awayPlayers: doc.teams.find(t => t.id === view.awayId).players,
      actions: fixture.actions ?? []
    };
    container.append(replay(fullRequest));
  }
}
