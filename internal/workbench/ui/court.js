import { element } from './dom.js';
export function court(lineup, retired = []) {
  const retiredSet = new Set(retired);
  const field = element('div');
  field.className = 'court';
  for (const slot of [4, 3, 2, 5, 6, 1]) {
    const player = lineup[slot - 1];
    const position = element('div');
    if (player && retiredSet.has(player.index)) position.classList.add('retired-spot');
    const strong = element('strong', `${slot} ${player?.name ?? '空位'}`);
    position.append(strong, element('small', `疲劳 ${player?.fatigue ?? 0}/40`));
    if (player && retiredSet.has(player.index)) {
      position.append(element('small', '伤退离场'));
    }
    field.append(position);
  }
  return field;
}
