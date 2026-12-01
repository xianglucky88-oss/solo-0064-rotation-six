import { element } from './dom.js';
import { table } from './table.js';

const serverName = value => (value === 'home' ? '主队' : '客队');

// 进入局间时，按服务端同样的默认值生成一份可编辑草稿。
// 目标默认取当前疲劳（即不强制恢复），教练再按需收紧；时段默认四段都可来。
export function draftIntermission(players, rows) {
  return {
    lineup: [0, 1, 2, 3, 4, 5],
    available: players.map(() => [1, 2, 3, 4]),
    goals: players.map((_, i) => (rows ? rows[i].fatigue : 0)),
    therapy: [],
    confirmed: false
  };
}

function ensureDraft(input, data) {
  const list = input.intermissions ?? [];
  // 第 N 局结束时（sets.length === N），本次局间对应 intermissions[N-1]。
  const between = data.sets.length - 1;
  if (list.length > between) return { input, intermission: list[between], created: false };
  const intermission = draftIntermission(input.players, data.intermission.rows);
  return {
    input: { ...input, intermissions: [...list, intermission] },
    intermission,
    created: true
  };
}

export function intermission(data, input, replace) {
  const panel = element('div');
  const seeded = ensureDraft(input, data);
  if (seeded.created) {
    // 请求里还没有本次局间草稿：先挂占位，再把默认草稿同步给工作台重新规划。
    panel.append(element('p', '正在载入局间理疗安排…'));
    queueMicrotask(() => replace(seeded.input));
    return panel;
  }
  let current = seeded.input;
  const view = data.intermission;

  const heading = element('h3', `局间理疗 · 第 ${view.between} 局后`);
  const intro = element(
    'p',
    `下一局：第 ${view.nextSet} 局，目标 ${view.nextTarget} 分，${serverName(view.nextServer)}开球。四段理疗每段只能给一人，每人每段减 4 点疲劳（最低到 0）；首发队员第四段集合热身，只能用前三段。`
  );
  panel.append(heading, intro);

  const commit = (mutator, thenRun = true) => {
    const between = data.sets.length - 1;
    const draft = structuredClone(current.intermissions[between]);
    mutator(draft);
    draft.confirmed = false;
    current = {
      ...current,
      intermissions: current.intermissions.map((item, i) => (i === between ? draft : item))
    };
    if (thenRun) replace(current);
  };

  // 教练重排主队六个首发位置。
  const lineupRow = element('div');
  lineupRow.className = 'inline';
  lineupRow.append(element('strong', '下一局首发（位置 1–6）'));
  view.lineup.forEach((playerIndex, slot) => {
    const select = element('select');
    for (const [i, player] of input.players.entries()) {
      const option = element('option', `${slot + 1} 号位 · ${player.name}`);
      option.value = String(i);
      if (i === playerIndex) option.selected = true;
      select.append(option);
    }
    select.addEventListener('change', () => commit(draft => {
      draft.lineup[slot] = Number(select.value);
    }));
    lineupRow.append(select);
  });
  panel.append(lineupRow);

  const rows = view.rows.map(row => {
    const available = element('span', row.available.join('、') || '无可来时段');
    const goal = element('input');
    Object.assign(goal, { type: 'number', min: 0, max: 40, value: row.goal });
    goal.addEventListener('change', () => {
      if (!goal.checkValidity()) return;
      commit(draft => {
        draft.goals[row.player] = goal.valueAsNumber;
      });
    });

    const checks = [1, 2, 3, 4].map(segment => {
      const label = element('label');
      label.className = 'check';
      const box = element('input');
      box.type = 'checkbox';
      box.checked = row.available.includes(segment);
      box.disabled = view.confirmed;
      box.addEventListener('change', () => {
        commit(draft => {
          const set = new Set(draft.available[row.player]);
          if (box.checked) set.add(segment);
          else set.delete(segment);
          draft.available[row.player] = [...set].sort((a, b) => a - b);
        });
      });
      label.append(box, document.createTextNode(segment));
      return label;
    });

    const relax = relaxControl(view, row, commit);
    return [
      row.starter ? '首发' : '替补',
      row.name,
      row.fatigue,
      goal,
      available,
      checks,
      row.therapy.length ? `第 ${row.therapy.join('、')} 段` : '—',
      row.recovered,
      statusCell(row, view),
      relax
    ];
  });

  panel.append(
    table(
      ['身份', '球员', '局末疲劳', '疲劳上限', '可来时段', '时段登记', '建议理疗', '恢复后', '达标', '放宽'],
      rows
    )
  );
  panel.append(feasibilityNote(view));

  if (!view.confirmed) {
    const confirm = element('button', '确认理疗安排并开启下一局');
    confirm.disabled = !view.feasible && !view.relax;
    confirm.addEventListener('click', () => {
      confirm.disabled = true;
      // view.therapy 在可行或放宽两种情况下都已是完整方案（每人每段唯一）。
      commit(draft => {
        draft.therapy = view.therapy.map(({ segment, player }) => ({ segment, player }));
        if (view.relax) {
          draft.relax = view.relax.player;
          draft.relaxedGoal = view.relax.relaxedGoal;
        }
        draft.confirmed = true;
      }, false);
      replace(current);
    });
    panel.append(confirm);
  } else {
    panel.append(element('p', '理疗安排已确认，疲劳已按安排恢复，下一局使用新首发。'));
  }
  return panel;
}

function relaxControl(view, row, commit) {
  if (view.feasible) return '—';
  const select = element('select');
  const empty = element('option', '不放宽');
  empty.value = '';
  select.append(empty);
  const option = element('option', `只放宽 ${row.name}`);
  option.value = String(row.player);
  if (view.relax && view.relax.player === row.player) option.selected = true;
  select.append(option);
  select.addEventListener('change', () => {
    commit(draft => {
      delete draft.relax;
      if (select.value !== '') draft.relax = Number(select.value);
    });
  });
  return select;
}

function statusCell(row, view) {
  if (row.achieved) return element('span', '达标');
  if (view.relax && row.player === view.relax.player) {
    return element('span', `放宽至 ${row.relaxedTo}`);
  }
  const miss = element('span', '未达标');
  miss.className = 'error';
  return miss;
}

function feasibilityNote(view) {
  if (view.feasible) {
    return element('p', '工作台已给出一份让所有人同时达标的理疗安排，确认后生效。');
  }
  if (view.relax) {
    return element(
      'p',
      `原目标排不出。只放宽 ${view.relax.name} 一人：上限从 ${view.relax.fromGoal} 最少放宽到 ${view.relax.relaxedTo}，其余球员目标与首发名单不变。`
    );
  }
  const note = element(
    'p',
    '现有登记下无法同时达标。可点定一名愿意放宽目标的队员，查看只调他一人时最少需要放宽多少；若仍排不出，请留在局间调整时段或首发。'
  );
  note.className = 'error';
  return note;
}
