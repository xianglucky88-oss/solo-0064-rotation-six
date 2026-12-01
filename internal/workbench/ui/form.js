import { element, labeled } from './dom.js';
import { fields } from './fields.js';
export function mount(form, update) {
  const controls = fields.map(({
    key,
    label,
    options,
    min,
    max,
    step
  }) => {
    const control = element(options ? 'select' : 'input');
    if (options) {
      for (const [value, name] of options) {
        const option = element('option', name);
        option.value = value;
        control.append(option);
      }
    } else {
      Object.assign(control, {
        type: 'number',
        min,
        max,
        step: step ?? 1,
        required: true
      });
    }
    control.addEventListener('change', () => {
      if (control.checkValidity()) update(key, options ? control.value : control.valueAsNumber);
    });
    form.append(labeled(label, control));
    return [key, control, options];
  });
  return input => {
    for (const [key, control, options] of controls) {
      if (options && (input[key] === undefined || input[key] === null || input[key] === '')) {
        // 旧回放没有打法字段时，表单展示服务端采用的默认 classic。
        control.value = options[0][0];
      } else {
        control.value = input[key] ?? '';
      }
    }
  };
}
