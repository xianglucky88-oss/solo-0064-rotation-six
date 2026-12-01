import { element, labeled } from './dom.js';

function select(items, suggested) {
  const control = element('select');
  for (const [key, label] of items) {
    const choice = element('option', label);
    choice.value = key;
    control.append(choice);
  }
  if (suggested !== undefined && control.querySelector(`option[value="${suggested}"]`)) {
    control.value = suggested;
  }
  return control;
}

// trialActions lets a teammate play the next ball. The route travels with the
// request and the suggested next decision is preselected, but every choice
// stays editable: the referee judges each ball on its own merits.
export function trialActions(out, progress, play) {
  const panel = element('div');
  panel.className = 'inline';
  const suggested = out.route?.[progress.length];
  const receive = select([['balanced', '均衡'], ['deep', '深区'], ['short', '短区']], suggested?.receive);
  const attack = select([['wing', '边攻'], ['quick', '快攻'], ['tip', '吊球']], suggested?.attack);
  const block = select([['read', '阅读'], ['commit', '盯快'], ['spread', '扩边']], suggested?.block);
  const playBall = element('button', '打一球');
  playBall.addEventListener('click', () => {
    playBall.disabled = true;
    Promise.resolve(
      play({
        receive: receive.value,
        attack: attack.value,
        block: block.value
      })
    ).finally(() => {
      playBall.disabled = false;
    });
  });
  panel.append(labeled('接发', receive), labeled('进攻', attack), labeled('拦网', block), playBall);
  if (suggested) {
    const hint = element('small', '已按获胜路线预选下一球，可改选其他方案。');
    panel.append(hint);
  }
  return panel;
}
