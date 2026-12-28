//go:build js && wasm

// The WebAssembly module. The page runs one instance for animation and a few
// more inside workers that sculpt avatars and render the fallback music.
package main

import (
	"encoding/json"
	"syscall/js"
	"unsafe"

	"zanystars/engine"
)

var dancers []*engine.Dancer

func bytesOf(b []byte) js.Value {
	a := js.Global().Get("Uint8Array").New(len(b))
	js.CopyBytesToJS(a, b)
	return a
}

func floats(f []float32) js.Value {
	return bytesOf(unsafe.Slice((*byte)(unsafe.Pointer(&f[0])), len(f)*4))
}

func jsonOf(v any) js.Value {
	b, _ := json.Marshal(v)
	return js.Global().Get("JSON").Call("parse", string(b))
}

func main() {
	api := map[string]any{
		"loop":     engine.Loop,
		"bones":    engine.NBones,
		"stride":   engine.Stride,
		"cast":     jsonOf(engine.Cast),
		"runSpeed": engine.RunSpeed,
		"marshals": jsonOf(engine.Marshals),
		"teams":    jsonOf(engine.Teams),
		"face":     jsonOf([]float32{engine.HC.X, engine.HC.Y, engine.HC.Z, engine.EyeC.X, engine.EyeC.Y, engine.EyeC.Z}),
		"build": js.FuncOf(func(_ js.Value, a []js.Value) any {
			// numbers past the drivers are the track marshals
			i, who := a[0].Int(), engine.Cast
			if i >= len(who) {
				i, who = i-len(who), engine.Marshals
			}
			m := engine.Build(who[i], float32(a[1].Float()))
			return map[string]any{"verts": bytesOf(m.Verts), "index": bytesOf(m.Index), "parts": jsonOf(m.Parts), "tris": m.NT}
		}),
		"synth": js.FuncOf(func(_ js.Value, a []js.Value) any {
			l, r := engine.Synth(a[0].Int())
			return map[string]any{"l": floats(l), "r": floats(r)}
		}),
		// beep(rate) renders the sound of one start light
		"beep": js.FuncOf(func(_ js.Value, a []js.Value) any { return floats(engine.LightBeep(a[0].Int())) }),
		// start(drivers, seed, m) sets up these cast members, each with their own style, followed by m clumsy marshals
		"start": js.FuncOf(func(_ js.Value, a []js.Value) any {
			dancers = nil
			for i := 0; i < a[0].Length(); i++ {
				dancers = append(dancers, engine.NewDancer(a[0].Index(i).Int()))
			}
			for i := 0; i < a[2].Int(); i++ {
				m := engine.NewDancer(100 + a[1].Int() + i)
				m.Clumsy = true
				dancers = append(dancers, m)
			}
			return nil
		}),
		// pose(i, songSeconds, wallSeconds, dt) returns the address of the matrices,
		// so the renderer can read them from linear memory without copying.
		"pose": js.FuncOf(func(_ js.Value, a []js.Value) any {
			d := dancers[a[0].Int()]
			if len(a) > 4 { // marshals: run, link, lost, neighbour left, neighbour right
				f := func(i int) float32 { return float32(a[i].Float()) }
				d.Mood = engine.Mood{Run: f(4), Link: f(5), Lost: f(6), Left: a[7].Bool(), Right: a[8].Bool()}
			}
			d.Pose(float32(a[1].Float()), float32(a[2].Float()), float32(a[3].Float()))
			return int(uintptr(unsafe.Pointer(&d.Bones[0])))
		}),
	}
	js.Global().Set("zany", js.ValueOf(api))
	select {}
}
