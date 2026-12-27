'use strict';
/* The screensaver: your pictures, or flat landscapes drawn here in the colours of the hour. Each
   one stays still until the next, so an old laptop can rest, and the clock changes sides. */
const saver = document.querySelector('#saver');
const HOLD = 25000;
// sky, sun or moon, then the land from far to near
const SKIES = {
  night: [['#0d1730', '#e9e4cf', ['#1b2a4e', '#152241', '#101a33', '#0a1123']], ['#141226', '#d8d2f0', ['#2a2547', '#201c39', '#17142a', '#0d0b1a']]],
  dawn: [['#f3b48c', '#fff0d2', ['#c9827d', '#9a5f73', '#664664', '#352c48']], ['#bcd3d6', '#fff5de', ['#8fb2b4', '#648d8f', '#3f6868', '#1f4041']]],
  day: [['#a9d3dc', '#fff6da', ['#7fb3ac', '#5a9484', '#38725f', '#1c4a3f']], ['#f0dcae', '#fffaf0', ['#dfae6c', '#c88748', '#9d5f33', '#653a24']]],
  dusk: [['#e8653f', '#ffd98a', ['#b8433f', '#862f43', '#552440', '#2a1730']], ['#5a3a78', '#ffb27a', ['#7a3f7c', '#58306a', '#3a2351', '#1d1433']]],
};
const between = (a, b) => a + Math.random() * (b - a);
const any = (list) => list[Math.floor(Math.random() * list.length)];

// A skyline from a few waves. "sharp" folds them into peaks.
function ridge(y, height, wave, sharp) {
  const w = [1, 2.3, 5.1, 11.7].map((f, i) => [f, between(0, 6.3), 1 / (1 + i * (sharp ? 1.2 : 2.4))]);
  let d = `M0 1080V${y}`;
  const at = [];
  for (let x = 0; x <= 1920; x += 16) {
    let h = 0;
    for (const [f, p, a] of w) { const s = Math.sin(x / wave * f + p); h += a * (sharp ? 1 - 2 * Math.abs(s) : s); }
    at.push([x, Math.round(y - h * height)]);
  }
  for (const [x, v] of at) d += `L${x} ${v}`;
  return { d: d + 'V1080Z', at };
}
const PLACES = {
  peaks: (land) => land.map((c, i) => `<path fill="${c}" d="${ridge(520 + i * 150, 170 - i * 34, 420 - i * 40, true).d}"/>`).join(''),
  dunes: (land) => land.map((c, i) => `<path fill="${c}" d="${ridge(600 + i * 125, 62 + i * 8, 520 + i * 90, false).d}"/>`).join(''),
  forest: (land) => land.map((c, i) => {
    const r = ridge(610 + i * 130, 46, 480, false), size = 40 + i * 34;
    let trees = '';
    for (let x = between(0, size); x < 1920; x += size * between(.5, 1.15)) {
      const y = r.at[Math.min(r.at.length - 1, Math.round(x / 16))][1] + 8, h = size * between(1.6, 2.7), w = h * .24;
      trees += [1, .72, .46].map((k, j) => `M${(x - w * k).toFixed()} ${(y - h * j * .27).toFixed()}L${x.toFixed()} ${(y - h * (.52 + j * .24)).toFixed()}L${(x + w * k).toFixed()} ${(y - h * j * .27).toFixed()}Z`).join('');
    }
    return `<path fill="${c}" d="${r.d}${trees}"/>`;
  }).join(''),
  sea: (land, sun, x) => `<path fill="${land[0]}" d="${ridge(600, 60, 300, true).d}"/><path fill="${land[1]}" d="M0 660H1920V1080H0Z"/>`
    + Array.from({ length: 11 }, (_, i) => { const w = between(60, 240) + i * 10; return `<rect x="${(x - w / 2 + between(-50, 50)).toFixed()}" y="${682 + i * 24}" width="${w.toFixed()}" height="${5 + i * .7}" rx="4" fill="${sun}" opacity=".75"/>`; }).join('')
    + `<path fill="${land[3]}" d="${ridge(1010, 60, 420, true).d}"/>`,
};
function landscape(hour) {
  const [sky, sun, land] = any(SKIES[hour < 6 || hour >= 21 ? 'night' : hour < 10 ? 'dawn' : hour < 17 ? 'day' : 'dusk']);
  const x = Math.round(between(500, 1500)), y = Math.round(between(210, 430)), dark = hour < 6 || hour >= 21;
  const stars = dark ? Array.from({ length: 70 }, () => `<circle cx="${between(0, 1920).toFixed()}" cy="${between(0, 560).toFixed()}" r="${between(1, 2.8).toFixed(1)}"/>`).join('') : '';
  const el = document.createElement('div');
  el.innerHTML = `<svg viewBox="0 0 1920 1080" preserveAspectRatio="xMidYMid slice" style="width:100%;height:100%;stroke:none"><rect width="1920" height="1080" fill="${sky}"/><g fill="${sun}" opacity=".8">${stars}</g><circle cx="${x}" cy="${y}" r="${dark ? 62 : 105}" fill="${sun}"/>${PLACES[any(Object.keys(PLACES))](land, sun, x)}</svg>`;
  return el;
}

const Saver = {
  on: false, list: [], next: 0,
  async start() {
    if (this.on) return;
    this.on = true;
    this.list = [];
    try { const p = await (await fetch('/api/photos')).json(); if (p.on) this.list = p.photos.map((x) => [Math.random(), x]).sort((a, b) => a[0] - b[0]).map((x) => x[1]); } catch { /* landscapes, then */ }
    if (!this.on) return;
    saver.querySelector('.frames').replaceChildren();
    await this.change(0);
    if (this.on) { this.tell(); saver.classList.add('on'); }
  },
  stop() {
    this.on = false;
    clearTimeout(this.timer);
    saver.classList.remove('on');
    saver.querySelector('.frames').replaceChildren();
  },
  tell() {
    const now = new Date();
    saver.querySelector('b').textContent = now.toLocaleTimeString([], { hour: 'numeric', minute: '2-digit' }).replace(/\s?[AP]M$/i, '');
    saver.querySelector('.time span').textContent = now.toLocaleDateString([], { weekday: 'long', month: 'long', day: 'numeric' });
  },
  async picture() {
    for (let tries = 0; tries < 5 && this.list.length; tries++) {
      const name = this.list[this.next++ % this.list.length], img = new Image();
      img.src = '/photos/' + name.split('/').map(encodeURIComponent).join('/');
      try { await img.decode(); } catch { continue; } // damaged, or taken away
      if (img.naturalHeight > img.naturalWidth) img.className = 'tall';
      return img;
    }
    return landscape(new Date().getHours());
  },
  async change(turn) {
    const el = await this.picture();
    if (!this.on) return;
    const box = saver.querySelector('.frames'), old = box.lastChild;
    box.append(el);
    this.tell();
    saver.classList.toggle('right', turn % 2 === 1);
    if (old) el.animate([{ opacity: 0 }, { opacity: 1 }], { duration: 1800, easing: 'ease-in-out' }).onfinish = () => old.remove();
    this.timer = setTimeout(() => this.change(turn + 1), HOLD);
  },
};
