import { element, labeled } from './dom.js';
import { screenPanel } from './screen.js';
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
  if (data.winner) {
    panel.className = 'inline';
    return panel;
  }
  const receive = select([['balanced', '均衡'], ['deep', '深区'], ['short', '短区']]);
  const attack = select([['wing', '边攻'], ['quick', '快攻'], ['tip', '吊球']]);
  const block = select([['read', '阅读'], ['commit', '盯快'], ['spread', '扩边']]);
  const slot = select([['', '不换人'], ...data.lineup.map(s => [s.slot, `${s.slot} ${s.name}`])]);
  const bench = select(data.bench.map(s => [s.index, s.name]));
  slot.disabled = bench.disabled = data.swaps >= 3 || !data.bench.length;
  const screening = screenPanel(data, input);
  const play = element('button', '打一球');
  const row = element('div');
  row.className = 'inline';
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
    const setup = screening.collect();
    if (setup) action.screen = setup;
    replace({
      ...input,
      actions: [...(input.actions ?? []), action]
    }).finally(() => {
      play.disabled = false;
    });
  });
  row.append(labeled('接发', receive), labeled('进攻', attack), labeled('拦网', block), labeled('换下', slot), labeled('换上', bench), play);
  panel.append(row, screening.el);
  return panel;
}
