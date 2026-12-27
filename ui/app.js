'use strict';
const $ = (s) => document.querySelector(s);
const COLS = 5;
const calm = matchMedia('(prefers-reduced-motion: reduce)');
const grid = $('#grid'), stage = $('#stage'), panel = $('#panel'), status_ = $('#status'), splash = $('#splash');
let tiles = [], lastTile = 0, sky = '';
const unit = () => Math.min(innerWidth / 1920, innerHeight / 1080);

/* ---------- Springs: interruptible, keep their velocity, sleep when settled ---------- */
const awake = new Set();
let last = 0;
class Spring {
  constructor(value, apply, response = 0.35, damping = 1) {
    Object.assign(this, { value, target: value, v: 0, apply, response, damping });
  }
  to(target, kick = 0) {
    this.target = target;
    if (calm.matches) { this.value = target; this.v = 0; this.apply(target); return; }
    this.v += kick;
    if (!awake.size) { last = performance.now(); requestAnimationFrame(tick); }
    awake.add(this);
  }
  set(value) { this.value = this.target = value; this.v = 0; this.apply(value); }
  step(dt) {
    const k = (2 * Math.PI / this.response) ** 2, c = 4 * Math.PI * this.damping / this.response;
    this.v += (k * (this.target - this.value) - c * this.v) * dt;
    this.value += this.v * dt;
    const eps = Math.max(1e-4, Math.abs(this.target) * 1e-4);
    if (Math.abs(this.v) < eps * 20 && Math.abs(this.target - this.value) < eps) {
      this.value = this.target; this.v = 0; awake.delete(this);
    }
    this.apply(this.value);
  }
}
function tick(now) {
  let dt = Math.min(0.05, (now - last) / 1000);
  last = now;
  const n = Math.max(1, Math.ceil(dt / 0.004));
  for (const s of [...awake]) for (let i = 0; i < n && awake.has(s); i++) s.step(dt / n);
  if (awake.size) requestAnimationFrame(tick);
}

/* ---------- Wallpaper: painted once, then left alone so an old GPU can rest ---------- */
const SKIES = {
  dawn:  { sky: ['#4b5f9e', '#c98aa6', '#ffd0a1'], sun: [.68, .56, '#fff0d0'], near: '#2a2549', far: '#d79aa0' },
  day:   { sky: ['#2f7fd6', '#7fbcf0', '#dcefFA'], sun: [.74, .22, '#ffffff'], near: '#123a5c', far: '#a9cfe8' },
  dusk:  { sky: ['#2a2c6b', '#b5557f', '#ffa66b'], sun: [.7, .58, '#ffe0a8'], near: '#1b1438', far: '#c9688a' },
  night: { sky: ['#070b22', '#16245a', '#3c4f92'], sun: [.74, .2, '#dfe8ff'], near: '#060a1c', far: '#33478a' },
};
const DARK_SKIES = {
  dawn:  { sky: ['#07070d', '#1d1522', '#4a2a2e'], sun: [.68, .56, '#d99a7c'], near: '#040407', far: '#2b1d26' },
  day:   { sky: ['#05080d', '#0c1a28', '#1d3a4f'], sun: [.74, .22, '#a9c6da'], near: '#030507', far: '#152735' },
  dusk:  { sky: ['#06060e', '#1f1128', '#54263a'], sun: [.7, .58, '#e08a68'], near: '#040308', far: '#2c1730' },
  night: { sky: ['#000003', '#060a18', '#111a33'], sun: [.74, .2, '#c3cee6'], near: '#010103', far: '#0e1630' },
};

/* ---------- Appearance: dark unless changed in the menu ---------- */
const LOOKS = { dark: 'Dark', light: 'Light', auto: 'Automatic' }; // automatic: dark from 5 pm to 9 am
for (const k in SCENES) LOOKS[k] = SCENES[k].name; // the themes in themes.js
const lookButtons = Object.entries(LOOKS).map(([id, name]) => {
  const b = document.createElement('button');
  b.dataset.look = id; b.setAttribute('role', 'menuitemradio');
  b.innerHTML = '<i class="swatch"></i><span></span><svg class="tick-mark" viewBox="0 0 24 24" aria-hidden="true"><path d="M5 12.5l4.5 4.5L19 7.5"/></svg>';
  b.children[1].textContent = name;
  return b;
});
$('#looks').append(...lookButtons);
const query = new URLSearchParams(location.search);
let look = [query.get('theme'), localStorage.getItem('look')].find((x) => x in LOOKS) || 'dark';
const isDark = () => document.documentElement.dataset.theme === 'dark';
function applyLook() {
  const h = new Date().getHours(), dark = look !== 'light' && (look !== 'auto' || h < 9 || h >= 17);
  $('#lookname').textContent = LOOKS[look];
  for (const b of lookButtons) b.setAttribute('aria-checked', b.dataset.look === look);
  if (look in SCENES) { enter(look); return false; }
  if (wanted) { leave(); sky = ''; }
  if (document.documentElement.dataset.theme === (dark ? 'dark' : 'light')) return false;
  document.documentElement.dataset.theme = dark ? 'dark' : 'light';
  for (const t of tiles) dress(t.face, t.app);
  return true;
}
const themed = (app) => isDark() ? { ...app, ...app.dark } : app;
function repaint(name) { // cross-fade from the old wallpaper
  const c = $('#wall');
  if (sky) {
    const old = document.createElement('canvas');
    old.width = c.width; old.height = c.height; old.style.cssText = 'position:fixed;inset:0;width:100%;height:100%';
    old.getContext('2d').drawImage(c, 0, 0); c.after(old);
    old.offsetWidth; old.classList.add('fading');
    setTimeout(() => old.remove(), 700);
  }
  paint(sky = name);
}
const phase = (h) => h < 5 || h >= 21 ? 'night' : h < 9 ? 'dawn' : h < 17 ? 'day' : 'dusk';
const mix = (a, b, t) => {
  const p = (c, i) => parseInt(c.slice(1 + i * 2, 3 + i * 2), 16);
  return `rgb(${[0, 1, 2].map((i) => Math.round(p(a, i) + (p(b, i) - p(a, i)) * t))})`;
};
function paint(name) {
  const c = $('#wall'), g = c.getContext('2d'), s = (isDark() ? DARK_SKIES : SKIES)[name];
  const w = c.width = Math.min(1920, innerWidth * devicePixelRatio), h = c.height = Math.round(w * innerHeight / innerWidth);
  const sky = g.createLinearGradient(0, 0, 0, h * .75);
  s.sky.forEach((x, i) => sky.addColorStop(i / 2, x));
  g.fillStyle = sky; g.fillRect(0, 0, w, h);
  let seed = 7;
  const rnd = () => (seed = (seed * 16807) % 2147483647) / 2147483647;
  if (name === 'night') for (let i = 0; i < 260; i++) {
    g.fillStyle = `rgba(255,255,255,${.15 + rnd() * .6})`;
    g.beginPath(); g.arc(rnd() * w, rnd() * h * .55, (.4 + rnd() * .9) * w / 1920, 0, 7); g.fill();
  }
  const [sx, sy, sc] = s.sun, glow = g.createRadialGradient(w * sx, h * sy, 0, w * sx, h * sy, w * .42);
  glow.addColorStop(0, sc + 'cc'); glow.addColorStop(.12, sc + '66'); glow.addColorStop(1, sc + '00');
  g.fillStyle = glow; g.fillRect(0, 0, w, h);
  g.fillStyle = sc; g.beginPath(); g.arc(w * sx, h * sy, w * .021, 0, 7); g.fill();
  const layers = 6;
  for (let l = 0; l < layers; l++) {
    const t = l / (layers - 1), base = h * (.6 + t * .33), amp = h * (.13 - t * .045);
    const a = rnd() * 9, b = rnd() * 9, d = rnd() * 9;
    const y = (x) => base - amp * (.55 * Math.sin(x * (3 + t * 2) + a) + .3 * Math.sin(x * 7.3 + b) + .1 * Math.sin(x * 17 + d) + .035 * Math.sin(x * 41 + a));
    const fill = g.createLinearGradient(0, base - amp, 0, base + h * .22);
    fill.addColorStop(0, mix(s.far, s.near, t)); fill.addColorStop(1, mix(s.far, s.near, Math.max(0, t - .22)));
    g.fillStyle = fill; g.beginPath(); g.moveTo(0, h);
    for (let x = 0; x <= 240; x++) g.lineTo(x / 240 * w, y(x / 240));
    g.lineTo(w, h); g.fill();
  }
  // The dock's glass is a blurred copy, far cheaper than live backdrop blur.
  const b = $('#blur'), bg = b.getContext('2d');
  b.width = 480; b.height = Math.round(480 * h / w);
  bg.filter = 'blur(14px) saturate(1.1)'; bg.drawImage(c, -20, -20, b.width + 40, b.height + 40);
  place();
}
function place() {
  const d = $('#dock');
  Object.assign($('#blur').style, { width: innerWidth + 'px', height: innerHeight + 'px', left: -(stage.offsetLeft + d.offsetLeft) + 'px', top: -d.offsetTop + 'px' });
  scrollY_.apply(scrollY_.value);
}
const scrollY_ = new Spring(0, (y) => {
  stage.style.transform = `translate3d(0,${y}px,0)`;
  $('#blur').style.transform = `translate3d(0,${-y}px,0)`; // glass stays fixed to the wallpaper
}, 0.45);
const dim = new Spring(0, (v) => { $('#dim').style.opacity = v; $('#blur').style.opacity = 1 - v; }, 0.4);

/* ---------- Clock ---------- */
const skyNow = () => query.get('sky') in SKIES ? query.get('sky') : phase(new Date().getHours());
function clock() {
  const now = new Date(), h = now.getHours();
  $('#clock').textContent = now.toLocaleTimeString([], { hour: 'numeric', minute: '2-digit' });
  $('#date').textContent = now.toLocaleDateString([], { weekday: 'long', month: 'long', day: 'numeric' });
  $('#greeting').textContent = h < 5 ? 'Good night' : h < 12 ? 'Good morning' : h < 18 ? 'Good afternoon' : 'Good evening';
  const p = skyNow();
  if ((applyLook() || p !== sky) && !(look in SCENES)) repaint(p);
  tellTime();
  setTimeout(clock, 60000 - now % 60000 + 20);
}

/* ---------- The themes in themes.js. The tiles above stay as they are, hidden. ---------- */
const root = $('#scene');
let scene = null, wanted = ''; // wanted: the theme being shown, or loading
const cellOf = (t) => scene ? scene.els[t.i] : t.el;
function tellTime() {
  if (!scene) return;
  const now = new Date(), half = new Intl.DateTimeFormat([], { hour: 'numeric' }).resolvedOptions().hour12;
  const short = now.toLocaleTimeString('en', { hour: 'numeric', minute: '2-digit', hourCycle: half ? 'h12' : 'h23' }).replace(/[^\d:]/g, '');
  $('#clock').textContent = scene.short ? short : now.toLocaleTimeString([], { hour: 'numeric', minute: '2-digit' });
  scene.time?.(short);
}
function fitScene() {
  const u = unit();
  Object.assign(root.style, { width: innerWidth / u + 'px', height: innerHeight / u + 'px', transform: `scale(${u})` });
}
async function enter(name) {
  if (!tiles.length) document.documentElement.dataset.scene = name; // the apps are still loading
  if (wanted === name || !tiles.length) return;
  wanted = name;
  const def = SCENES[name];
  await Promise.all(def.fonts.map((f) => document.fonts.load(f).catch(() => {})));
  if (wanted !== name) return; // changed again while the fonts loaded
  const was = document.activeElement;
  clearScene();
  document.documentElement.dataset.scene = name;
  document.documentElement.dataset.theme = 'dark';
  fitScene();
  const apps = tiles.map((t) => t.app), pals = apps.map(palette);
  scene = { ...def, pals, ...def.build(root, apps, pals, status_) };
  scene.els.forEach((el, i) => {
    el.addEventListener('focus', () => select(i));
    if (def.clickSelects) el.addEventListener('mousedown', (e) => e.preventDefault());
    else el.addEventListener('pointermove', (e) => { if (moved(e) && !panelOpen && !isOpen() && document.activeElement !== el) focusTile(i); });
    el.addEventListener('click', () => { if (def.clickSelects && lastTile !== i) focusTile(i); else open_(tiles[i]); });
  });
  tellTime();
  scene.select(lastTile);
  if (!panelOpen) focusTile(lastTile); else if (was !== document.activeElement) was.focus({ preventScroll: true });
}
function clearScene() {
  if (!scene) return;
  scene.leave?.();
  $('#bar').append(status_); status_.removeAttribute('style');
  root.replaceChildren(); root.removeAttribute('style');
  scene = null;
}
function leave() {
  clearScene(); wanted = '';
  delete document.documentElement.dataset.scene; delete document.documentElement.dataset.theme;
  $('#clock').textContent = new Date().toLocaleTimeString([], { hour: 'numeric', minute: '2-digit' });
  if (!panelOpen && tiles.length) focusTile(lastTile);
}
function sceneMove(dx, dy) {
  const at = document.activeElement, n = tiles.length;
  if (at !== status_ && !at.classList.contains('cell')) return focusTile(lastTile);
  const i = at === status_ ? n : lastTile, to = scene.next(i, dx, dy, lastTile);
  if (to === n) return status_.focus({ preventScroll: true });
  if (to >= 0) return focusTile(to);
  if (i < n && !calm.matches) scene.bump(i).animate([{}, { translate: `${dx * 16}px ${dy * 12}px` }, {}], { duration: 260, easing: 'ease-out' }); // nothing further that way
}
status_.addEventListener('focus', () => scene?.select(tiles.length));

/* ---------- Tiles ---------- */
function dress(el, plain) {
  const app = themed(plain);
  el.style.background = app.background || '#2b2f3f';
  el.style.backgroundSize = 'cover';
  el.replaceChildren();
  if (app.image) { el.style.backgroundImage = `url("/art/${encodeURIComponent(app.image)}")`; el.style.backgroundPosition = 'center'; return; }
  const m = document.createElement('span');
  m.className = 'mark ' + (app.style || '');
  m.style.color = app.color || '#fff';
  m.textContent = app.label || app.name;
  el.append(m);
}
function makeTile(app, i) {
  const el = document.createElement('button');
  el.className = 'tile'; el.setAttribute('aria-label', app.name);
  el.innerHTML = '<span class="card"><span class="shadow"></span><span class="face"></span><span class="sheen"></span></span><span class="name"></span>';
  const [card, shadow, face, sheen] = ['.card', '.shadow', '.face', '.sheen'].map((s) => el.querySelector(s));
  const name = el.querySelector('.name');
  name.textContent = app.name;
  dress(face, app);
  const t = { el, app, i, face };
  t.rest = () => { t.lift.to(0); t.press.to(0); t.x.to(0); t.y.to(0); };
  const draw = () => {
    if (!t.y) return;
    const f = t.lift.value, press = t.press.value;
    card.style.transform = `rotateX(${t.x.value}deg) rotateY(${t.y.value}deg) scale(${1 + .13 * f - .06 * press})`;
    shadow.style.opacity = Math.max(0, Math.min(1, f));
    sheen.style.opacity = Math.max(0, Math.min(1, f));
    sheen.style.setProperty('--sx', t.y.value * 3 + '%');
    sheen.style.setProperty('--sy', -38 - t.x.value * 3 + '%');
    name.style.opacity = i < COLS ? 0 : Math.max(0, f);
  };
  t.lift = new Spring(0, draw, .32); t.press = new Spring(0, draw, .2);
  t.x = new Spring(0, draw, .5, .8); t.y = new Spring(0, draw, .5, .8);
  el.addEventListener('focus', () => select(i));
  el.addEventListener('blur', () => t.rest());
  el.addEventListener('pointermove', (e) => { // tilt towards the pointer
    if (!moved(e)) return;
    if (document.activeElement !== el) el.focus({ preventScroll: true });
    const r = el.getBoundingClientRect();
    t.y.to(((e.clientX - r.left) / r.width - .5) * 14); t.x.to(-((e.clientY - r.top) / r.height - .5) * 12);
  });
  el.addEventListener('pointerleave', () => { t.x.to(0); t.y.to(0); });
  el.addEventListener('pointerdown', () => t.press.to(1));
  el.addEventListener('pointerup', () => t.press.to(0));
  el.addEventListener('click', () => open_(t));
  return t;
}
// A resting mouse must not steal focus when tiles scroll beneath it.
let mx = -1, my = -1;
function moved(e) { const m = e.clientX !== mx || e.clientY !== my; mx = e.clientX; my = e.clientY; return m; }

// Lowers the other tiles itself: blur events don't fire while the window is unfocused.
function select(i) {
  lastTile = i;
  if (scene) return scene.select(i);
  for (const t of tiles) if (t.i !== i) t.rest();
  tiles[i].lift.to(1);
  reveal(i);
}
function reveal(i) {
  const row = Math.floor(i / COLS), u = unit();
  if (row === 0) { scrollY_.to(0); dim.to(0); return; }
  const el = tiles[i].el, centre = grid.offsetTop + el.offsetTop + el.offsetHeight / 2;
  const end = grid.offsetTop + grid.offsetHeight + 60 * u - innerHeight;
  scrollY_.to(-Math.max(0, Math.min(end, centre - innerHeight * .6)));
  dim.to(.28);
}

/* ---------- Open and return: the tile grows into the app, then shrinks back ---------- */
let current = null;
const isOpen = () => current !== null && grow.target === 1;
const grow = new Spring(0, (p) => {
  if (!current) return;
  const r = current.rect, q = Math.max(0, Math.min(1, p)), W = innerWidth, H = innerHeight;
  const sx = (r.width + (W - r.width) * q) / W, sy = (r.height + (H - r.height) * q) / H;
  splash.style.transform = `translate(${r.left * (1 - q)}px,${r.top * (1 - q)}px) scale(${sx},${sy})`;
  splash.style.borderRadius = `${current.radius * (1 - q) / sx}px / ${current.radius * (1 - q) / sy}px`;
  if (scene) splash.firstChild.style.opacity = Math.max(0, q * 2 - 1); // the name would look squashed any earlier
  splash.style.opacity = Math.min(1, q * 12);
  if (grow.target === 0 && q < .002) { splash.style.display = 'none'; current = null; }
}, .42);
function show(t) {
  if (isOpen()) return;
  $('#hint').style.color = scene ? scene.pals[t.i].on : themed(t.app).color || '#fff';
  $('#hint').classList.add('on');
  if (current?.t === t) { grow.to(1); return; } // caught while closing: turn around from here
  if (scene) {
    const p = scene.pals[t.i], from = scene.round || cellOf(t), rect = from.getBoundingClientRect();
    if (lastTile !== t.i) scene.select(lastTile = t.i);
    current = { t, rect, radius: scene.round ? rect.width / 2 : (scene.radius || 0) * unit() };
    const m = make('span', 'big', t.app.name);
    Object.assign(m.style, { color: p.on, fontFamily: scene.font || p.font, fontWeight: 800, fontSize: Math.min(220, 2600 / t.app.name.length) * unit() + 'px' });
    splash.style.background = p.ground; splash.replaceChildren(m); splash.style.display = 'grid';
    grow.set(0.001); grow.to(1);
    return;
  }
  t.lift.set(0); t.x.set(0); t.y.set(0);
  current = { t, rect: t.el.getBoundingClientRect(), radius: 26 * unit() };
  t.lift.set(1);
  dress(splash, t.app);
  const mark = splash.querySelector('.mark');
  if (mark) mark.style.zoom = innerWidth / current.rect.width;
  splash.style.display = 'grid';
  grow.set(0.001); grow.to(1);
}
function hide() {
  $('#hint').classList.remove('on');
  if (current) { focusTile(current.t.i); grow.to(0); }
}
async function post(path) {
  const r = await fetch(path, { method: 'POST', headers: { 'X-Mediabox': '1' } });
  if (!r.ok) throw new Error((await r.text()).trim());
}
async function open_(t) {
  if (isOpen()) return;
  show(t);
  try { await post('/api/open/' + encodeURIComponent(t.app.id)); }
  catch (e) { hide(); toast(`${t.app.name} didn’t open. ${e.message}`); }
}
function listen() {
  let wasOpen = false;
  new EventSource('/api/events').onmessage = (e) => {
    const id = JSON.parse(e.data);
    if (id) { wasOpen = true; const t = tiles.find((x) => x.app.id === id); if (t) show(t); }
    else if (wasOpen) { wasOpen = false; hide(); }
  };
}
let toastTimer;
function toast(text) {
  const el = $('#toast'); el.textContent = text; el.classList.add('on');
  clearTimeout(toastTimer); toastTimer = setTimeout(() => el.classList.remove('on'), 6000);
}

/* ---------- Power panel ---------- */
let panelOpen = false;
const sheet = new Spring(0, (p) => {
  panel.style.opacity = Math.max(0, Math.min(1, p));
  panel.style.transform = `scale(${.8 + .2 * p})`;
  panel.style.visibility = panelOpen || p > .01 ? 'visible' : 'hidden'; // hiding it for even one frame drops the focus
}, .3);
const items = () => [...panel.querySelectorAll('.page:not([hidden]) button:not([hidden])')];
const inLooks = () => !$('#looks').hidden;
function showLooks(on) {
  $('#looks').hidden = !on; $('#menu').hidden = on;
  (on ? lookButtons.find((b) => b.dataset.look === look) : $('#look')).focus({ preventScroll: true });
}
function togglePanel(on) {
  panelOpen = on; panel.inert = !on; status_.setAttribute('aria-expanded', on);
  if (on) { panel.style.visibility = 'visible'; $('#looks').hidden = true; $('#menu').hidden = false; }
  sheet.to(on ? 1 : 0); dim.to(on ? .45 : 0);
  (on ? items()[0] : status_).focus({ preventScroll: true });
}
function setLook(name) {
  localStorage.setItem('look', look = name);
  if (applyLook()) repaint(skyNow());
}
status_.addEventListener('click', () => togglePanel(!panelOpen));
panel.addEventListener('pointermove', (e) => { const b = e.target.closest('button'); if (b && moved(e)) b.focus(); });
panel.addEventListener('click', async (e) => {
  const b = e.target.closest('button'); if (!b) return;
  if (b.id === 'look') return showLooks(true);
  if (b.id === 'lookback') return showLooks(false);
  if (b.dataset.look) return setLook(b.dataset.look); // stays open so you can try another
  togglePanel(false);
  try { await post('/api/power/' + b.dataset.power); } catch (err) { toast(err.message); }
});
document.addEventListener('pointerdown', (e) => { if (panelOpen && !panel.contains(e.target) && !status_.contains(e.target)) togglePanel(false); });

/* ---------- Remote, keyboard and gamepad ---------- */
function focusTile(i, dx = 0, dy = 0) {
  const t = tiles[i]; if (!t) return;
  cellOf(t).focus({ preventScroll: true });
  select(i);
  if (scene) return;
  t.y.to(0, dx * 110); t.x.to(0, -dy * 90); // the tile leans in the direction you moved
}
function nudge(dx, dy) { const t = tiles[lastTile]; t.y.to(0, dx * 150); t.x.to(0, -dy * 120); }
function move(dx, dy) {
  if (isOpen()) return;
  if (panelOpen) {
    const l = items(), i = l.indexOf(document.activeElement);
    if (dy) l[Math.max(0, Math.min(l.length - 1, i + dy))].focus();
    else if (dx > 0 && l[i]?.id === 'look') showLooks(true);
    else if (dx < 0 && inLooks()) showLooks(false);
    return;
  }
  if (scene) return sceneMove(dx, dy);
  if (document.activeElement === status_) { if (dy > 0) focusTile(lastTile, 0, 1); return; }
  if (!document.activeElement.classList.contains('tile')) return focusTile(lastTile);
  const col = lastTile % COLS, next = lastTile + dx + dy * COLS;
  if (dy < 0 && next < 0) { tiles[lastTile].rest(); return status_.focus({ preventScroll: true }); }
  if (dx && (col + dx < 0 || col + dx >= COLS || next >= tiles.length)) return nudge(dx, 0);
  if (dy > 0 && next >= tiles.length) {
    const lastRow = Math.floor((tiles.length - 1) / COLS);
    return Math.floor(lastTile / COLS) < lastRow ? focusTile(tiles.length - 1, 0, 1) : nudge(0, 1);
  }
  focusTile(next, dx, dy);
}
function back() {
  if (isOpen()) { post('/api/home').catch(() => {}); return; }
  if (panelOpen && inLooks()) showLooks(false); else if (panelOpen) togglePanel(false); else focusTile(0);
}
const press = () => { if (!isOpen()) document.activeElement.click(); };
const KEYS = { ArrowLeft: () => move(-1, 0), ArrowRight: () => move(1, 0), ArrowUp: () => move(0, -1), ArrowDown: () => move(0, 1), Escape: back, Backspace: back, BrowserBack: back, GoBack: back };
addEventListener('keydown', (e) => {
  if (e.key === 'Tab') return e.preventDefault();
  if ((e.key === 'Enter' || e.key === ' ') && (e.repeat || isOpen())) return e.preventDefault();
  if (KEYS[e.key]) { e.preventDefault(); KEYS[e.key](); }
});
addEventListener('contextmenu', (e) => e.preventDefault());
let padLoop = 0;
const held = {};
function pads() {
  padLoop = 0;
  const all = navigator.getGamepads().filter(Boolean); if (!all.length) return;
  if (document.hasFocus()) for (const p of all) {
    const b = (i) => p.buttons[i]?.pressed, now = performance.now();
    const state = { l: b(14) || p.axes[0] < -.6, r: b(15) || p.axes[0] > .6, u: b(12) || p.axes[1] < -.6, d: b(13) || p.axes[1] > .6, a: b(0), b: b(1) };
    const act = { l: () => move(-1, 0), r: () => move(1, 0), u: () => move(0, -1), d: () => move(0, 1), a: press, b: back };
    for (const k in state) {
      const id = p.index + k;
      if (!state[k]) { held[id] = 0; continue; }
      if (!held[id]) { act[k](); held[id] = now + 420; }
      else if (now > held[id] && 'lrud'.includes(k)) { act[k](); held[id] = now + 130; }
    }
  }
  padLoop = setTimeout(pads, 16);
}
addEventListener('gamepadconnected', () => { if (!padLoop) pads(); });

/* ---------- Start ---------- */
let resizeTimer;
addEventListener('resize', () => { if (scene) fitScene(); clearTimeout(resizeTimer); resizeTimer = setTimeout(() => { if (scene) return; paint(sky); reveal(lastTile); }, 120); });
// Chrome may hand focus back to the page body when an app window closes.
addEventListener('focus', () => { if (document.activeElement === document.body) focusTile(lastTile); });
(async () => {
  clock();
  try {
    const c = await (await fetch('/api/config')).json();
    tiles = c.apps.map(makeTile);
    grid.append(...tiles.map((t) => t.el));
    $('#exit').hidden = c.kiosk;
    if (c.warning) toast(c.warning);
    applyLook();
    if (!wanted) focusTile(0);
    listen();
  } catch (e) { toast('Media Box could not load your apps. ' + e.message); }
})();
