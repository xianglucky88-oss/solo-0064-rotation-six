import { element, labeled } from './dom.js';

const option = (value, label) => [value, label];

// endgameControls edits the challenge rules on the request. The cut comes
// from the current action list: the default is the last unfinished rally, and
// an explicit `through` can pin a different boundary.
export default function endgameControls(state) {
  const panel = element('div');
  panel.className = 'endgame';
  const balls = element('input');
  Object.assign(balls, { type: 'number', min: 1, max: 5, step: 1, required: true });
  balls.value = state.limits?.balls ?? 2;
  balls.addEventListener('change', () => {
    if (balls.checkValidity()) state.limits = { ...state.limits, balls: balls.valueAsNumber };
  });
  const through = element('input');
  Object.assign(through, { type: 'number', min: 0, step: 1 });
  through.value = state.through ?? '';
  through.placeholder = '留空＝最后一个未分胜负回合';
  through.addEventListener('change', () => {
    if (through.value === '' || through.checkValidity()) {
      state.through = through.value === '' ? undefined : through.valueAsNumber;
    }
  });
  panel.append(
    element('h3', '限招残局'),
    labeled('续打球数（1–5，连同原有球最多 60）', balls),
    labeled('截到第几球（留空自动）', through),
    attackLimit('快攻次数', 'quick', state),
    attackLimit('边攻次数', 'wing', state)
  );
  return panel;
}

function attackLimit(label, key, state) {
  const control = element('select');
  for (const [value, name] of [option('', '不限'), option('0', '0 次'), option('1', '1 次'), option('2', '2 次'), option('3', '3 次')]) {
    const choice = element('option', name);
    choice.value = value;
    control.append(choice);
  }
  control.value = state.limits?.[key] === undefined ? '' : String(state.limits[key]);
  control.addEventListener('change', () => {
    const next = { ...state.limits };
    if (control.value === '') delete next[key];
    else next[key] = Number(control.value);
    state.limits = next;
  });
  return labeled(label, control);
}
