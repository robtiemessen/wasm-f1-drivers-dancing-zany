package engine

import "math"

// Synth renders one seamless 16-beat loop of an original electro groove at the
// routine's tempo. It is the fallback when the original sound cannot play.
func Synth(rate int) (left, right []float32) {
	n := int(Loop * float64(rate))
	left, right = make([]float32, n), make([]float32, n)
	beat := 60.0 / BPM
	sr := float64(rate)
	r := rng(4242)
	add := func(at, length, pan, gain float64, f func(t float64) float64) {
		s := int(at * sr)
		for i := 0; i < int(length*sr); i++ {
			t := float64(i) / sr
			v := f(t) * gain * math.Min(1, (length-t)*200)
			o := (s + i) % n
			left[o] += float32(v * math.Sqrt(.5-pan*.5) * 1.414)
			right[o] += float32(v * math.Sqrt(.5+pan*.5) * 1.414)
		}
	}
	hz := func(m float64) float64 { return 440 * math.Pow(2, (m-69)/12) }
	ph := func(x float64) float64 { return math.Sin(2 * math.Pi * x) }

	for b := 0; b < Beats; b++ {
		t := float64(b) * beat
		frozen := b == 7 || b == 15 // the music drops out under the freeze
		if !frozen {
			add(t, .34, 0, .85, func(t float64) float64 {
				return math.Tanh(1.8*ph(46*t+9*(1-math.Exp(-t*32)))) * math.Exp(-t*9)
			})
		}
		if b%2 == 1 {
			lp := 0.0
			add(t, .22, .05, .34, func(t float64) float64 {
				w := float64(r.s())
				lp += (w - lp) * .35
				e := math.Exp(-t * 22)
				if t < .024 {
					e *= .5 + .5*math.Abs(ph(t*60))
				}
				return (w - lp) * e * 1.6
			})
		}
		for q := 0; q < 4; q++ {
			if frozen && q > 0 {
				continue
			}
			g := []float64{.05, .035, .12, .045}[q]
			d := []float64{70, 90, 26, 90}[q]
			prev := 0.0
			add(t+float64(q)*beat/4, .13, .3*float64(q%2*2-1), g, func(t float64) float64 {
				w := float64(r.s())
				v := w - prev
				prev = w
				return v * math.Exp(-t*d)
			})
		}
	}
	// squelchy bass
	bass := []struct{ s, n, l float64 }{{0, 33, 1}, {1.5, 33, .5}, {2.5, 45, .5}, {3, 36, .75}, {4, 29, 1}, {5.5, 29, .5}, {6, 31, .75}}
	for bar := 0; bar < 2; bar++ {
		for _, x := range bass {
			f, lp, bp := hz(x.n), 0.0, 0.0
			add((float64(bar)*8+x.s)*beat, x.l*beat*.9, 0, .30, func(t float64) float64 {
				p := math.Mod(t*f, 1)
				saw := 2*p - 1 + .6*ph(f*t*.5)
				c := 2 * math.Sin(math.Pi*(140+1500*math.Exp(-t*11))/sr)
				lp += c * bp
				bp += c * (saw - lp - .35*bp)
				return math.Tanh(lp*1.5) * math.Min(1, t*300)
			})
		}
	}
	// rubbery lead with an octave answer, plus chord stabs on the off-beats
	lead := []struct{ s, n float64 }{{0, 69}, {.75, 72}, {1.5, 76}, {2, 74}, {2.75, 72}, {3.5, 67}, {4, 69}, {4.5, 81}, {5, 79}, {5.75, 76}, {6.25, 74}, {6.5, 88}}
	for bar := 0; bar < 2; bar++ {
		for i, x := range lead {
			nn := x.n
			if bar == 1 && i > 7 {
				nn += 3
			}
			f := hz(nn)
			for e := 0; e < 3; e++ { // dotted echo
				g := .15 * math.Pow(.36, float64(e))
				add((float64(bar)*8+x.s+float64(e)*.75)*beat, .3, .35*float64(e%2*2-1)*float64(min(e, 1)), g, func(t float64) float64 {
					b := f * (1 + .05*math.Exp(-t*40))
					return math.Tanh(1.6*ph(b*t+.35*math.Exp(-t*9)*ph(2*f*t))) * math.Exp(-t*8) * math.Min(1, t*500)
				})
			}
		}
		for b := 0; b < 6; b++ {
			root := []float64{57, 57, 60, 60, 53, 55}[b]
			for _, iv := range []float64{0, 7, 12, 15} {
				f := hz(root + iv)
				add((float64(bar)*8+float64(b)+.5)*beat, .17, iv/15-.5, .045, func(t float64) float64 {
					return (math.Mod(t*f, 1) + math.Mod(t*f*1.006, 1) - 1) * math.Exp(-t*14) * math.Min(1, t*400)
				})
			}
		}
		// riser into the freeze
		lp := 0.0
		add((float64(bar)*8+6)*beat, beat*.72, 0, .10, func(t float64) float64 {
			lp += (float64(r.s()) - lp) * (.02 + t*.6)
			return lp * t * 3
		})
	}
	for i := range left {
		left[i] = float32(math.Tanh(float64(left[i])*1.05)) * .85
		right[i] = float32(math.Tanh(float64(right[i])*1.05)) * .85
	}
	return
}
