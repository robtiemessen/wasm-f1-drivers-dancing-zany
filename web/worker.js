// Sculpts avatars and renders music off the main thread.
importScripts('wasm_exec.js');
let ready;
onmessage = async ({ data }) => {
  if (data.module) {
    const go = new Go();
    ready = WebAssembly.instantiate(data.module, go.importObject).then(i => { go.run(i); });
    return;
  }
  await ready;
  if (data.build !== undefined) {
    const m = zany.build(data.build, data.coarse);
    postMessage({ id: data.id, mesh: m }, [m.verts.buffer, m.index.buffer]);
  } else if (data.beep) {
    const s = zany.beep(data.beep);
    postMessage({ id: data.id, beep: s }, [s.buffer]);
  } else if (data.synth) {
    const s = zany.synth(data.synth);
    postMessage({ id: data.id, synth: s }, [s.l.buffer, s.r.buffer]);
  }
};
