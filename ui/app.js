'use strict';
const $ = (s) => document.querySelector(s);
const COLS = 6;
const calm = matchMedia('(prefers-reduced-motion: reduce)');
const grid = $('#grid'), stage = $('#stage'), panel = $('#panel'), status_ = $('#status'), splash = $('#splash');
let tiles = [], lastTile = 0;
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
  $('#look .now').textContent = LOOKS[look];
  for (const b of lookButtons) b.setAttribute('aria-checked', b.dataset.look === look);
  if (look in SCENES) return enter(look);
  if (wanted) leave();
  if (document.documentElement.dataset.theme === (dark ? 'dark' : 'light')) return;
  document.documentElement.dataset.theme = dark ? 'dark' : 'light';
  for (const t of tiles) dress(t);
}
const themed = (app) => isDark() ? { ...app, ...app.dark } : app;
const scrollY_ = new Spring(0, (y) => { grid.style.transform = `translate3d(0,${y}px,0)`; }, 0.4);
const dim = new Spring(0, (v) => { $('#veil').style.opacity = v; }, 0.3);

/* ---------- The poster behind the rows ---------- */
let shown = null, posterTimer = 0, posterAt = 0;
function present(i, now) {
  clearTimeout(posterTimer);
  const t = tiles[i], wait = 140 - (performance.now() - posterAt);
  posterAt = performance.now();
  if (!now && wait > 0) { posterTimer = setTimeout(present, 140, i, true); return; } // holding a key: only draw where it stops
  if (shown === t && t.big?.isConnected) return;
  const old = shown, forward = !old || i > old.i;
  shown = t;
  t.big = document.createElement('div'); t.big.className = 'poster';
  if (t.photo) t.big.style.background = picture(t.app); else t.big.innerHTML = t.poster.art('0 0 1920 1080');
  $('#posters').append(t.big);
  while ($('#posters').children.length > 2) $('#posters').firstChild.remove();
  document.documentElement.style.setProperty('--on-poster', t.photo ? '#fff' : t.poster.on);
  const name = $('#title');
  const own = !t.photo && logo(themed(t.app), 100000, 760);
  name.style.fontSize = '';
  if (own) name.innerHTML = own; else name.textContent = t.photo ? '' : t.app.label || t.app.name;
  if (t.app.icon) name.prepend(icon(t.app));
  if (!own) for (let size = 156; size > 84 && (name.scrollWidth > name.clientWidth || name.offsetHeight > 330 * unit()); size -= 8) name.style.fontSize = size * unit() + 'px';
  if (!old || calm.matches) { while ($('#posters').children.length > 1) $('#posters').firstChild.remove(); return; }
  const last = t.big, ease = 'cubic-bezier(.16,1,.3,1)';
  last.animate([{ clipPath: forward ? 'inset(0 0 0 100%)' : 'inset(0 100% 0 0)' }, { clipPath: 'inset(0)' }], { duration: 520, easing: ease }).onfinish = () => { while (last.previousSibling) last.previousSibling.remove(); };
  name.animate([{ transform: `translateX(${(forward ? 60 : -60) * unit()}px)`, opacity: 0 }, { transform: 'none', opacity: 1 }], { duration: 420, easing: ease });
}
const icon = (app) => { const i = make('img', 'icon'); i.alt = ''; i.src = app.icon; i.onerror = () => i.remove(); return i; }; // web apps installed from the browser
const picture = (app) => `url("/art/${encodeURIComponent(app.image)}") center/cover`;

/* ---------- Clock ---------- */
function clock() {
  const now = new Date();
  $('#clock').textContent = now.toLocaleTimeString([], { hour: 'numeric', minute: '2-digit' });
  $('#date').textContent = now.toLocaleDateString([], { weekday: 'long', month: 'long', day: 'numeric' });
  applyLook();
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
function dress(t) {
  const app = themed(t.app), face = t.face;
  t.poster = poster(app, t.i);
  const name = document.createElement('span'), own = logo(app, 11000, 206);
  name.className = 'mark'; if (own) name.innerHTML = own; else name.textContent = app.label || app.name;
  if (app.icon) { name.classList.add('with-icon'); name.replaceChildren(icon(app), make('span', '', name.textContent)); }
  face.style.background = t.poster.ground; face.style.color = t.poster.on;
  face.replaceChildren(name);
  if (app.image) { // your own picture replaces the drawing once it has loaded
    if (t.photo) { face.style.background = picture(app); face.replaceChildren(); }
    else { const img = new Image(); img.onload = () => { t.photo = true; dress(t); if (!scene && lastTile === t.i) present(t.i, true); }; img.src = '/art/' + encodeURIComponent(app.image); }
  }
  if (shown === t) shown = null; // its colours may have changed
}
function makeTile(app, i) {
  const el = document.createElement('button');
  el.className = 'tile'; el.setAttribute('aria-label', app.name);
  el.innerHTML = '<span class="card"><span class="face"></span></span>';
  const card = el.firstChild, face = card.firstChild;
  const t = { el, app, i, face };
  dress(t);
  t.rest = () => { t.lift.to(0); t.press.to(0); };
  const draw = () => {
    if (!t.y) return;
    const f = t.lift.value;
    card.style.transform = `translate(${t.x.value * unit()}px,${t.y.value * unit()}px) scale(${1 + .07 * f - .05 * t.press.value})`;
    card.style.setProperty('--on', Math.max(0, Math.min(1, f)));
  };
  t.lift = new Spring(0, draw, .26); t.press = new Spring(0, draw, .2);
  t.x = new Spring(0, draw, .3, .8); t.y = new Spring(0, draw, .3, .8); // a short bump at the edges
  el.addEventListener('focus', () => select(i));
  el.addEventListener('blur', () => t.rest());
  el.addEventListener('pointermove', (e) => { if (moved(e) && document.activeElement !== el) el.focus({ preventScroll: true }); });
  el.addEventListener('pointerleave', () => t.press.to(0));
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
  present(i);
  reveal(i);
}
// Two rows fit. With more, the chosen row stays clear of both edges.
function reveal(i) {
  const u = unit(), el = tiles[i].el, box = $('#rows').clientHeight;
  const end = Math.max(0, grid.offsetTop + grid.offsetHeight - box), centre = grid.offsetTop + el.offsetTop + el.offsetHeight / 2;
  scrollY_.to(i < COLS || end < 2 ? 0 : -Math.max(0, Math.min(end, centre - box / 2)));
}

/* ---------- Open and return: the rows slide away from the poster, then come back ---------- */
let current = null, busy = ''; // busy: whatever is open, also when it has no tile
const isOpen = () => current !== null && grow.target === 1;
const grow = new Spring(0, (p) => {
  if (!current) return;
  if (!current.rect) { // Dark and Light
    const home = grow.target === 0 && p < .002;
    $('#rows').style.transform = home ? '' : `translate3d(0,${p * $('#rows').offsetHeight * 1.05}px,0)`;
    $('#bar').style.opacity = $('#date').style.opacity = home ? '' : Math.max(0, 1 - p * 2);
    if (home) current = null;
    return;
  }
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
  $('#hint').style.color = scene ? scene.pals[t.i].on : t.photo ? '#fff' : t.poster.on;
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
  if (lastTile !== t.i) select(t.i);
  present(t.i, true);
  t.press.to(0);
  current = { t };
  grow.to(1);
}
function hide() {
  $('#hint').classList.remove('on');
  if (current) { focusTile(current.t.i); grow.to(0); }
}
async function post(path, body) {
  const r = await fetch(path, { method: 'POST', headers: { 'X-Mediabox': '1' }, body: body && JSON.stringify(body) });
  if (!r.ok) throw new Error((await r.text()).trim());
  return r;
}
async function open_(t) {
  if (isOpen()) return;
  show(t);
  try { await post('/api/open/' + encodeURIComponent(t.app.id)); }
  catch (e) { hide(); toast(`${t.app.name} didn’t open. ${e.message}`); }
}
function listen() {
  let wasOpen = false;
  const events = new EventSource('/api/events');
  events.addEventListener('key', (e) => stir() || ({ left: KEYS.ArrowLeft, right: KEYS.ArrowRight, up: KEYS.ArrowUp, down: KEYS.ArrowDown, enter: press, back })[JSON.parse(e.data)]?.());
  events.addEventListener('paired', (e) => { if (panelOpen) togglePanel(false); toast(`${JSON.parse(e.data)} is now a remote`); });
  events.addEventListener('link', (e) => { stir(); if (panelOpen) togglePanel(false); toast(`Opening ${JSON.parse(e.data)} from your phone`); });
  events.onmessage = (e) => {
    const id = busy = JSON.parse(e.data);
    stir();
    if (id) { wasOpen = true; const t = tiles.find((x) => x.app.id === id); if (t) show(t); }
    else if (wasOpen) { wasOpen = false; hide(); refresh(); }
  };
  addEventListener('focus', refresh);
}
// Apps installed or removed in the browser show up as soon as you are home again.
let known = '', asking = false;
async function refresh() {
  if (asking) return;
  asking = true;
  try {
    const { apps } = await (await fetch('/api/config')).json();
    while (current && !isOpen()) await new Promise((r) => setTimeout(r, 100)); // still sliding back
    if (isOpen() || JSON.stringify(apps) === known) return;
    const at = tiles[lastTile]?.app.id, inPanel = panelOpen || document.activeElement === status_;
    clearScene(); wanted = ''; shown = null;
    fill(apps);
    lastTile = Math.max(0, tiles.findIndex((t) => t.app.id === at));
    applyLook();
    if (!wanted) { present(lastTile, true); if (!inPanel) focusTile(lastTile); }
  } catch { /* the next return home tries again */ } finally { asking = false; }
}
function fill(apps) {
  known = JSON.stringify(apps);
  tiles = apps.map(makeTile);
  grid.replaceChildren(...tiles.map((t) => t.el));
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
const subPage = () => panel.querySelector('.page:not(#menu):not([hidden])');
// The button that opens each page. The pages after the first two are in pages.js.
const PAGES = { look: 'looks', phone: 'pair', arrange: 'apps', prefs: 'settings', news: 'updates', wifi: 'wifis', sound: 'sounds', picture: 'pictures', 'saver-set': 'savers', software: 'updates' };
const LOAD = { pair: () => pairPhone() }, LEAVE = { pair: () => post('/api/remote/cancel').catch(() => {}) }; // run as a page opens and closes
const cameFrom = {}; // where you were on each page, to return there
const keyOf = (el) => el?.dataset?.key || el?.id;
function showPage(id = 'menu', returning) {
  const from = panel.querySelector('.page:not([hidden])');
  if (from.id !== id) {
    if (!returning) cameFrom[from.id] = keyOf(document.activeElement);
    LEAVE[from.id]?.();
  }
  for (const p of panel.querySelectorAll('.page')) p.hidden = p.id !== id;
  panel.scrollTop = 0;
  const was = returning && items().find((b) => keyOf(b) === cameFrom[id]);
  goTo(was || (id === 'looks' ? lookButtons.find((b) => b.dataset.look === look) : items()[id === 'settings' ? 1 : 0]));
  LOAD[id]?.(returning && cameFrom[id]);
  fitPanel();
}
const leavePage = () => showPage(subPage().dataset.parent, true);
function goTo(el) { el.focus({ preventScroll: true }); el.scrollIntoView({ block: 'nearest' }); }
// Some themes hang the menu above a button near the bottom. A tall page starts at the top instead.
function fitPanel() {
  panel.style.top = panel.style.bottom = panel.style.maxHeight = '';
  const edge = 40 * unit();
  if (!scene || look === 'type') { // below the clock: a long list scrolls
    const room = innerHeight - panel.offsetTop - edge, rows = items().map((b) => b.offsetTop + b.offsetHeight / 2);
    // Cut it through the middle of a row, so it's clear that there is more.
    panel.style.maxHeight = (panel.scrollHeight > room && rows.findLast((y) => y < room) || room) + 'px';
    return;
  }
  if (panel.offsetTop < edge || panel.offsetTop + panel.offsetHeight > innerHeight - edge) { panel.style.top = edge + 'px'; panel.style.bottom = 'auto'; }
}

/* ---------- Phone remote ---------- */
let pairTimer;
async function pairPhone() {
  clearTimeout(pairTimer);
  const box = $('#code'), help = $('#pairhelp');
  box.replaceChildren(); help.textContent = 'Getting a code…'; $('#forget').hidden = true;
  try {
    const { code, phones } = await (await post('/api/remote/pair')).json();
    if ($('#pair').hidden) return post('/api/remote/cancel');
    const n = code.length;
    let d = '';
    code.forEach((row, y) => { for (const m of row.matchAll(/1+/g)) d += `M${m.index} ${y}h${m[0].length}v1h-${m[0].length}z`; });
    box.innerHTML = `<svg viewBox="-4 -4 ${n + 8} ${n + 8}" shape-rendering="crispEdges"><path d="${d}"/></svg>`;
    help.textContent = 'Install the Media Box Remote app on your iPhone, then point its Camera at this code.';
    $('#forget').hidden = !phones;
    $('#forget span').textContent = phones === 1 ? 'Forget Paired Phone' : `Forget ${phones} Phones`;
    pairTimer = setTimeout(() => { if (!$('#pair').hidden && panelOpen) pairPhone(); }, 280000); // a code lasts five minutes
  } catch (e) { help.textContent = e.message; }
}
function togglePanel(on) {
  panelOpen = on; panel.inert = !on; status_.setAttribute('aria-expanded', on);
  if (on) panel.style.visibility = 'visible';
  if (on || subPage()) showPage('menu');
  sheet.to(on ? 1 : 0); dim.to(on ? .5 : 0);
  if (on) goTo(items()[0]); else status_.focus({ preventScroll: true });
}
function setLook(name) {
  localStorage.setItem('look', look = name);
  applyLook();
}
status_.addEventListener('click', () => togglePanel(!panelOpen));
panel.addEventListener('pointermove', (e) => { const b = e.target.closest('button'); if (moved(e) && b && !holding()) b.focus({ preventScroll: true }); });
panel.addEventListener('click', async (e) => {
  const b = e.target.closest('button'); if (!b) return;
  if (PAGES[b.id]) return showPage(PAGES[b.id]);
  if (b.classList.contains('backto')) return leavePage();
  if (b.act) return b.act(); // set in pages.js
  if (b.id === 'forget') {
    try { await post('/api/remote/forget'); leavePage(); toast('Paired phones forgotten'); } catch (err) { toast(err.message); }
    return;
  }
  if (b.dataset.look) return setLook(b.dataset.look); // stays open so you can try another
  togglePanel(false);
  try { await post('/api/power/' + b.dataset.power); } catch (err) { toast(err.message); }
});
document.addEventListener('pointerdown', (e) => { if (panelOpen && !panel.contains(e.target) && !status_.contains(e.target)) togglePanel(false); });

/* ---------- Remote, keyboard and gamepad ---------- */
function focusTile(i) {
  const t = tiles[i]; if (!t) return;
  cellOf(t).focus({ preventScroll: true });
  select(i);
}
function nudge(dx, dy) { const t = tiles[lastTile]; t.x.to(0, dx * 420); t.y.to(0, dy * 420); }
function move(dx, dy) {
  if (isOpen()) return;
  if (panelOpen) {
    const l = items(), i = l.indexOf(document.activeElement);
    if (typingMove(dx, dy) || heldMove(dy)) return;
    if (dy) goTo(l[Math.max(0, Math.min(l.length - 1, i + dy))]);
    else if (l[i]?.slide) l[i].slide(dx);
    else if (dx > 0 && PAGES[l[i]?.id]) showPage(PAGES[l[i].id]);
    else if (dx < 0 && subPage()) leavePage();
    return;
  }
  if (scene) return sceneMove(dx, dy);
  if (document.activeElement === status_) { if (dy > 0) focusTile(lastTile); return; }
  if (!document.activeElement.classList.contains('tile')) return focusTile(lastTile);
  const col = lastTile % COLS, next = lastTile + dx + dy * COLS;
  if (dy < 0 && next < 0) { tiles[lastTile].rest(); return status_.focus({ preventScroll: true }); }
  if (dx && (col + dx < 0 || col + dx >= COLS || next >= tiles.length)) return nudge(dx, 0);
  if (dy > 0 && next >= tiles.length) {
    const lastRow = Math.floor((tiles.length - 1) / COLS);
    return Math.floor(lastTile / COLS) < lastRow ? focusTile(tiles.length - 1) : nudge(0, 1);
  }
  focusTile(next);
}
function back() {
  if (isOpen()) { post('/api/home').catch(() => {}); return; }
  if (letGo()) return;
  if (panelOpen && subPage()) leavePage(); else if (panelOpen) togglePanel(false); else focusTile(0);
}
const press = () => { if (isOpen()) return; if (document.activeElement === field) submit(); else document.activeElement.click(); };
const KEYS = { ArrowLeft: () => move(-1, 0), ArrowRight: () => move(1, 0), ArrowUp: () => move(0, -1), ArrowDown: () => move(0, 1), Escape: back, Backspace: back, BrowserBack: back, GoBack: back };
addEventListener('keydown', (e) => {
  if (typed(e)) return;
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
    if (Object.values(state).some(Boolean) && stir()) for (const k in state) held[p.index + k] = Infinity; // it only woke the screen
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
addEventListener('resize', () => { if (scene) fitScene(); clearTimeout(resizeTimer); resizeTimer = setTimeout(() => { if (scene || !tiles.length) return; shown = null; present(lastTile, true); reveal(lastTile); }, 120); });
// Chrome may hand focus back to the page body when an app window closes.
addEventListener('focus', () => { if (document.activeElement === document.body) focusTile(lastTile); });
(async () => {
  clock();
  try {
    const c = await (await fetch('/api/config')).json();
    fill(c.apps);
    setUp(c);
    $('[data-power=sleep]').hidden = !c.canSleep;
    if (c.closeToReturn) $('#hint').textContent = 'Close the window to come back';
    if (c.warning) toast(c.warning);
    applyLook();
    if (!wanted) focusTile(0);
    listen();
  } catch (e) { toast('Media Box could not load your apps. ' + e.message); }
})();
