import { Renderer } from './gl.js';
import { paint, flag } from './paint.js';
import { Sound } from './sound.js';

const $ = id => document.getElementById(id);
const q = new URLSearchParams(location.search); // ?n=3&d=VERSTAPPEN,HAMILTON picks drivers; ?t=4.1 freezes a moment; ?m=1 calls the marshals, ?m=solo, group or chase picks their act
const debug = q.has('t');
const fail = e => { console.error(e); $('err').textContent = e.message || String(e); $('err').hidden = false; $('lights').classList.remove('on'); $('gate').classList.remove('on'); };

try {
  const go = new Go();
  const module = await (window.zanyFiles ? zanyFiles.module() : WebAssembly.compileStreaming(fetch('zany.wasm'))); // zanyFiles: the single-file build
  const inst = await WebAssembly.instantiate(module, go.importObject);
  go.run(inst);
  const { cast, marshals, teams, loop, bones, face } = zany;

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

  // --- line-up: two to six different drivers, drawn at random
  const draw = () => {
    if (q.has('d')) return q.get('d').split(',').map(s => cast.findIndex(c => c.short === s.toUpperCase())).filter(i => i >= 0);
    const n = Math.min(cast.length, Math.max(1, +q.get('n') || 2 + Math.floor(Math.random() * 5))), all = cast.map((_, i) => i);
    for (let i = 0; i < n; i++) { const j = i + Math.floor(Math.random() * (all.length - i)); [all[i], all[j]] = [all[j], all[i]]; }
    return all.slice(0, n);
  };
  // easter egg: in some line-ups one to three track marshals drop by during the dance
  const some = n => Math.floor(Math.random() * n), between = (a, b) => a + Math.random() * (b - a), wish = q.get('m');
  const lineup = () => {
    const ids = draw();
    if (debug || (wish ? wish === '0' : Math.random() > .3)) return ids;
    const n = wish === 'solo' ? 1 : wish === 'group' || wish === 'chase' ? 2 + some(2) : 1 + some(3), all = marshals.map((_, i) => cast.length + i);
    for (let i = 0; i < n; i++) ids.push(...all.splice(some(all.length), 1));
    return ids;
  };
  // the fuller the grid, the smaller everyone is in the picture, and the lighter each model and texture can be
  const small = (c, k) => { if (k === 1) return c; const s = document.createElement('canvas'); s.width = c.width / k; s.height = c.height / k; const g = s.getContext('2d'); g.imageSmoothingQuality = 'high'; g.drawImage(c, 0, 0, s.width, s.height); c.width = 0; return s; };
  const build = ids => Promise.all(ids.map(async i => {
    const n = ids.length, coarse = n > 14 ? 2.6 : n > 9 ? 2 : n > 6 ? 1.5 : 1, shrink = n > 14 ? 4 : n > 6 ? 2 : 1;
    const { mesh } = await ask({ build: i, coarse }), d = cast[i] || marshals[i - cast.length];
    return R.avatar(mesh, d, teams[d.team], small(paint(d, teams[d.team], face), shrink), shrink);
  }));
  let crew = [], extras = [], visit, nextVisit = 0, notice = 0, swapAt = -1e9, burst = -1e9, busy = false, seed = 1;
  const enter = next => {
    [...crew, ...extras].forEach(a => R.drop(a));
    extras = next.filter(a => a.driver.team === 'msh'); crew = next.filter(a => !extras.includes(a)); visit = null; notice = 0; form = Math.random() * 2 ** 31 | 0;
    zany.start(crew.map(a => cast.indexOf(a.driver)), seed += 7, extras.length);
    R.flags([...new Set(crew.map(a => a.driver.flag))], flag); // the crowd cheers for whoever is on the grid
    const P = spots(crew.length), order = crew.map((a, i) => i).sort((i, j) => P[i][0] - P[j][0]); // names run left to right, as the drivers stand
    $('labels').replaceChildren(...order.map(i => crew[i]).map(a => {
      const e = document.createElement('div'), b = document.createElement('b'), n = document.createElement('span'), s = document.createElement('small');
      const t = a.team, bright = c => (c >> 16 & 255) * .3 + (c >> 8 & 255) * .59 + (c & 255) * .11; const col = [t.base, t.accent, t.second].sort((x, y) => bright(y) - bright(x)).find(c => bright(c) < 235 && bright(c) > 70) ?? 0xffffff;
      e.style.setProperty('--c', '#' + col.toString(16).padStart(6, '0')); n.textContent = a.driver.num; const [first, ...last] = a.driver.name.split(' '), f = document.createElement('em'); f.textContent = first + ' '; b.append(n, ...(crew.length > 3 ? [] : [f]), last.join(' ')); s.textContent = t.name; e.append(b, s); a.label = e; return e;
    }));
    swapAt = performance.now();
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
      grid = true; light(0); cover(true); say('Drivers to the grid');
      sound.prepare(); const drivers = next && (made || build(next)).then(enter);
      drivers?.catch(() => {}); // reported by the await below
      if (alone) await drivers; // building on this thread would freeze the lights
      let due = performance.now();
      for (let i = 1; i <= 5; i++) { due += 1000; await wait(due - performance.now()); due = Math.max(due, performance.now() - 40); light(i); sound.beep(); }
      await Promise.all([wait(700 + Math.random() * 1900), drivers]);
      for (let r; r !== sound.ready;) await (r = sound.ready); // sound may be switched on during the lights
      light(0); cover(false); grid = false; outAt = burst = performance.now(); nextVisit = outAt + (wish ? 1500 : between(3e3, 25e3));
      say('Lights out');
      await sound.launch(); label();
    } finally { busy = false; $('shuffle').disabled = false; }
  };
  $('stage').classList.add('on');

  // --- camera and formation
  // a new formation for every line-up: a random shape, loosely held, in which nobody hides behind anybody
  let form = 1, formed = {};
  const formation = (n, tall) => {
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
  const spots = n => {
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
    const key = [n, tall, form].join(); if (formed.key !== key) formed = { key, P: formation(n, tall) };
    return [...formed.P];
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
  // --- the marshals' acts. Each one gets a list of [second, x to run to]; link and lost are [from, to] in seconds.
  const invite = (P, dist, view, half) => {
    const n = extras.length, z = Math.min(innerWidth / innerHeight < .8 ? -2.6 : -3, Math.min(...P.map(p => p[1])) - 1.25), deep = (dist - z) / dist, side = Math.random() < .5 ? -1 : 1;
    const out = view * (dist - z) + .9, hi = view * dist, speed = zany.runSpeed; // out: just past the edge of the picture
    const act = n === 1 ? 'solo' : wish === 'group' || wish === 'chase' ? wish : Math.random() < .68 ? 'group' : 'chase';
    let men;
    if (act === 'solo') { // runs in, dances in a gap or beside the drivers, runs off again
      const xs = P.map(p => p[0]).sort((a, b) => a - b), edge = Math.min(half + .25, hi - .35), gaps = [-edge, edge, ...xs.slice(1).map((x, i) => (x + xs[i]) / 2)];
      const x = gaps[some(gaps.length)] * deep, stay = between(14, 24);
      men = [{ x: side * out, path: [[0, x], [stay, (Math.random() < .5 ? -1 : 1) * out]] }];
    } else if (act === 'chase') { // straight across after each other, the last one well behind, and then all the way back
      const back = 2 * out / speed + 3.4;
      men = extras.map((_, i) => { const late = i * .42 + (i === n - 1) * .9; return { x: side * out, path: [[late, -side * out], [back + (n - 1 - i) * .42 + (i === 0) * .9, side * out]] }; });
    } else { // dance side by side, then arm in arm; all run off except one, who takes a moment to notice
      const wide = (P.length > 4 ? n * .72 + .3 : n * .47 + .25) / 2 / deep, mid = side * Math.max(0, Math.min(half + wide - .1, hi - wide)) * deep;
      const meet = 2 * out / speed + 5, end = meet + 1 + loop * 1.25;
      men = extras.map((_, i) => {
        const o = i - (n - 1) / 2, turn = side > 0 ? n - 1 - i : i, last = turn === n - 1; // whoever is nearest to the exit goes first
        const from = i === 0 ? -1 : i === n - 1 ? 1 : side;
        return { x: from * (out + (i === 1 && n === 3) * .8), path: [[0, mid + o * .72], [meet, mid + o * .47], [last ? end + 3.2 : end + turn * .3, side * out]], link: [meet + .7, end - .2], lost: last && [end + .3, end + 3.1], left: i < n - 1, right: i > 0 };
      });
    }
    return { t0: performance.now(), out, men: men.map((m, i) => ({ left: false, right: false, ...m, i, a: extras[i], z, run: 1, yaw: Math.sign(m.path[0][1] - m.x) * 1.4, link_: 0, lost_: 0 })) };
  };
  const perform = (dt, now) => {
    const at = (now - visit.t0) / 1000, busyIn = r => +(!!r && at > r[0] && at < r[1]);
    let left = 0;
    const seen = visit.men.filter(m => {
      const k = m.path.findLastIndex(p => at >= p[0]), to = k < 0 ? m.x : m.path[k][1], d = to - m.x, far = Math.abs(d) > .3;
      if (k < m.path.length - 1 || Math.abs(d) > .02) left++;
      m.x += Math.sign(d) * Math.min(Math.abs(d), Math.min(zany.runSpeed, Math.abs(d) * 7 + .1) * dt * (far ? Math.max(.25, m.run) : .25));
      m.run += (far - m.run) * Math.min(1, dt * 9);
      m.yaw += ((far ? Math.sign(d) * 1.4 : -m.x * .06) - m.yaw) * Math.min(1, dt * 9);
      m.link_ += (busyIn(m.link) - m.link_) * Math.min(1, dt * 5); m.lost_ += (busyIn(m.lost) - m.lost_) * Math.min(1, dt * 5);
      return Math.abs(m.x) < visit.out - .01;
    });
    if (!left) { visit = null; nextVisit = now + (wish ? 5e3 : between(40e3, 100e3)); }
    return seen;
  };
  let dealt, ctx, prev = performance.now(), slow = 0, frames = 0;
  const tick = nowMs => {
    requestAnimationFrame(tick);
    const now = performance.now(), dt = Math.min(.1, (now - prev) / 1000); prev = now;
    const wall = now / 1000, t = debug ? +(window.T ?? q.get('t')) : grid ? .1 + .045 * Math.sin(wall * 7) : sound.now(), beat = (t - .04) / (loop / 16);
    // drop resolution only when the graphics chip clearly cannot keep up
    if (!debug && document.visibilityState === 'visible' && now - swapAt > 2500) { frames++; if (dt > .026) slow++; if (frames >= 90) { if (slow > 55 && R.scale > .5) R.scale *= .82; frames = slow = 0; } } else frames = slow = 0;
    const P = spots(crew.length || 2), feet = new Float32Array((crew.length + extras.length) * 8), age = (now - swapAt) / 1000;
    const asp = innerWidth / innerHeight, half = Math.max(...P.map(p => Math.abs(p[0]))) + .62, fov = .50, tan = Math.tan(fov / 2);
    const full = crew.length > 1 && shot(P, asp, tan), zs = P.map(p => p[1]), area = [full ? Math.max(1, (half + .3) / 3.2, (Math.max(...zs) - Math.min(...zs) + 2.6) / 5.4) : 1, full ? full.zc : 0];
    const near = full ? full.D + full.zc : Math.max(1.16 / tan, half / (tan * asp)) + Math.max(...zs), pull = crew.length > 6 ? .12 : asp < .8 ? .35 : .09;
    if (extras.length && !visit && !grid && now > nextVisit) visit = invite(P, near * (1 + pull), tan * asp, half);
    const guests = visit ? perform(dt, now) : [];
    notice += ((visit ? 1 : 0) - notice) * Math.min(1, dt * 1.6); // the camera steps back and holds still for them
    const dist = near * (1 + pull * notice);
    guests.forEach((m, i) => { P[crew.length + i] = [m.x, m.z]; });
    const all = [...crew, ...guests.map(m => m.a)];
    all.forEach((a, i) => {
      const [x, z] = P[i], h = a.driver.height * (.985), m = guests[i - crew.length], k = debug || m ? 1 : Math.min(1, Math.max(0, age * 2.2 - i * Math.min(.16, 1.2 / crew.length))), e = 1 + 2.2 * (k - 1) ** 3 + 1.2 * (k - 1) ** 2;
      const ptr = m ? zany.pose(crew.length + m.i, t, wall, dt, m.run, m.link_, m.lost_, m.left, m.right) : zany.pose(i, t, wall, debug ? 0 : dt);
      a.B.set(new Float32Array(inst.exports.mem.buffer, ptr, bones * 12));
      R.place(a, x, z, m ? m.yaw : -x * .10 + (1 - k) * 2.6 + (debug ? +(q.get('yaw') || 0) : 0), h * Math.max(.001, e));
      for (let s = 0; s < 2; s++) { // ankle bone -> contact shadow
        const o = (5 + s * 9 + 8) * 12, r = [(s ? 1 : -1) * .095, .085, .04], w = [0, 1, 2].map(j => a.B[o + j * 4] * r[0] + a.B[o + j * 4 + 1] * r[1] + a.B[o + j * 4 + 2] * r[2] + a.B[o + j * 4 + 3]);
        const m = a.M; feet.set([m[0] * w[0] + m[8] * w[2] + m[12], 0, m[2] * w[0] + m[10] * w[2] + m[14], Math.max(0, w[1] - .085)], (i * 2 + s) * 4);
      }
    });
    const sw = debug ? 0 : Math.sin(wall * .23) * .20 * (1 - .75 * notice), push = debug ? 0 : Math.sin(wall * .17) * .16;
    let at = [0, .95, 0], eye = [Math.sin(sw) * dist, 1.18 + .25 * Math.sin(wall * .13) * !debug, Math.cos(sw) * (dist - push)];
    if (full) { const D = full.D * (1 + pull * notice) - push, a = sw * (crew.length > 6 ? .35 : .5); at = [0, full.y, full.zc]; eye = [Math.sin(a) * full.cs * D, full.y + full.sn * D, full.zc + Math.cos(a) * full.cs * D]; }
    if (q.has('face')) { at = [P[0][0], 1.50, P[0][1]]; const y = +(q.get('orbit') || 0); eye = [at[0] + Math.sin(y) * 1.7, 1.56, at[2] + Math.cos(y) * 1.7]; }
    const out = (now - outAt) / 1000; // since lights out: the camera shakes as the field launches
    if (out < .9) { const k = (.9 - out) ** 2 * .05; at = [at[0] + Math.sin(now * .071) * k, at[1] + Math.sin(now * .093) * k, at[2]]; }
    R.frame(all, { area, eye, at, fov, time: wall, beat, feet, confetti: (now - burst) / 1000, flash: Math.max(0, 1 - out * 3) });
    const seats = [form, asp.toFixed(2)].join(); if (crew.length && dealt !== seats) { dealt = seats; R.deal(crew); }
    const list = asp < .8 && crew.length > 2 && !full; $('labels').classList.toggle('tags', !!full); $('labels').classList.toggle('many', crew.length > 6 || !!full && asp < .8 && crew.length > 3); $('labels').classList.toggle('list', list); // narrow screens get a line-up instead of floating names
    if (full) crew.forEach(a => { const p = R.project([a.x, 1.80 * a.driver.height + .05, a.z]); a.label.style.zIndex = Math.round(a.z * 10) + 100; a.label.style.transform = `translate(${p[0] * innerWidth}px,${p[1] * innerHeight}px) translate(-50%,-100%)`; }); // name tags above the heads
    else crew.forEach(a => { if (list) { a.label.style.transform = ''; return; } const p = R.project([a.x, 0, a.z + .32]); a.label.style.transform = `translate(${p[0] * innerWidth}px,${Math.min(innerHeight - 78, p[1] * innerHeight + 8)}px) translateX(-50%)`; });
    window.ready = crew.length > 0;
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
  const first = e => { if (!debug && sound.on && !sound.audible && !e.target.closest?.('#bar, #gate')) joinSound().catch(fail); };
  ['touchend', 'mousedown'].forEach(e => addEventListener(e, first));
  addEventListener('keydown', e => { if (e.repeat || e.metaKey || e.ctrlKey || e.target.tagName === 'BUTTON' && (e.key === ' ' || e.key === 'Enter')) return; if ($('gate').classList.contains('on')) { if (e.key === ' ' || e.key === 'Enter') $('go').click(); return; } if (e.key === ' ') $('shuffle').click(); else if (e.key === 's') $('sound').click(); });
  let idle; const wake = () => { document.body.classList.remove('idle'); clearTimeout(idle); idle = setTimeout(() => document.body.classList.add('idle'), 3000); };
  ['pointermove', 'pointerdown', 'keydown'].forEach(e => addEventListener(e, wake)); wake(); label();
  if (!debug) {
    ctx = new AudioContext(); // starts suspended until the first click, unless the browser already trusts this page
    sound.load(ctx).catch(fail); ctx.onstatechange = label;
    // the drivers and the song load behind the Go button; a slow or blocked song doesn't hold it up for long
    const next = lineup(), made = build(next); made.catch(() => {});
    await Promise.race([sound.prime(), wait(5000)]);
    $('go').disabled = false; $('go').focus({ preventScroll: true });
    $('go').onclick = async () => {
      $('go').onclick = null; sound.touch(); // first, while the tap still counts
      await Promise.race([ctx.resume(), wait(500)]);
      $('gate').classList.remove('on'); start(next, made);
    };
  } else { cover(false); $('gate').classList.remove('on'); enter(await build(lineup())); }
} catch (e) { fail(e); }
