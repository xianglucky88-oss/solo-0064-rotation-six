import { get, run, create, trial } from './http.js';
import { mount } from './form.js';
import { editor } from './request.js';
import { status } from './status.js';
import { download } from './download.js';
import { present } from './result.js';
import { presentPlan, presentTrial } from './endgame.js';
import { trialActions } from './trial-actions.js';
import endgameControls from './endgame-controls.js';
import { bindAsset } from './asset.js';
const byId = id => document.getElementById(id);
const form = byId('controls');
const save = byId('save');
const target = byId('result');
const challenge = byId('challenge');
const message = status(byId('status'));
const report = error => message(error.message, true);
const setFields = mount(form, (key, value) => {
  try {
    edit.write({
      ...edit.read(),
      [key]: value
    });
  } catch (error) {
    report(error);
  }
});
const edit = editor(byId('request'), byId('json-file'), setFields, report);
const set = value => {
  edit.write(value);
  setFields(value);
};
let output,
  plan,
  revision = 0,
  rules = {
    limits: { balls: 2 }
  };
const reportFor = (error, id) => {
  if (id === revision) report(error);
};
const controls = endgameControls(rules);
challenge.append(controls);
save.disabled = true;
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
async function makeEndgame() {
  const id = ++revision;
  try {
    const input = edit.read();
    const body = { ...input, limits: { ...rules.limits } };
    if (rules.through === undefined) delete body.through;
    else body.through = rules.through;
    const data = await create(body);
    if (id !== revision) return;
    plan = data;
    presentPlan(target, data, input);
    save.disabled = !data.exportable;
    message(data.exportable ? '残局可导出' : `不能导出：${data.reason}`, !data.exportable);
  } catch (error) {
    reportFor(error, id);
  }
}
async function showTrial(input) {
  const id = ++revision;
  try {
    const data = await trial(input);
    if (id !== revision) return;
    presentTrial(target, data);
    if (!data.winner && data.view.status === 'playing') {
      target.append(
        trialActions(data, input.actions ?? [], action => {
          const next = {
            ...input,
            actions: [...(input.actions ?? []), action]
          };
          return showTrial(next);
        })
      );
    }
    message('试打完成');
  } catch (error) {
    reportFor(error, id);
  }
}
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
byId('make').addEventListener('click', () => {
  try {
    makeEndgame();
  } catch (error) {
    report(error);
  }
});
byId('load-endgame').addEventListener('click', () => {
  try {
    showTrial(edit.read());
  } catch (error) {
    report(error);
  }
});
save.addEventListener('click', () => {
  if (plan?.share) download('rotation-six-endgame.json', JSON.stringify(plan.share, null, 2));
  else if (output) download('rotation-six-result.json', JSON.stringify(output, null, 2));
});
bindAsset(byId('asset'), edit.read, set, process, report);
reset();
