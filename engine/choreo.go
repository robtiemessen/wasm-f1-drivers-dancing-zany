package engine

import "sort"

// The routine lasts 16 beats at 105 BPM. Key times below are seconds in the
// reference recording, whose first downbeat is at 0.04 s.
const (
	Loop  = 9.1429
	BPM   = 105.0
	Beats = 16
)

type key struct {
	t float32
	v []float32
}
type track struct {
	t []float32
	v [][]float32
	m [][]float32 // monotone (PCHIP) tangents: no overshoot, so freezes really freeze
}

func newTrack(ks ...key) *track {
	sort.SliceStable(ks, func(i, j int) bool { return ks[i].t < ks[j].t })
	// wrap two keys on both ends so the loop is seamless
	n := len(ks)
	var all []key
	for i := n - 2; i < n; i++ {
		all = append(all, key{ks[i].t - Loop, ks[i].v})
	}
	all = append(all, ks...)
	all = append(all, key{ks[0].t + Loop, ks[0].v}, key{ks[1].t + Loop, ks[1].v})
	tr := &track{}
	for _, k := range all {
		tr.t = append(tr.t, k.t)
		tr.v = append(tr.v, k.v)
	}
	d := len(all[0].v)
	for i := range all {
		m := make([]float32, d)
		if i > 0 && i < len(all)-1 {
			h0, h1 := tr.t[i]-tr.t[i-1], tr.t[i+1]-tr.t[i]
			for j := range m {
				a, b := (tr.v[i][j]-tr.v[i-1][j])/h0, (tr.v[i+1][j]-tr.v[i][j])/h1
				if a*b > 0 {
					w1, w2 := 2*h1+h0, h1+2*h0
					m[j] = (w1 + w2) / (w1/a + w2/b)
				}
			}
		}
		tr.m = append(tr.m, m)
	}
	return tr
}

func (tr *track) at(t float32, out []float32) {
	i := sort.Search(len(tr.t), func(i int) bool { return tr.t[i] > t }) - 1
	i = max(0, min(i, len(tr.t)-2))
	h := tr.t[i+1] - tr.t[i]
	u := clamp((t-tr.t[i])/h, 0, 1)
	u2, u3 := u*u, u*u*u
	for j := range out {
		out[j] = (2*u3-3*u2+1)*tr.v[i][j] + (u3-2*u2+u)*h*tr.m[i][j] + (3*u2-2*u3)*tr.v[i+1][j] + (u3-u2)*h*tr.m[i+1][j]
	}
}

// An arm pose, expressed for the left arm and mirrored for the right:
// wrist (out, up, forward) from the centre of the shoulders, finger direction,
// palm normal, elbow pole, finger curl.
type armPose [13]float32

func ap(w, f, p, e V, curl float32) armPose {
	return armPose{w.X, w.Y, w.Z, f.X, f.Y, f.Z, p.X, p.Y, p.Z, e.X, e.Y, e.Z, curl}
}

var (
	elbowDn   = V{.75, -1, -.25}
	elbowOut  = V{1, -.55, -.35}
	elbowBack = V{.75, -.1, -1}

	aFists   = ap(V{.135, -.10, .25}, V{.05, 1, .15}, V{-1, .05, -.1}, elbowOut, .95)
	aFistsLo = ap(V{.13, -.155, .245}, V{.05, 1, .25}, V{-1, .05, -.1}, elbowOut, .95)
	aFace    = ap(V{.105, .035, .235}, V{-.05, 1, -.05}, V{-1, 0, -.2}, elbowOut, .8)
	aOpening = ap(V{.29, -.17, .19}, V{.6, .05, .8}, V{-.5, -.8, .1}, elbowDn, .6)
	aDown    = ap(V{.335, -.365, .07}, V{.35, -.92, .15}, V{-.92, -.35, .1}, elbowBack, .5)
	aRise    = ap(V{.31, -.17, .20}, V{.6, .1, .75}, V{-.8, .2, .5}, elbowDn, .5)
	aShrug   = ap(V{.375, .055, .12}, V{.93, .28, .2}, V{-.28, .95, .1}, V{.25, -1, -.35}, .12)
	aEars    = ap(V{.185, .075, .175}, V{.05, 1, .08}, V{-.75, 0, .65}, V{.6, -1, .1}, .35)
	aFreeze  = ap(V{.285, .125, .13}, V{.34, .94, 0}, V{-.1, 0, 1}, V{.9, -1, -.1}, .04)
	aDrop    = ap(V{.23, -.03, .22}, V{.1, .98, .15}, V{-.2, -.1, .97}, V{1, -.7, 0}, .15)
	aPush    = ap(V{.13, -.10, .275}, V{.05, .93, .36}, V{-.1, -.3, .95}, elbowOut, .06)
	aPushLo  = ap(V{.17, -.215, .275}, V{-.05, .3, .95}, V{-.05, -.95, .3}, elbowOut, .06)
	aBurst   = ap(V{.385, -.15, .17}, V{.75, .15, .6}, V{-.25, -.6, .75}, elbowDn, .03)
	aFlare   = ap(V{.375, -.31, .09}, V{.88, -.35, .3}, V{-.35, -.93, .05}, elbowBack, .03)
)

func arm(t float32, p armPose) key  { return key{t, p[:]} }
func k(t float32, v ...float32) key { return key{t, v} }

func arms(left bool) *track {
	five := aPush
	if left {
		five = aPushLo
	}
	return newTrack(
		arm(.10, aFistsLo), arm(.38, aFists), arm(.62, aFistsLo), arm(.86, aFace), arm(1.0, aOpening), arm(1.15, aDown),
		arm(1.9, aDown), arm(2.01, aRise), arm(2.11, aFace.mix(aShrug, .55)), arm(2.24, aShrug), arm(3.14, aShrug),
		arm(3.36, aEars), arm(3.72, aEars), arm(3.86, aFreeze), arm(4.33, aFreeze), arm(4.46, aDrop),
		arm(4.62, aPush), arm(4.8, aPush), arm(4.98, five), arm(5.2, aPushLo), arm(5.42, aFace), arm(5.5, aFace),
		arm(5.61, aBurst), arm(5.74, aFlare), arm(6.2, aFlare), arm(6.42, aDown), arm(6.58, aRise),
		arm(6.7, aFace.mix(aShrug, .55)), arm(6.82, aShrug), arm(7.7, aShrug), arm(7.92, aEars), arm(8.3, aEars),
		arm(8.43, aFreeze), arm(8.92, aFreeze), arm(9.04, aDrop.mix(aFists, .6)),
	)
}

func (a armPose) mix(b armPose, t float32) armPose {
	for i := range a {
		a[i] += (b[i] - a[i]) * t
	}
	return a
}

// One planted-foot step list per side; x is distance out from the centre line.
func foot(right bool) *track {
	var ks []key
	plant := func(t, x float32) { ks = append(ks, k(t, x, 0, 0, 0)) }
	// lift raises the foot around t, moving from stance x0 to x1
	lift := func(t, x0, x1, h, fwd float32) {
		plant(t-.21, x0)
		ks = append(ks, k(t-.10, (x0+x1)/2+.02, h*.62, fwd*.6, .55), k(t, x1+.035, h, fwd, .22), k(t+.08, x1+.03, h*.72, fwd*.8, .05))
		plant(t+.2, x1)
	}
	hold := func(a, b, x0, x1 float32) {
		plant(a-.20, x0)
		ks = append(ks, k(a-.09, x0+.02, .25, .10, .5), k(a+.03, x1+.03, .40, .17, .35), k((a+b)/2, x1+.035, .375, .165, .30), k(b, x1+.03, .385, .165, .32))
		plant(b+.23, x1)
	}
	if right {
		plant(.02, .085)
		lift(.40, .085, .10, .33, .15)
		lift(1.47, .10, .185, .29, .12)
		lift(2.56, .185, .12, .33, .15)
		plant(3.1, .12)
		plant(3.42, .085)
		hold(3.92, 4.32, .085, .085)
		lift(4.97, .085, .10, .33, .15)
		lift(6.07, .10, .185, .29, .12)
		lift(7.13, .185, .12, .33, .15)
		plant(7.66, .12)
		plant(7.96, .085)
		hold(8.50, 8.90, .085, .085)
	} else {
		plant(.1, .085)
		lift(.94, .085, .185, .33, .13)
		lift(1.98, .185, .15, .31, .14)
		lift(3.12, .15, .085, .34, .15)
		plant(4.4, .085)
		lift(5.49, .085, .185, .33, .13)
		lift(6.53, .185, .15, .31, .14)
		lift(7.67, .15, .085, .34, .15)
		plant(8.9, .085)
	}
	return newTrack(ks...)
}

var (
	armL, armR   = arms(true), arms(false)
	footR, footL = foot(true), foot(false)

	// pelvis x (towards avatar's left), y, z, yaw, roll, pitch
	pelvis = func() *track {
		var ks []key
		add := func(t, x, y, yaw, roll float32) { ks = append(ks, k(t, x, y, -.012+y*.35, yaw, roll, 0)) }
		const hi, lo, deep = -.012, -.088, -.115
		add(.10, 0, lo, 0, 0)
		add(.40, .065, hi, .10, .05)
		add(.66, .0, lo, 0, 0)
		add(.93, -.07, hi, -.10, -.05)
		add(1.17, -.045, deep, -.04, -.05)
		add(1.47, .085, -.022, .10, .05)
		add(1.71, .035, deep, .04, .04)
		add(1.97, -.085, -.022, -.10, -.05)
		add(2.27, -.01, deep, 0, 0)
		add(2.56, .07, hi, .10, .05)
		add(2.84, 0, lo, 0, 0)
		add(3.11, -.07, hi, -.10, -.05)
		add(3.40, 0, lo-.012, 0, 0)
		add(3.68, 0, lo-.004, 0, 0)
		add(3.90, .075, hi+.002, .13, .07)
		add(4.32, .078, hi, .13, .075)
		add(4.64, 0, lo, 0, 0)
		add(4.96, .065, hi, .10, .05)
		add(5.20, 0, lo, 0, 0)
		add(5.48, -.07, hi, -.10, -.05)
		add(5.72, -.045, deep, -.04, -.05)
		add(6.07, .085, -.022, .10, .05)
		add(6.27, .035, deep, .04, .04)
		add(6.53, -.085, -.022, -.10, -.05)
		add(6.84, -.01, deep, 0, 0)
		add(7.13, .07, hi, .10, .05)
		add(7.41, 0, lo, 0, 0)
		add(7.67, -.07, hi, -.10, -.05)
		add(7.96, 0, lo-.012, 0, 0)
		add(8.26, 0, lo-.004, 0, 0)
		add(8.48, .075, hi+.002, .13, .07)
		add(8.90, .078, hi, .13, .075)
		return newTrack(ks...)
	}()

	// torso lean: roll (+ = towards avatar's right), pitch forward, yaw
	torso = newTrack(
		k(.1, 0, .09, 0), k(.4, -.03, .02, -.08), k(.66, 0, .09, 0), k(.93, .04, .10, .08),
		k(1.17, .10, .03, .05), k(1.47, -.05, -.02, -.12), k(1.71, -.09, .03, -.04), k(1.97, .07, -.02, .12),
		k(2.27, .03, -.05, 0), k(2.56, -.04, -.06, -.06), k(2.84, 0, -.02, 0), k(3.11, .05, -.06, .06),
		k(3.4, 0, .10, 0), k(3.68, 0, .11, 0), k(3.9, -.13, -.07, -.12), k(4.32, -.14, -.075, -.12),
		k(4.64, 0, .08, 0), k(4.96, -.03, .02, -.08), k(5.2, .03, .10, .02), k(5.48, .05, .08, .08),
		k(5.72, .10, .02, .05), k(6.07, -.05, -.03, -.12), k(6.27, -.09, .03, -.04), k(6.53, .07, -.02, .12),
		k(6.84, .03, -.05, 0), k(7.13, -.04, -.06, -.06), k(7.41, 0, -.02, 0), k(7.67, .05, -.06, .06),
		k(7.96, 0, .10, 0), k(8.26, 0, .11, 0), k(8.48, -.13, -.07, -.12), k(8.9, -.14, -.075, -.12),
	)

	// head: yaw (+ = avatar's left), pitch (+ = down), roll (+ = to avatar's right)
	head = newTrack(
		k(.1, 0, .10, 0), k(.4, -.10, -.04, .05), k(.66, 0, .12, 0), k(.93, .10, -.02, -.05),
		k(1.17, .12, .08, .10), k(1.47, -.10, -.05, -.05), k(1.71, -.12, .08, -.08), k(1.97, .08, -.05, .05),
		k(2.27, 0, .02, .10), k(2.56, -.08, -.08, .10), k(2.84, 0, .02, 0), k(3.11, .08, -.08, -.10),
		k(3.4, 0, .10, 0), k(3.7, 0, .12, 0), k(3.88, -.62, -.16, .20), k(4.05, -.72, -.20, .24), k(4.3, -.70, -.18, .22),
		k(4.5, -.1, .04, 0), k(4.64, 0, .1, 0), k(4.96, .08, -.02, -.06), k(5.2, .06, .14, -.12), k(5.48, .10, .02, -.08),
		k(5.72, .05, .05, .10), k(6.07, -.52, -.08, .08), k(6.27, -.48, .05, .05), k(6.53, -.42, -.05, .08),
		k(6.84, -.05, .02, .12), k(7.13, -.08, -.08, .10), k(7.41, 0, .02, 0), k(7.67, .08, -.08, -.10),
		k(7.96, 0, .10, 0), k(8.28, 0, .12, 0), k(8.46, -.62, -.16, .20), k(8.62, -.72, -.20, .24), k(8.88, -.70, -.18, .22),
	)
)
