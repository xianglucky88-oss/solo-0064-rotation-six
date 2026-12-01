import { element } from './dom.js';
import { table } from './table.js';
import { actions, attackLabel, serverLabel } from './rally-actions.js';
import { court } from './court.js';
import { replay } from './replay.js';
import { mountInjury, auditSection } from './injury.js';

export function present(target, data, input, replace, report) {
  const shortage = data.endReason === 'shortage';
  const headline = element('h2', `主队 ${data.home} : ${data.away} 客队`);
  if (shortage) headline.classList.add('shortage-headline');
  const summaryText = data.winner
    ? shortage
      ? `主队因伤退缺员、无法凑齐合法六人，判${data.winner === 'home' ? '主队' : '客队'}获胜 · 已保留 ${data.rallies.length} 个已打回合与当时比分`
      : `${data.winner === 'home' ? '主队' : '客队'}取胜`
    : `${data.server === 'home' ? '主队' : '客队'}发球 · 已换人 ${data.swaps} 次 · 剩余名额 ${data.remainingSwaps ?? ''}`;
  const summary = element('p', summaryText);
  if (shortage) summary.className = 'error-text';

  const retiredIndices = (data.retired ?? []).map(r => r.player);
  target.replaceChildren(headline, summary, court(data.lineup, retiredIndices));

  const actionPanel = actions(data, input, replace);
  target.append(actionPanel);

  mountInjury(target, {
    data,
    input,
    replace,
    report,
    tactics: () => (actionPanel.tactics ? actionPanel.tactics() : { receive: 'balanced', attack: 'wing', block: 'read' })
  });

  target.append(auditSection(data, input));

  if (data.rallies.length) {
    target.append(element('h3', '回合记录'));
    const nameOf = index => input?.players?.[index]?.name ?? `#${index}`;
    const rows = data.rallies.map(r => [
      r.number,
      serverLabel(r.server),
      r.pass.toFixed(2),
      attackLabel(r.attack),
      r.reason,
      `${r.home}:${r.away}`,
      Array.isArray(r.lineup) ? r.lineup.map(nameOf).join(' / ') : '—'
    ]);
    target.append(table(['球', '发球', '一传', '进攻', '得分原因', '比分', '场上六人'], rows));
    target.append(replay(input));
  }
}
