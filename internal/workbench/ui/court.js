import { element } from './dom.js';
export function court(lineup) {
  const field = element('div');
  field.className = 'court';
  for (const slot of [4, 3, 2, 5, 6, 1]) {
    const player = lineup[slot - 1];
    const position = element('div');
    position.append(element('strong', `${slot} ${player.name}`), element('small', `疲劳 ${player.fatigue}/40`));
    field.append(position);
  }
  return field;
}
