import { element } from './dom.js';
import { table } from './table.js';
import { planRun } from './http.js';
import { serverLabel } from './rally-actions.js';

export const DUTY_LABELS = {
  receive: '接发位',
  set: '组织位',
  serve: '发球位',
  attack: '进攻位',
  block: '拦网位'
};
export const dutyText = duty => DUTY_LABELS[duty] ?? duty ?? '—';

// 工具栏“伤退规划示例”载入后，由下一次挂载的规划面板自动勾选并开算。
let armedInjuries = null;
export function armInjuryDemo(ids) {
  armedInjuries = Array.isArray(ids) ? ids.slice() : null;
}

function badge(text, kind) {
  const node = element('span', text);
  node.className = `badge badge-${kind}`;
  return node;
}

function errorBox(message) {
  const box = element('div', message);
  box.className = 'shortage-box';
  return box;
}

// mountInjury 在结果区挂载“登记伤退 → 任一缺位选候补 → 整组确认”流程。
export function mountInjury(parent, ctx) {
  const { data, input, replace, report, tactics } = ctx;
  if (data.winner) return;

  const section = element('section');
  section.className = 'injury-panel';
  section.append(element('h3', '伤退登记与补位规划（死球）'));
  section.append(element('p',
    '死球时可一次登记一人或多人伤退，退出球员此后不能再上场。每个缺位只显示仍能与当前选择一起凑齐合法六人的候补；可随时撤回重选，整组确认后才实际换人和扣名额。'));

  // 第一步：勾选当前在场、同一球后伤退的队员。
  const checks = new Map();
  const checkWrap = element('div');
  checkWrap.className = 'injure-checks';
  for (const spot of data.lineup) {
    const label = element('label');
    label.className = 'injure-check';
    const cb = document.createElement('input');
    cb.type = 'checkbox';
    cb.value = String(spot.index);
    label.append(cb, document.createTextNode(` ${spot.slot} 位 · ${spot.name}（疲劳 ${spot.fatigue}/40）`));
    checkWrap.append(label);
    checks.set(spot.index, cb);
  }
  const register = element('button', '登记所选伤退并规划');
  register.type = 'button';
  const registerNote = element('span', '');
  registerNote.className = 'plan-status';
  const registerRow = element('div');
  registerRow.className = 'inline';
  registerRow.append(register, registerNote);
  section.append(checkWrap, registerRow);

  const planHost = element('div');
  planHost.className = 'plan-host';
  section.append(planHost);
  parent.append(section);

  let state = null; // { ids:number[], draft:Map<number,number> }
  let requestSeq = 0;

  register.addEventListener('click', () => {
    const ids = [...checks.values()]
      .filter(cb => cb.checked)
      .map(cb => Number(cb.value));
    if (!ids.length) {
      report?.(new Error('请至少勾选一名伤退队员'));
      return;
    }
    startPlanning(ids);
  });

  function startPlanning(ids) {
    state = { ids, draft: new Map() };
    register.disabled = true;
    planHost.replaceChildren(element('p', '正在计算各缺位的可行候补…'));
    refresh();
  }

  async function refresh() {
    if (!state) return;
    const seq = ++requestSeq;
    const draft = Object.fromEntries([...state.draft.entries()].map(([slot, player]) => [String(slot), player]));
    try {
      const plan = await planRun({ ...input, injuries: state.ids, draft });
      if (seq !== requestSeq) return;
      renderPlan(plan);
    } catch (error) {
      if (seq !== requestSeq) return;
      planHost.replaceChildren(errorBox(error.message));
      report?.(error);
    } finally {
      if (seq === requestSeq) register.disabled = false;
    }
  }

  function renderPlan(plan) {
    planHost.replaceChildren();
    const head = element('div');
    head.className = 'plan-head';
    head.append(
      element('strong', `本次缺位 ${plan.vacancies.length} 个 · 本场剩余名额 ${plan.remaining}`),
      badge(plan.feasible ? '可凑齐合法六人' : '无法凑齐六人', plan.feasible ? 'ok' : 'bad')
    );
    planHost.append(head);
    if (plan.message) {
      const msg = element('p', plan.message);
      msg.className = plan.feasible ? 'plan-status' : 'error-text';
      planHost.append(msg);
    }

    if (!plan.feasible) {
      planHost.append(errorBox(
        `${plan.message || '候补职责或名额无法覆盖全部缺位。'} 比赛将以缺员判对方获胜，保留已打各球与当前比分，且不会先换上一人。`));
    }

    for (const vacancy of plan.vacancies) {
      planHost.append(renderVacancyRow(vacancy));
    }

    const actionsRow = element('div');
    actionsRow.className = 'inline plan-actions';
    const withdrawAll = element('button', '全部撤回重选');
    withdrawAll.type = 'button';
    withdrawAll.disabled = state.draft.size === 0;
    withdrawAll.addEventListener('click', () => {
      state.draft.clear();
      refresh();
    });
    actionsRow.append(withdrawAll);

    if (plan.complete) {
      const confirm = element('button', `确认整组换人并打第 ${plan.afterRally + 1} 球`);
      confirm.type = 'button';
      confirm.className = 'primary-button';
      confirm.addEventListener('click', () => confirmGroup(confirm));
      actionsRow.append(confirm, element('span', `已选 ${state.draft.size} 人，将一次扣减 ${state.draft.size} 个名额`));
    } else if (!plan.feasible) {
      const forfeit = element('button', '确认缺员判负（保留比分与回合）');
      forfeit.type = 'button';
      forfeit.className = 'danger-button';
      forfeit.addEventListener('click', () => confirmForfeit(forfeit));
      actionsRow.append(forfeit);
    } else {
      actionsRow.append(element('span', '请从任一缺位选择候补；列表已排除无法与当前选择共同凑齐六人的人选。'));
    }
    planHost.append(actionsRow);
  }

  function renderVacancyRow(vacancy) {
    const row = element('div');
    row.className = 'vacancy-row';
    const title = element('div');
    title.className = 'vacancy-title';
    title.append(
      element('strong', `${vacancy.dutyName}（slot ${vacancy.slot}）`),
      document.createTextNode(` 原队员：${vacancy.name ?? '—'}`)
    );

    const select = document.createElement('select');
    select.className = 'vacancy-select';
    const placeholder = element('option', '— 未选择（撤回）—');
    placeholder.value = '';
    select.append(placeholder);
    for (const candidate of vacancy.options) {
      const roles = candidate.roles?.length ? candidate.roles.map(dutyText).join('、') : '未登记职责';
      const option = element('option', `${candidate.name}｜可顶 ${roles}`);
      option.value = String(candidate.index);
      select.append(option);
    }
    const current = state.draft.get(vacancy.slot);
    if (current != null) {
      select.value = String(current);
      if (select.value === '') {
        const extra = element('option', `已选球员 #${current}`);
        extra.value = String(current);
        select.append(extra);
        select.value = String(current);
      }
    }
    select.addEventListener('change', () => {
      if (select.value === '') state.draft.delete(vacancy.slot);
      else state.draft.set(vacancy.slot, Number(select.value));
      refresh();
    });

    const withdraw = element('button', '撤回');
    withdraw.type = 'button';
    withdraw.disabled = current == null;
    withdraw.addEventListener('click', () => {
      state.draft.delete(vacancy.slot);
      refresh();
    });

    row.append(title, select, withdraw);
    return row;
  }

  async function confirmGroup(button) {
    button.disabled = true;
    const replacements = [...state.draft.entries()]
      .sort((a, b) => a[0] - b[0])
      .map(([slot, player]) => ({ slot: Number(slot), player }));
    const action = { ...tactics?.(), injuries: state.ids, replacements };
    try {
      await replace({ ...input, actions: [...(input.actions ?? []), action] });
    } catch (error) {
      report?.(error);
      button.disabled = false;
    }
  }

  async function confirmForfeit(button) {
    button.disabled = true;
    const action = { injuries: state.ids, forfeit: true };
    try {
      await replace({ ...input, actions: [...(input.actions ?? []), action] });
    } catch (error) {
      report?.(error);
      button.disabled = false;
    }
  }

  // 工具栏示例按钮携带的预选伤退：自动勾选并开算。
  if (armedInjuries?.length) {
    const ids = armedInjuries.slice();
    armedInjuries = null;
    for (const id of ids) {
      const cb = checks.get(id);
      if (cb) cb.checked = true;
    }
    startPlanning(ids);
  }
}

// auditSection 渲染伤退/补位/退场核对记录，让同一回放可审计。
export function auditSection(data, input) {
  const wrap = element('section');
  wrap.className = 'audit-section';
  const episodes = data.episodes ?? [];
  if (!episodes.length) return wrap;
  wrap.append(element('h3', '伤退与补位记录'));

  const nameOf = index => input?.players?.[index]?.name ?? `#${index}`;

  for (const ep of episodes) {
    const card = element('div');
    card.className = `episode-card episode-${ep.status}`;
    const header = element('div');
    header.className = 'episode-header';
    header.append(
      element('strong', `记录 #${ep.id} · 第 ${ep.afterRally} 球后死球`),
      badge(ep.status === 'resolved'
        ? `整组补齐 · 第 ${ep.endedAtRally} 球起按新六人`
        : `缺员判负 · 第 ${ep.endedAtRally} 球后结束`,
      ep.status === 'resolved' ? 'ok' : 'bad')
    );
    const meta = element('p',
      `当时比分 主 ${ep.home} : ${ep.away} 客 · 死球时${serverLabel(ep.server)}发球` +
      (ep.message ? ` · ${ep.message}` : ''));
    card.append(header, meta);

    if (ep.fills?.length) {
      card.append(table(
        ['缺位', '职责', '退场队员', '补上候补'],
        ep.fills.map(f => [
          `slot ${f.slot}`,
          f.dutyName || dutyText(f.duty),
          `${f.injuredName ?? nameOf(f.injuredPlayer)}（#${f.injuredPlayer}）`,
          `${f.name ?? nameOf(f.player)}（#${f.player}）`
        ])
      ));
    } else if (ep.injured?.length) {
      card.append(table(
        ['伤退球员', '离开缺位', '职责'],
        ep.injured.map(i => [`${i.name}（#${i.player}）`, `slot ${i.slot}`, i.dutyName || dutyText(i.duty)])
      ));
    }

    // 逐名核对退场球员在伤退时点之后的所有回合阵容。
    const checksRows = (ep.injured ?? []).map(inj => {
      const later = (data.rallies ?? [])
        .filter(r => r.number > ep.afterRally && Array.isArray(r.lineup) && r.lineup.includes(inj.player))
        .map(r => r.number);
      const before = (data.rallies ?? [])
        .filter(r => r.number <= ep.afterRally && Array.isArray(r.lineup) && r.lineup.includes(inj.player))
        .map(r => r.number);
      return [
        `${inj.name}（#${inj.player}）`,
        before.length ? `伤退前第 ${before.join('、')} 球` : '伤退前未上场',
        later.length ? `伤退后第 ${later.join('、')} 球仍登场（异常）` : '伤退后未再上场 ✓'
      ];
    });
    if (checksRows.length) {
      card.append(element('h4', '退场球员后续登场核对'));
      card.append(table(['退场球员', '伤退前', '伤退后'], checksRows));
    }
    wrap.append(card);
  }
  return wrap;
}
