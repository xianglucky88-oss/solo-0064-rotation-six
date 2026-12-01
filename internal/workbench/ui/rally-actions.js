import { element, labeled } from './dom.js';
function select(items) {
  const control = element('select');
  for (const [key, label] of items) {
    const choice = element('option', label);
    choice.value = key;
    control.append(choice);
  }
  return control;
}
export function actions(data, input, replace) {
  const panel = element('div');
  panel.className = 'inline';
  if (data.state !== 'playing') return panel;
  const receive = select([['balanced', '均衡'], ['deep', '深区'], ['short', '短区']]);
  const attack = select([['wing', '边攻'], ['quick', '快攻'], ['tip', '吊球']]);
  const block = select([['read', '阅读'], ['commit', '盯快'], ['spread', '扩边']]);
  const slot = select([['', '不换人'], ...data.lineup.map(s => [s.slot, `${s.slot} ${s.name}`])]);
  const bench = select(data.bench.map(s => [s.index, s.name]));
  slot.disabled = bench.disabled = data.swaps >= 3 || !data.bench.length;
  const play = element('button', '打一球');
  play.addEventListener('click', () => {
    play.disabled = true;
    const action = {
      receive: receive.value,
      attack: attack.value,
      block: block.value
    };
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
  panel.append(labeled('接发', receive), labeled('进攻', attack), labeled('拦网', block), labeled('换下', slot), labeled('换上', bench), play);
  return panel;
}
