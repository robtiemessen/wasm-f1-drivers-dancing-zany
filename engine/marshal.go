package engine

import "math"

// Marshals occasionally turn up behind the drivers. They are made up, and they
// have not rehearsed.
var Marshals = []*Star{
	st("Marshal 1", "", 901, "", "msh", fair, 0x6b4a2e, HairShort, func(s *Star) {
		s.Cap, s.Vol, s.Eyes, s.Beard, s.Smile, s.Girth, s.Cheek, s.Age, s.Height, s.NoseW = true, .3, blue, 3, .9, 1.14, 1.2, .6, .97, 1.2
	}),
	st("Marshal 2", "", 902, "", "msh", pale, 0xb07a3c, HairMullet, func(s *Star) {
		s.Cap, s.Vol, s.Eyes, s.Jaw, s.Lips, s.Brow, s.Smile, s.Height, s.Girth, s.Nose = true, .45, green, .90, 1.35, .6, 1, .92, .93, .85
	}),
	st("Marshal 3", "", 903, "", "msh", brown, 0x14100e, HairBraids, func(s *Star) {
		s.Cap, s.Jaw, s.Lips, s.Brow, s.Smile, s.Height, s.Girth, s.Cheek = true, .91, 1.45, .7, .95, .94, .96, 1.1
	}),
	st("Marshal 4", "", 904, "", "msh", olive, 0x8d8a86, HairShort, func(s *Star) {
		s.Cap, s.Vol, s.Beard, s.Smile, s.Age, s.Long, s.Nose, s.Height, s.Ears = true, .3, 2, .6, .9, 1.08, 1.2, 1.05, 1.2
	}),
}

// The ways a marshal gets the routine wrong; each value is how much, 0 to 1.
const (
	slipLate  = iota // falls behind the beat, then hurries to catch up
	slipSide         // goes left when everybody goes right
	slipLost         // stops, scratches the head and looks at the others
	slipTrip         // stumbles, arms windmilling
	slipArms         // legs are right, arms are doing another part
	slipClean        // gets it right for once
	slipKinds
)

const slipLen = 3.1 // seconds per attempt

type slip struct {
	is   [slipKinds]float32
	u    float32 // seconds into the attempt
	wall float32
}

// slipAt picks the mistake for this moment: every kind comes by once per round, in a new order each time.
func (d *Dancer) slipAt(wall float32) slip {
	n := int(wall / slipLen)
	r := rng(uint32(n/slipKinds)*7907 + uint32(d.seed*1000) + 13)
	r.f()
	var bag [slipKinds]int
	for i := range bag {
		j := min(int(r.f()*float32(i+1)), i)
		bag[i], bag[j] = bag[j], i
	}
	s := slip{u: wall - float32(n)*slipLen, wall: wall}
	s.is[bag[n%slipKinds]] = ss(0, .45, s.u) * ss(slipLen, slipLen-.5, s.u)
	for i := range s.is {
		s.is[i] *= 1 - d.Lost
	}
	s.is[slipLost] = max(s.is[slipLost], d.Lost)
	return s
}

// lag is how far behind the music the marshal is, in seconds; never quite in time.
func (s *slip) lag() float32 {
	return .05 + .05*sin(s.wall*1.7) + .55*ss(0, 1.4, s.u)*ss(slipLen, slipLen-1.6, s.u)*min(1, s.is[slipLate]*1e3)
}

func (s *slip) body(pv *[6]float32, ts, hd *[3]float32) {
	flip := 1 - 2*s.is[slipSide]
	pv[0], pv[3], pv[4] = pv[0]*flip, pv[3]*flip, pv[4]*flip
	ts[0], ts[2] = ts[0]*flip, ts[2]*flip
	hd[0], hd[2] = hd[0]*flip, hd[2]*flip
	to := func(x *float32, v, k float32) { *x += (v - *x) * k }

	k := s.is[slipLost]
	for i, v := range [6]float32{.03, -.03, 0, 0, .03, 0} {
		to(&pv[i], v, k)
	}
	for i, v := range [3]float32{-.03, .02, 0} {
		to(&ts[i], v, k)
	}
	to(&hd[0], .75*sin(s.u*2.6), k)
	to(&hd[1], .06, k)
	to(&hd[2], .16, k)

	k = s.is[slipTrip]
	pitch := .50*sin(min(s.u*2.4, 3.14)) - .16*sin(clamp(s.u*2.4-3.14, 0, 3.14)) // forward, then too far back
	to(&pv[1], -.10-.05*abs(pitch), k)
	to(&pv[2], .16*pitch, k)
	to(&pv[4], .10*sin(s.u*6), k)
	to(&ts[0], .26*sin(s.u*5), k)
	to(&ts[1], pitch, k)
	to(&hd[1], -.25, k)
}

// arm adjusts one arm pose; side 0 is the right arm. other is the same moment for the opposite arm.
func (s *slip) arm(a *[13]float32, T float32, side int) {
	tr, op := armL, armR
	if side == 0 {
		tr, op = armR, armL
	}
	to := func(b armPose, k float32) {
		if k > 0 {
			*a = armPose(*a).mix(b, k)
		}
	}
	var b [13]float32
	op.at(T, b[:])
	to(b, s.is[slipSide])
	if s.is[slipArms] > 0 {
		t := T + 2.2
		if t > Loop {
			t -= Loop
		}
		tr.at(t, b[:])
		to(b, s.is[slipArms])
	}
	idle := aDown
	if side == 0 { // the right hand scratches the cap
		idle = ap(V{.235, .235 + .014*sin(s.wall*17), .05}, V{-.55, .8, .1}, V{-.8, -.55, 0}, V{1, -.35, 0}, .45)
	}
	to(idle, s.is[slipLost])
	w := s.u*10 + float32(side)*2.6
	to(ap(V{.40, .05 + .20*sin(w), .10 + .16*cos(w)}, V{.9, .3 * sin(w), .3}, V{-.2, -.9, .3}, elbowDn, .05), s.is[slipTrip])
}

func (s *slip) foot(f *[4]float32, T float32, side int) {
	op := footR
	if side == 0 {
		op = footL
	}
	mix := func(b [4]float32, k float32) {
		for i := range f {
			f[i] += (b[i] - f[i]) * k
		}
	}
	var b [4]float32
	op.at(T, b[:])
	mix(b, s.is[slipSide])
	mix([4]float32{.10, 0, 0, 0}, s.is[slipLost])
	// quick small steps to stay upright
	w := s.u*9 + float32(side)*3.14
	mix([4]float32{.13, .10 * max(0, sin(w)), .10 * cos(w), .1}, s.is[slipTrip])
}

// Mood is what somebody at the back is up to besides dancing. The line dance is for marshals only; every value fades from 0 to 1.
type Mood struct {
	Run         float32 // jogging, one hand on the cap
	Link        float32 // arm in arm with the neighbours, kicking along
	Lost        float32 // left behind, wondering where everybody went
	Left, Right bool    // has a neighbour on the avatar's left, right
}

const (
	RunSpeed  = 2.7 // metres per second
	runPeriod = .50 // two steps
)

func fade(x *float32, v, k float32) { *x += (v - *x) * k }

// kick gives the line dance on this beat: which leg goes up (0 right), a knee lift or a full kick, and how far along it is.
// Whoever stands on the right-hand end of the line uses the wrong leg half of the time.
func (m *Mood) kick(T float32) (leg int, high bool, up float32) {
	b := T / Loop * 16
	n := int(b)
	leg = n / 2 % 2
	if m.Left && !m.Right && n/4%2 == 1 {
		leg = 1 - leg
	}
	up = sin((b - float32(n)) * math.Pi)
	return leg, n%2 == 1, up * up
}

func (m *Mood) body(pv *[6]float32, ts, hd *[3]float32, T, w float32) {
	if k := m.Link; k > 0 {
		_, _, up := m.kick(T)
		b := T / Loop * 16
		sway := sin(b * math.Pi / 4)
		for i, v := range [6]float32{.05 * sway, -.075 + .055*up, 0, 0, .05 * sway, 0} {
			fade(&pv[i], v, k)
		}
		for i, v := range [3]float32{-.10 * sway, -.04 - .07*up, 0} {
			fade(&ts[i], v, k)
		}
		look := ss(8, 8.6, b) * ss(12, 11.4, b) // a proud glance at the neighbour
		if !m.Left {
			look = -look
		}
		fade(&hd[0], .75*look, k)
		fade(&hd[1], -.08, k)
		fade(&hd[2], .16*sway, k)
	}
	if k := m.Run; k > 0 {
		p := w / runPeriod * 2 * math.Pi
		for i, v := range [6]float32{0, -.055 + .035*sin(2*p-.6), 0, .16 * sin(p), 0, 0} {
			fade(&pv[i], v, k)
		}
		for i, v := range [3]float32{.05 * sin(p), .22, -.24 * sin(p)} {
			fade(&ts[i], v, k)
		}
		for i, v := range [3]float32{0, -.06, .07 * sin(p)} {
			fade(&hd[i], v, k)
		}
	}
}

func (m *Mood) arm(a *[13]float32, T, w float32, side int) {
	if m.Link > 0 {
		b := T / Loop * 16
		wave := sin(b * math.Pi)
		p := ap(V{.34 + .05*wave, .27, .06}, V{.3 + .35*wave, 1, 0}, V{-.1, 0, 1}, V{1, -.6, -.1}, .05)
		if side == 1 && m.Left || side == 0 && m.Right { // over the neighbour's shoulders
			p = ap(V{.40, .085, -.125 + .05*float32(side)}, V{.85, -.25, .45}, V{-.2, -1, .1}, V{.3, -.5, -1}, .3)
		}
		*a = armPose(*a).mix(p, m.Link)
	}
	if m.Run > 0 {
		s := sin(w / runPeriod * 2 * math.Pi)
		p := ap(V{.20, -.24 + .07*s, .10 + .20*s}, V{-.1, .35 + .3*s, .9}, V{-1, 0, 0}, V{.5, -.5, -1}, .9)
		if side == 0 { // keeps the cap on
			p = ap(V{.20, .30 + .012*s, .02}, V{-.75, .6, .1}, V{-.6, -.8, 0}, V{1, -.3, .1}, .3)
		}
		*a = armPose(*a).mix(p, m.Run)
	}
}

func (m *Mood) foot(f *[4]float32, T, w float32, side int) {
	mix := func(b [4]float32, k float32) {
		for i := range f {
			fade(&f[i], b[i], k)
		}
	}
	if m.Link > 0 {
		leg, high, up := m.kick(T)
		b := [4]float32{.09, 0, 0, 0}
		if leg == side {
			b = [4]float32{.09, .36 * up, .14 * up, .4 * up}
			if high {
				b = [4]float32{.09, .55 * up, .62 * up, -.75 * up}
			}
		}
		mix(b, m.Link)
	}
	if m.Run > 0 {
		c := float32(math.Mod(float64(w/runPeriod+.5*float32(side)), 1)) * 2
		const reach = RunSpeed * runPeriod / 4
		b := [4]float32{.07, 0, reach * (1 - 2*c), .1} // on the ground, moving back as fast as the body moves on
		if c > 1 {
			b = [4]float32{.07, .30 * sin((c-1)*math.Pi), -reach * cos((c-1)*math.Pi), .1 + .7*sin((c-1)*math.Pi)*(2-c)}
		}
		mix(b, m.Run)
	}
}
