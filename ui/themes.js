'use strict';
/* The extra themes: Big Type, The Shelf, The Tuner and Colour Wall. app.js decides when to show
   one; each builds its own buttons, one per app, and says where the arrow keys lead.
   A build function returns { els, select(i), next(i, dx, dy), ... } where i === els.length is the clock. */

// ground, text, three artwork colours, spine font and size, artwork number
const PALETTES = {
  netflix:     ['#d90b16', '#fff3ec', ['#8c0410', '#ff5a3c', '#1a0506'], 'Bebas Neue', 76, 0],
  hbomax:      ['#15151c', '#f3f1ff', ['#3c3c56', '#7d7bff', '#f3f1ff'], 'Rubik', 54, 1],
  skyshowtime: ['#5b24c9', '#ffe3f4', ['#3b1191', '#ff5fa8', '#ffb24a'], 'Righteous', 56, 2],
  youtube:     ['#f4f2ee', '#d90029', ['#dcd8d0', '#ff0033', '#1c1c1c'], 'Oswald', 60, 3],
  disney:      ['#0d3a94', '#cfeeff', ['#082869', '#39b8e8', '#ffffff'], 'Righteous', 64, 4],
  prime:       ['#17a5dc', '#04222f', ['#0c86b6', '#043447', '#ffd75e'], 'Fjalla One', 58, 5],
  appletv:     ['#bfc1c6', '#121316', ['#a4a7ae', '#121316', '#ffffff'], 'Rubik', 50, 6],
  applemusic:  ['#ff5d78', '#37000d', ['#e43b5a', '#ffffff', '#7a0a22'], 'Righteous', 54, 7],
  spotify:     ['#1fd162', '#04260f', ['#12ab4b', '#04260f', '#d8ff6b'], 'Rubik', 56, 8],
  twitch:      ['#8f49ff', '#ffffff', ['#7129e6', '#1b0b3a', '#d6bcff'], 'Bebas Neue', 76, 9],
  web:         ['#ffc33d', '#3b2300', ['#f2a71b', '#e8551a', '#ffffff'], 'Fjalla One', 62, 10],
};
const blend = (a, b, t) => '#' + [1, 3, 5].map((i) => Math.round(parseInt(a.slice(i, i + 2), 16) * (1 - t) + parseInt(b.slice(i, i + 2), 16) * t).toString(16).padStart(2, '0')).join('');
// Apps you added yourself get a palette from the first colour in their "background".
function palette(app, i) {
  let p = PALETTES[app.id];
  if (!p) {
    let g = (/#([0-9a-f]{6}|[0-9a-f]{3})(?![0-9a-f])/i.exec(app.background) || ['#3d5a80'])[0];
    if (g.length === 4) g = '#' + [...g.slice(1)].map((c) => c + c).join('');
    const [r, gr, b] = [1, 3, 5].map((k) => (parseInt(g.slice(k, k + 2), 16) / 255) ** 2.2);
    const light = .2126 * r + .7152 * gr + .0722 * b > .2, on = light ? '#141414' : '#ffffff';
    p = [g, on, [blend(g, '#000000', .28), blend(g, on, .8), blend(g, '#ffffff', .55)], ['Rubik', 'Fjalla One', 'Righteous', 'Oswald'][i % 4], 56, i % 11];
  }
  return { ground: p[0], on: p[1], art: p[2], font: `"MB ${p[3]}", system-ui, sans-serif`, size: p[4], pic: p[5] };
}

const make = (tag, cls, text) => { const e = document.createElement(tag); if (cls) e.className = cls; if (text) e.textContent = text; return e; };
const cell = (app, cls) => { const b = make('button', 'cell ' + cls); b.setAttribute('aria-label', app.name); return b; };
const svg = (box, body, extra = '') => `<svg viewBox="${box}" aria-hidden="true" ${extra}>${body}</svg>`;
const mark = (els, i) => els.forEach((e, k) => e.classList.toggle('on', k === i));
function shrink(el, max, min = 16) { // smaller text until the name fits
  let size = parseFloat(getComputedStyle(el).fontSize);
  while (el.scrollWidth > max && size > min) el.style.fontSize = (size -= 2) + 'px';
}

// Cover artwork, 420 x 692
function cover(p) {
  const [a, b, c] = p.art; let s = '';
  const R = (x, y, w, h, f) => { s += `<rect x="${x}" y="${y}" width="${w}" height="${h}" fill="${f}"/>`; };
  const C = (x, y, r, f) => { s += `<circle cx="${x}" cy="${y}" r="${r}" fill="${f}"/>`; };
  const P = (d, f) => { s += `<path d="${d}" fill="${f}"/>`; };
  const L = (d, w, f) => { s += `<path d="${d}" fill="none" stroke="${f}" stroke-width="${w}"/>`; };
  [
    () => { for (let k = 0; k < 5; k++) P(`M0 ${430 + k * 56}L420 ${250 + k * 56}V${278 + k * 56}L0 ${458 + k * 56}Z`, k % 2 ? a : b); },
    () => [230, 170, 110, 50].forEach((r, k) => C(210, 470, r, [a, b, p.ground, c][k])),
    () => { C(210, 470, 170, c); for (let k = 0; k < 6; k++) R(0, 470 + k * 32, 420, 10 + k * 4, p.ground); R(0, 660, 420, 40, b); },
    () => { R(0, 400, 420, 170, b); P('M165 430L275 485 165 540Z', '#fff'); R(0, 586, 420, 14, c); R(0, 612, 420, 8, c); },
    () => { P('M0 692V560Q210 400 420 560V692Z', a); C(300, 360, 54, c); for (let k = 0; k < 3; k++) L(`M-20 ${600 + k * 34}Q210 ${440 + k * 34} 440 ${600 + k * 34}`, 10, b); },
    () => { R(0, 380, 420, 312, a); P('M0 692L210 420 420 692Z', b); C(320, 440, 46, c); },
    () => { for (let k = 0; k < 7; k++) R(0, 330 + k * 52, 420, 6 + k * 6, k % 2 ? a : b); },
    () => [90, 180, 260, 150, 300, 210, 120].forEach((h, k) => R(18 + k * 56, 640 - h, 36, h, k % 3 === 1 ? b : c)),
    () => { [210, 160, 110].forEach((r, k) => { s += `<circle cx="210" cy="600" r="${r}" fill="none" stroke="${k === 1 ? c : b}" stroke-width="30"/>`; }); C(210, 600, 56, b); },
    () => { for (let y = 0; y < 6; y++) for (let x = 0; x < 7; x++) if ((x * 3 + y * 5) % 4 < 2) R(x * 60, 330 + y * 60, 60, 60, (x + y) % 3 ? b : c); },
    () => { C(210, 480, 180, c); P('M320 340L240 510 180 450Z', b); P('M100 620L180 450 240 510Z', p.on); },
  ][p.pic]();
  return svg('0 0 420 692', `<rect width="420" height="692" fill="${p.ground}"/>${s}`, 'preserveAspectRatio="none"');
}
// Wall shapes, 200 x 200, in one quiet colour
const SHAPES = [
  '<path d="M40 0h40l40 130V0h40v200h-40L80 70v130H40z"/>',
  '<path fill-rule="evenodd" d="M100 2a98 98 0 1 0 0 196 98 98 0 0 0 0-196zm0 40a58 58 0 1 1 0 116 58 58 0 0 1 0-116z"/><circle cx="100" cy="100" r="24"/>',
  '<path d="M100 0l24 70 76 2-60 46 22 74-62-43-62 43 22-74L0 72l76-2z"/>',
  '<path d="M30 10L190 100 30 190Z"/>',
  '<path d="M75 0h50v75h75v50h-75v75H75v-75H0V75h75z"/>',
  '<path d="M10 100Q100 190 190 100" class="l" stroke-width="36"/>',
  '<rect x="5" y="30" width="190" height="124" rx="16"/><rect x="60" y="166" width="80" height="16" rx="8"/>',
  '<ellipse cx="55" cy="160" rx="40" ry="32"/><ellipse cx="155" cy="140" rx="40" ry="32"/><path d="M75 30L195 5v135h-24V50L95 66v94H75z"/>',
  '<g class="l" stroke-width="26"><path d="M10 50Q100 10 190 66"/><path d="M26 98Q100 62 174 112"/><path d="M42 146Q100 114 158 158"/></g>',
  '<path d="M20 10h170v110l-50 50h-40l-30 30v-30H20z"/>',
  '<path d="M190 10L125 125 75 75ZM10 190L75 75 125 125Z"/>',
];
const shape = (p) => svg('0 0 200 200', SHAPES[p.pic].replaceAll('class="l"', `fill="none" stroke="${p.art[0]}" stroke-linecap="round"`), `style="fill:${p.art[0]}"`);

const SCENES = {
  type: {
    name: 'Big Type', fonts: ['800 40px "MB Archivo"'], font: '"MB Archivo", system-ui, sans-serif',
    clickSelects: true, // names move under the mouse, so the first click brings one up
    build(root, apps, pals) {
      const reel = make('div', 'reel'), date = make('div'); date.id = 'date2';
      const els = apps.map((a) => { const b = cell(a, 'row'); b.textContent = a.name; return b; });
      reel.append(...els); root.append(date, reel);
      const WIDE = 1760, tall = 440, tops = []; let y = 0;
      for (const e of els) { // stretch every name to the width of the screen
        e.style.fontSize = tall + 'px';
        let lo = 62, hi = 125;
        for (let k = 0; k < 7; k++) { const m = (lo + hi) / 2; e.style.fontStretch = m + '%'; if (e.offsetWidth > WIDE) hi = m; else lo = m; }
        e.style.fontStretch = lo + '%';
        const size = Math.min(520, tall * WIDE / e.offsetWidth);
        e.style.fontSize = size + 'px'; tops.push(y); y += size;
      }
      return {
        els, bump: (i) => els[i],
        time: () => { date.textContent = new Date().toLocaleDateString([], { weekday: 'long', month: 'long', day: 'numeric' }); },
        select(i) {
          if (i === els.length) return;
          mark(els, i); els.forEach((e, k) => e.classList.toggle('past', k < i));
          root.style.setProperty('--ground', pals[i].ground); root.style.setProperty('--on', pals[i].on);
          $('#status').style.setProperty('--ground', pals[i].ground); $('#status').style.setProperty('--on', pals[i].on);
          reel.style.transform = `translateY(${140 - tops[i]}px)`;
        },
        next: (i, dx, dy, last) => i === els.length ? (dx < 0 || dy > 0 ? last : -1) : dx > 0 || i + dy < 0 ? els.length : dy && i + dy < els.length ? i + dy : -1,
      };
    },
  },
  shelf: {
    name: 'The Shelf', fonts: ['400 40px "MB Bebas Neue"', '400 40px "MB Righteous"', '400 40px "MB Fjalla One"', '600 40px "MB Oswald"', '800 40px "MB Rubik"'], radius: 5,
    build(root, apps, pals, status) {
      root.append(make('div', 'under'), make('div', 'plank'));
      const mid = make('div', 'mid'), win = make('div', 'window'), row = make('div', 'cases');
      const els = apps.map((a, i) => {
        const b = cell(a, 'case'), p = pals[i];
        b.innerHTML = cover(p); b.style.color = p.on; b.style.fontFamily = p.font;
        const s = make('span', 'spine', a.name), f = make('span', 'cover', a.name);
        s.style.fontSize = p.size + 'px'; f.style.fontSize = p.size * 1.5 + 'px';
        b.append(s, f); return b;
      });
      row.append(...els); win.append(row); mid.append(win, status); root.append(mid);
      for (const e of els) { shrink(e.children[1], 340, 30); shrink(e.children[2], 352); }
      const total = 109 * els.length - 5 + 316, extra = total > 1520 ? total - 1480 : 0; // a cut-off case at the edge shows there are more
      win.classList.toggle('long', extra > 0);
      return {
        els, bump: (i) => els[i], short: true,
        select(i) {
          mark(els, i);
          if (extra && i < els.length) row.style.transform = `translateX(${-Math.max(0, Math.min(extra, i * 109 + 210 - 740))}px)`;
        },
        next: (i, dx, dy, last) => dy ? (i === els.length ? last : els.length) : i + dx >= 0 && i + dx <= els.length ? i + dx : -1,
      };
    },
  },
  tuner: {
    name: 'The Tuner', fonts: ['400 40px "MB Hanken Grotesk"'], font: '"MB Hanken Grotesk", system-ui, sans-serif', clickSelects: true,
    build(root, apps, pals, status) {
      const mid = make('div', 'mid'), holes = make('canvas', 'holes'), dial = make('div', 'dial'), hand = make('div', 'hand'), now = make('div', 'now');
      holes.width = holes.height = 1360; dial.append(hand);
      const step = apps.length > 1 ? Math.min(45, 270 / (apps.length - 1)) : 0, angle = (i) => (i - (apps.length - 1) / 2) * step;
      const ticks = apps.map((_, i) => { const t = make('div', 'tick'); t.style.transform = `rotate(${angle(i)}deg)`; return t; });
      const els = apps.map((a, i) => {
        const b = cell(a, 'station'), r = angle(i) * Math.PI / 180, x = Math.sin(r), top = Math.abs(x) < .1;
        b.textContent = a.name;
        b.style.left = 1340 + x * 304 + 'px'; b.style.top = 490 - Math.cos(r) * 300 + 'px';
        b.style.transform = `translate(${top ? -50 : x < 0 ? -100 : 0}%,${top ? -90 : -50}%)`;
        return b;
      });
      mid.append(holes, ...ticks, dial, ...els, now, status); root.append(mid);
      els.forEach((e) => shrink(e, 230, 20));
      const shown = []; // with many apps, leave out names that would overlap; the dial still stops there
      for (const e of els) {
        const r = e.getBoundingClientRect();
        if (shown.some((o) => r.left < o.right + 4 && o.left < r.right + 4 && r.top < o.bottom && o.top < r.bottom)) e.classList.add('crowded'); else shown.push(r);
      }
      let text = '';
      return {
        els, bump: () => now, short: true, round: dial,
        time(t) { if (t !== text) punch(holes, text = t); },
        select(i) {
          mark(els, i); mark(ticks, i); if (i === els.length) return;
          hand.style.transform = `rotate(${angle(i)}deg)`;
          now.textContent = apps[i].name; now.style.fontSize = ''; shrink(now, 840);
        },
        next: (i, dx, dy, last) => i === els.length ? last : dy ? els.length : i + dx >= 0 && i + dx < els.length ? i + dx : -1,
      };
    },
  },
  wall: {
    name: 'Colour Wall', fonts: ['800 40px "MB Gabarito"'], font: '"MB Gabarito", system-ui, sans-serif',
    build(root, apps, pals, status) {
      const wall = make('div', 'blocks'), n = apps.length;
      const els = apps.map((a, i) => {
        const b = cell(a, 'block'); b.style.background = pals[i].ground; b.style.color = pals[i].on;
        b.innerHTML = shape(pals[i]); b.append(make('span', 'title', a.name)); return b;
      });
      status.classList.add('block'); $('#clock').className = 'title';
      const all = [...els, status], cols = all.length <= 6 ? 3 : 4, lines = [];
      for (let i = 0; i < all.length; i += cols) { const l = make('div', 'line'); l.append(...all.slice(i, i + cols)); lines.push(l); }
      wall.append(...lines); root.append(wall);
      els.forEach((e) => { const w = cols === 3 ? 330 : 268; shrink(e.lastChild, w, 28); e.lastChild.style.maxWidth = w + 'px'; });
      return {
        els, bump: (i) => all[i].querySelector('.title'), short: true,
        select(i) { mark(all, i); mark(lines, Math.floor(i / cols)); },
        next(i, dx, dy) {
          const r = Math.floor(i / cols), c = i % cols;
          if (dx) return c + dx < 0 || c + dx >= cols || i + dx > n ? -1 : i + dx;
          if (r + dy < 0) return n; // up from the top row reaches the clock, as in the other themes
          return (r + dy) * cols > n ? -1 : Math.min(n, i + dy * cols);
        },
        leave() { status.classList.remove('block', 'on'); $('#clock').className = ''; },
      };
    },
  },
};

// The Tuner's clock: digits made of larger holes in the speaker grille
const DIGITS = ['01110100011000110001100011000101110', '00100011000010000100001000010001110', '01110100010000100010001000100011111', '11111000100010000010000011000101110', '00010001100101010010111110001000010', '11111100001111000001000011000101110', '00110010001000011110100011000101110', '11111000010001000100010000100001000', '01110100011000101110100011000101110', '01110100011000101111000010001001100'];
function punch(canvas, text) {
  const N = 27, g = canvas.getContext('2d'), s = canvas.width / N, on = new Set();
  let x = Math.floor((N - [...text].reduce((w, c) => w + (c === ':' ? 2 : 6), -1)) / 2);
  for (const c of text) {
    if (c === ':') { on.add(x + ',12').add(x + ',14'); x += 2; continue; }
    [...DIGITS[c]].forEach((v, k) => { if (v === '1') on.add((x + k % 5) + ',' + (10 + Math.floor(k / 5))); });
    x += 6;
  }
  g.clearRect(0, 0, canvas.width, canvas.height);
  for (let r = 0; r < N; r++) for (let c = 0; c < N; c++) {
    const o = on.has(c + ',' + r);
    g.beginPath(); g.arc((c + .5) * s, (r + .5) * s, o ? 21 : 9, 0, 7); g.fillStyle = o ? '#23241f' : '#7f8279'; g.fill();
  }
}
