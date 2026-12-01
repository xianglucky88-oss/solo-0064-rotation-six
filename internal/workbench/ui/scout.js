import { element } from './dom.js';
import { table } from './table.js';

const PATH_NAME = { quick: '快攻', wing: '边路', tip: '吊球' };
const TACTIC_NAME = { read: '阅读', commit: '盯快', spread: '扩边' };

export function pathName(value) {
  return PATH_NAME[value] ?? value ?? '—';
}

// 回合表新增的“客队观察”列：用一句中文概括这一球发出前客队定下的决策。
export function scoutCell(rally) {
  const s = rally.scout;
  if (!s) return '—';
  const parts = [];
  if (s.role === 'block') {
    parts.push(`拦网·${TACTIC_NAME[s.tactic] ?? s.tactic}`);
    if (s.focus) parts.push(`重点${pathName(s.focus)}`);
    if (s.observedFocus && !s.ready) parts.push(`观察到${pathName(s.observedFocus)}但无合格拦网人`);
  } else {
    parts.push(`进攻·${pathName(s.choice)}`);
    if (s.avoid) parts.push(`避开被拦的${pathName(s.avoid)}`);
  }
  if (Array.isArray(s.basedOn) && s.basedOn.length) {
    parts.push(`依据球 ${s.basedOn.join('、')}`);
  }
  return parts.join('｜');
}

function evidenceText(evidence) {
  if (!evidence) return '—';
  const rows = [];
  for (const kind of ['quick', 'wing', 'tip']) {
    const t = evidence[kind];
    if (!t || t.played === 0) continue;
    rows.push(`${pathName(kind)} 实际${t.played}发/得分${t.scored}/被拦${t.stopped}/窗口${t.window ?? 0}`);
  }
  return rows.length ? rows.join('；') : '无实际进攻证据（Ace 指令球不计）';
}

function decisionText(s) {
  if (s.role === 'block') {
    let text = `本球发出即定：${TACTIC_NAME[s.tactic] ?? s.tactic}`;
    if (s.focus) text += `，重点=${pathName(s.focus)}`;
    text += `；合适拦网人=${s.ready ? '有' : '无'}`;
    if (s.blockerName) text += `（${s.blockerName}，能力 ${Number(s.blockerGrade || 0).toFixed(2)}）`;
    return text;
  }
  let text = `客队接发选路=${pathName(s.choice)}`;
  if (s.avoid) text += `；避开屡次被拦的${pathName(s.avoid)}`;
  return text;
}

// 观察打法核对面板：逐球列出客队当时选了什么、依据哪些已打过的球、
// 证据统计与中文说明，便于用回合明细和下载的回放交叉核对。
export function scoutPanel(data) {
  const rows = (data.rallies ?? []).filter(r => r.scout);
  if (!rows.length) return null;
  const panel = element('div');
  panel.className = 'scout-audit';
  const heading = element('h3', '客队观察打法核对');
  panel.append(heading);

  if (Array.isArray(data.awayLineup) && data.awayLineup.length) {
    const lineup = element('p');
    lineup.className = 'scout-lineup';
    lineup.textContent = '客队当前轮转站位：' + data.awayLineup.map(s => `${s.slot}号位 ${s.name}`).join(' / ');
    panel.append(lineup);
  }
  const intro = element('p');
  intro.textContent = '以下决策均在该球发出时、只依据此前已实际发起的进攻作出；发球直接得分回合里记录的进攻指令不计入证据。';
  panel.append(intro);

  const tableEl = table(
    ['球', '环节', '当时决定', '依据的已打球', '实际攻路证据', '说明'],
    rows.map(r => {
      const s = r.scout;
      return [
        r.number,
        s.role === 'block' ? '客队拦防（客队发球）' : '客队接发进攻（主队发球）',
        decisionText(s),
        Array.isArray(s.basedOn) && s.basedOn.length ? s.basedOn.join('、') : '（尚无）',
        evidenceText(s.evidence),
        s.note ?? ''
      ];
    })
  );
  panel.append(tableEl);
  return panel;
}
