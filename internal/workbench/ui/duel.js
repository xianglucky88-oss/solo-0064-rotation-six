import { element, labeled } from './dom.js';
import { table } from './table.js';
import { download } from './download.js';
import { shareLink, remember, recall, forget } from './duel-storage.js';
import { createDuel, joinDuel, fetchDuel, pickDuel, confirmDuel, withdrawDuel } from './duel-api.js';

const RECEIVE = [['balanced', '均衡'], ['deep', '深区'], ['short', '短区']];
const ATTACK = [['wing', '边攻'], ['quick', '快攻'], ['tip', '吊球']];
const BLOCK = [['read', '阅读'], ['commit', '盯快'], ['spread', '扩边']];
const SIDE = (role) => (role === 'home' ? '主队' : '客队');

function select(items, value) {
  const control = element('select');
  for (const [key, label] of items) {
    const option = element('option', label);
    option.value = key;
    control.append(option);
  }
  if (value) control.value = value;
  return control;
}

function label(value, items) {
  return items.find(([key]) => key === value)?.[1] ?? value;
}

export function duelPanel(target, status) {
  let current = recall();
  let view = null;
  let draft = null; // unsaved control values for the current ball
  let dirty = false; // current ball has edits that are not saved yet
  let confirmButton = null; // the current confirm control, if rendered
  let hintText = null; // the current confirm hint, if rendered
  let busy = false;
  const panel = element('div');
  panel.className = 'duel-panel';
  target.append(panel);

  const guard = async (work) => {
    if (busy) return;
    busy = true;
    try {
      await work();
    } catch (error) {
      status(error.message, true);
    } finally {
      busy = false;
    }
  };

  const store = (data, token) => {
    current = { id: data.id, token: token ?? current?.token, role: data.role };
    remember(current);
  };

  const fetchAndRender = async () => {
    if (!current) return;
    view = await fetchDuel(current.id, current.token);
    render();
  };

  // A pick or confirmation change is sent once; the returned view is the
  // server's authoritative snapshot, so two browsers converge even if one
  // receipt was lost.
  const act = (work) =>
    guard(async () => {
      status('提交中…');
      const data = await work();
      draft = null;
      dirty = false;
      view = data;
      render();
      status('已同步');
    });

  const render = () => {
    panel.replaceChildren();
    if (!current) {
      panel.append(entryView());
      return;
    }
    if (!view) {
      panel.append(element('p', '正在读取对抗…'));
      return;
    }
    panel.append(scoreView(view), tacticsView(view), confirmView(view));
    if (view.rallies.length) {
      panel.append(
        element('h3', '本场回合'),
        table(
          ['球', '发球', '一传', '进攻', '得分原因', '比分'],
          view.rallies.map((r) => [
            r.number,
            SIDE(r.server),
            r.pass.toFixed(2),
            label(r.attack, ATTACK),
            r.reason,
            `${r.home}:${r.away}`
          ])
        ),
        downloadButton('rotation-six-duel.json', view)
      );
    }
  };

  function entryView() {
    const box = element('div');
    box.className = 'inline';
    const role = select([['home', '主队教练'], ['away', '客队教练']]);
    const start = element('button', '开一场新对抗');
    start.addEventListener('click', () =>
      act(async () => {
        const data = await createDuel(role.value);
        store(data, data.token);
        return data.view;
      })
    );
    const joinSelect = select([['away', '客队教练'], ['home', '主队教练']]);
    const id = element('input');
    id.placeholder = '对抗编号';
    const invited = new URL(location.href).searchParams.get('duel');
    if (invited) id.value = invited;
    const join = element('button', '以邀请身份加入');
    join.addEventListener('click', () =>
      act(async () => {
        if (!id.value.trim()) throw new Error('请填写对抗编号');
        const data = await joinDuel(id.value.trim(), joinSelect.value);
        store(data, data.token);
        history.replaceState(null, '', `?duel=${encodeURIComponent(data.id)}`);
        return data.view;
      })
    );
    box.append(labeled('本方席位', role), start, labeled('加入席位', joinSelect), labeled('对抗编号', id), join);
    return box;
  }

  function scoreView(v) {
    const head = element('div');
    head.className = 'inline';
    const title = element('h2', `${SIDE(v.role)}教练 · 第 ${v.ball} 球`);
    const score = element(
      'p',
      `主队 ${v.home} : ${v.away} 客队 · ${SIDE(v.server)}发球` + (v.winner ? ` · ${SIDE(v.winner)}取胜` : '')
    );
    const bar = element('div');
    bar.className = 'inline';
    const copy = element('button', '复制邀请链接');
    copy.addEventListener('click', async () => {
      const link = shareLink(v.id);
      try {
        await navigator.clipboard.writeText(link);
        status('邀请链接已复制');
      } catch {
        status(link);
      }
    });
    const refresh = element('button', '刷新赛况');
    refresh.addEventListener('click', () => guard(fetchAndRender));
    const leave = element('button', '离开对抗');
    leave.addEventListener('click', () => {
      forget();
      current = null;
      view = null;
      draft = null;
      render();
    });
    bar.append(copy, refresh, leave);
    const wrap = element('div');
    wrap.append(head, title, score, bar);
    return wrap;
  }

  function tacticsView(v) {
    const serving = v.server === v.role;
    const frozen = v.you.confirmed || v.winner !== '';
    const fresh = draft && draft.ball === v.ball && draft.serving === serving;
    const pick = v.you.pick ?? {};
    const form = element('div');
    form.className = 'inline';
    const controls = {};
    if (serving) {
      controls.block = select(BLOCK, fresh ? draft.block : pick.block || 'read');
      form.append(labeled('拦网', controls.block));
    } else {
      controls.receive = select(RECEIVE, fresh ? draft.receive : pick.receive || 'balanced');
      controls.attack = select(ATTACK, fresh ? draft.attack : pick.attack || 'wing');
      form.append(labeled('接发', controls.receive), labeled('进攻', controls.attack));
    }
    const rememberDraft = () => {
      draft = { ball: v.ball, serving };
      for (const [key, control] of Object.entries(controls)) draft[key] = control.value;
      dirty = true;
      // The saved pick no longer matches what the coach is looking at, so
      // confirmation must wait for a save.
      if (confirmButton) confirmButton.disabled = true;
      if (hintText) hintText.textContent = '有未保存的选择，请先保存再确认这一球。';
    };
    for (const control of Object.values(controls)) control.addEventListener('change', rememberDraft);
    const note = element(
      'p',
      serving ? '你是发球方，本球决定拦网。' : '你是接发方，本球决定一传和进攻。'
    );
    note.classList.add('muted');
    const submit = element('button', '保存选择');
    submit.disabled = frozen || v.winner !== '';
    submit.addEventListener('click', () => {
      rememberDraft();
      act(() => {
        const tactics = {};
        for (const [key, control] of Object.entries(controls)) tactics[key] = control.value;
        return pickDuel(v.id, current.token, v.ball, pick.version ?? 0, tactics);
      });
    });
    form.append(submit);
    const wrap = element('div');
    wrap.append(note, form);
    return wrap;
  }

  function confirmView(v) {
    const wrap = element('div');
    wrap.className = 'inline';
    confirmButton = null;
    hintText = null;
    if (v.winner) {
      wrap.append(element('p', '比赛结束。'));
      return wrap;
    }
    const mine = element('p', v.you.confirmed ? '本方已确认。' : '本方尚未确认。');
    const theirs = element('p', v.opponent.confirmed ? '对方已确认。' : '等待对方确认。');
    const confirm = element('button', v.you.confirmed ? '已确认' : '确认本球选择');
    confirm.disabled = v.you.confirmed || !(v.you.pick?.version) || dirty;
    confirm.addEventListener('click', () =>
      act(() => confirmDuel(v.id, current.token, v.ball, v.you.pick.version))
    );
    const withdraw = element('button', '撤回确认');
    withdraw.disabled = !v.you.confirmed;
    withdraw.addEventListener('click', () =>
      act(() => withdrawDuel(v.id, current.token, v.ball))
    );
    const hint = element(
      'p',
      v.you.confirmed && v.opponent.confirmed
        ? '双方已确认，正在结算本球。'
        : dirty
          ? '有未保存的选择，请先保存再确认这一球。'
          : '两份确认都有效后才结算这一球；对方确认前你可以撤回重选。'
    );
    confirmButton = confirm;
    hintText = hint;
    hint.classList.add('muted');
    wrap.append(mine, theirs, confirm, withdraw, hint);
    return wrap;
  }

  // Poll so the second browser sees the opponent's confirmation and the
  // single agreed result without a manual refresh. Re-render only when the
  // visible facts changed; a pending edit is preserved via draft.
  let ticking = false;
  setInterval(() => {
    if (busy || ticking || !current || !view) return;
    ticking = true;
    fetchDuel(current.id, current.token)
      .then((data) => {
        const changed =
          data.ball !== view.ball ||
          data.settled !== view.settled ||
          data.you.confirmed !== view.you.confirmed ||
          data.opponent.confirmed !== view.opponent.confirmed ||
          data.winner !== view.winner ||
          (data.you.pick?.version ?? 0) !== (view.you.pick?.version ?? 0);
        view = data;
        if (changed) render();
      })
      .catch(() => {
        /* transient; retry on the next tick */
      })
      .finally(() => {
        ticking = false;
      });
  }, 3000);

  render();
  if (current) guard(fetchAndRender);

  return { resume: () => guard(fetchAndRender) };
}

function downloadButton(name, data) {
  const save = element('button', '下载本场结果');
  save.addEventListener('click', () => download(name, JSON.stringify(data, null, 2)));
  return save;
}
