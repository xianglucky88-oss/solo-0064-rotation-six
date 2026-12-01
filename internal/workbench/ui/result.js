import { element } from './dom.js';
import { table } from './table.js';
import { actions } from './rally-actions.js';
import { court } from './court.js';
import { replay } from './replay.js';

const TEAM = { home: '主队', away: '客队' };

function stageLabel(r) {
  if (!r.stage) return '正式';
  if (r.stage === 'official') return `正式·第${r.group}组`;
  if (r.stage === 'receive-feed') return `喂${TEAM[r.feedTo] ?? ''}·接发`;
  if (r.stage === 'serve-feed') return `喂${TEAM[r.feedTo] ?? ''}·发球方`;
  return r.stage;
}

function summaryText(data) {
  if (data.winner) return `${data.winner === 'home' ? '主队' : '客队'}取胜`;
  if (data.mode === 'youth3' && data.next) {
    return `青训三球制 · ${data.next.label} · 已换人 ${data.swaps} 次`;
  }
  return `${data.server === 'home' ? '主队' : '客队'}发球 · 已换人 ${data.swaps} 次`;
}

export function present(target, data, input, replace) {
  const headline = element('h2', `主队 ${data.home} : ${data.away} 客队`);
  const summary = element('p', summaryText(data));
  const nodes = [headline, summary, court(data.lineup), actions(data, input, replace)];

  if (data.notes?.length) {
    const notes = element('div');
    notes.className = 'notes';
    for (const note of data.notes) notes.append(element('p', `⚠ ${note}`));
    nodes.push(notes);
  }
  target.replaceChildren(...nodes);

  if (data.rallies.length) {
    target.append(element('h3', '回合记录'));
    const headers = ['球', '类型', '发球/防守', '一传', '进攻', '得分原因', '比分'];
    const rows = data.rallies.map(r => [
      r.number,
      stageLabel(r),
      TEAM[r.server] ?? r.server,
      r.pass.toFixed(2),
      r.attack,
      r.reason + (r.swapRejected ? '（组内换人被拒）' : ''),
      `${r.home}:${r.away}`
    ]);
    target.append(table(headers, rows), replay(input, data.mode));
  }
}
