'use strict';
/* The menu's pages after Appearance and Phone Remote: arranging apps, settings and typing. */
const getJSON = async (path) => { const r = await fetch(path); if (!r.ok) throw new Error((await r.text()).trim()); return r.json(); };
const listOf = (page) => $(`#${page} .list`);
const note = (page, text) => { $(`#${page} .note`).textContent = text; fitPanel(); };
const showing = (page) => panelOpen && !$('#' + page).hidden;
const sentence = (text) => text.charAt(0).toUpperCase() + text.slice(1) + (/[.!?]$/.test(text) ? '' : '.');
const TICK = '<svg class="tick-mark" viewBox="0 0 24 24" aria-hidden="true"><path d="M5 12.5l4.5 4.5L19 7.5"/></svg>';
const LOCK = '<svg viewBox="0 0 24 24" aria-hidden="true"><rect x="5.5" y="10.5" width="13" height="9" rx="2"/><path d="M8.5 10.5V8a3.5 3.5 0 0 1 7 0v2.5"/></svg>';

function row(key, name, act, more = {}) {
  const b = document.createElement('button');
  b.dataset.key = key; b.act = act;
  b.setAttribute('role', 'checked' in more ? 'menuitemradio' : 'menuitem');
  b.append(make('span', 'name', name));
  if (more.now) b.append(make('span', 'now', more.now));
  if (more.html) b.insertAdjacentHTML('beforeend', more.html);
  if ('checked' in more) { b.setAttribute('aria-checked', more.checked); b.insertAdjacentHTML('beforeend', TICK); }
  return b;
}
const heading = (text) => make('h3', '', text);
// Redraws a page's list and stays on the row you were on.
function fillList(page, rows, at) {
  const was = at || ($('#' + page).contains(document.activeElement) && keyOf(document.activeElement));
  listOf(page).replaceChildren(...rows);
  if (showing(page)) goTo(items().find((b) => was && keyOf(b) === was) || rows.find((r) => r.act) || items()[0]);
  fitPanel();
}

/* ---------- Typing: a real text box, and keys on screen for a remote ---------- */
const field = $('#field'), keysBox = $('#keys');
const LAYERS = {
  abc: ['1234567890', 'qwertyuiop', 'asdfghjkl-', 'zxcvbnm._@'],
  ABC: ['1234567890', 'QWERTYUIOP', 'ASDFGHJKL-', 'ZXCVBNM._@'],
  sym: ['1234567890', '!?#$%&*+=/', '()[]{}<>|\\', ':;\'",^~`€£'],
};
let layer = 'abc', asked = null, sending = false;
function drawKeys(at) {
  const key = (label, act, cls = '') => { const b = make('button', cls, label); b.dataset.key = 'k' + label; b.act = act; return b; };
  const flip = (to, k) => () => { layer = to; drawKeys(k); };
  keysBox.replaceChildren(
    ...LAYERS[layer].flatMap((r) => [...r]).map((c) => key(c, () => insert(c))),
    key(layer === 'ABC' ? 'abc' : 'ABC', flip(layer === 'ABC' ? 'abc' : 'ABC', 0), 'wide'),
    key(layer === 'sym' ? 'abc' : '#+=', flip(layer === 'sym' ? 'abc' : 'sym', 1), 'wide'),
    key('Space', () => insert(' '), 'wide'), key('Delete', erase, 'wide'), key(asked?.ok || 'Done', submit, 'wide'));
  if (at !== undefined) keysBox.children[40 + at].focus({ preventScroll: true });
}
function insert(c) {
  field.setRangeText(c, field.selectionStart, field.selectionEnd, 'end');
  if (layer === 'ABC') { const i = [...keysBox.children].indexOf(document.activeElement); layer = 'abc'; drawKeys(); keysBox.children[i]?.focus({ preventScroll: true }); } // one capital, as on a phone
}
function erase() {
  const s = field.selectionStart, e = field.selectionEnd;
  if (s !== e) field.setRangeText('', s, e, 'end'); else if (s) field.setRangeText('', s - 1, s, 'end');
}
// done gets the text. If it fails, the reason shows here and the text stays.
function ask({ title, value = '', hint = '', ok = 'Done', parent, done }) {
  asked = { done, ok };
  $('#typing').dataset.parent = parent;
  $('#typing .backto span').textContent = title;
  field.value = value;
  layer = 'abc'; drawKeys();
  if (showing('typing')) note('typing', hint); else { showPage('typing'); note('typing', hint); }
  field.setSelectionRange(value.length, value.length);
  keysBox.children[10].focus({ preventScroll: true });
}
async function submit() {
  if (sending || !asked) return;
  const mine = asked;
  sending = true;
  note('typing', 'One moment…');
  try { await mine.done(field.value); } catch (e) { if (asked === mine && showing('typing')) note('typing', sentence(e.message)); } finally { sending = false; }
}
LEAVE.typing = () => { asked = null; field.value = ''; };
// Handles a real keyboard while the typing page is open. True: nothing more to do.
function typed(e) {
  if (!showing('typing')) return false;
  const inField = document.activeElement === field;
  if (e.key === 'Enter' && inField) { e.preventDefault(); if (!e.repeat) submit(); return true; }
  if (inField) return !['ArrowUp', 'ArrowDown', 'Escape', 'Tab', 'BrowserBack', 'GoBack'].includes(e.key);
  if (e.key.length === 1 || e.key === 'Backspace' || e.key === 'Dead') { field.focus({ preventScroll: true }); return true; } // the letter lands in the text box
  return false;
}
function typingMove(dx, dy) {
  if (!showing('typing')) return false;
  const at = document.activeElement.getBoundingClientRect(), x = at.x + at.width / 2, y = at.y + at.height / 2;
  let best, least = Infinity;
  for (const el of [$('#typing .backto'), field, ...keysBox.children]) {
    if (el === document.activeElement) continue;
    const r = el.getBoundingClientRect();
    const along = dx ? (r.x + r.width / 2 - x) * dx : (r.y + r.height / 2 - y) * dy;
    const aside = dx ? Math.max(0, Math.abs(r.y + r.height / 2 - y) - 2) * 50 : Math.max(0, r.x - x, x - r.right);
    if (along > 2 && along + aside * 3 < least && (!dx || aside === 0)) { least = along + aside * 3; best = el; }
  }
  best?.focus({ preventScroll: true });
  return true;
}

/* ---------- Arrange Apps ---------- */
let allApps = [], held_ = null, chosen = null; // held_: the id being moved
const holding = () => held_ !== null;
const change = (m) => post('/api/apps', m);
function drawApps(at) {
  const rows = allApps.map((a) => {
    const b = row(a.id, a.name, () => holding() ? drop(a.id) : openApp(a), { now: a.hidden ? 'Hidden' : '' });
    if (a.hidden) b.classList.add('off');
    if (a.id === held_) { b.classList.add('held'); b.insertAdjacentHTML('beforeend', '<svg viewBox="0 0 24 24" aria-hidden="true"><path d="M8 9.5l4-4.5 4 4.5M8 14.5l4 4.5 4-4.5"/></svg>'); }
    return b;
  });
  fillList('apps', [...rows, row('add-site', 'Add a Website…', addSite)], at);
  $('#apps .backto span').textContent = holding() ? 'Move, then press Enter' : 'Arrange Apps';
}
async function loadApps(at) {
  try { allApps = await getJSON('/api/apps'); drawApps(at); } catch (e) { note('apps', sentence(e.message)); }
}
LOAD.apps = loadApps;
LEAVE.apps = () => { held_ = null; };
function openApp(a) {
  chosen = a;
  $('#app .backto span').textContent = a.name;
  const rows = [
    row('move', 'Move', () => { held_ = a.id; cameFrom.apps = a.id; const list = allApps; showPage('apps', true); allApps = list; drawApps(a.id); }),
    row('rename', 'Rename…', () => ask({ title: 'Rename ' + a.name, value: a.name, parent: 'app', ok: 'Save', done: async (name) => { await change({ do: 'rename', id: a.id, name }); await arranged(a.id); } })),
    a.hidden ? row('show', 'Show on Home Screen', () => alter(a, 'show')) : row('hide', 'Hide', () => alter(a, 'hide')),
  ];
  if (a.id.startsWith('site-')) rows.push(row('remove', 'Remove Website', () => alter(a, 'remove')));
  showPage('app');
  note('app', '');
  fillList('app', rows, 'move');
}
async function arranged(id) { // back to the list, with the home screen behind it up to date
  cameFrom.apps = id;
  showPage('apps', true);
  await refresh();
}
async function alter(a, what) {
  const i = allApps.findIndex((x) => x.id === a.id);
  try { await change({ do: what, id: a.id }); await arranged(what === 'remove' ? (allApps[i + 1] || allApps[i - 1])?.id : a.id); } catch (e) { note('app', sentence(e.message)); }
}
function heldMove(dy) {
  if (!holding()) return false;
  const i = allApps.findIndex((a) => a.id === held_), j = i + dy;
  if (dy && j >= 0 && j < allApps.length) { [allApps[i], allApps[j]] = [allApps[j], allApps[i]]; drawApps(held_); }
  return true;
}
async function drop(onto) { // a mouse can click the place instead
  const id = held_, i = allApps.findIndex((a) => a.id === id), j = allApps.findIndex((a) => a.id === onto);
  if (j >= 0 && j !== i) allApps.splice(j, 0, ...allApps.splice(i, 1));
  held_ = null;
  drawApps(id);
  try { await change({ do: 'order', ids: allApps.map((a) => a.id) }); await refresh(); } catch (e) { note('apps', sentence(e.message)); loadApps(id); }
}
function letGo() { if (!holding()) return false; drop(held_); return true; }
function addSite() {
  ask({ title: 'Web Address', hint: 'For example plex.tv', ok: 'Next', parent: 'apps', done: async (url) => {
    const name = await (await post('/api/site-name', { url })).json();
    ask({ title: 'Name', value: name, hint: 'How it appears on the home screen', ok: 'Add', parent: 'apps', done: async (name) => arranged(await (await change({ do: 'add', url, name })).json()) });
  } });
}

/* ---------- Wi-Fi ---------- */
const bars = (n) => `<span class="bars" aria-hidden="true">${[1, 2, 3, 4].map((i) => `<i class="${n > (i - 1) * 25 ? 'on' : ''}" style="height:calc(${i * 7} * var(--u))"></i>`).join('')}</span>`;
let wifiTurn = 0;
LOAD.wifis = async (at) => {
  const turn = ++wifiTurn;
  if (!listOf('wifis').children.length) note('wifis', 'Looking for networks…');
  for (const path of ['/api/wifi', '/api/wifi?scan']) { // what is known already, then a fresh look
    try {
      const w = await getJSON(path);
      if (turn !== wifiTurn || !showing('wifis')) return;
      if (w.state === 'none') { fillList('wifis', []); return note('wifis', 'This laptop has no Wi-Fi that works here.'); }
      if (w.state === 'off') { fillList('wifis', [row('on', 'Turn Wi-Fi On', async () => { note('wifis', 'One moment…'); try { await post('/api/wifi/on'); setTimeout(() => showing('wifis') && LOAD.wifis(), 3000); } catch (e) { note('wifis', sentence(e.message)); } })]); return note('wifis', 'Wi-Fi is off.'); }
      fillList('wifis', w.networks.map((n) => row('w' + n.name, n.name, () => joinNetwork(n), { checked: n.on, now: n.saved && !n.on ? 'Saved' : '', html: (n.locked ? LOCK : '') + bars(n.signal) })), at);
      note('wifis', w.networks.length ? '' : path.endsWith('scan') ? 'No networks found.' : 'Looking for networks…');
      $('#wifi .now').textContent = w.networks.find((n) => n.on)?.name || '';
    } catch (e) { if (turn === wifiTurn) note('wifis', sentence(e.message)); }
  }
};
LEAVE.wifis = () => { wifiTurn++; };
async function joinNetwork(n) {
  const password = (hint) => ask({ title: n.name, hint, ok: 'Join', parent: 'wifis', done: async (password) => {
    if (!password) throw new Error('type the password first');
    note('typing', 'Connecting…');
    await post('/api/wifi/join', { name: n.name, password });
    cameFrom.wifis = 'w' + n.name;
    if (showing('typing')) leavePage();
  } });
  if (n.on) return note('wifis', `You’re connected to ${n.name}.`);
  if (n.work) return note('wifis', 'This network asks for a user name too. Set it up from the normal desktop first.');
  if (n.locked && !n.saved) return password('Type the Wi-Fi password');
  wifiTurn++;
  note('wifis', `Connecting to ${n.name}…`);
  try { await post('/api/wifi/join', { name: n.name }); if (showing('wifis')) LOAD.wifis('w' + n.name); }
  catch (e) { if (!showing('wifis')) return; if (/password/.test(e.message)) password('The saved password didn’t work. Type it again'); else note('wifis', sentence(e.message)); }
}

/* ---------- Sound ---------- */
let volumeTimer;
LOAD.sounds = async (at) => {
  try {
    const s = await getJSON('/api/sound');
    if (!showing('sounds')) return;
    let level = s.muted ? 0 : Math.min(100, s.volume);
    const volume = row('volume', 'Volume', () => {});
    volume.firstChild.style.flex = 'none';
    volume.insertAdjacentHTML('beforeend', '<span class="level"><i></i></span>');
    const draw = () => { volume.querySelector('i').style.width = level + '%'; volume.setAttribute('aria-label', `Volume ${level} percent`); };
    const set = (v) => { level = Math.max(0, Math.min(100, v)); draw(); clearTimeout(volumeTimer); volumeTimer = setTimeout(() => post('/api/volume', { volume: level }).catch((e) => note('sounds', sentence(e.message))), 60); };
    volume.slide = (dx) => set(level + dx * 5);
    volume.addEventListener('click', (e) => { const r = volume.querySelector('.level').getBoundingClientRect(); if (e.detail && e.clientX >= r.x - 10) set(Math.round((e.clientX - r.x) / r.width * 20) * 5); });
    draw();
    fillList('sounds', [volume, heading('Play through'), ...s.outputs.map((o) => row('o' + o.id, o.name, async () => {
      note('sounds', '');
      try { await post('/api/sound', { id: o.id }); } catch (e) { note('sounds', sentence(e.message)); }
      LOAD.sounds('o' + o.id);
    }, { checked: o.on }))], at);
    if (!s.outputs.length) note('sounds', 'No sound outputs found.');
  } catch (e) { note('sounds', sentence(e.message)); }
};

/* ---------- Picture ---------- */
let pictureTimer;
const sizeName = (s) => { const [w, h] = s.split('x'); return `${{ '3840x2160': '4K, ', '1920x1080': '1080p, ', '1280x720': '720p, ' }[s] || ''}${w} × ${h}`; };
LOAD.pictures = async (at) => {
  clearInterval(pictureTimer); pictureTimer = 0;
  try {
    const p = await getJSON('/api/picture');
    if (!showing('pictures')) return;
    const rows = p.sizes.map((s) => row('p' + s, sizeName(s), () => s === p.size || tryPicture(s), { checked: s === p.size }));
    if (p.laptop) rows.push(row('laptop', 'Laptop Screen', async () => {
      note('pictures', '');
      try { await post('/api/picture/laptop', { id: p.laptop === 'on' ? 'off' : 'on' }); } catch (e) { return note('pictures', sentence(e.message)); }
      if (showing('pictures')) LOAD.pictures('laptop');
    }, { now: p.laptop === 'on' ? 'On' : 'Off' }));
    fillList('pictures', rows, at || 'p' + p.size);
    note('pictures', 'Smaller sizes are easier on an old laptop. Most services send 1080p or less.');
  } catch (e) { note('pictures', sentence(e.message)); }
};
async function tryPicture(size) {
  try { await post('/api/picture', { id: size }); } catch (e) { return note('pictures', sentence(e.message)); }
  let left = 14;
  const finish = (what) => async () => { clearInterval(pictureTimer); pictureTimer = 0; try { await post('/api/picture/' + what); } catch (e) { toast(sentence(e.message)); } if (showing('pictures')) LOAD.pictures(); };
  fillList('pictures', [row('keep', 'Keep ' + sizeName(size), finish('keep')), row('undo', 'Go Back', finish('undo'))], 'keep');
  const count = () => { note('pictures', `Does it look right? It goes back in ${left} second${left === 1 ? '' : 's'}.`); if (left-- <= 0) finish('undo')(); };
  count();
  pictureTimer = setInterval(count, 1000);
}
LEAVE.pictures = () => { if (pictureTimer) { clearInterval(pictureTimer); pictureTimer = 0; post('/api/picture/undo').catch(() => {}); } };

/* ---------- Screensaver ---------- */
const WAITS = { 0: 'Never', 2: 'After 2 Minutes', 5: 'After 5 Minutes', 10: 'After 10 Minutes' };
let saverWait = localStorage.getItem('saver') in WAITS ? +localStorage.getItem('saver') : 5;
const nameWait = () => { $('#saver-set .now').textContent = saverWait ? saverWait + ' min' : 'Off'; };
LOAD.savers = async (at) => {
  const p = await getJSON('/api/photos').catch(() => ({ count: 0, folder: 'Pictures' }));
  if (!showing('savers')) return;
  const show_ = (on) => async () => { try { await post('/api/photos/' + (on ? 'on' : 'off')); LOAD.savers(on ? 'mine' : 'drawn'); } catch (e) { note('savers', sentence(e.message)); } };
  fillList('savers', [
    ...Object.entries(WAITS).map(([m, name]) => row('s' + m, name, () => { localStorage.setItem('saver', saverWait = +m); nameWait(); LOAD.savers('s' + m); }, { checked: +m === saverWait })),
    heading('Show'),
    row('drawn', 'Landscapes', show_(false), { checked: !p.on }),
    row('mine', 'My Pictures', show_(true), { checked: !!p.on, now: p.count ? String(p.count) : 'None yet' }),
    row('try', 'Preview', () => Saver.start()),
  ], at || 's' + saverWait);
  note('savers', p.count ? '' : `To use your own, put them in the ${p.folder} folder from the normal desktop.`);
};
let stirred = performance.now();
function stir() { stirred = performance.now(); if (!Saver.on) return false; Saver.stop(); return true; } // true: it only woke the screen
for (const type of ['keydown', 'pointerdown', 'wheel', 'click']) addEventListener(type, (e) => {
  const woke = stir();
  if (woke && type === 'pointerdown') wokeAt = performance.now(); // the click that follows is part of waking
  if (woke || (type === 'click' && performance.now() - wokeAt < 600)) { e.preventDefault(); e.stopImmediatePropagation(); }
}, { capture: true, passive: false });
let wokeAt = -1e9, sx = -1, sy = -1;
addEventListener('pointermove', (e) => { const far = Math.hypot(e.clientX - sx, e.clientY - sy); if (sx < 0 || far > 6) { if (sx >= 0) stir(); sx = e.clientX; sy = e.clientY; } }, true);
setInterval(() => {
  if (saverWait && !Saver.on && !busy && !current && !showing('pair') && document.hasFocus() && !document.hidden && performance.now() - stirred > saverWait * 60000) Saver.start();
}, 5000);

/* ---------- Software Update ---------- */
let updateTimer;
function drawUpdate(u, checking) {
  $('#news').hidden = !u.latest || u.state === 'done';
  $('#news b').textContent = u.latest ? `Update to ${u.latest}` : '';
  $('#software .now').textContent = u.latest || u.current;
  if (!showing('updates')) return;
  const run = u.state === 'running', done = u.state === 'done';
  fillList('updates', run || done || checking ? [] : [u.latest
    ? row('get', `Update to ${u.latest}`, async () => { await post('/api/update').catch((e) => note('updates', sentence(e.message))); watchUpdate(); })
    : row('check', 'Check Now', () => { drawUpdate(u, true); watchUpdate('?now'); })]);
  note('updates', done ? (kiosk ? 'Updated. Media Box is starting again…' : 'Updated. Close Media Box and open it again to use the new version.')
    : run ? `Updating to ${u.latest}. This takes a few minutes. You can keep using Media Box.`
    : checking ? 'Checking…' : u.message ? sentence(u.message) : u.latest ? `You have ${u.current}.` : `${u.current} is the newest version.`);
}
async function watchUpdate(query = '') {
  clearTimeout(updateTimer);
  try {
    const u = await getJSON('/api/update' + query);
    drawUpdate(u);
    if (u.state === 'running') updateTimer = setTimeout(watchUpdate, 2000);
  } catch (e) { note('updates', sentence(e.message)); }
}
LOAD.updates = () => { if (!listOf('updates').children.length) note('updates', 'Checking…'); watchUpdate(); };

/* ---------- What this computer can do ---------- */
let kiosk = false;
function setUp(c) {
  kiosk = c.kiosk;
  for (const what of ['wifi', 'sound', 'picture', 'terminal']) $('#' + what).hidden = !c.can[what];
  $('#software').hidden = !c.can.update;
  $('#terminal').act = async () => { togglePanel(false); try { await post('/api/terminal'); } catch (e) { toast(sentence(e.message)); } };
  nameWait();
  if (c.can.update) { watchUpdate(); setInterval(watchUpdate, 3600000); }
  const before = localStorage.getItem('version');
  if (before && before !== c.version) toast(`Media Box is now version ${c.version}`);
  localStorage.setItem('version', c.version);
}
