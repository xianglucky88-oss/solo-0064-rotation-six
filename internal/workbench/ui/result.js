import { element } from './dom.js';
import { table } from './table.js';
import { actions } from './rally-actions.js';
import { court } from './court.js';
import { replay } from './replay.js';
import { scoutCell, scoutPanel } from './scout.js';
export function present(target, data, input, replace) {
  const headline = element('h2', `主队 ${data.home} : ${data.away} 客队`);
  const summary = element('p', data.winner ? `${data.winner === 'home' ? '主队' : '客队'}取胜` : `${data.server === 'home' ? '主队' : '客队'}发球 · 已换人 ${data.swaps} 次 · 客队打法 ${data.opponent === 'scout' ? '观察适应' : '经典循环'}`);
  target.replaceChildren(headline, summary, court(data.lineup), actions(data, input, replace));
  if (data.rallies.length) {
    target.append(element('h3', '回合记录'));
    target.append(table(['球', '发球', '一传', '进攻', '得分原因', '比分', '客队观察'], data.rallies.map(r => [r.number, r.server, r.pass.toFixed(2), r.attack, r.reason, `${r.home}:${r.away}`, scoutCell(r)])));
    const audit = scoutPanel(data);
    if (audit) target.append(audit);
    target.append(replay(input));
  }
}
