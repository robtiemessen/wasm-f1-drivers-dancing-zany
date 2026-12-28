// Paints each driver's suit lettering and facial detail onto one texture:
// top-left = suit front, top-right = suit back, bottom-left = face.
const css = h => '#' + h.toString(16).padStart(6, '0');
const Q = 1024;

export function paint(d, team, face) {
  const c = document.createElement('canvas');
  c.width = c.height = Q * 2;
  const g = c.getContext('2d');
  const cond = '"Avenir Next Condensed","Roboto Condensed","Arial Narrow",sans-serif';
  const text = (s, x, y, size, col, w = 800, max = 900) => {
    g.font = `italic ${w} ${size}px ${cond}`;
    g.textAlign = 'center'; g.textBaseline = 'middle'; g.fillStyle = col;
    g.fillText(s, x, y, max);
  };
  // suit space: 0.54 m wide, 0.58 m tall, from y = 0.80 to 1.38
  const X = m => (m / .54 + .5) * Q, Y = m => (1 - (m - .80) / .58) * Q, S = m => m / .54 * Q;
  const ink = css(team.ink), acc = css(team.accent);

  // front
  g.save(); g.beginPath(); g.rect(0, 0, Q, Q); g.clip();
  g.strokeStyle = 'rgba(0,0,0,.38)'; g.lineWidth = 5;
  g.beginPath(); g.moveTo(X(0), Y(1.34)); g.lineTo(X(0), Y(.97)); g.stroke();
  g.strokeStyle = 'rgba(255,255,255,.30)'; g.lineWidth = 2; g.setLineDash([5, 5]); g.stroke(); g.setLineDash([]);
  g.fillStyle = '#c9ccd2'; g.fillRect(X(0) - 6, Y(1.325), 12, 26);
  text(team.name.toUpperCase(), X(0), Y(1.165), S(.038), ink, 800, S(.172));
  if (d.num < 900) { // marshals only get the word on the chest
  g.fillStyle = acc; g.fillRect(X(-.080), Y(1.140), S(.16), S(.007));
  text(String(d.num), X(.062), Y(1.228), S(.058), ink, 900);
  flag(g, d.flag, X(-.088), Y(1.248), S(.050), S(.033));
  text(d.short, X(-.063), Y(1.203), S(.017), ink, 700, S(.075));
  }
  // seams
  g.strokeStyle = 'rgba(0,0,0,.16)'; g.lineWidth = 3;
  for (const s of [-1, 1]) { g.beginPath(); g.moveTo(X(s * .12), Y(1.34)); g.quadraticCurveTo(X(s * .105), Y(1.1), X(s * .125), Y(.8)); g.stroke(); }
  g.restore();

  // back
  g.save(); g.translate(Q, 0); g.beginPath(); g.rect(0, 0, Q, Q); g.clip();
  text(d.short || team.name.toUpperCase(), X(0), Y(1.255), S(.044), ink, 800, S(.24));
  if (d.short) text(String(d.num), X(0), Y(1.13), S(.15), ink, 900);
  g.restore();

  // face space: 0.26 m wide, 0.34 m tall, centred on the skull
  g.save(); g.translate(0, Q); g.beginPath(); g.rect(0, 0, Q, Q); g.clip();
  const U = m => (m / .26 + .5) * Q, W = m => (1 - (m + .17) / .34) * Q, R = m => m / .26 * Q;
  const blob = (x, y, r, col, a, sy = 1) => {
    g.save(); g.translate(U(x), W(y)); g.scale(1, sy);
    const h = g.createRadialGradient(0, 0, 0, 0, 0, R(r));
    h.addColorStop(0, `rgba(${col},${a})`); h.addColorStop(.5, `rgba(${col},${a * .55})`); h.addColorStop(1, `rgba(${col},0)`);
    g.fillStyle = h; g.fillRect(-R(r), -R(r), R(r) * 2, R(r) * 2); g.restore();
  };
  const ey = face[4] - face[1], ex = face[3];
  let seed = d.num * 97 + 13;
  const rnd = () => (seed = seed * 16807 % 2147483647) / 2147483647;
  for (const s of [-1, 1]) {
    blob(s * .058, -.030, .034, '214,72,58', .26);
    blob(s * ex, ey, .040, '110,48,36', .20, .8);
    blob(s * ex * .95, ey - .026, .022, '96,50,60', .14 + .16 * d.age, .45);
    blob(s * .112, 0, .03, '205,70,55', .20);
  }
  blob(0, -.036, .022, '214,70,55', .20);
  blob(0, -.094, .020, '100,45,35', .20, .4);
  // expression and age lines
  g.lineCap = 'round';
  const line = (a, w, ...p) => { g.strokeStyle = `rgba(95,42,30,${a})`; g.lineWidth = R(w); g.beginPath(); g.moveTo(U(p[0]), W(p[1])); g.quadraticCurveTo(U(p[2]), W(p[3]), U(p[4]), W(p[5])); g.stroke(); };
  g.filter = 'blur(3px)';
  for (const s of [-1, 1]) {
    line(.20 + .22 * d.age, .0020, s * .024, -.040, s * .046, -.050, s * .049, -.076);
    if (d.age > .25) for (let i = 0; i < 3; i++) line(.28 * d.age, .0012, s * .074, .012 - i * .007, s * .080, .013 - i * .010, s * .087, .016 - i * .013);
  }
  if (d.age > .3) for (let i = 0; i < 3; i++) line(.22 * d.age, .0014, -.045, .066 + i * .011, 0, .071 + i * .011, .045, .066 + i * .011);
  g.filter = 'none';
  // pores and freckles
  for (let i = 0; i < 2600; i++) { g.fillStyle = rnd() > .5 ? 'rgba(90,40,25,.05)' : 'rgba(255,225,200,.05)'; g.beginPath(); g.arc(rnd() * Q, rnd() * Q, 1 + rnd() * 2, 0, 7); g.fill(); }
  // stubble
  if (d.beard) {
    const hc = [d.hair >> 16 & 255, d.hair >> 8 & 255, d.hair & 255].map(v => v * .55 | 0).join();
    const inBeard = (x, y) => {
      const dx = Math.abs(x) / .085, t = -y;
      if (t < .040 + .040 * (1 - dx * dx) && !(Math.abs(x) < .036 && t > .055)) return 0;
      const m = Math.hypot(x / .034, (y + .078) / .012);
      return m < 1 ? 0 : Math.min(1, (t - .030) / .04) * Math.min(1, (m - 1) * 3);
    };
    const full = d.beard === 2;
    g.filter = 'blur(9px)'; g.fillStyle = `rgba(${hc},${full ? .34 : d.beard === 3 ? .10 : .17})`;
    for (let x = -.1; x < .1; x += .006) for (let y = -.17; y < -.03; y += .006) if (inBeard(x, y) > .35) g.fillRect(U(x), W(y), R(.007), R(.007));
    g.filter = 'none'; g.lineWidth = 1.7;
    const n = full ? 9000 : d.beard === 3 ? 2500 : 6500;
    for (let i = 0; i < n; i++) {
      const x = (rnd() - .5) * .2, y = -.03 - rnd() * .14;
      if (rnd() > inBeard(x, y)) continue;
      g.strokeStyle = `rgba(${hc},${.25 + rnd() * .3})`;
      g.beginPath(); g.moveTo(U(x), W(y)); g.lineTo(U(x + x * .02 + (rnd() - .5) * .001), W(y - .0024)); g.stroke();
    }
  }
  g.restore();
  return c;
}

export function flag(g, f, x, y, w, h) {
  const H = (...c) => c.forEach((k, i) => { g.fillStyle = k; g.fillRect(x, y + h * i / c.length, w, h / c.length + 1); });
  const V = (...c) => c.forEach((k, i) => { g.fillStyle = k; g.fillRect(x + w * i / c.length, y, w / c.length + 1, h); });
  const disc = (k, r, cx = .5) => { g.fillStyle = k; g.beginPath(); g.arc(x + w * cx, y + h / 2, h * r, 0, 7); g.fill(); };
  const jack = (x, y, w, h) => {
    g.save(); g.beginPath(); g.rect(x, y, w, h); g.clip(); g.fillStyle = '#012169'; g.fillRect(x, y, w, h);
    const X = (k, l) => { g.strokeStyle = k; g.lineWidth = l * h; g.beginPath(); g.moveTo(x, y); g.lineTo(x + w, y + h); g.moveTo(x + w, y); g.lineTo(x, y + h); g.stroke(); };
    const P = (k, l) => { g.fillStyle = k; g.fillRect(x + w / 2 - l * h / 2, y, l * h, h); g.fillRect(x, y + h / 2 - l * h / 2, w, l * h); };
    X('#fff', .2); X('#c8102e', .08); P('#fff', .33); P('#c8102e', .2); g.restore();
  };
  ({
    nl: () => H('#ae1c28', '#fff', '#21468b'), it: () => V('#009246', '#fff', '#ce2b37'), fr: () => V('#0055a4', '#fff', '#ef4135'),
    de: () => H('#111', '#dd0000', '#ffce00'), mc: () => H('#ce1126', '#fff'), th: () => H('#a51931', '#f4f5f8', '#2d2a4a', '#2d2a4a', '#f4f5f8', '#a51931'),
    es: () => H('#aa151b', '#f1bf00', '#f1bf00', '#aa151b'), ar: () => { H('#74acdf', '#fff', '#74acdf'); disc('#f6b40e', .13); },
    mx: () => { V('#006847', '#fff', '#ce1126'); disc('#8a5a2b', .12); }, jp: () => { H('#fff'); disc('#bc002d', .3); },
    fi: () => { H('#fff'); g.fillStyle = '#003580'; g.fillRect(x + w * .28, y, w * .16, h); g.fillRect(x, y + h * .38, w, h * .24); },
    ca: () => {
      V('#ff0000', '#fff', '#fff', '#ff0000'); g.fillStyle = '#ff0000'; g.beginPath();
      const leaf = [[0, -.40], [.07, -.27], [.15, -.31], [.12, -.10], [.22, -.20], [.25, -.14], [.36, -.16], [.32, -.04], [.38, 0], [.20, .15], [.22, .22], [.02, .19], [.02, .38]]; // right half, top to stem
      [...leaf, ...leaf.map(([a, b]) => [-a, b]).reverse()].forEach(([a, b]) => g.lineTo(x + w / 2 + a * h, y + h / 2 + b * h)); g.fill();
    },
    br: () => { H('#009c3b'); g.fillStyle = '#ffdf00'; g.beginPath(); g.moveTo(x + w * .08, y + h / 2); g.lineTo(x + w / 2, y + h * .1); g.lineTo(x + w * .92, y + h / 2); g.lineTo(x + w / 2, y + h * .9); g.fill(); disc('#002776', .22); },
    gb: () => jack(x, y, w, h),
    au: () => { H('#012169'); jack(x, y, w / 2, h / 2); g.fillStyle = '#fff'; [[.25, .76], [.75, .2], [.75, .82], [.64, .46], [.87, .4]].forEach(p => { g.beginPath(); g.arc(x + w * p[0], y + h * p[1], h * .06, 0, 7); g.fill(); }); },
    nz: () => { H('#012169'); jack(x, y, w / 2, h / 2); g.fillStyle = '#e4002b'; [[.75, .2], [.75, .82], [.64, .46], [.87, .4]].forEach(p => { g.beginPath(); g.arc(x + w * p[0], y + h * p[1], h * .07, 0, 7); g.fill(); }); },
  })[f]?.();
}
