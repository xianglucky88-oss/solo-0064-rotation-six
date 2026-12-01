import { get, run } from './http.js';
import { mount } from './form.js';
import { editor } from './request.js';
import { status } from './status.js';
import { download } from './download.js';
import { present } from './result.js';
import { bindAsset } from './asset.js';
const byId = id => document.getElementById(id);
const form = byId('controls');
const save = byId('save');
const target = byId('result');
const message = status(byId('status'));
const report = error => message(error.message, true);
let output,
  revision = 0;
const reportFor = (error, id) => {
  if (id === revision) report(error);
};
async function process(input) {
  const id = ++revision;
  save.disabled = true;
  message('处理中…');
  try {
    const data = await run(input);
    if (id !== revision) return;
    present(target, data, input, replacement => {
      set(replacement);
      return process(replacement);
    });
    output = data;
    save.disabled = false;
    message('处理完成');
  } catch (error) {
    reportFor(error, id);
  }
}
const setFields = mount(form, (key, value) => {
  try {
    const next = {
      ...edit.read(),
      [key]: value
    };
    edit.write(next);
    // Switching the format changes the whole ball schedule, so recompute at
    // once instead of waiting for the explicit 重算 button.
    if (key === 'mode') process(next);
  } catch (error) {
    report(error);
  }
});
const edit = editor(byId('request'), byId('json-file'), input => {
  try {
    // Loading a downloaded archive is a reopen: sync the controls and run it.
    set(input);
    process(input);
  } catch (error) {
    report(error);
  }
}, report);
const set = value => {
  edit.write(value);
  setFields(value);
};
async function reset() {
  const id = ++revision;
  try {
    const input = await get('/api/demo');
    if (id === revision) {
      set(input);
      await process(input);
    }
  } catch (error) {
    reportFor(error, id);
  }
}
form.addEventListener('submit', event => {
  event.preventDefault();
  try {
    process(edit.read());
  } catch (error) {
    report(error);
  }
});
byId('demo').addEventListener('click', reset);
save.addEventListener('click', () => download('rotation-six-result.json', JSON.stringify(output, null, 2)));
bindAsset(byId('asset'), edit.read, set, process, report);
reset();
