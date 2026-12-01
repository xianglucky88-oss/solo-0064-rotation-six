import { element, labeled } from './dom.js';

export const ATTACK_LABELS = { wing: '边攻', quick: '快攻', tip: '吊球' };
export const SERVER_LABELS = { home: '主队', away: '客队' };
export const attackLabel = kind => ATTACK_LABELS[kind] ?? kind;
export const serverLabel = side => SERVER_LABELS[side] ?? side;

function select(items) {
  const control = element('select');
  for (const [key, label] of items) {
    const choice = element('option', label);
    choice.value = key;
    control.append(choice);
  }
  return control;
}

export function tacticControls() {
  const receive = select([['balanced', '均衡'], ['deep', '深区'], ['short', '短区']]);
  const attack = select([['wing', '边攻'], ['quick', '快攻'], ['tip', '吊球']]);
  const block = select([['read', '阅读'], ['commit', '盯快'], ['spread', '扩边']]);
  return {
    receive,
    attack,
    block,
    value: () => ({ receive: receive.value, attack: attack.value, block: block.value })
  };
}

export function actions(data, input, replace) {
  const panel = element('div');
  panel.className = 'inline';
  const tactics = tacticControls();
  panel.append(
    labeled('接发', tactics.receive),
    labeled('进攻', tactics.attack),
    labeled('拦网', tactics.block)
  );
  // 伤退整组确认时复用同一套下一球战术选择。
  panel.tactics = tactics.value;
  if (data.winner) return panel;
  const slot = select([['', '不换人'], ...data.lineup.map(s => [s.slot, `${s.slot} ${s.name}`])]);
  const bench = select(data.bench.map(s => [s.index, s.name]));
  slot.disabled = bench.disabled = data.swaps >= data.maxSwaps || !data.bench.length;
  const play = element('button', '打一球');
  play.type = 'button';
  play.addEventListener('click', () => {
    play.disabled = true;
    const action = { ...tactics.value() };
    if (slot.value) action.swap = {
      slot: Number(slot.value),
      player: Number(bench.value)
    };
    replace({
      ...input,
      actions: [...(input.actions ?? []), action]
    }).finally(() => {
      play.disabled = false;
    });
  });
  panel.append(labeled('换下', slot), labeled('换上', bench), play);
  return panel;
}
