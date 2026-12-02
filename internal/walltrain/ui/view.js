// 球场视图坐标：保留四周留白，支持点击取点与线路绘制。
const PAD = 70;

export function view(svg) {
  const width = Number(svg.viewBox.baseVal.width || 600);
  const height = Number(svg.viewBox.baseVal.height || 720);
  return {
    width,
    height,
    // 由馆坐标 (x,y) 映射到 SVG 坐标。
    toXY(s, p) {
      const spanX = s.rightWall - s.leftWall;
      const spanY = Math.max(-s.release.y, 4);
      const minY = s.release.y - 0.6;
      const maxY = spanY + 0.8;
      const sx = (width - 2 * PAD) / spanX;
      const sy = (height - 2 * PAD) / (maxY - minY);
      const scale = Math.min(sx, sy);
      const ox = PAD + (width - 2 * PAD - spanX * scale) / 2;
      const oy = PAD + (height - 2 * PAD - (maxY - minY) * scale) / 2;
      return {
        x: ox + (p.x - s.leftWall) * scale,
        y: oy + (p.y - minY) * scale
      };
    },
    // 由 SVG 坐标反算馆坐标，供点击添加顶点使用。
    fromXY(s, evt) {
      const pt = svgPoint(svg, evt);
      const spanX = s.rightWall - s.leftWall;
      const spanY = Math.max(-s.release.y, 4);
      const minY = s.release.y - 0.6;
      const maxY = spanY + 0.8;
      const sx = (width - 2 * PAD) / spanX;
      const sy = (height - 2 * PAD) / (maxY - minY);
      const scale = Math.min(sx, sy);
      const ox = PAD + (width - 2 * PAD - spanX * scale) / 2;
      const oy = PAD + (height - 2 * PAD - (maxY - minY) * scale) / 2;
      return {
        x: round3(s.leftWall + (pt.x - ox) / scale),
        y: round3(minY + (pt.y - oy) / scale)
      };
    }
  };
}

function svgPoint(svg, evt) {
  const rect = svg.getBoundingClientRect();
  return {
    x: (evt.clientX - rect.left) * (Number(svg.viewBox.baseVal.width) / rect.width),
    y: (evt.clientY - rect.top) * (Number(svg.viewBox.baseVal.height) / rect.height)
  };
}

function round3(v) {
  return Math.round(v * 1000) / 1000;
}

const SVG_NS = 'http://www.w3.org/2000/svg';

export function el(tag, attrs = {}, text) {
  const node = document.createElementNS(SVG_NS, tag);
  for (const [k, v] of Object.entries(attrs)) node.setAttribute(k, v);
  if (text !== undefined) node.textContent = text;
  return node;
}
