'use strict';
/* The posters behind Dark, Light and Automatic: one flat drawing per app, 1920 x 1080.
   The name sits over the left half and the app rows cover everything below 640, so the
   subject lives on the right, above that line. Opening an app uncovers the rest.
   Classes starting with "go-" move once when a poster appears (see style.css). */
const R = (x, y, w, h, f, r = 0) => `<rect x="${x}" y="${y}" width="${w}" height="${h}" rx="${r}" fill="${f}"/>`;
const C = (x, y, r, f) => `<circle cx="${x}" cy="${y}" r="${r}" fill="${f}"/>`;
const P = (d, f) => `<path d="${d}" fill="${f}"/>`;
const L = (d, w, f, more = '') => `<path d="${d}" fill="none" stroke="${f}" stroke-width="${w}" ${more}/>`;
const G = (cls, body, at) => `<g class="${cls}"${at ? ` style="transform-origin:${at}"` : ''}>${body}</g>`;
const times = (n, f) => Array.from({ length: n }, (_, i) => f(i)).join('');

// Each entry: ground, shade, accent, light, text colour, drawing
const POSTERS = {
  netflix: ['#c40a16', '#8f0610', '#ffb52e', '#fff1e2', '#fff1e2', (g, s, a, l) => { // theatre curtains and popcorn
    const fold = (x) => P(`M${x} 0h46v1080h-46z`, s);
    return R(960, 0, 960, 1080, '#23040a') + P('M1410 0L1720 712H1100Z', '#5a0a14') + `<ellipse cx="1410" cy="712" rx="310" ry="46" fill="#7d101c"/>`
      + G('go-up', times(13, (i) => C(1265 + (i % 7) * 48 + (i > 6 ? 26 : 0), 262 - (i > 6 ? 44 : 0) - (i % 2) * 16, 36, i % 3 ? l : a)) + P('M1220 270H1600L1550 700H1270Z', l) + times(4, (i) => P(`M${1258 + i * 95} 270h48L${1512 - (3 - i) * 71 + 12} 700h-36Z`, g)))
      + G('go-left', P('M0 0H1250C1230 300 1160 520 1010 640L1060 1080H0Z', g) + times(9, (i) => fold(20 + i * 112)) + P('M1124 0h62C1176 260 1112 470 975 618C1070 450 1120 250 1124 0Z', s))
      + G('go-right', P('M1920 0H1570C1590 300 1660 520 1800 640L1760 1080H1920Z', g) + P('M1696 0h-62C1644 260 1704 460 1822 612C1740 450 1700 250 1696 0Z', s) + fold(1790) + fold(1880));
  }],
  hbomax: ['#1b1a2b', '#2c2a45', '#8e84ff', '#ece9ff', '#ffffff', (g, s, a, l) => // a film reel, and the film running off it
    C(1420, 330, 400, s) + L('M1420 565H1960', 100, a) + times(10, (i) => R(1416 + i * 56, 527, 26, 16, g, 3) + R(1416 + i * 56, 587, 26, 16, g, 3))
    + G('go-spin', C(1420, 330, 285, l) + times(5, (i) => { const t = i * 1.2566 - 1.57; return C((1420 + 165 * Math.cos(t)).toFixed(1), (330 + 165 * Math.sin(t)).toFixed(1), 72, g); }) + C(1420, 330, 36, a), '1420px 330px')],
  skyshowtime: ['#4a1cab', '#32107f', '#ff5fa8', '#ffb24a', '#ffe9f5', (g, s, a, l) => // sunset over water
    C(1420, 470, 420, '#5f27c7') + G('go-up', C(1420, 470, 300, l) + times(5, (i) => R(1100, 330 + i * 46, 640, 8 + i * 5, i > 3 ? '#5f27c7' : '#5f27c7')))
    + R(0, 560, 1920, 520, s) + times(8, (i) => R(1420 - 250 + i * 22 + (i % 2) * 40, 584 + i * 52, 500 - i * 44, 16, i % 2 ? a : l, 8))
    + G('go-left', L('M1060 200q32-34 60 0q30-34 62 0M1190 130q24-26 46 0q24-26 48 0', 10, a))],
  youtube: ['#f1ebe0', '#ddd3c2', '#e5001f', '#25211d', '#25211d', (g, s, a, l) => // a film camera on its legs
    C(1430, 350, 330, s) + L('M1430 520L1240 1100M1430 520L1430 1100M1430 520L1620 1100', 26, l)
    + G('go-spin', C(1330, 190, 96, l) + C(1330, 190, 30, g) + times(3, (i) => C(1330 + 58 * Math.cos(i * 2.09), 190 + 58 * Math.sin(i * 2.09), 18, g)), '1330px 190px') + G('go-spin', C(1530, 170, 116, l) + C(1530, 170, 34, g) + times(3, (i) => C(1530 + 72 * Math.cos(i * 2.09 + 1), 170 + 72 * Math.sin(i * 2.09 + 1), 22, g)), '1530px 170px')
    + R(1230, 280, 420, 250, a, 26) + P('M1230 350L1110 290V520L1230 460Z', l) + P('M1395 335L1515 405 1395 475Z', '#fff') + R(1650, 330, 56, 90, l, 10)],
  disney: ['#0c2a78', '#071a50', '#4cc4f0', '#ffd98a', '#e9f6ff', (g, s, a, l) => { // fireworks over the hills
    const burst = (x, y, r, f, n) => G('go-burst', times(n, (i) => { const t = i * 2 * Math.PI / n, c = Math.cos(t), d = Math.sin(t); return L(`M${(x + r * .32 * c).toFixed(1)} ${(y + r * .32 * d).toFixed(1)}L${(x + r * (i % 2 ? .78 : 1) * c).toFixed(1)} ${(y + r * (i % 2 ? .78 : 1) * d).toFixed(1)}`, 12, f) + C((x + r * (i % 2 ? .94 : 1.16) * c).toFixed(1), (y + r * (i % 2 ? .94 : 1.16) * d).toFixed(1), 9, f); }), `${x}px ${y}px`);
    return times(24, (i) => C((i * 397) % 1900 + 10, (i * 173) % 430 + 20, i % 3 ? 3 : 5, '#6f8fd8')) + burst(1390, 270, 200, l, 16) + burst(1690, 190, 120, a, 12) + burst(1130, 160, 90, '#ff8fb0', 10)
      + P('M0 1080V640Q300 560 640 620T1240 560T1920 520V1080Z', '#123a98') + P('M0 1080V720Q420 600 900 660T1920 590V1080Z', s)
      + R(1560, 470, 60, 130, s) + P('M1550 476L1590 400 1630 476Z', s) + R(1640, 500, 40, 90, s) + P('M1632 506L1660 446 1688 506Z', s) + R(1580, 510, 18, 28, l);
  }],
  prime: ['#0f86c4', '#0a5f92', '#ffd052', '#f4fbff', '#ffffff', (g, s, a, l) => // mountains
    G('go-up', C(1640, 210, 110, a)) + G('go-up', P('M900 1080L1240 330 1600 1080Z', '#2ca4e0') + P('M1120 1080L1480 150 1920 960V1080Z', s) + P('M1480 150L1384 398 1440 370 1482 430 1530 372 1610 390Z', l) + P('M1240 330L1172 480 1222 462 1262 500 1312 480Z', l))
    + P('M0 1080V640Q500 520 1000 600T1920 560V1080Z', '#07405f')],
  appletv: ['#33363d', '#25272d', '#ffcf7a', '#e9ebef', '#ffffff', (g, s, a, l) => // a television in the evening
    G('go-fade', P('M1700 190L1920 640H1470Z', '#5b5344')) + R(0, 600, 1920, 480, s) + P('M1655 96H1745L1790 200H1610Z', a) + R(1694, 200, 12, 400, l) + R(1640, 590, 120, 14, l, 7)
    + R(1060, 520, 500, 80, '#8a5a3c', 8) + R(1090, 600, 16, 60, '#5d3a26') + R(1514, 600, 16, 60, '#5d3a26')
    + L('M1310 170L1230 70M1310 170L1400 60', 10, l) + R(1090, 160, 440, 340, '#d8643c', 40) + R(1125, 195, 300, 270, '#17323d', 34) + G('go-fade', R(1125, 195, 300, 270, '#9adbe0', 34) + C(1330, 285, 46, a) + P('M1125 431V400Q1210 320 1290 390T1425 370V431Q1425 465 1391 465H1159Q1125 465 1125 431Z', '#2f8f83'))
    + C(1478, 250, 22, l) + C(1478, 320, 22, l) + times(4, (i) => R(1456, 380 + i * 20, 44, 8, '#9e4222', 4))],
  applemusic: ['#f2506d', '#c92b4c', '#ffd9a0', '#2a0a14', '#ffffff', (g, s, a, l) => // a record player
    R(1050, 40, 780, 580, s, 40) + R(1050, 600, 780, 50, '#a81f3d', 20) + C(1360, 330, 262, '#a81f3d') + G('go-spin', C(1360, 330, 245, l) + [205, 170, 135].map((r) => `<circle cx="1360" cy="330" r="${r}" fill="none" stroke="#54202f" stroke-width="5"/>`).join('') + C(1360, 330, 88, a) + P('M1360 242a88 88 0 0 1 88 88H1360Z', g) + C(1360, 330, 13, l), '1360px 330px')
    + G('go-arm', L('M1735 130V360L1545 470', 20, '#fff', 'stroke-linejoin="round"') + R(1500, 452, 74, 40, '#fff', 8), '1735px 130px') + C(1735, 130, 46, '#fff') + C(1735, 130, 18, s) + C(1735, 545, 30, a)],
  spotify: ['#19b955', '#0f8f3f', '#e0ff7a', '#06240f', '#06240f', (g, s, a, l) => { // loudspeakers
    const box = (x, y, w, h, r1, r2) => R(x, y, w, h, l, 22) + C(x + w / 2, y + h * .24, r2 + 14, '#17432a') + C(x + w / 2, y + h * .24, r2, a) + C(x + w / 2, y + h * .24, r2 * .4, l) + C(x + w / 2, y + h * .65, r1 + 20, '#17432a') + G('go-beat', C(x + w / 2, y + h * .65, r1, a) + C(x + w / 2, y + h * .65, r1 * .62, g) + C(x + w / 2, y + h * .65, r1 * .3, l), `${x + w / 2}px ${y + h * .65}px`);
    return G('go-beat', [470, 380, 290].map((r, i) => C(1420, 360, r, ['#1bc25a', '#17ad4e', s][i])).join(''), '1420px 360px') + R(0, 620, 1920, 460, '#14a048') + box(1130, 150, 270, 480, 88, 36) + box(1430, 70, 320, 560, 110, 46);
  }],
  twitch: ['#6f2ce0', '#4d17ab', '#ffe14d', '#f1e8ff', '#ffffff', (g, s, a, l) => { // a little arcade game
    const px = (x, y, k, rows, f) => P(rows.map((r, j) => [...r].map((c, i) => c === '#' ? `M${x + i * k} ${y + j * k}h${k}v${k}h-${k}z` : '').join('')).join(''), f);
    return times(10, (i) => R((i * 211) % 1880, (i * 97) % 380 + 30, 14, 14, '#9a63f5')) + G('go-hop', px(1230, 130, 34, ['..#.....#..', '...#...#...', '..#######..', '.##.###.##.', '###########', '#.#######.#', '#.#.....#.#', '...##.##...'], l))
      + times(3, (i) => G('go-hop', px(1060 + i * 330, 452 + (i % 2) * -20, 14, ['.###.', '#####', '#####', '#####', '.###.'], a))) + times(8, (i) => R(976 + i * 124, 560, 120, 60, i % 2 ? '#3a0f86' : s) + R(976 + i * 124, 560, 120, 14, '#5fe0a0')) + times(4, (r) => times(16, (i) => R(i * 128 - (r % 2 ? 64 : 0), 624 + r * 118, 124, 114, (i + r) % 3 ? '#3a0f86' : '#340c79')));
  }],
  web: ['#f5a81c', '#d9860c', '#1f6f78', '#fff6df', '#3a2000', (g, s, a, l) => // a paper plane around the globe
    C(1430, 400, 350, '#ffbd45') + C(1430, 400, 270, a) + P('M1270 200Q1380 150 1440 230T1370 350 1260 400 1190 330Q1210 250 1270 200ZM1500 370Q1610 330 1680 390T1610 560 1500 520 1500 370ZM1330 500Q1400 470 1420 540T1360 640Q1290 580 1330 500Z', '#8fd0b0')
    + L('M1160 400H1700M1430 130V670M1430 130C1270 270 1270 530 1430 670C1590 530 1590 270 1430 130', 5, '#2f8a92')
    + L('M930 560C1120 640 1240 470 1390 420S1600 300 1650 220', 9, l, 'stroke-dasharray="4 30"') + G('go-fly', P('M1830 70L1590 170 1670 210Z', l) + P('M1830 70L1670 210 1690 290Z', '#e9d8b0') + P('M1830 70L1690 290 1730 236Z', l) + P('M1830 70L1730 236 1790 262Z', l))],
};
// Apps you added yourself share these, in a colour of their own.
const SPARE = [
  (g, s, a, l) => C(1430, 340, 400, s) + G('go-beat', C(1430, 340, 300, a) + C(1430, 340, 200, g) + C(1430, 340, 110, l), '1430px 340px') + R(0, 640, 1920, 440, s),
  (g, s, a, l) => G('go-up', times(7, (i) => R(1060 + i * 112, 560 - [180, 330, 250, 470, 390, 290, 420][i], 88, 700, [a, l, s][i % 3], 14))) + R(0, 640, 1920, 440, s),
  (g, s, a, l) => G('go-left', times(6, (i) => L(`M${960 + i * 130} 1080L${1330 + i * 130} -20`, 64, [s, a, s, l, s, a][i]))),
];
// The app's logo, or its name when there is none. "area" keeps wide and tall logos equally heavy.
function logo(app, area, most) {
  if (!LOGOS[app.id] || app.label) return null;
  const [box, body] = LOGOS[app.id], ratio = box[2] / box[3], h = Math.min(Math.sqrt(area / ratio), most / ratio);
  return svg(box.join(' '), body, `class="logo${app.background ? '' : ' own'}" style="--bg:${app.background ? palette({ background: app.background }, 0).ground : 'none'};width:calc(${(h * ratio).toFixed(1)} * var(--u));height:calc(${h.toFixed(1)} * var(--u))"`);
}
function poster(app, i) {
  let p = POSTERS[app.id];
  if (!p || app.background) { // your own colour, from the first one in "background"
    const { ground: g, on } = palette({ background: app.background }, i);
    p = [g, blend(g, '#000000', .28), blend(g, on, .55), blend(g, on, .85), app.color || on, p ? p[5] : SPARE[i % SPARE.length]];
  }
  const [g, s, a, l, on, draw] = p, body = R(0, 0, 1920, 1080, g) + draw(g, s, a, l);
  return { ground: g, on, art: (box) => svg(box, body, 'class="art" preserveAspectRatio="xMidYMid slice"') };
}
