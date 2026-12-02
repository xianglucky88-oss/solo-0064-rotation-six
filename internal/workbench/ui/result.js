import { element } from './dom.js';
import { table } from './table.js';
import { actions } from './rally-actions.js';
import { court } from './court.js';
import { replay } from './replay.js';

// 把一球的掩护判定整理成可核对的一行：锁定眼位、两刻各由谁遮挡、实际起跑时刻。
function screenNote(s) {
  if (!s) return '—';
  const hit = (s.hitBlock ?? []).join('、') || '无';
  const net = (s.netBlock ?? []).join('、') || '无';
  return `眼位 ${s.eye.toFixed(2)}｜击球遮挡 ${hit}｜过网遮挡 ${net}｜起跑 ${s.start.toFixed(3)}s`;
}

export function present(target, data, input, replace) {
  const headline = element('h2', `主队 ${data.home} : ${data.away} 客队`);
  const summary = element('p', data.winner ? `${data.winner === 'home' ? '主队' : '客队'}取胜` : `${data.server === 'home' ? '主队' : '客队'}发球 · 已换人 ${data.swaps} 次`);
  target.replaceChildren(headline, summary, court(data.lineup), actions(data, input, replace));
  if (data.rallies.length) {
    const rows = data.rallies.map(r => {
      const judged = r.screen && (r.screen.foul || r.screen.late);
      return [
        r.number,
        r.server,
        judged ? '—' : r.pass.toFixed(2),
        r.attack || '—',
        r.reason,
        screenNote(r.screen),
        `${r.home}:${r.away}`
      ];
    });
    target.append(element('h3', '回合记录'), table(['球', '发球', '一传', '进攻', '得分原因', '掩护判定', '比分'], rows), replay(input));
  }
}
