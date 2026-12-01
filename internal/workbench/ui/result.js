import { element } from './dom.js';
import { table } from './table.js';
import { actions } from './rally-actions.js';
import { court } from './court.js';
import { replay } from './replay.js';
import { practicePanel, practiceResult } from './practice.js';

export function present(target, data, input, replace) {
  const headline = element('h2', `主队 ${data.home} : ${data.away} 客队`);
  const summary = element('p', data.winner ? `${data.winner === 'home' ? '主队' : '客队'}取胜` : `${data.server === 'home' ? '主队' : '客队'}发球 · 已换人 ${data.swaps} 次`);
  target.replaceChildren(headline, summary, court(data.lineup), actions(data, input, replace));
  const practice = practiceResult(data, input, replace);
  if (practice) target.append(practice);
  // A pending adoption must be played or withdrawn before a new drill, so the
  // start panel is hidden while it waits for the next away serve.
  const pendingAdoption = data.practice && data.practice.status === 'planned' && data.practice.pending;
  if (!data.winner && !pendingAdoption) target.append(practicePanel(data, input, replace));
  if (data.rallies.length) {
    const headers = ['球', '发球', '一传'];
    const showReceiver = data.rallies.some(r => r.receiver);
    if (showReceiver) headers.push('接发人');
    headers.push('进攻', '得分原因', '比分');
    target.append(
      element('h3', '回合记录'),
      table(headers, data.rallies.map(r => {
        const row = [r.number, r.server, r.pass.toFixed(2)];
        if (showReceiver) row.push(r.receiver || '—');
        row.push(r.attack, r.reason, `${r.home}:${r.away}`);
        return row;
      })),
      replay(input)
    );
  }
}
