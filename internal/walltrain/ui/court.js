import { el, view } from './view.js';

const COLORS = {
  wall: '#6ea8c4',
  segment: '#c3ed72',
  net: '#d7dde0',
  netMouth: '#f0d28a',
  target: '#e0a06b',
  route: '#8fd3c7',
  bad: '#ff8d76',
  release: '#e8eef0',
  blocker: '#b48cd9',
  text: '#eef2f0'
};

export function renderCourt(svg, session, lastRoute, draft = null) {
  const s = session.scenario;
  const v = view(svg);
  svg.replaceChildren();

  drawWalls(svg, v, s);
  drawNet(svg, v, s);
  drawBlockers(svg, v, s);
  drawTargets(svg, v, s);
  if (draft) drawDraft(svg, v, s, draft);
  drawRelease(svg, v, s);
  if (lastRoute) drawRoute(svg, v, s, lastRoute);
}

function drawDraft(svg, v, s, draft) {
  const pts = draft.points.map(p => v.toXY(s, p));
  if (pts.length >= 2) {
    svg.append(el('polyline', {
      points: pts.map(p => `${p.x},${p.y}`).join(' '),
      fill: 'none', stroke: COLORS.target, 'stroke-width': 2, 'stroke-dasharray': '5 4', opacity: 0.8
    }));
  }
  pts.forEach(p => svg.append(el('circle', { cx: p.x, cy: p.y, r: 4, fill: COLORS.target })));
}

function drawWalls(svg, v, s) {
  for (const wallX of [s.leftWall, s.rightWall]) {
    const a = v.toXY(s, { x: wallX, y: s.release.y - 0.6 });
    const b = v.toXY(s, { x: wallX, y: Math.max(-s.release.y, 4) + 0.8 });
    svg.append(el('line', { x1: a.x, y1: a.y, x2: b.x, y2: b.y, stroke: COLORS.wall, 'stroke-width': 6 }));
    const label = v.toXY(s, { x: wallX, y: 0 });
    svg.append(el('text', { x: label.x + (wallX === s.leftWall ? -12 : 12), y: label.y, fill: COLORS.text, 'text-anchor': 'middle', 'font-size': 13 }, wallX === s.leftWall ? '左墙' : '右墙'));
  }
  // 有效碰墙段（己方半场 y<0），含两端。
  drawSegmentOnWall(svg, v, s, 'left', s.leftSegment, s.leftWall);
  drawSegmentOnWall(svg, v, s, 'right', s.rightSegment, s.rightWall);
}

function drawSegmentOnWall(svg, v, s, side, seg, wallX) {
  const enabled = s.wallEnabled && s.wallEnabled[side];
  const a = v.toXY(s, { x: wallX, y: -seg[0] });
  const b = v.toXY(s, { x: wallX, y: -seg[1] });
  svg.append(el('line', {
    x1: a.x, y1: a.y, x2: b.x, y2: b.y,
    stroke: enabled ? COLORS.segment : '#5c6b66',
    'stroke-width': 10, 'stroke-linecap': 'round', opacity: 0.9
  }));
}

function drawNet(svg, v, s) {
  const left = v.toXY(s, { x: s.leftWall, y: 0 });
  const right = v.toXY(s, { x: s.rightWall, y: 0 });
  svg.append(el('line', { x1: left.x, y1: left.y, x2: right.x, y2: right.y, stroke: COLORS.net, 'stroke-width': 2, 'stroke-dasharray': '7 6' }));
  // 标志杆与网口范围，两端可用。
  for (const [x, name] of [[s.netMouth[0], '标志杆'], [s.netMouth[1], '']]) {
    const p = v.toXY(s, { x, y: 0 });
    svg.append(el('line', { x1: p.x, y1: p.y - 26, x2: p.x, y2: p.y + 26, stroke: COLORS.netMouth, 'stroke-width': 4 }));
    if (name) svg.append(el('text', { x: p.x, y: p.y - 34, fill: COLORS.netMouth, 'text-anchor': 'middle', 'font-size': 12 }, name));
  }
  const mid = v.toXY(s, { x: (s.netMouth[0] + s.netMouth[1]) / 2, y: 0 });
  svg.append(el('text', { x: mid.x, y: mid.y + 42, fill: COLORS.net, 'text-anchor': 'middle', 'font-size': 12 }, '网 y=0（上为对方半场）'));
}

function drawBlockers(svg, v, s) {
  const yTop = v.toXY(s, { x: 0, y: 0 }).y;
  for (const b of s.blockers) {
    const a = v.toXY(s, { x: b.low, y: 0 });
    const c = v.toXY(s, { x: b.high, y: 0 });
    svg.append(el('rect', {
      x: Math.min(a.x, c.x), y: yTop - 18, width: Math.abs(c.x - a.x), height: 36,
      fill: COLORS.blocker, opacity: 0.35, stroke: COLORS.blocker
    }));
    const mid = v.toXY(s, { x: (b.low + b.high) / 2, y: 0 });
    svg.append(el('text', { x: mid.x, y: yTop - 24, fill: COLORS.blocker, 'text-anchor': 'middle', 'font-size': 12 }, b.name));
  }
}

function drawTargets(svg, v, s) {
  for (const t of s.targets) {
    if (t.kind === 'polygon') {
      const pts = t.points.map(p => {
        const q = v.toXY(s, p);
        return `${q.x},${q.y}`;
      }).join(' ');
      svg.append(el('polygon', { points: pts, fill: COLORS.target, 'fill-opacity': 0.18, stroke: COLORS.target, 'stroke-width': 2 }));
    } else if (t.kind === 'segment') {
      const a = v.toXY(s, t.points[0]);
      const b = v.toXY(s, t.points[1]);
      svg.append(el('line', { x1: a.x, y1: a.y, x2: b.x, y2: b.y, stroke: COLORS.target, 'stroke-width': 4, 'stroke-linecap': 'round' }));
      t.points.forEach(p => drawDot(svg, v, s, p, COLORS.target, 5));
    } else {
      drawDot(svg, v, s, t.points[0], COLORS.target, 7);
    }
  }
}

function drawRelease(svg, v, s) {
  drawDot(svg, v, s, s.release, COLORS.release, 7);
  const p = v.toXY(s, s.release);
  svg.append(el('text', { x: p.x + 10, y: p.y + 4, fill: COLORS.release, 'font-size': 12 }, '出手点'));
}

function drawDot(svg, v, s, p, color, r) {
  const q = v.toXY(s, p);
  svg.append(el('circle', { cx: q.x, cy: q.y, r, fill: color, stroke: '#10191d', 'stroke-width': 1.5 }));
}

function drawRoute(svg, v, s, route) {
  const color = route.legal && !(route.blockedBy || []).length ? COLORS.route : COLORS.bad;
  const start = v.toXY(s, s.release);
  const end = v.toXY(s, route.landing);
  if (route.wallHit) {
    const hit = v.toXY(s, route.wallHit);
    svg.append(el('polyline', {
      points: `${start.x},${start.y} ${hit.x},${hit.y} ${end.x},${end.y}`,
      fill: 'none', stroke: color, 'stroke-width': 3, 'stroke-dasharray': '9 5'
    }));
    drawDot(svg, v, s, route.wallHit, color, 6);
    svg.append(el('text', { x: hit.x + 8, y: hit.y, fill: color, 'font-size': 12 }, '碰墙'));
  } else {
    svg.append(el('line', { x1: start.x, y1: start.y, x2: end.x, y2: end.y, stroke: color, 'stroke-width': 3, 'stroke-dasharray': '9 5' }));
  }
  drawDot(svg, v, s, route.landing, color, 7);
  // 过网点。
  const cross = v.toXY(s, { x: route.crossX, y: 0 });
  svg.append(el('circle', { cx: cross.x, cy: cross.y, r: 5, fill: 'none', stroke: color, 'stroke-width': 2.5 }));
  svg.append(el('text', { x: cross.x, y: cross.y + 60, fill: color, 'text-anchor': 'middle', 'font-size': 12 }, `过网 x=${route.crossX.toFixed(2)}`));
}
