import { Renderer } from './gl.js';
import { paint, flag } from './paint.js';
import { Sound } from './sound.js';

const $ = id => document.getElementById(id);
const q = new URLSearchParams(location.search); // ?n=3&d=VERSTAPPEN,HAMILTON picks drivers; ?t=4.1 freezes a moment; ?m=1 calls the marshals, ?m=solo, group or chase picks their act; ?f=1 calls the firefighter, ?f=salto shows one trick
const debug = q.has('t');
// The Go button works from the first moment, even while everything is still loading: it lights up, and
// what needs the tap itself (sound) happens right here.
let ctx, tap; const tapped = new Promise(ok => { tap = ok; });
$('go').onclick = () => {
  $('go').onclick = null; $('go').classList.add('lit');
  window.zanySound?.touch(); ctx ||= new AudioContext(); ctx.resume(); tap();
};
const fail = e => { console.error(e); $('err').textContent = e.message || String(e); $('err').hidden = false; $('lights').classList.remove('on'); $('gate').classList.remove('on'); };

try {
  const go = new Go();
  const module = await (window.zanyFiles ? zanyFiles.module() : WebAssembly.compileStreaming(fetch('zany.wasm'))); // zanyFiles: the single-file build
  const inst = await WebAssembly.instantiate(module, go.importObject);
  go.run(inst);
  const { cast, marshals, fire, tricks, teams, loop, bones, face } = zany;

  // --- worker pool; where workers are not allowed (some in-app viewers) the work happens on this thread
  const pool = [], jobs = new Map(); let nextJob = 0, turn = 0, alone = false;
  const done = m => { jobs.get(m.id)?.ok(m); jobs.delete(m.id); };
  const here = ({ msg: m, no }) => setTimeout(() => {
    try { done({ id: m.id, ...(m.build !== undefined ? { mesh: zany.build(m.build, m.coarse) } : m.beep ? { beep: zany.beep(m.beep) } : { synth: zany.synth(m.synth) }) }); } catch (e) { no(e); }
  });
  const giveUp = e => { if (alone) return; console.warn('No workers:', e.message); alone = true; pool.forEach(w => w.terminate()); [...jobs.values()].forEach(here); };
  const hire = () => {
    const w = new Worker(window.zanyFiles?.worker || 'worker.js');
    w.onmessage = e => done(e.data); w.onerror = giveUp; w.postMessage({ module });
    pool.push(w); turn = pool.length - 1;
  };
  const ask = msg => new Promise((ok, no) => {
    const id = nextJob++, job = { ok, no, msg: { ...msg, id } }; jobs.set(id, job);
    if (!alone && pool.length < Math.min(5, Math.max(1, (navigator.hardwareConcurrency || 4) - 1))) try { hire(); } catch (e) { jobs.delete(id); giveUp(e); jobs.set(id, job); }
    if (alone) here(job); else pool[turn++ % pool.length].postMessage(job.msg);
  });

  const R = window.zanyStage = new Renderer($('stage'), bones, face);
  if (q.has('s')) R.scale = +q.get('s');
  const sound = window.zanySound = new Sound(loop, ask);

  // --- line-up: two to four different drivers, drawn at random
  const some = n => Math.floor(Math.random() * n), between = (a, b) => a + Math.random() * (b - a), wish = q.get('m');
  const lineup = (skip = []) => {
    if (q.has('d')) return q.get('d').split(',').map(s => cast.findIndex(c => c.short === s.toUpperCase())).filter(i => i >= 0);
    const all = cast.map((_, i) => i).filter(i => !skip.includes(i)), n = Math.min(all.length, Math.max(1, +q.get('n') || 2 + Math.floor(Math.random() * 3)));
    for (let i = 0; i < n; i++) { const j = i + Math.floor(Math.random() * (all.length - i)); [all[i], all[j]] = [all[j], all[i]]; }
    return all.slice(0, n);
  };
  // the fuller the grid, the smaller everyone is in the picture, and the lighter each model and texture can be
  const small = (c, k) => { if (k === 1) return c; const s = document.createElement('canvas'); s.width = c.width / k; s.height = c.height / k; const g = s.getContext('2d'); g.imageSmoothingQuality = 'high'; g.drawImage(c, 0, 0, s.width, s.height); c.width = 0; return s; };
  const build = (ids, n = ids.length) => Promise.all(ids.map(async i => {
    const coarse = n > 14 ? 2.6 : n > 9 ? 2 : n > 6 ? 1.5 : 1, shrink = n > 14 ? 4 : n > 6 ? 2 : 1;
    const { mesh } = await ask({ build: i, coarse }), d = cast[i] || marshals[i - cast.length] || fire;
    return R.avatar(mesh, d, teams[d.team], small(paint(d, teams[d.team], face), shrink), shrink);
  }));
  let crew = [], troupe = [], visit = null, nextVisit = Infinity, notice = 0, camera, swapAt = -1e9, burst = -1e9, busy = false, seed = 1;
  let relay = null, leaving = [], rounds = 0, lastT = 0, cutAt = 0, turnTo = null, areaIs = null;
  const isMarshal = a => a.driver.team === 'msh', newForm = () => Math.random() * 2 ** 31 | 0;
  const join = a => { a.id = zany.add(cast.includes(a.driver) ? cast.indexOf(a.driver) : 100 + seed++, isMarshal(a)); return a; };
  const quit = a => { R.drop(a); if (a.id) zany.remove(a.id); };
  const enter = next => {
    [...crew, ...leaving, ...(relay?.men || [])].forEach(quit); relay = null; leaving = []; turnTo = areaIs = null;
    next.forEach(join); crew = next; visit = null; notice = 0; form = newForm();
    tag(); swapAt = performance.now();
  };
  const tag = () => {
    R.flags([...new Set(crew.map(a => a.driver.flag))], flag); // the crowd cheers for whoever is on the grid
    const P = spots(crew.length), order = crew.map((a, i) => i).sort((i, j) => P[i][0] - P[j][0]); // names run left to right, as the drivers stand
    $('labels').replaceChildren(...order.map(i => crew[i]).map(a => {
      const e = document.createElement('div'), b = document.createElement('b'), n = document.createElement('span'), s = document.createElement('small');
      const t = a.team, bright = c => (c >> 16 & 255) * .3 + (c >> 8 & 255) * .59 + (c & 255) * .11; const col = [t.base, t.accent, t.second].sort((x, y) => bright(y) - bright(x)).find(c => bright(c) < 235 && bright(c) > 70) ?? 0xffffff;
      e.style.setProperty('--c', '#' + col.toString(16).padStart(6, '0')); n.textContent = a.driver.num; const [first, ...last] = a.driver.name.split(' '), f = document.createElement('em'); f.textContent = first + ' '; b.append(n, ...(crew.length > 3 ? [] : [f]), last.join(' ')); s.textContent = t.name; e.append(b, s); a.label = e; return e;
    }));
  };

  // --- race start: one red light per second, a hold of unpredictable length, then lights out.
  // Drivers and music load behind it; a slow machine simply gets a longer hold.
  const wait = ms => new Promise(r => setTimeout(r, ms));
  let grid = !debug, outAt = -1e9;
  const lamps = [...$('lights').firstElementChild.children];
  const light = n => { document.body.dataset.lights = n; lamps.forEach((l, i) => l.classList.toggle('lit', i < n)); };
  const cover = on => $('lights').classList.toggle('on', on);
  const say = m => { $('status').textContent = m; };
  const raceStart = async (next, made) => {
    if (busy) return; busy = true; $('shuffle').disabled = true;
    try {
      grid = true; light(0); cover(true); $('labels').classList.remove('late'); say('Drivers to the grid');
      sound.prepare(); const drivers = next && (made || build(next)).then(enter);
      drivers?.catch(() => {}); // reported by the await below
      if (alone) await drivers; // building on this thread would freeze the lights
      let due = performance.now();
      for (let i = 1; i <= 5; i++) { due += 1000; await wait(due - performance.now()); due = Math.max(due, performance.now() - 40); light(i); sound.beep(); }
      await Promise.all([wait(700 + Math.random() * 1900), drivers]);
      for (let r; r !== sound.ready;) await (r = sound.ready); // sound may be switched on during the lights
      light(0); cover(false); grid = false; outAt = burst = cutAt = performance.now(); rounds = lastT = 0; nextVisit = outAt + (wish ? 1500 : between(3e3, 12e3)); hire4().catch(e => console.warn('No marshals:', e.message)).then(callFire).catch(e => console.warn('No firefighter:', e.message));
      alarm = outAt + (drill ? 1500 : between(8e3, 40e3)); act = null;
      say('Lights out');
      await sound.launch(); label();
    } finally { busy = false; $('shuffle').disabled = false; }
  };
  $('stage').classList.add('on');

  // --- camera and formation
  // a new formation for every line-up: a random shape, loosely held, in which nobody hides behind anybody
  let form = 1; const formed = new Map();
  const formation = (n, tall, form) => {
    let seed = form; const rnd = () => ((seed = (seed * 16807 + 11) % 2147483647) / 2147483647), pick = a => a[Math.floor(rnd() * a.length)], flip = () => rnd() < .5 ? -1 : 1;
    const wide = tall ? .85 : 2.5, shapes = {
      line: (i, m) => [i - m, 0], arrow: (i, m) => [i - m, -Math.abs(i - m)], vee: (i, m) => [i - m, Math.abs(i - m)], stairs: (i, m, s) => [i - m, (i - m) * s],
      zigzag: (i, m, s) => [(i - m) * .8, (i % 2 - .5) * s * 1.3], arc: (i, m, s) => [i - m, s * (i - m) ** 2 * .4],
      ring: (i, m, s, a) => [Math.cos(a + i / n * 6.283) * (n + 2) * .22, Math.sin(a + i / n * 6.283) * (n + 2) * .22], loner: (i, m, s) => i ? [i - m - .5, -.9] : [s * rnd() * m, .9],
    };
    const fits = (p, P) => Math.abs(p[0]) <= wide && P.every(q => {
      const x = Math.abs(p[0] - q[0]), z = Math.abs(p[1] - q[1]);
      return x > (z < .5 ? .92 : z < (tall ? 1.5 : 9) ? (tall ? .42 : .62) : 0); // side by side, in the gap between two others, or (on a phone) well behind
    });
    for (let k = 0; k < 60; k++) {
      const name = rnd() < (tall && n > 4 ? .6 : .4) ? 'crowd' : pick(Object.keys(shapes));
      for (let l = 0; l < 25; l++) {
        const s = flip(), a = rnd() * 6.283, m = (n - 1) / 2, loose = rnd() * .35, P = [];
        const dx = tall ? Math.min(.95, .85 / m) : .9 + rnd() * .3, dz = tall ? .6 + rnd() * .5 : .45 + rnd() * .75;
        if (name === 'crowd') { // everybody picks a free spot
          const w = Math.min(wide, n * .5), d = tall ? n * .72 : 1.6 + rnd() * 1.8;
          for (let i = 0; i < n * 60 && P.length < n; i++) { const p = [(rnd() * 2 - 1) * w, rnd() * d]; if (fits(p, P)) P.push(p); }
        } else for (let i = 0; i < n; i++) P.push(shapes[name](i, m, s, a).map((v, j) => v * (j ? dz : dx) + (rnd() - .5) * loose));
        const mid = j => (Math.max(...P.map(p => p[j])) + Math.min(...P.map(p => p[j]))) / 2, cx = mid(0), cz = mid(1);
        P.forEach(p => { p[0] -= cx; p[1] -= cz; });
        if (P.length < n || Math.max(...P.map(p => Math.abs(p[1]))) > (tall ? 2.6 : 1.9) || !P.every((p, i) => fits(p, P.slice(0, i)))) continue;
        P.name = name; for (let i = n - 1; i > 0; i--) { const j = Math.floor(rnd() * (i + 1)); [P[i], P[j]] = [P[j], P[i]]; }
        return P;
      }
    }
    return Array.from({ length: n }, (_, i) => tall ? [(i % 2 - .5) * .95 + (i & 2 ? .2 : -.2), (n / 2 - i) * .8] : [(i - (n - 1) / 2) * .95, 0]);
  };
  const spots = (n, f = form) => {
    const tall = innerWidth / innerHeight < .8;
    if (n > 6) { // rows, everyone in the gaps of the row in front
      const rows = tall ? Math.ceil(n / (n < 9 ? 2 : n < 16 ? 3 : 4)) : n < 12 ? 2 : n < 18 ? 3 : 4, dx = tall ? .86 : 1.05, dz = tall ? 1.25 : 1.35, P = [];
      let first, side = 1;
      for (let r = 0, left = n; r < rows; r++) {
        const m = Math.floor(left / (rows - r)); left -= m; first ??= m;
        const shift = (first + m + r) % 2 ? side * .5 : 0; if (shift) side = -side;
        for (let i = 0; i < m; i++) P.push([(i - (m - 1) / 2 + shift) * dx, ((rows - 1) * .6 - r) * dz]);
      }
      const xs = P.map(p => p[0]), mid = (Math.max(...xs) + Math.min(...xs)) / 2; P.forEach(p => { p[0] -= mid; });
      return P;
    }
    if (n === 1) return [[0, 0]];
    const key = [n, tall, f].join(); if (!formed.has(key)) { if (formed.size > 9) formed.clear(); formed.set(key, formation(n, tall, f)); }
    return [...formed.get(key)];
  };
  // camera for a full grid: from higher up, exactly far enough back to fit everybody
  let shotKey, shotIs;
  const shot = (P, asp, tan) => {
    const key = [P.length, form, asp].join(); if (key === shotKey) return shotIs;
    const zs = P.map(p => p[1]), zc = (Math.max(...zs) + Math.min(...zs)) / 2, deep = Math.max(...zs) - Math.min(...zs), top = P.length > 6 ? 2 : 2.12, tilt = asp < .8 ? (P.length > 6 ? .36 : Math.min(.23, .07 + .05 * deep)) : Math.min(.30, .06 + .07 * deep), sn = Math.sin(tilt), cs = Math.cos(tilt);
    const span = (D, y) => {
      let lo = 9, hi = -9, wide = 0;
      for (const [x, z] of P) for (const h of [0, top]) { const d = D - (h - y) * sn - (z - zc) * cs, Y = ((h - y) * cs - (z - zc) * sn) / d / tan; lo = Math.min(lo, Y); hi = Math.max(hi, Y); wide = Math.max(wide, (Math.abs(x) + .5) / d / tan / asp); }
      return [lo, hi, wide];
    };
    let near = 3, far = 60, y = 1;
    for (let i = 0; i < 24; i++) {
      const D = (near + far) / 2; let s;
      for (let j = 0; j < 5; j++) { s = span(D, y); y += ((s[0] + s[1]) / 2 - (asp < .8 ? Math.min(.02, Math.max(-.34, -.84 + (s[1] - s[0]) / 2)) : .02)) * D * tan / cs; }
      s = span(D, y); if (s[1] - s[0] < 1.74 && s[2] < .96) far = D; else near = D;
    }
    shotKey = key; return shotIs = { D: far, y, zc, sn, cs };
  };
  // --- the marshals: one to four of them drop by every minute, whatever the drivers are doing. Each arrives and
  // leaves in their own time and stays for three to five dances. They look for a gap to be seen in, and once
  // per visit they do something together: a line dance arm in arm, or chasing each other past.
  const hire4 = async () => { // the same four keep coming back, so they are built only once
    if (troupe.length || debug || alone || wish === '0' || hire4.busy) return;
    hire4.busy = true;
    try { const made = []; for (const i of marshals.keys()) made.push(join((await build([cast.length + i], 1))[0])); troupe = made; } finally { hire4.busy = false; }
  };
  const invite = (now, view) => {
    const n = Math.min(troupe.length, wish === 'solo' ? 1 : wish === 'group' || wish === 'chase' ? 2 + some(3) : 1 + some(4)), pool = [...troupe], side = Math.random() < .5 ? -1 : 1;
    const men = Array.from({ length: n }, (_, i) => {
      const a = pool.splice(some(pool.length), 1)[0], at = i * between(.6, 2.2);
      return { a, i, at, until: at + loop * between(3, 5), from: Math.random() < .5 ? side : -side, to: Math.random() < .5 ? -1 : 1, run: 1, link_: 0, lost_: 0, left: false, right: false, x: null };
    });
    const meet = Math.max(...men.map(m => m.at)) + between(5, 7.5), chase = wish === 'chase' || wish !== 'group' && Math.random() < .3;
    return { t0: now, men, side, meet: n > 1 ? meet : Infinity, act: chase ? 'chase' : 'line', part: meet + (chase ? 11 : 2.2 + loop), spots: null };
  };
  // places at the back where the camera can see them between the drivers, given as x
  const gaps = (P, n, z, dist, view) => {
    const hi = view * (dist - z) - .7, seen = P.map(([x, pz]) => x * (dist - z) / (dist - pz)), took = [];
    for (let i = 0; i < n; i++) {
      let best = 0, score = -1;
      for (let x = -hi; x <= hi; x += .12) {
        const s = Math.min(.8, ...seen.map(v => Math.abs(v - x))) + Math.random() * .08 - (took.some(v => Math.abs(v - x) < .85) ? 5 : 0) - Math.abs(x) / hi * .1;
        if (s > score) { score = s; best = x; }
      }
      took.push(best);
    }
    return took;
  };
  const perform = (P, dt, now, dist, view) => {
    const at = (now - visit.t0) / 1000, n = visit.men.length, back = view > .36 ? -5.8 : -7.4, edge = z => view * (dist - z) + .9; // behind the next drivers
    const key = [form, n, view.toFixed(2)].join(); // other drivers, other gaps
    if (visit.key !== key) { visit.key = key; visit.spots = gaps(P.slice(0, crew.length), n, back, dist, view); }
    const together = at > visit.meet && at < visit.part, u = at - visit.meet;
    const last = visit.men.reduce((a, b) => b.until > a.until ? b : a);
    const seen = visit.men.filter(m => {
      const lane = back - m.i * .62; let x = visit.spots[m.i], z = lane, link = 0, lost = 0; const o = m.i - (n - 1) / 2;
      if (m.x === null) { m.x = m.from * edge(lane); m.z = lane; m.yaw = -m.from * 1.4; }
      if (at < m.at || m.gone) return false;
      if (at > m.until) { x = m.to * (edge(m.z) + 1); z = m.z; if (n > 1 && m === last && at < m.until + 2.8) { x = m.x; lost = 1; } } // where did they all go?
      else if (together && visit.act === 'line') {
        const wide = n * .47 / 2 + .3, hi = view * (dist - back) - wide, c = Math.max(-hi, Math.min(hi, visit.spots[0]));
        x = c + o * .47; z = back; link = +(u > 2.2 && at < visit.part - .3);
      } else if (together) { // off on one side and back again, the last one well behind
        const late = m.i * .45 + (m.i === n - 1) * .9;
        if (u > late && u < late + 4.6) x = visit.side * (edge(lane) - 1); else if (u >= late + 4.6 && u < late + 7) x = -visit.side * (edge(lane) - 2);
      }
      const dx = x - m.x, dz = z - m.z, d = Math.hypot(dx, dz), far = d > .3;
      const s = Math.min(d, Math.min(zany.runSpeed, d * 7 + .1) * dt * (far ? Math.max(.25, m.run) : .25)); if (d > 1e-4) { m.x += dx / d * s; m.z += dz / d * s; }
      m.run += (far - m.run) * Math.min(1, dt * 9); swing(m, far ? Math.atan2(dx, dz) * .9 : -m.x * .06, dt);
      m.left = m.i < n - 1; m.right = m.i > 0;
      m.link_ += (link - m.link_) * Math.min(1, dt * 5); m.lost_ += (lost - m.lost_) * Math.min(1, dt * 5);
      if (at > m.until && Math.abs(m.x) > edge(m.z)) { m.gone = true; return false; }
      return true;
    });
    if (visit.men.every(m => m.gone)) { nextVisit = now + (wish ? 4e3 : between(3e3, 10e3)); visit = null; }
    return seen;
  };
  // --- the firefighter: once a minute, at an unexpected moment, one comes tumbling in at the very back, shows some
  // stunts and two old dances, and tumbles off again. Every trick lasts a number of beats and starts on the beat.
  const drill = q.get('f'), named = n => tricks.findIndex(t => t.Name === n);
  let fighter = null, act = null, alarm = Infinity, beats = 0, lastBeat = 0;
  const callFire = async () => {
    if (fighter || debug || alone || drill === '0' || callFire.busy) return;
    callFire.busy = true;
    try { fighter = join((await build([cast.length + marshals.length], 1))[0]); } finally { callFire.busy = false; }
  };
  const programme = () => {
    const one = named(drill), [first, second] = Math.random() < .5 ? ['macarena', 'egyptian'] : ['egyptian', 'macarena'], stunts = ['salto', 'backflip', 'roll', 'headspin'].sort(() => Math.random() - .5);
    return (one >= 0 ? Array(4).fill(drill) : [first, ...stunts.slice(0, 2), second, stunts[2]]).map(named);
  };
  const moves = ['cartwheel', 'roll', 'salto', 'cartwheel'].map(named);
  const drillOn = (P, dt, now, beat, dist, view) => {
    let step = beat - lastBeat; lastBeat = beat; if (step < -8) step += 16; else if (step > 8) step -= 16; // the song starts over
    beats += Math.max(0, step);
    if (!act) {
      if (!fighter || grid || now < alarm) return null;
      const from = Math.random() < .5 ? -1 : 1, z = view > .36 ? -8.9 : -10;
      act = { a: fighter, t0: now, x: from * (view * (dist - z) + .9), z, yaw: -from * 1.5, to: Math.random() < .5 ? -1 : 1, list: programme(), now: -1, dir: 1, from: 0, run: 1, link_: 0, lost_: 0, left: false, right: false, fire: true };
    }
    const m = act, edge = view * (dist - m.z) + .9, size = m.a.driver.height * .985;
    const key = [form, view.toFixed(2), visit?.men.length].join(); // the best place to be seen, also between the marshals
    if (m.now < 0 && m.key !== key) { m.key = key; m.spot = gaps([...P.slice(0, crew.length), ...(visit?.men || []).filter(v => v.x !== null).map(v => [v.x, v.z])], 1, m.z, dist, view)[0]; }
    if (m.now >= 0 && beats - m.from >= tricks[m.now].Beats) { m.x += m.dir * tricks[m.now].Travel * size * !tricks[m.now].Dance; m.from += tricks[m.now].Beats; m.now = -1; }
    let goal = m.x;
    if (m.now < 0) {
      if (!m.list.length && Math.abs(m.x) > edge) { alarm = Math.max(now + 8e3, m.t0 + between(50e3, 70e3)); act = null; return null; }
      const off = m.spot - m.x, near = Math.abs(off) < .5, bar = Math.floor(beats + .02), go = (i, dir) => { m.now = i; m.dir = dir; m.from = bar; };
      const ready = m.run < .1 || Math.abs(m.x) > edge - .5, onBeat = beats - bar < .25;
      if (!m.list.length) { if (onBeat && ready) go(moves[some(4)], m.to); } // off again
      else if (Math.abs(off) > 2) { if (onBeat && ready) go(moves[some(4)], Math.sign(off)); }
      else if (!near && !(tricks[m.list[0]].Travel * 1)) goal = m.spot; // a few steps to where everybody can see it
      else if (onBeat && ready) { const i = m.list.shift(), T = tricks[i].Travel; go(i, tricks[i].Dance || !T ? Math.random() < .5 ? -1 : 1 : (Math.sign(off) || 1) * Math.sign(T)); }
    }
    const far = m.now < 0 && Math.abs(goal - m.x) > .12;
    if (far) m.x += Math.sign(goal - m.x) * Math.min(Math.abs(goal - m.x), zany.runSpeed * .8 * dt);
    m.run = m.now >= 0 ? 0 : m.run + (far - m.run) * Math.min(1, dt * 10); swing(m, far ? Math.sign(goal - m.x) * 1.4 : 0, m.now >= 0 ? 1 : dt);
    return m;
  };
  // --- the relay: after every second round of the dance the next drivers take over, without stopping the music.
  // They are built during the dance, come on from the left, each in their own way, and wait behind the others.
  const ROUNDS = +q.get('r') || 2, gaits = zany.gaits, STUMBLE = gaits.length - 1, GOODBYE = STUMBLE - 1;
  const relays = () => !debug && !grid && !alone && !q.has('d') && crew.length > 0 && crew.length <= 12;
  const recruit = async () => {
    const mine = relay = { state: 'build' }, ids = lineup(crew.map(a => cast.indexOf(a.driver))), todo = [...ids], made = [];
    try {
      const hand = async () => { for (let i; relay === mine && (i = todo.shift()) !== undefined;) made.push(...await build([i], ids.length)); };
      await Promise.all([hand(), hand()]); // two at a time, so that the dance keeps running smoothly
    } catch (e) { console.warn('No relay:', e.message); todo.length = 0; made.forEach(quit); if (relay === mine) relay.state = 'off'; return; }
    if (relay !== mine) return made.forEach(quit); // new drivers were called in the meantime
    Object.assign(mine, { state: 'ready', men: made, form: newForm() });
    made.forEach(join); manners(mine.men, 'come');
  };
  // everybody has a favourite way to come and another one to go; within a group they all differ
  const manners = (men, what) => {
    const used = new Set();
    men.forEach(a => {
      const i = cast.indexOf(a.driver); let g = (what === 'come' ? i * 3 + 1 : i * 7 + 4) % GOODBYE;
      for (let k = 0; k < GOODBYE && used.has(g); k++) g = (g + 1) % GOODBYE;
      used.add(g); a[what] = g;
    });
  };
  // Start times for people who cross the stage one after the other, so that nobody runs into a slower one in the same lane.
  // Each has x (from), to, z and v; the list runs from the first to the last in line.
  const queue = (list, gap) => list.forEach((b, j) => {
    b.at = j ? list[j - 1].at + .12 : 0;
    for (const a of list.slice(0, j)) if (Math.abs(a.z - b.z) < .7) {
      const end = a.at + (a.to - a.x) / a.v; // when the one in front is there
      b.at = Math.max(b.at, a.at + (gap - (a.x - b.x)) / a.v, end - (a.to - gap - b.x) / b.v);
    }
  });
  const edgeAt = (z, near, view) => view * Math.max(1, near - z) + .9; // just outside the picture
  // the waiting places: the next formation, further back and a little flatter
  const waiting = (Q, P) => { const back = Math.min(...P.map(p => p[1])) - 1.15, front = Math.max(...Q.map(p => p[1])); return Q.map(([x, z]) => [x, back + (z - front) * .6]); };
  const callUp = (P, near, view) => {
    const W = waiting(spots(relay.men.length, relay.form), P);
    const line = relay.men.map((a, i) => ({ a, x: -edgeAt(W[i][1], near, view), to: W[i][0], z: W[i][1], v: gaits[a.come].Speed })).sort((a, b) => b.to - a.to);
    queue(line, .95);
    return { line, need: Math.max(...line.map(l => l.at + (l.to - l.x) / l.v)) + .9 };
  };
  const fadeTo = (a, k, v, dt, rate = 9) => { a[k] = (a[k] || 0) + (v - (a[k] || 0)) * Math.min(1, dt * rate); };
  // moves somebody on in the given gait; true once they are there
  const travel = (a, x, z, dt, style, tempo, face) => {
    const dx = x - a.px, dz = z - a.pz, d = Math.hypot(dx, dz), far = d > .1, g = gaits[style];
    if (far || a.go > .02) { a.style = style; a.tempo = tempo; }
    fadeTo(a, 'go', +far, dt);
    const s = Math.min(d, Math.min(g.Speed * tempo, d * 6 + .1) * Math.max(.25, a.go) * dt); if (d > 1e-4) { a.px += dx / d * s; a.pz += dz / d * s; }
    swing(a, far ? Math.atan2(dx, dz) + (g.Back ? Math.PI : 0) : face, dt);
    return !far && a.go < .1;
  };
  const swing = (a, to, dt) => { const d = ((to - a.yaw) % 6.2832 + 9.4248) % 6.2832 - 3.1416; a.yaw += d * Math.min(1, dt * 8); };
  const takeOver = (now, near, view) => {
    const old = [...crew].sort((a, b) => b.px - a.px); manners(old, 'leave');
    crew = relay.men; form = relay.form;
    // whoever stands furthest from the exit may not notice, dances on, and gets a push from one of the new drivers
    const Q = spots(crew.length), end = old.at(-1), clear = (x0, z0, x1, z1, list) => list.every(([x, z]) => { // is there room to run in a straight line?
      const dx = x1 - x0, dz = z1 - z0, u = Math.max(0, Math.min(1, ((x - x0) * dx + (z - z0) * dz) / (dx * dx + dz * dz || 1))); return Math.hypot(x0 + dx * u - x, z0 + dz * u - z) > .55;
    });
    const pusher = Math.random() < .8 && crew.filter((a, i) => {
      const rest = crew.filter(b => b !== a);
      return clear(a.px, a.pz, end.px - .6, end.pz, rest.map(b => [b.px, b.pz])) && clear(end.px, end.pz, ...Q[i], [...rest.map(b => [b.px, b.pz]), ...Q.filter((_, j) => j !== i)]);
    }).sort((a, b) => Math.hypot(a.px - end.px, a.pz - end.pz) - Math.hypot(b.px - end.px, b.pz - end.pz))[0];
    const sleeper = pusher ? end : null, others = old.filter(a => a !== sleeper);
    if (others.length && Math.random() < .75) others[some(others.length)].leave = GOODBYE; // backwards, waving
    const line = others.map(a => ({ a, x: a.px, to: edgeAt(a.pz, near, view), z: a.pz, v: gaits[a.leave].Speed * 1.4 }));
    queue(line, .8); line.forEach(l => { l.a.off = now + l.at * 1000; l.a.exit = l.to; });
    if (sleeper) { sleeper.off = Infinity; sleeper.exit = edgeAt(sleeper.pz, near, view); sleeper.leave = STUMBLE; pusher.push = { on: sleeper, t: 0 }; }
    leaving = old; old.forEach(a => { a.walked = true; }); crew.forEach(a => { a.free = false; a.moving = true; });
    relay = null; rounds = 0; swapAt = burst = now; $('labels').classList.add('late'); tag();
  };
  // moves everybody who is not simply dancing on their spot; P are the spots of the current drivers
  const direct = (P, dt, now, near, view) => {
    leaving = leaving.filter(a => {
      if (now >= a.off) travel(a, a.exit + 1, a.pz, dt, a.leave, 1.4, 0);
      fadeTo(a, 'push_', 0, dt); fadeTo(a, 'wave_', 0, dt);
      if (a.px < a.exit) return true;
      quit(a); return false;
    });
    crew.forEach((a, i) => {
      const [x, z] = P[i], face = -x * .10, p = a.push;
      if (!a.moving) { a.px = x; a.pz = z; a.yaw = face; a.go = a.wave_ = a.push_ = 0; return; }
      fadeTo(a, 'wave_', 0, dt, 6);
      if (p) { // run up to the sleeper, give a good shove, watch for a moment
        const o = p.on;
        if (!p.t) {
          if (leaving.every(l => l === o || l.px > o.px + .8)) { travel(a, o.px - .60, o.pz, dt, a.come, 1.5, 1.4); if (Math.hypot(a.px - o.px + .60, a.pz - o.pz) < .14) p.t = now; }
          return;
        }
        const s = (now - p.t) / 1000; swing(a, 1.4, dt); fadeTo(a, 'go', +(s > .25 && s < .8), dt); fadeTo(a, 'push_', +(s < .8), dt, 14); a.style = 2; a.tempo = .7;
        if (s > .25 && s < .8) { a.px += .85 * dt; if (o.off > now) { o.px = Math.max(o.px, a.px + .55); swing(o, .6, dt); } }
        if (s > .55 && o.off > now) o.off = now;
        if (s > 1.25) a.push = null;
        return;
      }
      // forward as soon as everyone who still has to pass in front has done so
      a.free ||= leaving.every(l => l.px > a.px + .65 || l.pz < Math.min(a.pz, z) - .45 || l.pz > Math.max(a.pz, z) + .45)
        && crew.every(b => b === a || b.free || Math.abs(b.px - a.px) > .5 || b.pz < a.pz || b.pz > z + .5); // nor a colleague who is still waiting
      if (a.free) { if (travel(a, x, z, dt, a.come, 1.3, face)) a.moving = false; } else { fadeTo(a, 'go', 0, dt); swing(a, face, dt); }
    });
    if (relay?.state !== 'walk') return;
    const W = waiting(spots(relay.men.length, relay.form), P);
    relay.there = true;
    relay.line.forEach(l => {
      const a = l.a, [x, z] = W[relay.men.indexOf(a)], s = (now - relay.t0) / 1000 - l.at;
      if (s < 0) { relay.there = false; a.px = -edgeAt(z, near, view); a.pz = z; return; }
      if (travel(a, x, z, dt, a.come, 1, -x * .10)) a.since ??= now; else if (!a.since) relay.there = false;
      const w = (now - a.since) / 1000; fadeTo(a, 'wave_', +(a.greets && w > .2 && w < 2.4), dt, 6); // hello, we are next
    });
  };
  let seats, prev = performance.now(), slow = 0, frames = 0;
  const tick = nowMs => {
    requestAnimationFrame(tick);
    const now = performance.now(), dt = Math.min(.1, (now - prev) / 1000); prev = now;
    const wall = now / 1000, t = debug ? +(window.T ?? q.get('t')) : grid ? .1 + .045 * Math.sin(wall * 7) : sound.now(), beat = (t - .04) / (loop / 16);
    // drop resolution only when the graphics chip clearly cannot keep up
    if (!debug && document.visibilityState === 'visible' && now - swapAt > 2500) { frames++; if (dt > .026) slow++; if (frames >= 90) { if (slow > 55 && R.scale > .5) R.scale *= .82; frames = slow = 0; } } else frames = slow = 0;
    const P = spots(crew.length || 2), age = (now - swapAt) / 1000;
    const asp = innerWidth / innerHeight, half = Math.max(...P.map(p => Math.abs(p[0]))) + .62, fov = .50, tan = Math.tan(fov / 2);
    const full = crew.length > 1 && shot(P, asp, tan), zs = P.map(p => p[1]);
    const near = full ? full.D + full.zc : Math.max(1.16 / tan, half / (tan * asp)) + Math.max(...zs), pull = asp < .8 ? .10 : .07;
    if (!grid && !debug) {
      const view = tan * asp, cam = Math.max(near, turnTo?.near || 0);
      const cut = t < lastT - loop / 2 && now - cutAt > loop * 400; lastT = t; if (cut) { cutAt = now; rounds++; }
      if (!relay && relays() && now - Math.max(swapAt, outAt) > 3500) recruit();
      if (relay?.state === 'ready') {
        const plan = callUp(P, cam, view), left = Math.max(0, ROUNDS - 1 - rounds) * loop + loop - t; // until the next change
        if (left < plan.need + .4 && left > plan.need - .6 || rounds >= ROUNDS - 1 && plan.need > loop - .6 && t < .6) { // a long way to go: one round later, then
          Object.assign(relay, { state: 'walk', t0: now, line: plan.line });
          plan.line.forEach(({ a, x, z }) => { a.px = x; a.pz = z; a.go = 1; a.yaw = Math.PI / 2 * (gaits[a.come].Back ? -1 : 1); a.style = a.come; a.tempo = 1; a.greets = Math.random() < .6; a.walked = true; });
        }
      }
      if (cut && relay?.state === 'walk' && relay.there && rounds >= ROUNDS) { turnTo = { ...camera, t: now, near }; return void takeOver(now, cam, view); }
      direct(P, dt, now, cam, view);
    } else crew.forEach((a, i) => { if (!a.moving) [a.px, a.pz, a.yaw] = [...P[i], -P[i][0] * .10]; });
    if (troupe.length && !visit && !grid && now > nextVisit) visit = invite(now, tan * asp);
    const guests = visit ? perform(P, dt, now, near * (1 + pull), tan * asp) : [], hero = grid || debug ? null : drillOn(P, dt, now, beat, near * (1 + pull), tan * asp);
    if (hero) guests.push(hero);
    notice += ((visit || act ? 1 : 0) - notice) * Math.min(1, dt * 1.6); // the camera steps back and holds still for them
    const dist = near * (1 + pull * notice);
    const coming = relay?.state === 'walk' ? relay.men.filter(a => a.px > -edgeAt(a.pz, near, tan * asp)) : [];
    const all = [...crew, ...leaving, ...coming, ...guests.map(m => m.a)], feet = new Float32Array(all.length * 8), still = .1 + .045 * Math.sin(wall * 7);
    all.forEach((a, i) => {
      const m = guests[i - all.length + guests.length], x = m ? m.x : a.px, z = m ? m.z : a.pz, h = a.driver.height * (.985), k = debug || m || a.walked ? 1 : Math.min(1, Math.max(0, age * 2.2 - i * Math.min(.16, 1.2 / crew.length))), e = 1 + 2.2 * (k - 1) ** 3 + 1.2 * (k - 1) ** 2;
      if (m) zany.mood(a.id, m.run, m.link_, m.lost_, m.left, m.right); else zany.act(a.id, a.go || 0, a.style || 0, a.tempo || 1, a.wave_ || 0, a.push_ || 0);
      if (m?.fire) zany.show(a.id, m.now, m.dir, beats - m.from); else if (debug && a.driver === fire) zany.show(a.id, named(drill), +(q.get('dir') || 1), +(window.T ?? q.get('t')));
      const ptr = zany.pose(a.id, coming.includes(a) ? still : t, wall, debug ? 0 : dt); // the next drivers hold their first pose
      a.B.set(new Float32Array(inst.exports.mem.buffer, ptr, bones * 12));
      R.place(a, x, z, m ? m.yaw : a.yaw + (1 - k) * 2.6 + (debug ? +(q.get('yaw') || 0) : 0), h * Math.max(.001, e));
      for (let s = 0; s < 2; s++) { // ankle bone -> contact shadow
        const o = (5 + s * 9 + 8) * 12, r = [(s ? 1 : -1) * .095, .085, .04], w = [0, 1, 2].map(j => a.B[o + j * 4] * r[0] + a.B[o + j * 4 + 1] * r[1] + a.B[o + j * 4 + 2] * r[2] + a.B[o + j * 4 + 3]);
        const m = a.M; feet.set([m[0] * w[0] + m[8] * w[2] + m[12], 0, m[2] * w[0] + m[10] * w[2] + m[14], Math.max(0, w[1] - .085)], (i * 2 + s) * 4);
      }
    });
    const sw = debug ? 0 : Math.sin(wall * .23) * .20 * (1 - .75 * notice), push = debug ? 0 : Math.sin(wall * .17) * .16;
    let at = [0, .95, 0], eye = [Math.sin(sw) * dist, 1.18 + .25 * Math.sin(wall * .13) * !debug, Math.cos(sw) * (dist - push)];
    if (full) { const D = full.D * (1 + pull * notice) - push, a = sw * (crew.length > 6 ? .35 : .5); at = [0, full.y, full.zc]; eye = [Math.sin(a) * full.cs * D, full.y + full.sn * D, full.zc + Math.cos(a) * full.cs * D]; }
    if (q.has('face')) { at = [P[0][0], 1.50, P[0][1]]; const y = +(q.get('orbit') || 0); eye = [at[0] + Math.sin(y) * 1.7, 1.56, at[2] + Math.cos(y) * 1.7]; }
    const goal = { eye, at };
    if (turnTo) { // on to the next formation, without a cut
      const u = Math.min(1, (now - turnTo.t) / 2600), e = u * u * (3 - 2 * u), mix = (a, b) => a.map((v, i) => v + (b[i] - v) * e);
      eye = mix(turnTo.eye, eye); at = mix(turnTo.at, at); if (u === 1) turnTo = null;
    }
    camera = { eye, at };
    const out = (now - outAt) / 1000; // since lights out: the camera shakes as the field launches
    if (out < .9) { const k = (.9 - out) ** 2 * .05; at = [at[0] + Math.sin(now * .071) * k, at[1] + Math.sin(now * .093) * k, at[2]]; }
    // the shadows cover everyone in the picture
    const X = Math.max(half + .3, ...all.map(a => Math.min(Math.abs(a.x), tan * asp * near))), Z = [...zs, ...[...leaving, ...coming].map(a => a.z)], z0 = Math.min(...Z), z1 = Math.max(...Z);
    const area = full || leaving.length || coming.length ? [Math.max(1, X / 3.2, (z1 - z0 + 2.6) / 5.4), (z0 + z1) / 2] : [1, 0];
    areaIs = areaIs ? areaIs.map((v, i) => v + (area[i] - v) * Math.min(1, dt * 4)) : area;
    const deal = [form, asp.toFixed(2)].join(); if (crew.length && seats !== deal) { seats = deal; R.deal(P.slice(0, crew.length), goal.eye, goal.at, fov); }
    R.frame(all, { area: areaIs, eye, at, fov, time: wall, beat, feet, confetti: (now - burst) / 1000, flash: Math.max(0, 1 - out * 3) });
    const list = asp < .8 && crew.length > 2 && !full; $('labels').classList.toggle('tags', !!full); $('labels').classList.toggle('many', crew.length > 6 || !!full && asp < .8 && crew.length > 3); $('labels').classList.toggle('list', list); // narrow screens get a line-up instead of floating names
    if (full) crew.forEach(a => { const p = R.project([a.x, 1.80 * a.driver.height + .05, a.z]); a.label.style.zIndex = Math.round(a.z * 10) + 100; a.label.style.transform = `translate(${p[0] * innerWidth}px,${p[1] * innerHeight}px) translate(-50%,-100%)`; }); // name tags above the heads
    else crew.forEach(a => { if (list) { a.label.style.transform = ''; return; } const p = R.project([a.x, 0, a.z + .32]); a.label.style.transform = `translate(${p[0] * innerWidth}px,${Math.min(innerHeight - 78, p[1] * innerHeight + 8)}px) translateX(-50%)`; });
    window.ready = crew.length > 0; window.zanyShow = act && [tricks[act.now]?.Name || '-', act.x.toFixed(1), (beats - act.from).toFixed(1)].join(' '); window.zanyRelay = [relay?.state, rounds, leaving.length].join();
  };
  requestAnimationFrame(tick);

  // --- controls
  const label = () => {
    const on = debug || sound.audible;
    $('sound').setAttribute('aria-pressed', on); $('sound').title = on ? 'Turn sound off (S)' : 'Turn sound on (S)';
  };
  const start = (next, made) => raceStart(next, made).catch(fail);
  const shuffle = () => start(lineup());
  // sound joins whatever is going on: the lights, or the dance at the point it has reached
  const toggleSound = async () => {
    if (sound.audible) { sound.on = false; sound.prepare(grid); return label(); }
    await joinSound();
  };
  const joinSound = async () => {
    sound.on = true; sound.touch(); await ctx.resume(); label(); // touch has to come first, while the tap still counts
    if (grid) return void sound.prepare();
    const mine = sound.prepare(false); await mine;
    if (sound.ready === mine && !grid) await sound.launch(sound.now());
  };
  $('sound').onclick = () => toggleSound().catch(fail);
  $('shuffle').onclick = async () => { if (busy) return; sound.touch(); await ctx.resume(); shuffle(); };
  // sound is on by default, but browsers hold it back until the first tap, wherever that is
  const first = e => { if (!debug && sound.on && (!sound.audible || sound.song.state === 'blocked') && !e.target.closest?.('#bar, #gate')) joinSound().catch(fail); };
  ['touchend', 'mousedown'].forEach(e => addEventListener(e, first));
  addEventListener('keydown', e => { if (e.repeat || e.metaKey || e.ctrlKey || e.target.tagName === 'BUTTON' && (e.key === ' ' || e.key === 'Enter')) return; if ($('gate').classList.contains('on')) { if (e.key === ' ' || e.key === 'Enter') $('go').click(); return; } if (e.key === ' ') $('shuffle').click(); else if (e.key === 's') $('sound').click(); });
  let idle; const wake = () => { document.body.classList.remove('idle'); clearTimeout(idle); idle = setTimeout(() => document.body.classList.add('idle'), 3000); };
  ['pointermove', 'pointerdown', 'keydown'].forEach(e => addEventListener(e, wake)); wake(); label();
  if (!debug) {
    ctx ||= new AudioContext(); // starts suspended until the first tap
    sound.load(ctx).catch(fail); ctx.onstatechange = label;
    // the drivers and the song load while the Go button waits
    const next = lineup(), made = build(next); made.catch(() => {}); sound.prime();
    await tapped;
    await Promise.all([Promise.race([ctx.resume(), wait(500)]), wait(320)]);
    $('gate').classList.add('off'); start(next, made); await wait(260); $('gate').classList.remove('on');
  } else { cover(false); $('gate').classList.remove('on'); enter(await build(drill ? [cast.length + marshals.length] : lineup())); }
} catch (e) { fail(e); }
