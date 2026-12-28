// The dance follows the music's clock: the original song in SoundCloud's own player, which has to
// stay visible while it plays, or the built-in track when that is unavailable. Without music it
// follows plain time.
const SONG = 'https://soundcloud.com/fortnite-emotes-233882809/the-zany-emote';
const LEAD = .235, SPAN = 9.1495; // the song's first downbeat and the length of one round of the dance in it, in seconds
const OFFSET = .04; // the choreography is keyed with its first downbeat here

export class Sound {
  constructor(loop, render) {
    this.loop = loop; this.render = render; this.on = true; this.last = OFFSET; this.t0 = performance.now(); this.held = true;
    this.song = { state: 'none', halt: 0 }; // none, idle, priming, blocked, ready, starting, playing
  }
  // seconds into the dance, wrapped to one loop
  now() {
    if (this.held) return this.keep(OFFSET);
    if (this.song.state === 'playing') {
      const n = performance.now(), p = this.song.pos + Math.min(.4, (n - this.song.at) / 1000);
      return this.keep(p < LEAD ? OFFSET : (p - LEAD) % SPAN * this.loop / SPAN + OFFSET);
    }
    if (this.src) return this.keep(Math.max(0, this.ctx.currentTime - this.at - (this.ctx.outputLatency || .02)) + OFFSET);
    return this.keep((performance.now() - this.t0) / 1000);
  }
  keep(t) { this.last = t; return ((t % this.loop) + this.loop) % this.loop; }
  free(from = this.last) { this.t0 = performance.now() - from * 1000; this.held = false; }

  // --- the beep of a start light
  async load(ctx) {
    this.ctx = ctx; this.bus = ctx.createGain(); this.bus.connect(ctx.destination);
    const s = new Float32Array((await this.render({ beep: ctx.sampleRate })).beep.buffer);
    this.tone = ctx.createBuffer(1, s.length, ctx.sampleRate); this.tone.copyToChannel(s, 0);
  }
  get audible() { return this.on && this.ctx?.state === 'running'; }
  beep() {
    if (!this.audible || !this.tone) return;
    const s = this.ctx.createBufferSource(), g = this.ctx.createGain(); s.buffer = this.tone; g.gain.value = .8; s.connect(g).connect(this.bus); s.start(); this.started = (this.started || 0) + 1;
  }

  // --- music: prepare() during the red lights, launch() when they go out
  // hold keeps the dance waiting on its first pose; without it the dance carries on silently
  prepare(hold = true) {
    this.stop(); this.held = hold;
    this.show(this.audible);
    return this.ready = this.audible ? Promise.all([this.track(), this.prime()]) : Promise.resolve();
  }
  track() {
    return this.buf ||= this.render({ synth: this.ctx.sampleRate }).then(({ synth: s }) => {
      const l = new Float32Array(s.l.buffer), b = this.ctx.createBuffer(2, l.length, this.ctx.sampleRate);
      b.copyToChannel(l, 0); b.copyToChannel(new Float32Array(s.r.buffer), 1); return b;
    });
  }
  // from is the point in the dance where the music comes in
  async launch(from = OFFSET) {
    this.stop(); this.free(from);
    if (!this.audible) return;
    const turn = this.turn;
    if (this.song.state === 'ready' && await this.sing(from)) return;
    if (turn !== this.turn) return;
    this.free(this.held ? OFFSET : this.last);
    const b = await this.track(); if (turn !== this.turn) return;
    const skip = Math.max(0, this.now() - OFFSET), s = this.ctx.createBufferSource();
    s.buffer = b; s.loop = true; s.connect(this.bus); this.at = this.ctx.currentTime + .02 - skip; s.start(this.at + skip, skip); this.src = s;
  }
  stop() {
    this.turn = (this.turn || 0) + 1; // cancels a launch still waiting for the music
    this.src?.stop(); this.src = null;
    if (this.song.state === 'playing') { this.free(); this.song.state = 'idle'; this.song.halt = performance.now(); this.song.w.pause(); } else {
      if (this.song.state === 'starting') { this.song.state = 'idle'; this.song.halt = performance.now(); this.song.w.pause(); this.song.started(false); }
      this.free();
    }
  }

  // --- the SoundCloud player
  show(on) { document.body.classList.toggle('song', on); }
  // iPhones only play the song after a tap, and only if the player has fetched it before that tap. So the
  // page calls prime() right away, which tries once without sound. The first tap then unlocks it (touch), after
  // which it may start by itself for every line-up.
  touch() { if (!this.song.tapped && ['idle', 'priming', 'blocked', 'ready'].includes(this.song.state)) { this.song.touched = true; this.sample(); } }
  sample() { const g = this.song; g.state = 'priming'; g.w.setVolume(0); g.w.play(); }
  // lets the song play inaudibly for a moment, so that it can start on cue
  prime() {
    const g = this.song;
    if (g.state === 'ready') return;
    return new Promise(done => {
      setTimeout(done, 6000); // too slow or not allowed: the built-in track takes over
      g.primed = done;
      this.player().then(() => { if (g.state === 'idle' || g.state === 'blocked') this.sample(); }, done);
    });
  }
  player() {
    const g = this.song;
    return g.load ||= new Promise((ok, no) => {
      const s = document.createElement('script'); s.src = 'https://w.soundcloud.com/player/api.js';
      s.onerror = () => { g.load = null; no(new Error('offline')); };
      s.onload = () => {
        const f = document.createElement('iframe'), E = SC.Widget.Events;
        f.allow = 'autoplay'; f.title = 'The Zany Emote on SoundCloud';
        f.src = 'https://w.soundcloud.com/player/?url=' + encodeURIComponent(SONG) + '&auto_play=false&color=%23e8101f&show_teaser=false';
        document.getElementById('song').replaceChildren(f);
        const w = g.w = SC.Widget(f);
        w.bind(E.READY, () => { g.state = 'idle'; ok(); });
        w.bind(E.ERROR, () => { g.state = 'none'; g.primed?.(); });
        w.bind(E.PLAY_PROGRESS, e => { const pos = e.currentPosition / 1000; this.progress(pos); this.encore(pos, pos / e.relativePosition); });
        w.bind(E.PAUSE, () => { if (g.state === 'priming') { g.state = 'blocked'; g.touched = false; g.primed?.(); return; } if (g.state === 'playing') { this.free(); g.state = 'idle'; g.halt = performance.now(); } }); // paused on the bar: the dance goes on in silence
        // a song that ends says it's paused first, so by now the state is idle; the dance goes on until the first note
        w.bind(E.FINISH, () => { if (this.audible && !this.held && (g.state === 'playing' || g.state === 'idle' && performance.now() - g.halt < 2000)) { g.state = 'idle'; g.halt = 0; w.seekTo(0); w.play(); } });
      };
      document.head.append(s);
    });
  }
  // just before the song ends it goes back a whole number of rounds, so that neither the music nor the dance misses a beat
  encore(pos, length) {
    const g = this.song, rounds = Math.floor((length - LEAD - .5) / SPAN);
    if (g.state !== 'playing' || !(rounds > 1) || pos < LEAD + rounds * SPAN || performance.now() - (g.again || 0) < 1500) return;
    g.again = performance.now(); g.w.seekTo(1000 * (pos - rounds * SPAN));
  }
  progress(pos) {
    const g = this.song;
    if (g.state === 'priming' || g.state === 'blocked' && (this.held || !this.audible)) {
      g.state = 'ready'; g.tapped ||= g.touched; g.w.pause(); g.w.seekTo(0); g.w.setVolume(100); g.primed?.(); return;
    }
    if (g.state === 'starting' || (g.state === 'idle' || g.state === 'blocked') && this.audible && !this.held && performance.now() - g.halt > 500) { // our cue, or play pressed on the bar
      if (g.state !== 'starting') { this.turn++; g.tapped = true; this.src?.stop(); this.src = null; }
      g.state = 'playing'; this.held = false; g.started?.(true);
    }
    if (g.state === 'playing') { g.pos = pos; g.at = performance.now(); }
  }
  sing(from) {
    const g = this.song, turn = this.turn; g.state = 'starting'; this.held = from === OFFSET; // at the start the dance waits for the first note
    if (from !== OFFSET) g.w.seekTo(1000 * (LEAD + ((from - OFFSET + this.loop) % this.loop) * SPAN / this.loop));
    g.w.play();
    return new Promise(done => {
      g.started = done;
      setTimeout(() => { if (g.state === 'starting' && turn === this.turn) { g.state = 'idle'; g.halt = performance.now(); g.w.pause(); } done(g.state === 'playing'); }, 1500);
    });
  }
}
