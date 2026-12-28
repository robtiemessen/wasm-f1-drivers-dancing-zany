package engine

import "math"

// Groove is a dancer's own way of doing the routine. The moves, their order, the leading leg and the
// beat are the same for everybody; only size, posture and looseness differ.
type Groove struct {
	Bounce, Sway, Twist, Lean float32 // body: size of the movement, 1 is by the book
	Knee, Stance              float32 // how high the knees come; feet wider apart in metres
	Wide, High, Uneven        float32 // arms: reach, height in metres, left hand above right in metres
	Curl                      float32 // looser (-) or tighter (+) fingers
	Posture, Chin, Tilt       float32 // leaning forward, chin down, head to one side, in radians
	Look, Nod                 float32 // size of the head turns; extra nodding on the beat
	Drag                      float32 // seconds the arms trail the feet
}

func newGroove(i int) Groove {
	r := rng(uint32(i)*104729 + 4242)
	for n := 0; n < 3; n++ {
		r.f()
	}
	in := func(a, b float32) float32 { return a + (b-a)*r.f() }
	big := in(-1, 1) // some do everything small and cool, others go all out
	g := Groove{
		Bounce: 1 + .22*big + in(-.12, .12), Sway: 1 + .25*big + in(-.2, .2), Twist: 1 + .3*big + in(-.25, .35), Lean: 1 + .3*big + in(-.25, .35),
		Knee: 1 + .11*big + in(-.07, .07), Stance: in(-.012, .03),
		Wide: 1.03 + .04*big + in(-.03, .05), High: .012*big + in(-.022, .028), Uneven: in(-.022, .022), Curl: in(-.12, .12),
		Posture: in(-.07, .08), Chin: in(-.09, .08), Tilt: in(-.08, .08), Look: 1 + .15*big + in(-.2, .15), Nod: max(0, in(-.05, .09)),
		Drag: in(0, .035),
	}
	return g
}

func (g *Groove) body(pv *[6]float32, ts, hd *[3]float32, T float32) {
	const mid = -.062 // average height of the hips below standing
	pv[0] *= g.Sway
	pv[1] = mid + (pv[1]-mid)*g.Bounce
	pv[3], pv[4] = pv[3]*g.Twist, pv[4]*g.Twist
	ts[0], ts[1], ts[2] = ts[0]*g.Lean, ts[1]+g.Posture, ts[2]*g.Lean
	hd[0], hd[2] = hd[0]*g.Look, hd[2]*g.Look+g.Tilt
	hd[1] += g.Chin + g.Nod*sin(T/Loop*32*math.Pi)
}

func (g *Groove) arm(a *[13]float32, sg float32) {
	a[0] *= g.Wide
	a[1] += g.High + g.Uneven*sg
	a[2] *= g.Wide
	a[12] += g.Curl
}

func (g *Groove) foot(f *[4]float32) {
	f[0] += g.Stance
	f[1] *= g.Knee
	f[2] *= .5 + .5*g.Knee
}
