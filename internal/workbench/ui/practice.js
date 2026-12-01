import { element, labeled } from './dom.js';

// practicePanel is the coach's pre-rally reception drill setup. It edits
// input.practice and reruns; the drill is computed by the server at the
// current point, i.e. before = number of formal balls already recorded.
export function practicePanel(data, input, replace) {
  const panel = element('div');
  panel.className = 'inline';
  if (data.winner) return panel;
  const current = input.practice ?? {};
  const leads = data.lineup.map(s => [String(s.index), `${s.slot} ${s.name}`]);
  const deep = select(leads, String(current.deepLead ?? data.lineup[4]?.index ?? 0));
  const short = select(leads, String(current.shortLead ?? data.lineup[5]?.index ?? 1));
  const passLine = select([['0.45', '0.45'], ['0.7', '0.70']], current.passLine === 0.7 ? '0.7' : '0.45');
  const start = element('button', `在第 ${(input.actions ?? []).length + 1} 球前开练`);
  start.addEventListener('click', () => {
    start.disabled = true;
    // A fresh drill starts without an adoption; the coach adopts explicitly
    // from the drill report, so a used formation is never silently reused.
    replace({
      ...input,
      practice: {
        before: (input.actions ?? []).length,
        deepLead: Number(deep.value),
        shortLead: Number(short.value),
        passLine: Number(passLine.value)
      }
    }).finally(() => {
      start.disabled = false;
    });
  });
  panel.append(labeled('深接负责人', deep), labeled('短接负责人', short), labeled('达标线', passLine), start);
  return panel;
}

function select(items, value) {
  const control = element('select');
  for (const [key, label] of items) {
    const choice = element('option', label);
    choice.value = key;
    control.append(choice);
  }
  control.value = value ?? '';
  return control;
}

const passLabel = {
  deep: '仅深接达标',
  short: '仅短接达标',
  both: '两组都达标',
  none: '两组都未达标'
};

// practiceResult renders the latest drill report and the adopt/withdraw
// controls. It is the pre-drill marking of the six balls and which side passes.
export function practiceResult(data, input, replace) {
  const report = data.practice;
  if (!report) return null;
  const wrap = element('div');
  wrap.className = 'practice';
  wrap.append(element('h3', '接发练习'), element('p', report.message));
  if (report.status !== 'planned') {
    wrap.append(element('p', '六球凑不齐，暂不开练；正式比赛和没开练时一样。'));
    return wrap;
  }
  wrap.append(element('p',
    `发球压力 ${report.pressure.toFixed(2)} · 达标线 ${report.passLine.toFixed(2)} · ` +
    `难 ${report.counts.hard} / 中 ${report.counts.medium} / 易 ${report.counts.easy} 档`));

  const deepName = report.deepLead ? report.deepLead.name : '深接';
  const shortName = report.shortLead ? report.shortLead.name : '短接';
  const table = element('table');
  const header = table.createTHead().insertRow();
  for (const label of ['球', '档位', '扰动', '难度', `深接 ${deepName}`, `短接 ${shortName}`, '达标方']) {
    const cell = element('th', label);
    cell.scope = 'col';
    header.append(cell);
  }
  const body = table.createTBody();
  for (const ball of report.balls) {
    const row = body.insertRow();
    const values = [
      ball.position,
      ball.levelIndex,
      ball.perturbation.toFixed(3),
      ball.label,
      `${ball.deepQuality.toFixed(3)} @${ball.deepFatigue}`,
      `${ball.shortQuality.toFixed(3)} @${ball.shortFatigue}`,
      passLabel[ball.passing]
    ];
    for (const value of values) row.insertCell().textContent = value;
  }
  const scroll = element('div');
  scroll.className = 'scroll';
  scroll.append(table);
  wrap.append(scroll);

  const controls = element('div');
  controls.className = 'inline';
  if (report.adopted) {
    const name = report.adoptLead ? report.adoptLead.name : '';
    const state = report.consumed
      ? `已在第 ${report.consumedBall} 球正式接发用完`
      : report.pending ? '等待主队下一次正式接发' : '未再使用';
    controls.append(element('span',
      `已采用${report.adopted === 'deep' ? '深接' : '短接'}分工${name ? `，接发人 ${name}` : ''} · ${state}`));
    if (!report.consumed) {
      // While pending, the coach may reselect the on-court receiver or
      // withdraw the formation entirely.
      const leads = data.lineup.map(s => [String(s.index), `${s.slot} ${s.name}`]);
      const pick = select(leads, String(report.adoptLead ? report.adoptLead.index : ''));
      const reselect = element('button', '重选接发人');
      reselect.addEventListener('click', () => {
        reselect.disabled = true;
        replace({
          ...input,
          practice: { ...input.practice, adoptLead: Number(pick.value) }
        }).finally(() => {
          reselect.disabled = false;
        });
      });
      controls.append(labeled('接发人', pick), reselect);
      if (report.pending) {
        const withdraw = element('button', '退出采用');
        withdraw.addEventListener('click', () => {
          withdraw.disabled = true;
          const next = { ...input, practice: { ...input.practice } };
          delete next.practice.adopt;
          delete next.practice.adoptLead;
          replace(next).finally(() => {
            withdraw.disabled = false;
          });
        });
        controls.append(withdraw);
      }
    }
  } else {
    for (const [side, name, lead] of [
      ['deep', '深接', report.deepLead],
      ['short', '短接', report.shortLead]
    ]) {
      const choose = element('button', `采用${name}分工`);
      choose.addEventListener('click', () => {
        choose.disabled = true;
        replace({
          ...input,
          practice: { ...input.practice, adopt: side, adoptLead: lead.index }
        }).finally(() => {
          choose.disabled = false;
        });
      });
      controls.append(choose);
    }
  }
  wrap.append(controls);
  return wrap;
}
