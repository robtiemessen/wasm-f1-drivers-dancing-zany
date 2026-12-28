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

var (
	dancers = map[int]*engine.Dancer{}
	last    int
)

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
		"gaits":    jsonOf(engine.Gaits),
		"marshals": jsonOf(engine.Marshals),
		"fire":     jsonOf(engine.Firefighter),
		"tricks":   jsonOf(engine.Tricks),
		"teams":    jsonOf(engine.Teams),
		"face":     jsonOf([]float32{engine.HC.X, engine.HC.Y, engine.HC.Z, engine.EyeC.X, engine.EyeC.Y, engine.EyeC.Z}),
		"build": js.FuncOf(func(_ js.Value, a []js.Value) any {
			// numbers past the drivers are the track marshals, and then comes the firefighter
			i, who := a[0].Int(), engine.Firefighter
			if n := len(engine.Cast); i < n {
				who = engine.Cast[i]
			} else if i-n < len(engine.Marshals) {
				who = engine.Marshals[i-n]
			}
			m := engine.Build(who, float32(a[1].Float()))
			return map[string]any{"verts": bytesOf(m.Verts), "index": bytesOf(m.Index), "parts": jsonOf(m.Parts), "tris": m.NT}
		}),
		"synth": js.FuncOf(func(_ js.Value, a []js.Value) any {
			l, r := engine.Synth(a[0].Int())
			return map[string]any{"l": floats(l), "r": floats(r)}
		}),
		// beep(rate) renders the sound of one start light
		"beep": js.FuncOf(func(_ js.Value, a []js.Value) any { return floats(engine.LightBeep(a[0].Int())) }),
		// add(i, clumsy) brings somebody on stage and returns their number; i decides on the style
		"add": js.FuncOf(func(_ js.Value, a []js.Value) any {
			last++
			d := engine.NewDancer(a[0].Int())
			d.Clumsy = a[1].Bool()
			dancers[last] = d
			return last
		}),
		"remove": js.FuncOf(func(_ js.Value, a []js.Value) any {
			delete(dancers, a[0].Int())
			return nil
		}),
		// act(number, go, style, tempo, wave, push) is for drivers who come and go
		"act": js.FuncOf(func(_ js.Value, a []js.Value) any {
			d, f := dancers[a[0].Int()], func(i int) float32 { return float32(a[i].Float()) }
			d.Go, d.Style, d.Tempo, d.Wave, d.Push = f(1), a[2].Int(), f(3), f(4), f(5)
			return nil
		}),
		// mood(number, run, link, lost, neighbour left, neighbour right) is for marshals
		"mood": js.FuncOf(func(_ js.Value, a []js.Value) any {
			f := func(i int) float32 { return float32(a[i].Float()) }
			dancers[a[0].Int()].Mood = engine.Mood{Run: f(1), Link: f(2), Lost: f(3), Left: a[4].Bool(), Right: a[5].Bool()}
			return nil
		}),
		// show(number, trick, direction, beat) is for the firefighter; without a trick it's the ordinary dance
		"show": js.FuncOf(func(_ js.Value, a []js.Value) any {
			k := a[1].Int()
			dancers[a[0].Int()].Show = engine.Show{On: k >= 0, Kind: max(k, 0), Dir: float32(a[2].Float()), Beat: float32(a[3].Float())}
			return nil
		}),
		// pose(number, songSeconds, wallSeconds, dt) returns the address of the matrices,
		// so the renderer can read them from linear memory without copying.
		"pose": js.FuncOf(func(_ js.Value, a []js.Value) any {
			d, f := dancers[a[0].Int()], func(i int) float32 { return float32(a[i].Float()) }
			d.Pose(f(1), f(2), f(3))
			return int(uintptr(unsafe.Pointer(&d.Bones[0])))
		}),
	}
	js.Global().Set("zany", js.ValueOf(api))
	select {}
}
