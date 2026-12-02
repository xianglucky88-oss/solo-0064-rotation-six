function input(label, value, onChange, opts = {}) {
  const wrap = document.createElement('label');
  wrap.append(label);
  const box = document.createElement('input');
  box.type = 'number';
  box.step = opts.step ?? '0.05';
  box.value = Number.isFinite(value) ? value : '';
  if (opts.min !== undefined) box.min = opts.min;
  box.addEventListener('change', () => {
    if (box.checkValidity()) onChange(box.valueAsNumber);
  });
  wrap.append(box);
  return wrap;
}

function checkbox(labelText, checked, onChange) {
  const wrap = document.createElement('label');
  const box = document.createElement('input');
  box.type = 'checkbox';
  box.checked = checked;
  box.addEventListener('change', () => onChange(box.checked));
  wrap.append(box, document.createTextNode(labelText));
  return wrap;
}

export function renderSettings(host, session, onChange) {
  const s = session.scenario;
  host.replaceChildren();

  const geometry = document.createElement('div');
  geometry.className = 'field-grid';
  geometry.append(
    input('左墙 x', s.leftWall, v => onChange(['scenario', 'leftWall'], v)),
    input('右墙 x', s.rightWall, v => onChange(['scenario', 'rightWall'], v)),
    input('网口下界', s.netMouth[0], v => onChange(['scenario', 'netMouth', 0], v)),
    input('网口上界', s.netMouth[1], v => onChange(['scenario', 'netMouth', 1], v)),
    input('出手点 x', s.release.x, v => onChange(['scenario', 'release', 'x'], v)),
    input('出手点 y', s.release.y, v => onChange(['scenario', 'release', 'y'], v), { max: -0.01 })
  );
  host.append(geometry);

  const walls = document.createElement('div');
  walls.className = 'inline';
  walls.append(
    checkbox('启用左墙', !!s.wallEnabled.left, v => onChange(['scenario', 'wallEnabled', 'left'], v)),
    checkbox('启用右墙', !!s.wallEnabled.right, v => onChange(['scenario', 'wallEnabled', 'right'], v))
  );
  host.append(walls);

  const segments = document.createElement('div');
  segments.className = 'field-grid';
  segments.append(
    input('左墙有效段 距网≥', s.leftSegment[0], v => onChange(['scenario', 'leftSegment', 0], v), { min: 0 }),
    input('左墙有效段 距网≤', s.leftSegment[1], v => onChange(['scenario', 'leftSegment', 1], v), { min: 0 }),
    input('右墙有效段 距网≥', s.rightSegment[0], v => onChange(['scenario', 'rightSegment', 0], v), { min: 0 }),
    input('右墙有效段 距网≤', s.rightSegment[1], v => onChange(['scenario', 'rightSegment', 1], v), { min: 0 })
  );
  host.append(segments);

  const h = document.createElement('h3');
  h.textContent = '拦网人网口覆盖（边缘算覆盖）';
  host.append(h);
  s.blockers.forEach((b, i) => host.append(blockerRow(b, i, onChange)));
  const add = document.createElement('button');
  add.type = 'button';
  add.textContent = '增加拦网人';
  add.addEventListener('click', () => onChange(['addBlocker'], null));
  host.append(add);
}

function blockerRow(b, i, onChange) {
  const row = document.createElement('div');
  row.className = 'blocker-row';
  const name = document.createElement('input');
  name.placeholder = '名称';
  name.value = b.name;
  name.addEventListener('change', () => onChange(['scenario', 'blockers', i, 'name'], name.value));
  const low = document.createElement('input');
  low.type = 'number'; low.step = '0.05'; low.value = b.low;
  low.addEventListener('change', () => onChange(['scenario', 'blockers', i, 'low'], low.valueAsNumber));
  const high = document.createElement('input');
  high.type = 'number'; high.step = '0.05'; high.value = b.high;
  high.addEventListener('change', () => onChange(['scenario', 'blockers', i, 'high'], high.valueAsNumber));
  const del = document.createElement('button');
  del.type = 'button'; del.textContent = '删'; del.className = 'danger';
  del.addEventListener('click', () => onChange(['removeBlocker'], i));
  row.append(name, low, high, del);
  return row;
}
