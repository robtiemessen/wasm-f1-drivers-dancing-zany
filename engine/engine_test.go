package engine

import (
	"math"
	"testing"
	"time"
)

func TestCastBuilds(t *testing.T) {
	seen := map[string]bool{}
	for _, c := range append(append(append([]*Star(nil), Cast...), Marshals...), Firefighter) {
		if seen[c.Name] {
			t.Errorf("duplicate %s", c.Name)
		}
		seen[c.Name] = true
		if _, ok := Teams[c.Team]; !ok {
			t.Errorf("%s: unknown team %q", c.Name, c.Team)
		}
		t.Run(c.Short, func(t *testing.T) {
			t.Parallel() // each driver is independent
			t0 := time.Now()
			m := Build(c, 1)
			t.Logf("%-18s %6d verts %6d tris %v", c.Name, m.NV, m.NT, time.Since(t0).Round(time.Millisecond))
			if m.NV < 20000 || m.NV > 250000 {
				t.Errorf("%s: suspicious vertex count %d", c.Name, m.NV)
			}
			for _, p := range m.Parts {
				if p.Count == 0 {
					t.Errorf("%s: part %s is empty", c.Name, p.Name)
				}
			}
			far := Build(c, 2.6) // as used on a full grid
			t.Logf("%-18s full grid: %6d tris", c.Name, far.NT)
			limit := m.NT / 4
			if c.Style == HairBraids { // braids keep their detail
				limit = m.NT / 3
			}
			if far.NT > limit || len(far.Parts) != len(m.Parts) {
				t.Errorf("%s: light version has %d tris, %d parts", c.Name, far.NT, len(far.Parts))
			}
			for _, p := range far.Parts {
				if p.Count == 0 {
					t.Errorf("%s: light part %s is empty", c.Name, p.Name)
				}
			}
		})
	}
}

func BenchmarkBuild(b *testing.B) {
	for i := 0; i < b.N; i++ {
		Build(Cast[0], 1)
	}
}

func bonePos(d *Dancer, b int, p V) V {
	o := d.Bones[b*12:]
	return V{o[0]*p.X + o[1]*p.Y + o[2]*p.Z + o[3], o[4]*p.X + o[5]*p.Y + o[6]*p.Z + o[7], o[8]*p.X + o[9]*p.Y + o[10]*p.Z + o[11]}
}

// The routine must be finite, continuous (also across the loop) and keep feet above the floor.
func TestRoutine(t *testing.T) {
	for i := range Cast {
		testRoutine(t, NewDancer(i))
	}
}

func testRoutine(t *testing.T, d *Dancer) {
	var prev [NBones * 12]float32
	const dt = 1.0 / 120
	worst, wt, wb := float32(0), 0.0, 0
	for i := 0; float64(i)*dt <= Loop*2; i++ {
		tt := float64(i) * dt
		d.Pose(float32(math.Mod(tt, Loop)), float32(tt), dt)
		for j, x := range d.Bones {
			if x != x {
				t.Fatalf("NaN at %.2f bone %d", tt, j/12)
			}
			if i > 0 && j%4 == 3 && j/12 < BLid {
				if v := abs(x - prev[j]); v > worst {
					worst, wt, wb = v, tt, j/12
				}
			}
		}
		prev = d.Bones
		for s := 0; s < 2; s++ {
			if y := bonePos(d, bSide+s*sideN+sFoot, side(AnkleR, s)).Y; y < AnkleR.Y-.012 {
				t.Fatalf("foot %d sinks to %.3f at %.2f", s, y, tt)
			}
		}
	}
	t.Logf("largest offset step %.3f at %.2fs bone %d", worst, wt, wb)
	if worst > .35 {
		t.Errorf("pop of %.2f at %.2fs in bone %d", worst, wt, wb)
	}
}

// Knees must alternate right, left, right, left, right, left, then the held right-knee freeze.
func TestLifts(t *testing.T) {
	for i := range Cast {
		testLifts(t, NewDancer(i))
	}
}

func testLifts(t *testing.T, d *Dancer) {
	for _, c := range []struct {
		t    float32
		side int
	}{{.40, 0}, {.94, 1}, {1.47, 0}, {1.98, 1}, {2.56, 0}, {3.12, 1}, {4.1, 0}, {4.97, 0}, {5.49, 1}, {6.07, 0}, {6.53, 1}, {7.13, 0}, {7.67, 1}, {8.7, 0}} {
		d.Pose(c.t, 0, 0)
		up := bonePos(d, bSide+c.side*sideN+sFoot, side(AnkleR, c.side)).Y
		dn := bonePos(d, bSide+(1-c.side)*sideN+sFoot, side(AnkleR, 1-c.side)).Y
		if up-dn < .2 {
			t.Errorf("t=%.2f: expected side %d lifted, got %.2f vs %.2f", c.t, c.side, up, dn)
		}
	}
}

// The marshal must make every kind of mistake, visibly, without glitches or feet through the floor.
func TestMarshal(t *testing.T) {
	d, good := NewDancer(3), NewDancer(3)
	d.Clumsy = true
	var off [slipKinds]float32
	var was [2][5]V
	var fast, when [2]float32
	const dt = 1.0 / 120
	for i := 0; float64(i)*dt < slipLen*slipKinds*4; i++ {
		tt := float32(float64(i) * dt)
		d.Pose(tt, tt, dt)
		good.Pose(tt, tt, dt)
		s := d.slipAt(tt)
		for j, x := range d.Bones {
			if x != x {
				t.Fatalf("NaN at %.2f bone %d", tt, j/12)
			}
		}
		for k, who := range []*Dancer{good, d} { // real speed of head, hands and feet
			for j, q := range [5]V{bonePos(who, BHead, HeadR), bonePos(who, bSide+sHand, side(WristR, 0)), bonePos(who, bSide+sideN+sHand, side(WristR, 1)),
				bonePos(who, bSide+sFoot, side(AnkleR, 0)), bonePos(who, bSide+sideN+sFoot, side(AnkleR, 1))} {
				if v := q.Sub(was[k][j]).Len() / dt; i > 0 && v > fast[k] {
					fast[k], when[k] = v, tt
				}
				was[k][j] = q
			}
		}
		for sd := 0; sd < 2; sd++ {
			b := bSide + sd*sideN
			if y := bonePos(d, b+sFoot, side(AnkleR, sd)).Y; y < AnkleR.Y-.012 {
				t.Fatalf("foot %d sinks to %.3f at %.2f", sd, y, tt)
			}
			w := side(WristR, sd)
			for k, x := range s.is {
				if x > .9 {
					off[k] = max(off[k], bonePos(d, b+sHand, w).Sub(bonePos(good, b+sHand, w)).Len())
				}
			}
		}
	}
	t.Logf("top speed: dancer %.1f m/s, marshal %.1f m/s at %.2fs", fast[0], fast[1], when[1])
	if fast[1] > 2*fast[0] {
		t.Errorf("marshal jumps: %.1f m/s at %.2fs", fast[1], when[1])
	}
	t.Logf("hands off by up to %.2f m per mistake", off)
	for k, x := range off {
		if k != slipClean && x < .15 {
			t.Errorf("mistake %d is hardly visible: %.2f", k, x)
		}
	}
}

// Jogging and the line dance must stay finite, above the floor and free of jumps, also while fading in and out.
func TestMarshalMoods(t *testing.T) {
	for _, m := range []Mood{{Run: 1}, {Link: 1, Left: true}, {Link: 1, Right: true}, {Link: 1, Left: true, Right: true}, {Lost: 1}} {
		d := NewDancer(5)
		d.Clumsy = true
		var was [4]V
		top, high := float32(0), float32(0)
		const dt = 1.0 / 120
		for i := 0; i < 120*24; i++ {
			tt := float32(i) * dt
			k := .5 - .5*cos(tt*.9)
			d.Mood = Mood{Run: m.Run * k, Link: m.Link * k, Lost: m.Lost * k, Left: m.Left, Right: m.Right}
			d.Pose(tt, tt, dt)
			for j, x := range d.Bones {
				if x != x {
					t.Fatalf("%+v: NaN at %.2f bone %d", m, tt, j/12)
				}
			}
			for s := 0; s < 2; s++ {
				b := bSide + s*sideN
				f := bonePos(d, b+sFoot, side(AnkleR, s))
				if f.Y < AnkleR.Y-.012 {
					t.Fatalf("%+v: foot %d sinks to %.3f at %.2f", m, s, f.Y, tt)
				}
				high = max(high, f.Y)
				for j, q := range [2]V{f, bonePos(d, b+sHand, side(WristR, s))} {
					if i > 0 {
						top = max(top, q.Sub(was[s*2+j]).Len()/dt)
					}
					was[s*2+j] = q
				}
			}
		}
		t.Logf("%+v: top speed %.1f m/s, highest ankle %.2f m", m, top, high)
		if top > 11 {
			t.Errorf("%+v: jumps, %.1f m/s", m, top)
		}
	}
}

// Everybody does the same routine, near enough to the original, but no two do it alike.
func TestGrooves(t *testing.T) {
	book := NewDancer(0)
	book.Groove = Groove{Bounce: 1, Sway: 1, Twist: 1, Lean: 1, Knee: 1, Wide: 1, Look: 1}
	book.Energy, book.Delay = 1, 0
	var all []*Dancer
	for i := range Cast {
		all = append(all, NewDancer(i))
	}
	spots := func(d *Dancer, tt float32) (o [5]V) {
		d.Pose(tt, tt, 0)
		for s := 0; s < 2; s++ {
			o[s], o[2+s] = bonePos(d, bSide+s*sideN+sHand, side(WristR, s)), bonePos(d, bSide+s*sideN+sFoot, side(AnkleR, s))
		}
		o[4] = bonePos(d, BHead, HC)
		return
	}
	n := 0
	off := make([]float32, len(all)) // average distance from the book
	worst, twins := float32(0), float32(9)
	pair := map[[2]int]float32{}
	for tt := float32(0); tt < Loop; tt += .05 {
		ref := spots(book, tt)
		var at [][5]V
		for i, d := range all {
			at = append(at, spots(d, tt))
			for k := range ref {
				v := at[i][k].Sub(ref[k]).Len()
				off[i] += v / 5
				worst = max(worst, v)
			}
			for j := 0; j < i; j++ {
				for k := range ref {
					pair[[2]int{j, i}] += at[i][k].Sub(at[j][k]).Len() / 5
				}
			}
		}
		n++
	}
	for i := range off {
		if off[i] /= float32(n); off[i] > .07 {
			t.Errorf("%s strays %.3f m from the routine", Cast[i].Name, off[i])
		}
	}
	for _, v := range pair {
		twins = min(twins, v/float32(n))
	}
	t.Logf("average distance from the original %.3f m, furthest moment %.2f m, most alike pair differs %.3f m", off, worst, twins)
	if twins < .012 {
		t.Errorf("two drivers dance the same: %.3f m", twins)
	}
}

func TestStartSounds(t *testing.T) {
	const rate = 24000
	peakAndTail := func(name string, x []float32) {
		peak, at := float32(0), 0
		for i, v := range x {
			if v != v {
				t.Fatalf("%s: NaN at %d", name, i)
			}
			if abs(v) > peak {
				peak, at = abs(v), i
			}
		}
		t.Logf("%s %.1fs peak %.2f at %.2fs", name, float64(len(x))/rate, peak, float64(at)/rate)
		if peak < .1 || peak > 1.05 {
			t.Errorf("%s: peak %.2f out of range", name, peak)
		}
	}
	beep := LightBeep(rate)
	peakAndTail("beep", beep)
	// the tone must sit at 492 Hz, like the reference
	power := func(f float64) float64 {
		var a, b float64
		for i, v := range beep {
			s, c := math.Sincos(2 * math.Pi * f * float64(i) / rate)
			a, b = a+float64(v)*s, b+float64(v)*c
		}
		return a*a + b*b
	}
	if p := power(492); p < 5*power(430) || p < 5*power(560) {
		t.Error("beep is not tuned to 492 Hz")
	}
}

// Every way of coming and going has to start, stop and look natural: feet on the ground, no jumps.
func TestGaits(t *testing.T) {
	for g := range Gaits {
		for _, tempo := range []float32{1, 1.4} {
			d := NewDancer(5)
			var was [4]V
			top, high, slide, n := float32(0), float32(0), float32(0), 0
			const dt = 1.0 / 120
			for i := 0; i < 120*24; i++ {
				tt := float32(i) * dt
				k := clamp(1.6*sin(tt*.9), 0, 1)
				d.Act = Act{Go: k, Style: g, Tempo: tempo, Wave: clamp(2*sin(tt*.5), 0, 1), Push: clamp(2*sin(tt*.37), 0, 1), phase: d.Act.phase}
				d.Pose(tt, tt, dt)
				for j, x := range d.Bones {
					if x != x {
						t.Fatalf("%s: NaN at %.2f bone %d", Gaits[g].Name, tt, j/12)
					}
				}
				low, on := float32(9), V{}
				up := float32(1)
				if Gaits[g].Name == "moonwalk" { // the flat foot glides, the one on its toes stands
					up = -1
				}
				for s := 0; s < 2; s++ {
					b := bSide + s*sideN
					f := bonePos(d, b+sFoot, side(AnkleR, s))
					if f.Y < AnkleR.Y-.012 {
						t.Fatalf("%s: foot %d sinks to %.3f at %.2f", Gaits[g].Name, s, f.Y, tt)
					}
					high = max(high, f.Y)
					if i > 0 && f.Y*up < low {
						low, on = f.Y*up, f.Sub(was[s*2]).Mul(1/dt)
					}
					for j, q := range [2]V{f, bonePos(d, b+sHand, side(WristR, s))} {
						if i > 0 {
							top = max(top, q.Sub(was[s*2+j]).Len()/dt)
						}
						was[s*2+j] = q
					}
				}
				if k == 1 { // the foot on the ground stays put while the body moves over it
					v := Gaits[g].Speed * tempo
					if Gaits[g].Back {
						v = -v
					}
					slide, n = slide+abs(on.Z+v), n+1
				}
			}
			t.Logf("%-8s x%.1f: top speed %4.1f m/s, highest ankle %.2f m, average slip %.2f m/s", Gaits[g].Name, tempo, top, high, slide/float32(n))
			if top > 12 {
				t.Errorf("%s: jumps, %.1f m/s", Gaits[g].Name, top)
			}
			if slide/float32(n) > .45 {
				t.Errorf("%s: skates, %.2f m/s", Gaits[g].Name, slide/float32(n))
			}
		}
	}
}
