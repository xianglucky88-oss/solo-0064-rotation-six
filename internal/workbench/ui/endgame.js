import { element } from './dom.js';
import { table } from './table.js';
import { download } from './download.js';

const attackName = attack => ({ quick: '快攻', wing: '边攻', tip: '吊球' }[attack] ?? attack);
const receiveName = receive => ({ balanced: '均衡', deep: '深区', short: '短区' }[receive] ?? receive);
const blockName = block => ({ read: '阅读', commit: '盯快', spread: '扩边' }[block] ?? block);

function ledger(node, view) {
  const line = element('p');
  line.className = 'ledger';
  const left = ({ quickLeft, wingLeft }) => `${quickLeft === undefined ? '不限' : quickLeft} 快攻 / ${wingLeft === undefined ? '不限' : wingLeft} 边攻`;
  line.textContent = `续打 ${view.ballsUsed}/${view.balls} 球 · 剩余 ${left(view)} · 随机进度 ${view.nextDraw}`;
  node.append(line);
}

function rejected(node, rejection) {
  if (!rejection) return;
  const box = element('div');
  box.className = 'rejection';
  box.append(
    element('strong', `第 ${rejection.ball} 球被拒绝`),
    element('p', `${attackName(rejection.action.attack)}·${receiveName(rejection.action.receive)}：${rejection.reason}`),
    element('p', '比分、轮转、体力和下一次抽样都保持在试打前。')
  );
  node.append(box);
}

// presentPlan renders a creation result. A plan with exportable=false carries
// no share file at all; the button is not offered.
export function presentPlan(target, plan, input) {
  const headline = element('h2', `残局 ${plan.endgame.home} : ${plan.endgame.away} · 目标 ${input.target}`);
  const summary = element(
    'p',
    `${plan.endgame.server === 'home' ? '主队' : '客队'}发球 · 已打 ${plan.endgame.played} 球 · 续打最多 ${plan.endgame.limits.balls} 球 · 连同原有共 ${plan.totalBalls} 球`
  );
  target.replaceChildren(headline, summary);
  if (!plan.exportable) {
    target.append(element('p', `不能导出：${plan.reason}`));
    return;
  }
  const route = plan.route.map(step => [
    step.ball,
    receiveName(step.action.receive),
    attackName(step.action.attack),
    blockName(step.action.block),
    step.result.winner === 'home' ? '主队' : '客队',
    step.result.reason,
    step.quickLeft === undefined ? '不限' : step.quickLeft,
    step.wingLeft === undefined ? '不限' : step.wingLeft
  ]);
  target.append(
    element('h3', '获胜路线'),
    table(['球', '接发', '进攻', '拦网', '本球', '得分原因', '剩快攻', '剩边攻'], route),
    element('p', '导入后按这条路线逐球打即可在限制内获胜。')
  );
  const save = element('button', '下载限招残局');
  save.addEventListener('click', () => download('rotation-six-endgame.json', JSON.stringify(plan.share, null, 2)));
  target.append(save);
}

// presentTrial renders a live trial or an imported share. The ledger is
// authoritative: refusals are shown with the unchanged state message, and the
// remaining choices show what each decision would cost.
export function presentTrial(target, out) {
  const headline = element('h2', `主队 ${out.home} : ${out.away} 客队`);
  const summary = element(
    'p',
    out.winner
      ? `${out.winner === 'home' ? '主队取胜，挑战完成' : '客队先到，挑战失败'}`
      : `${out.server === 'home' ? '主队发球' : '客队发球'} · ${out.view.situation}`
  );
  target.replaceChildren(headline, summary);
  ledger(target, out.view);
  rejected(target, out.view.rejected);
  if (out.view.choices?.length) {
    target.append(element('h3', '可选下一球'));
    const rows = out.view.choices.map(choice => [
      `接发 ${receiveName(choice.action.receive)}`,
      `进攻 ${attackName(choice.action.attack)}`,
      `拦网 ${blockName(choice.action.block)}`,
      choice.quickLeft === undefined ? '不限' : choice.quickLeft,
      choice.wingLeft === undefined ? '不限' : choice.wingLeft,
      choice.reason ?? ''
    ]);
    target.append(table(['接发', '进攻', '拦网', '剩快攻', '剩边攻', '提示'], rows));
  }
  if (out.rallies?.length) {
    target.append(
      element('h3', '回合记录'),
      table(
        ['球', '发球', '一传', '进攻', '得分原因', '比分'],
        out.rallies.map(r => [r.number, r.server, r.pass.toFixed(2), attackName(r.attack), r.reason, `${r.home}:${r.away}`])
      )
    );
  }
}
