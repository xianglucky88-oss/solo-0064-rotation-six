import { element, labeled } from './dom.js';
import { download } from './download.js';

function select(items) {
  const control = element('select');
  for (const [key, label] of items) {
    const choice = element('option', label);
    choice.value = key;
    control.append(choice);
  }
  return control;
}

const TEAM = { home: '主队', away: '客队' };

// Derive the upcoming ball phase from the authoritative result, with a
// structural fallback for responses that predate the next-ball descriptor.
export function phaseOf(data) {
  if (data.mode === 'youth3' && data.next) return data.next;
  const played = data.rallies?.length ?? 0;
  const pos = played % 3;
  const group = Math.floor(played / 3) + 1;
  const official = data.rallies?.[Math.floor(played / 3) * 3];
  const server = official?.server ?? data.server ?? 'home';
  if (pos === 0) {
    return { stage: 'official', group, swapAllowed: true, label: `第 ${group} 组 · 正式发球（${TEAM[server] ?? server}先开球）` };
  }
  if (pos === 1) {
    const feedTo = server === 'home' ? 'away' : 'home';
    return { stage: 'receive-feed', group, feedTo, swapAllowed: false, label: `第 ${group} 组 · 喂给${TEAM[feedTo]}（当组接发队）` };
  }
  return { stage: 'serve-feed', group, feedTo: server, swapAllowed: false, label: `第 ${group} 组 · 喂给${TEAM[server]}（当组发球队）` };
}

function playLabel(phase) {
  if (phase.stage === 'official') return '打正式发球';
  if (phase.stage === 'receive-feed') return `喂${TEAM[phase.feedTo] ?? ''}（接发队）这颗`;
  if (phase.stage === 'serve-feed') return `喂${TEAM[phase.feedTo] ?? ''}（发球队）这颗`;
  return '打一球';
}

export function actions(data, input, replace) {
  const panel = element('div');
  panel.className = 'inline rally-panel';
  if (data.winner) return panel;
  const youth = data.mode === 'youth3';
  const phase = youth ? phaseOf(data) : null;

  const receive = select([['balanced', '均衡'], ['deep', '深区'], ['short', '短区']]);
  const attack = select([['wing', '边攻'], ['quick', '快攻'], ['tip', '吊球']]);
  const block = select([['read', '阅读'], ['commit', '盯快'], ['spread', '扩边']]);
  const slot = select([['', '不换人'], ...data.lineup.map(s => [s.slot, `${s.slot} ${s.name}`])]);
  const bench = select(data.bench.map(s => [s.index, s.name]));

  const swapWindow = !youth || phase.swapAllowed;
  slot.disabled = bench.disabled = !swapWindow || data.swaps >= 3 || !data.bench.length;
  // Feed passes are fixed at quality 0.75, so the receive plan cannot change
  // that ball; keep the control visible but inactive during feed slots.
  receive.disabled = youth && phase.stage !== 'official';

  if (youth) {
    const heading = element('p', phase.label);
    heading.className = 'phase-hint';
    panel.append(heading);
    if (!phase.swapAllowed) {
      panel.append(element('small', '组内三球进行中：此时换人会被拒绝，当前球照常进行；请等下一组正式发球前再换人。'));
    } else if (data.swaps >= 3) {
      panel.append(element('small', '换人名额已用完（每场最多三次）。'));
    } else {
      panel.append(element('small', '仅在每组正式发球前可按实时站位换人；换上的球员会随存档保留。'));
    }
  }

  const play = element('button', youth ? playLabel(phase) : '打一球');
  play.type = 'button';
  play.addEventListener('click', () => {
    play.disabled = true;
    const action = {
      receive: receive.value,
      attack: attack.value,
      block: block.value
    };
    // Swaps are only attached in the legal pre-official window; the backend
    // also rejects any stray in-group swap defensively.
    if (slot.value && !slot.disabled) action.swap = {
      slot: Number(slot.value),
      player: Number(bench.value)
    };
    const nextInput = {
      ...input,
      actions: [...(input.actions ?? []), action]
    };
    if (youth) nextInput.mode = input.mode || 'youth3';
    replace(nextInput).finally(() => {
      play.disabled = false;
    });
  });
  panel.append(labeled('接发', receive), labeled('进攻', attack), labeled('拦网', block), labeled('换下', slot), labeled('换上', bench), play);

  if (youth) {
    const save = element('button', '下载存档（可重开）');
    save.type = 'button';
    save.className = 'archive-button';
    save.addEventListener('click', () => download('rotation-six-youth-save.json', JSON.stringify(input, null, 2)));
    panel.append(save);
  }
  return panel;
}
