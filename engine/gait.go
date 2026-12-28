package engine

import "math"

// Gait is a way to come on stage or to leave it.
type Gait struct {
	Name   string
	Speed  float32 // metres per second
	period float32 // seconds for two steps
	lift   float32 // how high the feet go
	Back   bool    // walks backwards

	drop, bob, sway, twist, lean, roll float32
}

// Gaits, in the order the page refers to them. The last two are for special occasions.
var Gaits = []Gait{
	{Name: "swagger", Speed: 1.5, period: .96, lift: .12, drop: .055, bob: .018, sway: .05, twist: .24, lean: -.07, roll: .09},
	{Name: "sneak", Speed: 1.45, period: .90, lift: .25, drop: .12, bob: .02, sway: .01, twist: .08, lean: .34},
	{Name: "wave", Speed: 1.7, period: .90, lift: .11, drop: .055, bob: .018, sway: .02, twist: .12, lean: .02},
	{Name: "march", Speed: 1.6, period: .92, lift: .36, drop: .045, bob: .012, sway: .01, lean: -.05},
	{Name: "moonwalk", Speed: 1.4, period: 1.0, lift: .012, Back: true, drop: .07, bob: .006, sway: .012, twist: .10, lean: .10},
	{Name: "zombie", Speed: 1.3, period: 1.10, lift: .07, drop: .05, bob: .012, sway: .05, twist: .10, lean: .06, roll: .17},
	{Name: "chicken", Speed: 1.6, period: .66, lift: .17, drop: .13, bob: .02, sway: .02, twist: .12, lean: .24},
	{Name: "skip", Speed: 2.0, period: .70, lift: .30, drop: .06, bob: .05, sway: .01, twist: .16, lean: .04},
	{Name: "steer", Speed: 2.5, period: .50, lift: .24, drop: .08, bob: .02, twist: .08, lean: .16, roll: .16},
	{Name: "plane", Speed: 2.5, period: .50, lift: .26, drop: .06, bob: .025, twist: .06, lean: .20, roll: .26},
	{Name: "goodbye", Speed: 1.7, period: .84, lift: .12, Back: true, drop: .055, bob: .018, sway: .02, twist: .10},
	{Name: "stumble", Speed: 2.5, period: .46, lift: .20, drop: .09, bob: .03, sway: .05, twist: .22, lean: .42, roll: .14},
}

// Act is what a driver does besides dancing; Go, Wave and Push fade from 0 to 1.
type Act struct {
	Go    float32 // on the move
	Style int     // which gait
	Tempo float32 // 1 is the normal pace
	Wave  float32 // to whoever is dancing
	Push  float32 // both hands against somebody's back
	phase float32 // steps taken, in pairs
}

func (m *Act) body(pv *[6]float32, ts, hd *[3]float32, dt float32) {
	if k := m.Push; k > 0 {
		fade(&ts[1], .26, k)
		fade(&ts[2], 0, k)
		fade(&hd[1], -.10, k)
	}
	if k := m.Wave; k > 0 {
		fade(&hd[0], 0, k)
		fade(&hd[2], .10, k)
	}
	k := m.Go
	if k <= 0 {
		return
	}
	g := &Gaits[m.Style]
	m.phase += min(dt, .1) * m.Tempo / g.period
	p := m.phase * 2 * math.Pi
	slow := sin(p * .37) // leaning into imaginary corners
	roll := g.roll * sin(p)
	if g.Name == "steer" || g.Name == "plane" {
		roll = g.roll * slow
	}
	for i, v := range [6]float32{g.sway * sin(p), -g.drop - g.bob*cos(2*p), 0, g.twist * cos(p), .4 * roll, 0} {
		fade(&pv[i], v, k)
	}
	for i, v := range [3]float32{roll, g.lean * (1 - .3*m.Push), -1.5 * g.twist * cos(p)} {
		fade(&ts[i], v, k)
	}
	look := [3]float32{0, -.6 * g.lean, -.5 * roll}
	switch g.Name {
	case "sneak": // is anybody watching?
		look[0] = .7 * clamp(2*slow, -1, 1)
	case "chicken":
		look[1] += .22 * sin(2*p)
	case "moonwalk":
		look[1] = .22
	case "zombie":
		look[2] = .24
	}
	for i, v := range look {
		fade(&hd[i], v, k)
	}
}

func waving(p float32) armPose {
	w := sin(p)
	return ap(V{.33 + .08*w, .36, .06}, V{.1 + .45*w, 1, 0}, V{0, 0, 1}, V{1, -.6, -.1}, .04)
}

func (m *Act) arm(a *[13]float32, wall float32, side int) {
	if k := m.Go; k > 0 {
		p := m.phase * 2 * math.Pi
		c, sg := cos(p), float32(2*side-1)
		c *= sg // an arm swings along with the other leg
		q := ap(V{.215, -.41 + .03*c, .05 + .15*c}, V{-.05, -1, .15 + .35*c}, V{-1, 0, 0}, V{.4, -.1, -1}, .4)
		switch Gaits[m.Style].Name {
		case "swagger":
			q = ap(V{.33, -.34 + .03*c, .04 + .19*c}, V{.1, -1, .2 + .3*c}, V{-1, 0, -.2}, V{1, .1, -.7}, .5)
		case "sneak": // paws up
			q = ap(V{.12, -.03 + .06*c, .33}, V{0, -1, .35}, V{0, -.3, -1}, V{.7, -1, 0}, .45)
		case "wave", "goodbye":
			if side == 0 {
				q = waving(wall * 11)
			}
		case "march":
			q = ap(V{.19, -.36 + .20*max(0, c), .04 + .34*c}, V{0, -1 + max(0, c), .2 + .8*max(0, c)}, V{-1, 0, 0}, V{.3, -.2, -1}, .95)
		case "zombie":
			q = ap(V{.17, .02 + .04*sin(p+sg), .46}, V{0, -.35, 1}, V{0, -1, -.35}, V{.6, -1, 0}, .15)
		case "chicken": // hands in the armpits, flapping
			f := sin(2 * p)
			q = ap(V{.19, -.13 + .02*f, .09}, V{-.8, .3, .3}, V{-.3, -.9, 0}, V{1, .45 + .75*f, -.25}, .6)
		case "steer":
			t := .11 * sin(p*.37) * sg
			q = ap(V{.13, -.12 + t, .36}, V{-.3, .7, .6}, V{-.8, -.2, .3}, V{.8, -1, 0}, .85)
		case "plane":
			q = ap(V{.62, .02, .02}, V{1, 0, 0}, V{0, -1, 0}, V{0, -.3, -1}, .02)
		case "stumble": // windmills
			w := p*1.0 + sg*1.2
			q = ap(V{.40, .06 + .30*sin(w), .10 + .28*cos(w)}, V{.8, .6 * sin(w), .6 * cos(w)}, V{0, -1, .2}, V{.6, -.6, -.6}, .05)
		}
		*a = armPose(*a).mix(q, k)
	}
	if m.Wave > 0 && side == 0 {
		*a = armPose(*a).mix(waving(wall*11), m.Wave)
	}
	if m.Push > 0 {
		*a = armPose(*a).mix(ap(V{.14, -.05, .45}, V{0, .95, .35}, V{0, -.2, 1}, V{.7, -1, 0}, .08), m.Push)
	}
}

func (m *Act) foot(f *[4]float32, side int) {
	if m.Go <= 0 {
		return
	}
	g := &Gaits[m.Style]
	c := float32(math.Mod(float64(m.phase+.5*float32(side)), 1)) * 2
	reach := g.Speed * g.period / 4
	b := [4]float32{.075, 0, reach * (1 - 2*c), 0} // on the ground, moving back as fast as the body moves on
	if c > 1 {
		up := sin((c - 1) * math.Pi)
		b = [4]float32{.075, g.lift * up, -reach * cos((c-1)*math.Pi), .5 * up * (1.4 - c)}
		if g.Name == "march" { // straight legs, kicked out
			b[1], b[2], b[3] = g.lift*.75*up, b[2]+.16*up, -.35*up
		}
	}
	if g.Name == "moonwalk" && c <= 1 { // the standing foot is up on its toes
		b[1], b[3] = .035*sin(c*math.Pi), .45*sin(c*math.Pi)
	}
	if g.Back {
		b[2] = -b[2]
	}
	for i := range f {
		fade(&f[i], b[i], m.Go)
	}
}
