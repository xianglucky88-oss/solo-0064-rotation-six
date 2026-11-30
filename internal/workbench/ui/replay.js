import { element } from './dom.js';
import { download } from './download.js';
export function replay(input) {
  const save = element('button', '下载可重放指令');
  save.addEventListener('click', () => download('rotation-six-replay.json', JSON.stringify(input, null, 2)));
  return save;
}
