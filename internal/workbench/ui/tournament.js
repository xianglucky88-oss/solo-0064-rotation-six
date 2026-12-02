import { get, post } from './http.js';
import { status } from './status.js';
import { download } from './download.js';
import { element } from './dom.js';
import {
  renderStandings,
  renderContention,
  renderFixtureTabs,
  renderWorkbench
} from './tournament-view.js';

const byId = id => document.getElementById(id);
const message = status(byId('status'));
const report = error => message(error.message || String(error), true);
const STORAGE_KEY = 'rotation-six-tournament-doc-v1';

let doc = null;
let analysis = null;
let activeId = null;
let revision = 0;

function validShape(input) {
  return input && typeof input === 'object' &&
    Array.isArray(input.teams) && input.teams.length === 3 &&
    Array.isArray(input.fixtures) && input.fixtures.length === 3 &&
    Number.isInteger(input.target);
}

function loadLocal() {
  try {
    const raw = localStorage.getItem(STORAGE_KEY);
    if (!raw) return null;
    const parsed = JSON.parse(raw);
    return validShape(parsed) ? parsed : null;
  } catch {
    return null;
  }
}

function saveLocal() {
  try {
    localStorage.setItem(STORAGE_KEY, JSON.stringify(doc));
  } catch {
    // 存储不可用时赛事仍在页面内存中工作。
  }
}

async function refresh() {
  if (!doc) return;
  const id = ++revision;
  message('正在重算三场对阵并分析争位…');
  try {
    const data = await post('/api/tournament/analyze', doc);
    if (id !== revision) return;
    analysis = data;
    if (!activeId || !data.fixtures.some(f => f.id === activeId)) {
      activeId = (data.fixtures.find(f => !f.finished) || data.fixtures[0]).id;
    }
    renderAll();
    saveLocal();
    if (data.allComplete) {
      message('三场对阵全部完赛，正式排名与争位结论已收敛');
    } else {
      message(`已重算并枚举 ${data.scenarioCount} 种合法终场组合`);
    }
  } catch (error) {
    if (id === revision) report(error);
  }
}

function renderAll() {
  renderStandings(byId('standings'), analysis);
  renderContention(byId('contention'), doc, analysis);
  renderFixtureTabs(byId('fixture-tabs'), doc, analysis, activeId, selectFixture);
  renderWorkbench(byId('match-workbench'), doc, analysis, activeId, replaceAction);
}

function selectFixture(id) {
  activeId = id;
  renderFixtureTabs(byId('fixture-tabs'), doc, analysis, activeId, selectFixture);
  renderWorkbench(byId('match-workbench'), doc, analysis, activeId, replaceAction);
}

// 工作台“打一球”/清空：只更新当前这场的指令序列，随后整体重算。
async function replaceAction(next) {
  const fixture = doc.fixtures.find(f => f.id === activeId);
  if (!fixture) return;
  fixture.seed = next.seed ?? fixture.seed;
  fixture.actions = Array.isArray(next.actions) ? next.actions : [];
  await refresh();
}

function renderTeamEditors() {
  const wrap = byId('team-editors');
  wrap.replaceChildren();
  doc.teams.forEach((team, index) => {
    const card = element('article');
    card.className = 'team-card';
    const title = element('h3', `队伍 ${index + 1}`);
    const nameInput = document.createElement('input');
    nameInput.type = 'text';
    nameInput.value = team.name;
    nameInput.maxLength = 12;
    nameInput.setAttribute('aria-label', `队伍 ${index + 1} 名称`);
    nameInput.addEventListener('change', () => {
      const name = nameInput.value.trim();
      if (!name) {
        report(new Error('队伍名称不能为空'));
        nameInput.value = team.name;
        return;
      }
      team.name = name;
      refresh();
    });
    const nameLabel = element('label');
    nameLabel.className = 'team-name-field';
    nameLabel.append(document.createTextNode('队名'), nameInput);

    const rosterArea = document.createElement('textarea');
    rosterArea.rows = 10;
    rosterArea.spellcheck = false;
    rosterArea.value = JSON.stringify(team.players, null, 2);
    rosterArea.setAttribute('aria-label', `${team.name} 名单 JSON`);

    const apply = element('button', '应用名单');
    apply.type = 'button';
    apply.className = 'secondary-button';
    apply.addEventListener('click', () => {
      try {
        const players = JSON.parse(rosterArea.value);
        if (!Array.isArray(players) || players.length < 6 || players.length > 10) {
          throw new Error('名单需为 6–10 名球员的 JSON 数组');
        }
        const names = new Set();
        for (const p of players) {
          if (!p || typeof p.name !== 'string' || !p.name.trim()) {
            throw new Error('每名球员需要姓名');
          }
          for (const key of ['serve', 'receive', 'set', 'hit', 'block']) {
            if (!Number.isInteger(p[key]) || p[key] < 1 || p[key] > 99) {
              throw new Error(`球员「${p.name}」的 ${key} 能力需为 1–99 的整数`);
            }
          }
          if (names.has(p.name)) throw new Error(`球员姓名重复：${p.name}`);
          names.add(p.name);
        }
        team.players = players;
        refresh();
        message(`已应用「${team.name}」名单（${players.length} 人）`);
      } catch (error) {
        report(error);
      }
    });

    card.append(title, nameLabel, rosterArea, apply);
    wrap.append(card);
  });
}

function syncTargetInput() {
  byId('target').value = doc.target;
}

async function loadDemo(variant) {
  const id = ++revision;
  message('载入示例赛事…');
  try {
    const loaded = await get(`/api/tournament/demo?variant=${encodeURIComponent(variant)}`);
    if (id !== revision) return;
    doc = loaded;
    activeId = doc.fixtures.find(f => f.id === 'f-jia-bing')?.id || doc.fixtures[0].id;
    syncTargetInput();
    renderTeamEditors();
    await refresh();
  } catch (error) {
    report(error);
  }
}

function bindToolbar() {
  byId('demo-42').addEventListener('click', () => loadDemo('lead-4-2'));
  byId('demo-99').addEventListener('click', () => loadDemo('nine-nine'));
  byId('download-doc').addEventListener('click', () => {
    download('rotation-six-tournament.json', JSON.stringify(doc, null, 2));
  });
  byId('doc-file').addEventListener('change', async event => {
    const file = event.target.files[0];
    event.target.value = '';
    if (!file) return;
    try {
      const parsed = JSON.parse(await file.text());
      if (!validShape(parsed)) throw new Error('文件不是有效的三支队伍循环赛 JSON');
      doc = parsed;
      activeId = doc.fixtures[0].id;
      syncTargetInput();
      renderTeamEditors();
      await refresh();
    } catch (error) {
      report(error);
    }
  });
  byId('target').addEventListener('change', event => {
    const value = Number(event.target.value);
    if (!Number.isInteger(value) || value < 5 || value > 25) {
      report(new Error('目标分需为 5–25 的整数'));
      event.target.value = doc.target;
      return;
    }
    doc.target = value;
    refresh();
  });
}

async function init() {
  bindToolbar();
  const saved = loadLocal();
  if (saved) {
    doc = saved;
    syncTargetInput();
    renderTeamEditors();
    await refresh();
  } else {
    await loadDemo('lead-4-2');
  }
}

init();
