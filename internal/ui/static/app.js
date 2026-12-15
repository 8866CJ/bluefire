// Bluefire builder. No dependencies. The document being edited is a plain
// object with the same shape as the YAML; the local server renders, validates
// and previews it. Every change is saved to localStorage immediately and to a
// draft file on disk shortly after, so a reload never loses work.
'use strict';
const KEY = 'bluefire.builder.draft.v1';
const S = { doc: null, types: [], tab: 'Basics', res: null, seed: '', saved: '' };
const TABS = ['Basics', 'People', 'Requirements', 'Checks', 'Pools & groups', 'Variables', 'Engine', 'Plan', 'README', 'Answer key', 'YAML'];
const $ = (id) => document.getElementById(id);

function blank() {
  return { bluefire: 1, id: 'my-scenario', name: 'My Scenario', target: { os: 'ubuntu', versions: ['22.04'] }, difficulty: 'easy', seed: 1,
    story: { company: '', text: '' }, you: { name: 'kestrel' }, users: { admins: [], standard: [] }, services: { critical: [] },
    software: { required: [], authorized_tools: [] }, checks: [] };
}

function el(tag, attrs, ...kids) {
  const e = document.createElement(tag);
  for (const [k, v] of Object.entries(attrs || {})) {
    if (k.startsWith('on')) e.addEventListener(k.slice(2), v);
    else if (k === 'class') e.className = v;
    else if (v === true) e.setAttribute(k, '');
    else if (v !== false && v != null) e.setAttribute(k, v);
  }
  for (const k of kids.flat()) if (k != null) e.append(k.nodeType ? k : document.createTextNode(k));
  return e;
}

// ---- persistence and validation ----
let tSave, tCheck;
function changed(structural) {
  try { localStorage.setItem(KEY, JSON.stringify({ doc: S.doc, tab: S.tab, seed: S.seed })); } catch (e) { /* private mode: the disk draft still works */ }
  clearTimeout(tSave); tSave = setTimeout(saveDraft, 800);
  clearTimeout(tCheck); tCheck = setTimeout(validate, 350);
  if (structural) render();
}
async function saveDraft() {
  try {
    await fetch('/api/draft', { method: 'PUT', body: JSON.stringify({ doc: S.doc, tab: S.tab, seed: S.seed }) });
    S.saved = new Date().toLocaleTimeString(); status();
  } catch (e) { S.saved = 'not saved to disk (server stopped?)'; status(); }
}
function prune(v) { // drop empty strings, arrays and objects so half-filled forms give clear "missing" errors
  if (Array.isArray(v)) { const a = v.map(prune).filter((x) => x !== undefined); return a.length ? a : undefined; }
  if (v && typeof v === 'object') {
    const o = {}; for (const [k, x] of Object.entries(v)) { const p = prune(x); if (p !== undefined) o[k] = p; }
    return Object.keys(o).length ? o : undefined;
  }
  return v === '' || v == null ? undefined : v;
}
let seq = 0;
async function validate() {
  const mine = ++seq;
  const doc = prune(S.doc) || {};
  if (!doc.checks) doc.checks = [];
  const body = { doc }; if (S.seed !== '' && !isNaN(+S.seed)) body.seed = +S.seed;
  try {
    const r = await (await fetch('/api/validate', { method: 'POST', body: JSON.stringify(body) })).json();
    if (mine !== seq) return;
    S.res = r; status(); problems();
    if (['Plan', 'README', 'Answer key', 'YAML'].includes(S.tab)) render();
  } catch (e) { S.res = null; $('status').textContent = 'Cannot reach the local Bluefire process. Your work is still saved in this browser.'; }
}
function status() {
  const r = S.res, s = $('status'); s.textContent = '';
  if (!r) return;
  const errs = r.diags.filter((d) => !d.warning).length, warns = r.diags.length - errs;
  s.append(r.ok ? el('b', { class: 'ok' }, 'Valid') : el('b', { class: 'bad' }, errs + (errs === 1 ? ' problem' : ' problems')));
  if (r.ok) s.append(` · ${r.checks} checks · maximum score ${r.max} · seed ${r.seed}`);
  if (warns) s.append(` · ${warns} warning${warns === 1 ? '' : 's'}`);
  s.append(' · draft saved ' + (S.saved || 'in this browser'));
}
function tabFor(path) {
  const p = path.split('/')[1] || '';
  return { checks: 'Checks', pools: 'Pools & groups', groups: 'Pools & groups', vars: 'Variables', engine: 'Engine', users: 'People', you: 'People',
    services: 'Requirements', software: 'Requirements', firewall: 'Requirements', business_dirs: 'Requirements', packages: 'Requirements', routes_traffic: 'Requirements' }[p] || 'Basics';
}
function problems() {
  const box = $('problems'); box.textContent = '';
  const ds = S.res ? S.res.diags : [];
  box.append(el('h2', {}, ds.length ? 'Problems (' + ds.length + ')' : 'Problems'));
  if (!ds.length) { box.append(el('div', { class: 'none' }, 'None. The scenario is valid.')); return; }
  for (const d of ds) {
    box.append(el('button', { class: 'diag' + (d.warning ? ' warn' : ''), onclick: () => { S.tab = tabFor(d.path); changed(true); } },
      d.msg, el('code', {}, (d.path || '/') + ' · line ' + d.line + ' of the YAML')));
  }
}

// ---- form helpers ----
function field(label, obj, key, o = {}) {
  let input;
  const cur = obj[key];
  const set = (v, structural) => { if (v === '' || v == null) delete obj[key]; else obj[key] = v; changed(structural || o.structural); };
  if (o.options) {
    input = el('select', { onchange: (e) => set(e.target.value, true) }, o.options.map((x) => el('option', { value: x, selected: String(cur ?? o.def ?? '') === x }, x || '(default)')));
  } else if (o.kind === 'bool') {
    input = el('input', { type: 'checkbox', checked: cur ?? o.def ?? false, onchange: (e) => set(e.target.checked) });
    return el('label', { class: 'check' }, input, label, o.help ? el('span', { class: 'help' }, ' ' + o.help) : null);
  } else if (o.kind === 'text') {
    input = el('textarea', { oninput: (e) => set(e.target.value) }); input.value = cur ?? '';
  } else if (o.kind === 'list') {
    input = el('input', { placeholder: 'comma separated', oninput: (e) => set(e.target.value.split(',').map((x) => x.trim()).filter(Boolean).map((x) => (/^-?\d+$/.test(x) && o.nums ? +x : x))) });
    input.value = (cur || []).join(', ');
  } else if (o.kind === 'int') {
    input = el('input', { type: 'number', oninput: (e) => set(e.target.value === '' ? '' : +e.target.value) }); input.value = cur ?? '';
  } else {
    // a value typed as ${var} or digits for an int-like generic param stays as typed; the validator reports type problems
    input = el('input', { placeholder: o.placeholder || (o.def != null ? String(o.def) : ''), oninput: (e) => set(e.target.value) }); input.value = cur ?? '';
  }
  return el('label', { class: o.wide || o.kind === 'text' ? 'wide' : '' }, label + (o.required ? ' *' : ''), input, o.help ? el('div', { class: 'help' }, o.help) : null);
}
const sub = (obj, key, def) => (obj[key] ??= def);
const card = (title, ...kids) => el('div', { class: 'card' }, title ? el('h2', {}, title) : null, ...kids);
const family = () => ((S.doc.target || {}).os || '').startsWith('windows') ? 'windows' : 'linux';

function checkCard(list, i, inPool) {
  const c = list[i], t = S.types.find((x) => x.name === c.type);
  const cats = {};
  for (const x of S.types) if (x.os.includes(family())) (cats[x.category] ??= []).push(x);
  const typeSel = el('select', { onchange: (e) => { c.type = e.target.value; c.params = {}; changed(true); } },
    t ? null : el('option', { value: c.type || '', selected: true }, c.type ? c.type + ' (unknown or wrong OS)' : 'Choose a type…'),
    Object.entries(cats).map(([cat, ts]) => el('optgroup', { label: cat }, ts.map((x) => el('option', { value: x.name, selected: x.name === c.type }, x.name)))));
  const move = (d) => { const j = i + d; if (j < 0 || j >= list.length) return; [list[i], list[j]] = [list[j], list[i]]; changed(true); };
  const params = sub(c, 'params', {});
  return el('div', { class: 'card' },
    el('div', { class: 'chead' },
      el('span', { class: 't' + (t && t.penalty ? ' pen' : '') }, (c.id || '(no id)') + (t && t.penalty ? ' · penalty' : '')),
      el('span', { class: 'btns' },
        el('button', { class: 'small', title: 'Move up', onclick: () => move(-1) }, '↑'), el('button', { class: 'small', title: 'Move down', onclick: () => move(1) }, '↓'),
        el('button', { class: 'small', onclick: () => { const d = JSON.parse(JSON.stringify(c)); d.id = (c.id || 'check') + '-copy'; list.splice(i + 1, 0, d); changed(true); } }, 'Duplicate'),
        el('button', { class: 'small danger', onclick: () => { list.splice(i, 1); changed(true); } }, 'Remove'))),
    t ? el('p', { class: 'summary' }, t.summary) : null,
    el('div', { class: 'grid' },
      field('Id', c, 'id', { required: true }), el('label', {}, 'Type *', typeSel),
      field(t && t.penalty ? 'Points (negative)' : 'Points', c, 'points', { kind: 'int' }),
      inPool ? null : field('Group', c, 'group', { options: [''].concat((S.doc.groups || []).map((g) => g.id).filter(Boolean)) }),
      field('Requires (ids)', c, 'requires', { kind: 'list' }), field('Do after (ids)', c, 'after', { kind: 'list' }),
      field('Early penalty', c, 'early_penalty', { kind: 'int' }), field('Answer-key note', c, 'hint', {})),
    t && t.params.length ? el('h3', {}, 'Parameters') : null,
    t ? el('div', { class: 'grid' }, t.params.map((p) => field(p.name, params, p.name, {
      kind: p.kind === 'enum' ? undefined : p.kind, options: p.kind === 'enum' ? (p.required ? p.enum : [''].concat(p.enum)) : undefined,
      def: p.default, help: p.help, required: p.required, nums: true }))) : null);
}
function checkList(list, inPool) {
  return [list.map((_, i) => checkCard(list, i, inPool)),
    el('button', { class: 'primary', onclick: () => { list.push({ id: 'check-' + (list.length + 1), type: '', points: 3, params: {} }); changed(true); } }, '+ Add check')];
}
function rows(list, make, cols) {
  return [list.map((item, i) => el('div', { class: 'row' }, cols(item), el('button', { class: 'small danger', onclick: () => { list.splice(i, 1); changed(true); } }, 'Remove'))),
    el('button', { onclick: () => { list.push(make()); changed(true); } }, '+ Add')];
}

// ---- tabs ----
const VIEWS = {
  Basics: (d) => [card('Scenario',
    el('div', { class: 'grid' }, field('Id', d, 'id', { required: true, help: 'lowercase letters, digits and dashes' }), field('Name', d, 'name', { required: true }),
      field('Target OS', sub(d, 'target', {}), 'os', { options: ['ubuntu', 'mint', 'debian', 'windows', 'windows-server', 'freebsd'] }),
      field('Versions', d.target, 'versions', { kind: 'list' }), field('Difficulty', d, 'difficulty', { options: ['easy', 'medium', 'hard'], help: 'easy lists everything; hard hides requirements in the story' }),
      field('Default seed', d, 'seed', { kind: 'int' }))),
    card('Story', el('div', { class: 'grid' }, field('Company', sub(d, 'story', {}), 'company', {}),
      field('Story text', d.story, 'text', { kind: 'text', help: 'Leave empty for a generated opener. Requirements such as critical services are added to the prose automatically.' }))),
    card('Preview seed', el('div', { class: 'grid' }, (() => { const o = { seed: S.seed }; const f = field('Seed used for previews in this builder', o, 'seed', { kind: 'int', help: 'Empty = the default seed above. Try a few to see what randomization does.' });
      f.querySelector('input').addEventListener('input', (e) => { S.seed = e.target.value; }); return f; })()))],
  People: (d) => [card('Your account', el('div', { class: 'grid' }, field('(you) account name', sub(d, 'you', {}), 'name', { required: true, help: 'Its password is never changed or scored.' }),
      field('Password (only if the build creates the account)', d.you, 'password', {}))),
    card('Authorized administrators', rows(sub(sub(d, 'users', {}), 'admins', []), () => ({ name: '', password: '' }), (a) => [field('Name', a, 'name', {}), field('Password (listed in the README)', a, 'password', {})])),
    card('Authorized standard users', field('Names', d.users, 'standard', { kind: 'list' }))],
  Requirements: (d) => [card('Services and software',
    el('div', { class: 'grid' }, field('Critical services', sub(d, 'services', {}), 'critical', { kind: 'list', help: 'ssh, apache2, vsftpd, samba, mysql… / rdp, iis, smb. Penalty if stopped; cannot also be a scored removal.' }),
      field('Required software', sub(d, 'software', {}), 'required', { kind: 'list' }), field('Authorized security tools', d.software, 'authorized_tools', { kind: 'list' }),
      field('Firewall named in the README', d, 'firewall', { options: ['', 'ufw', 'nftables', 'firewalld', 'iptables', 'windows', 'pf', 'ipfw', 'none'] }),
      field('Business directories', d, 'business_dirs', { kind: 'list', help: 'Files here (even media) must be kept.' }),
      field('This machine routes traffic', d, 'routes_traffic', { kind: 'bool' }))),
    card('Offline package caches', el('div', { class: 'grid' }, field('.deb cache directory', sub(d, 'packages', {}), 'deb_cache', {}), field('.msi cache directory', d.packages, 'msi_cache', {}), field('.pkg cache directory (FreeBSD)', d.packages, 'pkg_cache', {}))),
    card('Generated penalties', el('div', { class: 'grid' }, field('Create penalty checks for the lists above', d, 'auto_penalties', { kind: 'bool', def: true }), field('Points per generated penalty', d, 'penalty_points', { kind: 'int', placeholder: '5' })))],
  Checks: (d) => [card('Checks', el('p', { class: 'summary' }, 'Scored checks award points when fixed; penalty checks subtract while broken. Forensics questions are numbered in order.')), checkList(sub(d, 'checks', []))],
  'Pools & groups': (d) => [card('Partial-credit groups', rows(sub(d, 'groups', []), () => ({ id: '', points: 10, mode: 'proportional' }),
      (g) => [field('Id', g, 'id', { structural: false }), field('Title', g, 'title', {}), field('Points', g, 'points', { kind: 'int' }), field('Mode', g, 'mode', { options: ['proportional', 'all_or_nothing'] })])),
    sub(d, 'pools', []).map((p, i) => card('Pool ' + (p.id || i + 1), el('div', { class: 'grid' }, field('Id', p, 'id', {}), field('Pick this many', p, 'pick', { kind: 'int' })),
      el('button', { class: 'small danger', onclick: () => { d.pools.splice(i, 1); changed(true); } }, 'Remove pool'), el('h3', {}, 'Candidates (the seed picks)'), checkList(sub(p, 'from', []), true))),
    el('button', { onclick: () => { d.pools.push({ id: 'pool-' + (d.pools.length + 1), pick: 1, from: [] }); changed(true); } }, '+ Add pool')],
  Variables: (d) => {
    const vars = sub(d, 'vars', {}), kinds = ['username', 'word', 'pick_from', 'int_range', 'hex'];
    return [card('Seeded variables', el('p', { class: 'summary' }, 'Use a variable anywhere as ${name}. The seed picks its value, so each seed gives a different image.'),
      Object.entries(vars).map(([name, def]) => {
        const kind = Object.keys(def)[0] || 'username';
        const val = el('input', { placeholder: { pick_from: 'a, b, c', int_range: 'low, high', hex: 'bytes' }[kind] || '(no value needed)', disabled: kind === 'username' || kind === 'word',
          oninput: (e) => { const v = e.target.value; vars[name] = { [kind]: kind === 'hex' ? +v : v.split(',').map((x) => x.trim()).filter(Boolean).map((x) => (kind === 'int_range' ? +x : x)) }; changed(); } });
        val.value = Array.isArray(def[kind]) ? def[kind].join(', ') : (def[kind] === true ? '' : def[kind] ?? '');
        return el('div', { class: 'row' }, el('label', {}, 'Name', el('input', { value: name, onchange: (e) => { const n = e.target.value.trim(); if (n && n !== name) { vars[n] = def; delete vars[name]; changed(true); } } })),
          el('label', {}, 'Kind', el('select', { onchange: (e) => { const k = e.target.value; vars[name] = { [k]: k === 'username' || k === 'word' ? true : k === 'hex' ? 4 : [] }; changed(true); } }, kinds.map((k) => el('option', { selected: k === kind }, k)))),
          el('label', {}, 'Value', val), el('button', { class: 'small danger', onclick: () => { delete vars[name]; changed(true); } }, 'Remove'));
      }),
      el('button', { onclick: () => { let n = 'var' + (Object.keys(vars).length + 1); vars[n] = { username: true }; changed(true); } }, '+ Add variable')),
      S.res && S.res.vars ? card('Values for the preview seed', el('table', {}, Object.entries(S.res.vars).map(([k, v]) => el('tr', {}, el('td', {}, '${' + k + '}'), el('td', {}, v))))) : null];
  },
  Engine: (d) => { const e = sub(d, 'engine', {}), sb = sub(e, 'scoreboard', {});
    return [card('Scoring engine', el('div', { class: 'grid' }, field('Seconds between scoring passes', e, 'interval', { kind: 'int', placeholder: '60' }), field('Round length (minutes, 0 = none)', e, 'time_limit', { kind: 'int' }),
      field('Penalty each time the engine is stopped', e, 'stop_penalty', { kind: 'int', placeholder: '0 = flag only' }), field('Report port', e, 'report_port', { kind: 'int', placeholder: '8640' }),
      field('Desktop notifications', e, 'notifications', { kind: 'bool', def: true }), field('Sounds', e, 'sounds', { kind: 'bool' }))),
    card('LAN scoreboard (optional)', el('div', { class: 'grid' }, field('Scoreboard URL', sb, 'url', { placeholder: 'http://10.0.0.5:8650' }), field('Round key', sb, 'round_key', { help: 'Same key as `bluefire scoreboard --key`. Images score fully without a scoreboard.' })))]; },
  Plan: () => !S.res || !S.res.ok ? [card('Plan', 'Fix the problems listed on the right to see the plan.')] :
    [card('Dry run: what a build with seed ' + S.res.seed + ' will do', el('table', {}, el('tr', {}, el('th', {}, 'Check'), el('th', {}, 'Type'), el('th', {}, 'Points'), el('th', {}, 'Changes')),
      S.res.plan.map((l) => el('tr', {}, el('td', {}, l.id + (l.auto ? ' (auto)' : '')), el('td', {}, l.type), el('td', {}, l.group ? 'group ' + l.group : String(l.points)), el('td', {}, l.changes.join('; '))))))],
  README: () => [S.res && S.res.ok ? el('iframe', { title: 'README preview', sandbox: '', srcdoc: S.res.readme }) : card('README preview', 'Fix the problems listed on the right to preview the README.')],
  'Answer key': () => [S.res && S.res.ok ? el('iframe', { title: 'Answer key preview', sandbox: '', srcdoc: S.res.key }) : card('Answer key', 'Fix the problems listed on the right to preview the answer key.')],
  YAML: () => { const ta = el('textarea', { style: 'min-height:55vh', spellcheck: 'false' }); ta.value = S.res ? S.res.yaml : '';
    return [card('YAML', el('p', { class: 'summary' }, 'This is what Export writes. You can also edit or paste YAML here and apply it.'), ta,
      el('div', { style: 'margin-top:8px' }, el('button', { class: 'primary', onclick: () => importYAML(ta.value) }, 'Apply this YAML')))]; },
};

function render() {
  const tabs = $('tabs'); tabs.textContent = '';
  for (const t of TABS) tabs.append(el('button', { 'aria-current': t === S.tab ? 'true' : 'false', onclick: () => { S.tab = t; changed(true); } }, t));
  const main = $('main'), y = window.scrollY; main.textContent = '';
  for (const n of VIEWS[S.tab](S.doc).flat(3)) if (n) main.append(n);
  window.scrollTo(0, y);
}
async function importYAML(text) {
  const r = await (await fetch('/api/parse', { method: 'POST', body: JSON.stringify({ yaml: text }) })).json();
  if (r.error) { alert('That is not valid YAML: ' + r.error); return; }
  S.doc = Object.assign(blank(), r.doc); S.doc.checks ??= []; changed(true);
}
function download(name, text) {
  const a = el('a', { href: URL.createObjectURL(new Blob([text], { type: 'text/yaml' })), download: name }); document.body.append(a); a.click(); a.remove();
}

async function start() {
  S.types = (await (await fetch('/api/types')).json()).map((t) => Object.assign(t, { params: t.params || [] }));
  let d = null;
  try { d = JSON.parse(localStorage.getItem(KEY) || 'null'); } catch (e) { d = null; }
  if (!d || !d.doc) { try { d = await (await fetch('/api/draft')).json(); } catch (e) { d = null; } }
  S.doc = d && d.doc ? d.doc : blank(); S.tab = d && TABS.includes(d.tab) ? d.tab : 'Basics'; S.seed = (d && d.seed) || '';
  for (const n of await (await fetch('/api/examples')).json()) $('examples').append(el('option', { value: n }, n.replace('.yaml', '')));
  $('examples').onchange = async (e) => { if (!e.target.value) return;
    if (!confirm('Replace the scenario you are editing with this example?')) { e.target.value = ''; return; }
    const r = await (await fetch('/api/examples?name=' + encodeURIComponent(e.target.value))).json(); S.doc = r.doc; e.target.value = ''; changed(true); };
  $('new').onclick = () => { if (confirm('Start a new, empty scenario? The current one will be replaced.')) { S.doc = blank(); changed(true); } };
  $('import').onclick = () => $('file').click();
  $('file').onchange = async (e) => { const f = e.target.files[0]; if (f) importYAML(await f.text()); e.target.value = ''; };
  $('export').onclick = async () => { await validate(); if (S.res) download((S.doc.id || 'scenario') + '.yaml', S.res.yaml); };
  window.addEventListener('beforeunload', () => { try { localStorage.setItem(KEY, JSON.stringify({ doc: S.doc, tab: S.tab, seed: S.seed })); } catch (e) { /* ignore */ } });
  render(); validate();
}
start();
