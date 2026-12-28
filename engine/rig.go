package engine

// Rest pose. +Y up, avatar faces +Z, so its right side is -X. Side 0 = right, 1 = left.
const (
	BPelvis = iota
	BSpine
	BChest
	BNeck
	BHead
	bSide // first of the two 9-bone side blocks
)
const (
	sUpArm = iota
	sForeArm
	sTwist
	sHand
	sF1
	sF2
	sThigh
	sShin
	sFoot
	sideN
)
const (
	BLid   = bSide + 2*sideN
	BEye   = BLid + 2
	BHair1 = BEye + 2
	BHair2 = BHair1 + 1
	BTail  = BHair2 + 1
	NBones = BTail + 1
)

const (
	upperLen = 0.24
	foreLen  = 0.225
	palmLen  = 0.085
	thighLen = 0.385
	shinLen  = 0.375
	EyeR     = 0.0255
)

const r2 = 0.70710678

var (
	PelvisR   = V{0, .86, 0}
	SpineR    = V{0, .98, 0}
	ChestR    = V{0, 1.12, 0}
	NeckR     = V{0, 1.33, -.012}
	HeadR     = V{0, 1.375, -.012}
	HC        = V{0, 1.533, 0} // centre of the skull
	ShoulderR = V{.165, 1.265, -.005}
	ArmDir    = V{r2, -r2, 0}
	ElbowR    = ShoulderR.Add(ArmDir.Mul(upperLen))
	WristR    = ShoulderR.Add(ArmDir.Mul(upperLen + foreLen))
	HipR      = V{.088, .845, 0}
	KneeR     = V{.092, .46, .006}
	AnkleR    = V{.095, .085, 0}
	EyeC      = V{.0415, 1.540, .0755}
)

func side(v V, s int) V {
	if s == 0 {
		v.X = -v.X
	}
	return v
}

func segDist(p, a, b V) float32 {
	ba := b.Sub(a)
	return p.Sub(a).Sub(ba.Mul(clamp(p.Sub(a).Dot(ba)/ba.Dot(ba), 0, 1))).Len()
}

// weigh assigns up to four bone influences to a rest-pose point.
func weigh(p V, mode RigMode) (bn [4]uint8, w [4]float32) {
	var a [NBones]float32
	s := 0
	if p.X >= 0 {
		s = 1
	}
	switch mode {
	case RLid:
		a[BLid+s] = 1
	case REye:
		a[BEye+s] = 1
	case RTail:
		t := ss(.92, .72, p.Y)
		a[BPelvis], a[BTail] = 1-t, t
	case RHair:
		// long hair swings progressively more towards the tips
		t := ss(1.468, 1.31, p.Y)
		u := ss(1.31, 1.13, p.Y)
		a[BHead], a[BHair1], a[BHair2] = 1-t, t*(1-u), t*u
	case RHead:
		t := ss(1.345, 1.405, p.Y)
		n := ss(1.29, 1.35, p.Y)
		a[BHead], a[BNeck], a[BChest] = t, (1-t)*n, (1-t)*(1-n)
	default:
		q := V{abs(p.X), p.Y, p.Z}
		arm := float32(0)
		if q.Y > .6 && q.X > .1 {
			dA := segDist(q, ShoulderR.Add(ArmDir.Mul(.05)), ShoulderR.Add(ArmDir.Mul(.62))) - .05
			dT := min(segDist(q, V{.06, 1.20, 0}, V{.045, .86, 0})-.115, segDist(q, V{0, 1.27, 0}, V{.10, 1.265, 0})-.06)
			arm = ss(-.045, .045, dT-dA)
		}
		b := bSide + s*sideN
		if arm > 0 {
			t := q.Sub(ShoulderR).Dot(ArmDir)
			e, tw, h := ss(upperLen-.04, upperLen+.04, t), ss(upperLen+.05, upperLen+.2, t), ss(upperLen+foreLen-.012, upperLen+foreLen+.012, t)
			k := float32(upperLen + foreLen + palmLen)
			f1, f2 := ss(k-.008, k+.012, t), ss(k+.026, k+.044, t)
			if q.Z > .046 && t < k+.03 { // the thumb stays with the palm
				f1, f2 = 0, 0
			}
			a[b+sUpArm] = arm * (1 - e)
			a[b+sForeArm] = arm * e * (1 - tw)
			a[b+sTwist] = arm * e * tw * (1 - h)
			a[b+sHand] = arm * h * (1 - f1)
			a[b+sF1] = arm * h * f1 * (1 - f2)
			a[b+sF2] = arm * h * f1 * f2
		}
		r := 1 - arm
		leg := ss(.885, .775, q.Y)
		if mode == RJacket {
			leg *= .55
		}
		if leg > 0 {
			l := ss(-.022, .022, p.X)
			kn, ft := ss(KneeR.Y+.055, KneeR.Y-.055, q.Y), ss(.125, .075, q.Y)
			for i := 0; i < 2; i++ {
				o := bSide + i*sideN
				x := l
				if i == 0 {
					x = 1 - l
				}
				x *= r * leg
				a[o+sThigh] = x * (1 - kn)
				a[o+sShin] = x * kn * (1 - ft)
				a[o+sFoot] = x * kn * ft
			}
		}
		r *= 1 - leg
		sp, ch, nk := ss(.88, 1.01, q.Y), ss(1.03, 1.17, q.Y), ss(1.315, 1.375, q.Y)
		a[BPelvis] = r * (1 - sp)
		a[BSpine] = r * sp * (1 - ch)
		a[BChest] = r * ch * (1 - nk)
		a[BNeck] = r * nk
	}
	for i := 0; i < 4; i++ {
		best := 0
		for j := range a {
			if a[j] > a[best] {
				best = j
			}
		}
		bn[i], w[i] = uint8(best), a[best]
		a[best] = -1
	}
	t := float32(0)
	for i := range w {
		w[i] = max(w[i], 0)
		t += w[i]
	}
	for i := range w {
		w[i] /= t
	}
	return
}
