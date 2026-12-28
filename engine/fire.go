package engine

import "math"

// Firefighter is on duty at the back of the grid, and very good at everything except standing still.
var Firefighter = st("Firefighter", "", 951, "", "fir", olive, 0x1c1512, HairShort, func(s *Star) {
	s.Helmet, s.Vol, s.Eyes, s.Beard, s.Brow, s.Jaw, s.Smile, s.Height, s.Girth = true, .3, blue, 3, 1.3, 1.08, 1, 1.05, 1.06
})

// Trick is one item of the show. Its length is in beats of the song, so everything lands in time.
type Trick struct {
	Name   string
	Beats  int
	Travel float32 // metres covered sideways
	Dance  bool
}

const (
	trickRoll = iota
	trickCartwheel
	trickSalto
	trickBackflip
	trickHeadspin
	trickMacarena
	trickEgyptian
)

var Tricks = []Trick{
	{Name: "roll", Beats: 4, Travel: 1.7},
	{Name: "cartwheel", Beats: 4, Travel: 2.3},
	{Name: "salto", Beats: 4, Travel: 1.4},
	{Name: "backflip", Beats: 4, Travel: -.7},
	{Name: "headspin", Beats: 8},
	{Name: "macarena", Beats: 16, Dance: true},
	{Name: "egyptian", Beats: 16, Dance: true},
}

const beatLen = Loop / 16 // seconds

// Show is the trick somebody is doing right now.
type Show struct {
	On   bool
	Kind int
	Dir  float32 // 1 goes to the avatar's left, -1 to the right
	Beat float32 // beats since the trick began
}

// up is 1 between a and b and eases in and out over r beats.
func up(b, a, z, r float32) float32 { return ss(a, a+r, b) * ss(z, z-r, b) }

// in is how much of the pose comes from the trick; the rest is the ordinary routine.
func (m *Show) in() float32 {
	if !m.On {
		return 0
	}
	return up(m.Beat, 0, float32(Tricks[m.Kind].Beats), .4)
}

// tuck, crouch, split and cheer are the ingredients of all stunts, each from 0 to 1.
func (m *Show) shape() (tuck, crouch, reach, split, cheer float32) {
	b := m.Beat
	switch m.Kind {
	case trickRoll:
		return up(b, .3, 3.3, .7), 0, 0, 0, up(b, 2.8, 4, .6)
	case trickCartwheel:
		return 0, 0, up(b, .1, 3.5, .6), up(b, .7, 3.2, .7), 0
	case trickSalto, trickBackflip:
		return up(b, 1.6, 2.75, .35), up(b, .4, 1.5, .5) + .8*up(b, 2.8, 3.6, .3), up(b, .95, 1.95, .6), 0, up(b, 3.0, 4, .5)
	case trickHeadspin:
		return .8 * (up(b, .4, 1.9, .5) + up(b, 6.1, 7.4, .5)), 0, 0, up(b, 1.6, 6.4, .6), up(b, 6.9, 8, .55)
	}
	return
}

func (m *Show) body(pv *[6]float32, ts, hd *[3]float32) {
	k := m.in()
	if k <= 0 {
		return
	}
	b := m.Beat
	p, t, h := [6]float32{0, -.03}, [3]float32{}, [3]float32{}
	hit := abs(cos(b * math.Pi)) // 1 on the beat
	switch m.Kind {
	case trickMacarena:
		wig := up(b, 11.8, 15.1, .3)
		hop := up(b, 14.9, 15.9, .4)
		sway := sin(b * math.Pi / 2)
		fast := sin(b * 2 * math.Pi)
		p = [6]float32{.045*sway*(1-wig) + .085*fast*wig, -.045 - .03*hit - .06*wig + .04*hop, 0, .22 * fast * wig, .07*sway*(1-wig) + .16*fast*wig, 0}
		t = [3]float32{-.05 * sway, -.03, 0}
		h = [3]float32{.12 * sway, -.05 + .06*hit, .09 * sway}
	case trickEgyptian:
		peck := sin(b * 2 * math.Pi)
		p = [6]float32{0, -.055 - .025*hit, .035 * peck, 0, 0, 0}
		t = [3]float32{0, -.09 - .05*peck, 0}
		h = [3]float32{-.30 * m.egyptian(), .16 * peck, 0} // half an eye on the audience
	default:
		tuck, crouch, reach, split, cheer := m.shape()
		p[1] -= .27*crouch + .02*split
		t[1] = 1.0*tuck + .55*crouch*(1-tuck) - .06*reach - .12*cheer
		h[1] = .5*tuck - .25*crouch - .22*reach - .12*cheer
	}
	for i := range p {
		fade(&pv[i], p[i], k)
	}
	for i := range t {
		fade(&ts[i], t[i], k)
		fade(&hd[i], h[i], k)
	}
}

var (
	cheerArm = ap(V{.34, .33, .06}, V{.5, .85, 0}, V{0, 0, 1}, V{1, -.6, -.1}, .04)
	tuckArm  = ap(V{.17, -.33, .27}, V{-.6, -.5, .5}, V{-.4, -.2, -.9}, V{1, -.1, -.1}, .5)
	backArm  = ap(V{.26, -.34, -.20}, V{.1, -.8, -.5}, V{-.9, -.2, 0}, V{.5, .2, -1}, .2)
	reachArm = ap(V{.20, .42, .02}, V{.25, .35, .9}, V{0, .95, -.35}, V{1, 0, -.4}, .02)
	spinArm  = ap(V{.56, .15, .05}, V{.95, .3, 0}, V{0, 0, 1}, V{.2, -1, -.3}, .04)

	hipsArm = ap(V{.235, -.33, .04}, V{-.4, -.6, .3}, V{-.8, .1, -.3}, V{1, 0, -.6}, .3)
	// the macarena, for one arm; the right hand goes first and the left follows a beat later
	macarena = [6]armPose{
		ap(V{.17, 0, .43}, V{0, 0, 1}, V{0, -1, 0}, V{.7, -1, 0}, .05),              // out, palm down
		ap(V{.17, 0, .43}, V{0, 0, 1}, V{0, 1, 0}, V{.6, -1, 0}, .05),               // palm up
		ap(V{-.09, 0, .19}, V{-.8, .45, -.2}, V{0, -.2, -1}, V{.4, -1, .6}, .2),     // on the other shoulder
		ap(V{.215, .24, .03}, V{-.5, .8, -.2}, V{-.9, -.4, 0}, V{1, -.1, .1}, .3),   // on the helmet
		ap(V{-.05, -.31, .19}, V{-.7, -.6, -.1}, V{0, -.1, -1}, V{.9, -.4, .4}, .3), // on the other hip
		hipsArm,
	}
	pharaohFront = ap(V{.17, .19, .30}, V{0, -.05, 1}, V{0, -1, -.05}, V{.1, -.7, .7}, .02)
	pharaohBack  = ap(V{.19, -.23, -.27}, V{0, .05, -1}, V{0, -1, -.05}, V{.1, .7, -.7}, .02)
)

// cheer throws the arm up, by way of the side.
func (a armPose) cheer(k float32) armPose {
	a = a.mix(cheerArm, k)
	a[3] += 3.2 * k * (1 - k)
	a[0] += .5 * k * (1 - k)
	return a
}

// egyptian is the way the walk like a pharaoh is going: 1 or -1, turning around every four beats.
func (m *Show) egyptian() float32 {
	x := float32(1)
	for turn := float32(4); turn < 16; turn += 4 {
		x *= 1 - 2*ss(turn-.3, turn+.3, m.Beat)
	}
	return x * m.Dir
}

func (m *Show) arm(a *[13]float32, side int) {
	k := m.in()
	if k <= 0 {
		return
	}
	b := m.Beat
	q := hipsArm
	switch m.Kind {
	case trickMacarena:
		u := b - float32(side)
		for i, next := range macarena {
			v := ss(0, .5, u-2*float32(i))
			q = q.mix(next, v)
			if i == 1 {
				q[6] -= 3 * v * (1 - v) // the palm turns over inwards
			}
		}
		q = q.cheer(up(b, 14.5, 16, .6))
	case trickEgyptian:
		f := .5 - .5*m.egyptian()*float32(1-2*side) // the arm nearest to the audience goes in front
		q = pharaohBack.mix(pharaohFront, 1-f)
		if v := f * (1 - f); v > 0 { // on the way round it passes the hip
			q[1] -= .9 * v
			q[0] += .4 * v
			q[3] += 2 * v
			q[9] += 3 * v
		}
		peck := sin(b * 2 * math.Pi)
		q[2] += .035 * peck
	default:
		tuck, crouch, reach, split, cheer := m.shape()
		if b < 2 { // swing the arms for the jump
			q = q.mix(backArm, crouch)
		}
		if m.Kind == trickHeadspin {
			q = q.mix(spinArm, split)
		}
		q = q.mix(reachArm, reach)
		way := reach * (1 - reach) // up along the side, in a wide swing
		q[3] += 2.6 * way
		q[0] += .7 * way
		q[2] += .9 * way
		q = q.mix(tuckArm, min(1, tuck)).cheer(cheer)
	}
	*a = armPose(*a).mix(q, k)
}

func (m *Show) foot(f *[4]float32, side int) {
	k := m.in()
	if k <= 0 {
		return
	}
	b := m.Beat
	q := [4]float32{.11, 0, 0, 0}
	switch m.Kind {
	case trickMacarena:
		hop := up(b, 14.9, 15.9, .4)
		q = [4]float32{.13, .12 * hop, 0, .3 * hop}
	case trickEgyptian: // steps of one beat, as long as the way covered in a beat
		c := float32(math.Mod(float64(b+float32(side)), 2))
		q = [4]float32{.07, 0, pharaohStep * (.5 - c), 0}
		if c > 1 {
			q = [4]float32{.07, .13 * sin((c-1)*math.Pi), pharaohStep * (c - 1.5), .5 * sin((c-1)*math.Pi) * (2 - c)}
		}
	default:
		tuck, _, _, split, _ := m.shape()
		tuck = min(1, tuck)
		q[1] += .43*tuck + .17*split
		q[2] += .10 * tuck
		q[0] += .36*split - .02*tuck
		q[3] = .5 * split
		if m.Kind == trickHeadspin { // the legs scissor while spinning
			q[2] += .20 * split * sin(b*math.Pi) * float32(1-2*side)
		}
	}
	for i := range f {
		fade(&f[i], q[i], k)
	}
}

const pharaohStep = .26 // metres per beat

// place turns the finished pose in the air: somersaults, cartwheels and the way they travel.
func (d *Dancer) place() {
	m := &d.Show
	if !m.On {
		return
	}
	b, dir := m.Beat, m.Dir
	n := float32(Tricks[m.Kind].Beats)
	c := V{0, .87, .06} // what the body turns around
	r := rotY(0)
	x, fly := float32(0), float32(0)
	side := dir * math.Pi / 2 * up(b, 0, n, .8) // seen from the side
	air := func(from, to, high float32) {
		if u := (b - from) / (to - from); u > 0 && u < 1 {
			fly = 4 * high * u * (1 - u)
		}
	}
	const turn = 2 * math.Pi
	tr := Tricks[m.Kind].Travel
	switch m.Kind {
	case trickRoll:
		r = rotY(side).Mul(rotX(turn * ss(.7, 3.0, b)))
		x = tr * ss(.4, 3.2, b)
	case trickCartwheel:
		r = rotZ(-dir * turn * ss(.5, 3.5, b))
		x = tr * ss(.3, 3.7, b)
	case trickSalto, trickBackflip: // one and a half beats in the air, as gravity wants it
		way := float32(1)
		if tr < 0 {
			way = -1
		}
		r = rotY(side).Mul(rotX(way * turn * ss(1.35, 3.0, b)))
		x = tr * ss(1.2, 3.1, b)
		air(1.4, 2.95, .95)
	case trickHeadspin:
		c.Z = 0
		over := math.Pi * (ss(.8, 2.1, b) + ss(5.9, 7.2, b))
		r = rotY(dir * turn * 3 * ss(1.8, 6.4, b)).Mul(rotX(over))
	case trickMacarena: // a full turn in the final jump, where the original has a quarter
		r = rotY(dir * turn * ss(14.9, 15.9, b))
		air(15, 15.9, .28)
	case trickEgyptian:
		r = rotY(1.42 * m.egyptian() * up(b, 0, n, .5))
		w := float32(math.Mod(float64(b), 8))
		x = dir * pharaohStep * (4 - abs(w-4))
	}
	if !Tricks[m.Kind].Dance {
		x *= dir
	}
	low := float32(9)
	for _, q := range d.outline() {
		low = min(low, r.Ap(q.at.Sub(c)).Y-q.r)
	}
	// stand on whatever is lowest, or fly
	k := up(b, 0, n, .2)
	base := -low
	if up := c.Y + fly; fly > 0 && up > base {
		base = up
	}
	p := V{x, c.Y + (base-c.Y)*k, 0}.Add(V{c.X, 0, c.Z})
	for i := 0; i < NBones; i++ {
		o := d.Bones[i*12:]
		for j := 0; j < 4; j++ {
			v := V{o[j], o[4+j], o[8+j]}
			if j == 3 {
				v = v.Sub(c)
			}
			v = r.Ap(v)
			if j == 3 {
				v = v.Add(p)
			}
			o[j], o[4+j], o[8+j] = v.X, v.Y, v.Z
		}
	}
}

type knob struct {
	at V
	r  float32
}

// outline is a handful of balls that touch the ground when the body does.
func (d *Dancer) outline() (out [27]knob) {
	n := 0
	put := func(b int, p V, r float32) {
		o := d.Bones[b*12:]
		out[n] = knob{V{o[0]*p.X + o[1]*p.Y + o[2]*p.Z + o[3], o[4]*p.X + o[5]*p.Y + o[6]*p.Z + o[7], o[8]*p.X + o[9]*p.Y + o[10]*p.Z + o[11]}, r}
		n++
	}
	put(BPelvis, V{0, .90, -.01}, .11)
	put(BSpine, V{0, 1.02, 0}, .10)
	put(BChest, V{0, 1.20, 0}, .12)
	for _, v := range [5]V{{0, 1.745, -.01}, {.15, 1.60, 0}, {-.15, 1.60, 0}, {0, 1.59, .17}, {0, 1.585, -.20}} { // the helmet
		put(BHead, v, .005)
	}
	put(BHead, HC, .12)
	for s := 0; s < 2; s++ {
		b := bSide + s*sideN
		put(b+sUpArm, side(ShoulderR, s), .06)
		put(b+sForeArm, side(ElbowR, s), .05)
		put(b+sHand, side(WristR, s), .035)
		put(b+sF1, side(WristR.Add(ArmDir.Mul(palmLen+.03)), s), .012)
		put(b+sThigh, side(HipR, s), .09)
		put(b+sShin, side(KneeR, s), .06)
		put(b+sFoot, side(V{.095, 0, -.06}, s), 0)
		put(b+sFoot, side(V{.095, 0, .06}, s), 0)
		put(b+sFoot, side(V{.095, .02, .15}, s), .02)
	}
	return
}
