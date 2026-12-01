import { element } from './dom.js';
import { download } from './download.js';
export function replay(input, mode) {
  const youth = mode === 'youth3';
  const save = element('button', youth ? '下载存档（JSON，可重新载入）' : '下载可重放指令');
  save.type = 'button';
  save.addEventListener('click', () => download(
    youth ? 'rotation-six-youth-save.json' : 'rotation-six-replay.json',
    JSON.stringify(input, null, 2)
  ));
  return save;
}
