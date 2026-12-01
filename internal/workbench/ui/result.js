import { element } from './dom.js';
import { table } from './table.js';
import { actions } from './rally-actions.js';
import { court } from './court.js';
import { replay } from './replay.js';
import { intermission } from './intermission.js';

const sideName = value => (value === 'home' ? '主队' : '客队');

function setHistory(data) {
  if (!data.sets.length) return null;
  return table(
    ['局次', '目标分', '主队', '客队', '胜方'],
    data.sets.map(set => [set.number, set.target, set.home, set.away, sideName(set.winner)])
  );
}

function headline(data) {
  const title = element('h2', `局分 主队 ${data.homeWins} : ${data.awayWins} 客队`);
  if (data.state === 'finished') {
    const champion = data.homeWins === 2 ? '主队' : '客队';
    return [title, element('p', `${champion}赢下两局，整场结束`)];
  }
  if (data.state === 'intermission') {
    return [title, element('p', `第 ${data.sets.length} 局结束，进入局间理疗`)];
  }
  return [
    title,
    element('p', `第 ${data.sets.length + 1} 局进行中 · 当前 ${data.home} : ${data.away} · ${sideName(data.server)}发球 · 已换人 ${data.swaps} 次`)
  ];
}

export function present(target, data, input, replace) {
  target.replaceChildren();
  target.append(...headline(data));
  const history = setHistory(data);
  if (history) {
    target.append(element('h3', '各局比分'), history);
  }
  if (data.state === 'intermission') {
    target.append(intermission(data, input, replace));
    return;
  }
  target.append(element('h3', '场上阵容'), court(data.lineup));
  if (data.state !== 'finished') {
    target.append(actions(data, input, replace));
  }
  if (data.rallies.length) {
    target.append(
      element('h3', '回合记录'),
      table(
        ['球', '局', '发球', '一传', '进攻', '得分原因', '比分'],
        data.rallies.map(r => [r.number, r.set, r.server, r.pass.toFixed(2), r.attack, r.reason, `${r.home}:${r.away}`])
      ),
      replay(input)
    );
  }
}
