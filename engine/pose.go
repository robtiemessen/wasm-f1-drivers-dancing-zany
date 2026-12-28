package engine

import "math"

const HeadScale = 1.13

type xf struct {
	r M
	p V
}

func (a xf) at(rest, q V) V { return a.p.Add(a.r.Ap(q.Sub(rest))) }

type spring struct{ x, v V }

// Dancer keeps the per-avatar state that is not a pure function of time.
type Dancer struct {
	Bones  [NBones * 12]float32
	Energy float32 // 0.8 subtle .. 1.15 over the top
	Delay  float32
	seed   float32
	hair   spring
	tail   spring
	prev   V
	prevP  V
	warm   bool
	Clumsy bool // dances like a marshal
	Mood
	Act
	Show   Show
	Groove Groove
}

func NewDancer(i int) *Dancer {
	r := rng(uint32(i)*7919 + 77)
	r.f()
	return &Dancer{Energy: .97 + .06*r.f(), Delay: .025 * r.f(), seed: r.f() * 10, Groove: newGroove(i)}
}

func (d *Dancer) set(b int, x xf, rest V) {
	o := d.Bones[b*12:]
	t := x.p.Sub(x.r.Ap(rest))
	o[0], o[1], o[2], o[3] = x.r.X.X, x.r.Y.X, x.r.Z.X, t.X
	o[4], o[5], o[6], o[7] = x.r.X.Y, x.r.Y.Y, x.r.Z.Y, t.Y
	o[8], o[9], o[10], o[11] = x.r.X.Z, x.r.Y.Z, x.r.Z.Z, t.Z
}

// ik2 returns the middle joint of a two-bone chain, bending towards pole.
func ik2(a, b V, l1, l2 float32, pole V) (mid, end V) {
	d := b.Sub(a)
	l := clamp(d.Len(), abs(l1-l2)+.01, (l1+l2)*.9985)
	x := d.Norm()
	y := pole.Sub(x.Mul(pole.Dot(x))).Norm()
	c := (l1*l1 + l*l - l2*l2) / (2 * l1 * l)
	return a.Add(x.Mul(l1 * c)).Add(y.Mul(l1 * sqrt(max(0, 1-c*c)))), a.Add(x.Mul(l))
}

func nlerp(a, b M, t float32) M {
	return frame(a.X.Lerp(b.X, t), a.Y.Lerp(b.Y, t))
}

func (s *spring) step(target V, dt, stiff, damp float32) {
	for n := 0; n < 4; n++ {
		h := dt / 4
		a := target.Sub(s.x).Mul(stiff).Sub(s.v.Mul(damp))
		s.v = s.v.Add(a.Mul(h))
		s.x = s.x.Add(s.v.Mul(h))
	}
	if l := s.x.Len(); l > .8 {
		s.x = s.x.Mul(.8 / l)
	}
}

// Pose evaluates the routine at time t (seconds) and writes the skinning matrices.
func (d *Dancer) Pose(t, wall, dt float32) {
	var oops slip
	if d.Clumsy {
		oops = d.slipAt(wall)
		t -= oops.lag()
	}
	T := float32(math.Mod(float64(t-d.Delay)+Loop*4, Loop))
	if T < .02 { // first keys start just after zero; the wrapped copies cover this
		T += 0
	}
	e := d.Energy
	var pv [6]float32
	var ts, hd [3]float32
	pelvis.at(T, pv[:])
	torso.at(T, ts[:])
	head.at(T, hd[:])
	d.Groove.body(&pv, &ts, &hd, T)
	if d.Clumsy {
		oops.body(&pv, &ts, &hd)
	}
	d.Mood.body(&pv, &ts, &hd, T, wall+d.seed)
	d.Act.body(&pv, &ts, &hd, dt)
	d.Show.body(&pv, &ts, &hd)

	pel := xf{rotY(pv[3] * e).Mul(rotZ(pv[4] * e)), PelvisR.Add(V{pv[0], min(pv[1]*e, -.010), pv[2]})}
	lean := func(f float32) M {
		return rotY(ts[2] * f * e).Mul(rotZ(ts[0] * f * e)).Mul(rotX(ts[1] * f * e))
	}
	// the chest counter-rotates so the shoulders stay level over tilting hips
	un := rotZ(-pv[4] * .8 * e)
	spn := xf{pel.r.Mul(un).Mul(lean(.45)), pel.at(PelvisR, SpineR)}
	breath := float32(math.Sin(float64(wall*2.1+d.seed))) * .006
	ch := xf{spn.r.Mul(lean(.55)).Mul(rotX(breath)), spn.at(SpineR, ChestR)}
	hr := func(f float32) M {
		return rotY(hd[0] * f).Mul(rotZ(hd[2] * f * e)).Mul(rotX((hd[1] - ts[1]*.6) * f * e))
	}
	nk := xf{ch.r.Mul(hr(.4)), ch.at(ChestR, NeckR)}
	// the head is drawn a little larger than life so faces read from the grandstand
	h := xf{ch.r.Mul(hr(1)).Mul(M{V{HeadScale, 0, 0}, V{0, HeadScale, 0}, V{0, 0, HeadScale}}), nk.at(NeckR, HeadR)}
	d.set(BPelvis, pel, PelvisR)
	d.set(BSpine, spn, SpineR)
	d.set(BChest, ch, ChestR)
	d.set(BNeck, nk, NeckR)
	d.set(BHead, h, HeadR)

	for s := 0; s < 2; s++ {
		b := bSide + s*sideN
		sg := float32(1)
		tr, ft := armL, footL
		if s == 0 {
			sg, tr, ft = -1, armR, footR
		}
		fl := func(v V) V { return V{v.X * sg, v.Y, v.Z} }

		// --- arm
		var a [13]float32
		ta := T - d.Groove.Drag
		if ta < 0 {
			ta += Loop
		}
		tr.at(ta, a[:])
		d.Groove.arm(&a, sg)
		if d.Clumsy {
			oops.arm(&a, T, s)
		}
		d.Mood.arm(&a, T, wall+d.seed, s)
		d.Act.arm(&a, wall, s)
		d.Show.arm(&a, s)
		shR := side(ShoulderR, s)
		sh := ch.at(ChestR, shR)
		c0 := V{0, ShoulderR.Y, 0}
		rel := V{a[0], a[1], a[2]}
		wr := ch.at(ChestR, c0.Add(fl(rel)))
		// raising a hand lifts the shoulder a little
		sh = sh.Add(ch.r.Ap(fl(V{-.004, .10 * max(0, rel.Y+.02), 0})))
		pole := ch.r.Ap(fl(V{a[9], a[10], a[11]}))
		el, we := ik2(sh, wr, upperLen, foreLen, pole)
		dir := side(ArmDir, s)
		restF := frame(dir, V{0, 0, -1}) // elbows point backwards at rest
		uF := frame(el.Sub(sh), el.Sub(sh.Lerp(we, .5)))
		fF := frame(we.Sub(el), el.Sub(sh.Lerp(we, .5)))
		d.set(b+sUpArm, xf{uF.Mul(restF.T()), sh}, shR)
		elR := side(ElbowR, s)
		foreRot := fF.Mul(restF.T())
		d.set(b+sForeArm, xf{foreRot, el}, elR)
		fd, pn := ch.r.Ap(fl(V{a[3], a[4], a[5]})), ch.r.Ap(fl(V{a[6], a[7], a[8]}))
		palmRest := side(V{-r2, -r2, 0}, s)
		handF, handR := frame(fd, pn), frame(dir, palmRest)
		hand := handF.Mul(handR.T())
		// twist bone: halfway between forearm and hand around the forearm axis
		handUp := hand.Ap(V{0, 0, -1})
		tw := frame(fF.X, fF.Y.Lerp(handUp.Sub(fF.X.Mul(handUp.Dot(fF.X))).Norm(), .5))
		d.set(b+sTwist, xf{tw.Mul(restF.T()), el}, elR)
		wrR := side(WristR, s)
		hx := xf{hand, we}
		d.set(b+sHand, hx, wrR)
		// fingers curl around the knuckle axis
		curl := clamp(a[12]+.05*sin(wall*3+d.seed+float32(s)), 0, 1)
		ax := dir.Cross(palmRest).Norm()
		kR := wrR.Add(dir.Mul(palmLen))
		f1 := xf{hand.Mul(axisAngle(ax, curl*1.5)), hx.at(wrR, kR)}
		k2 := kR.Add(dir.Mul(.035))
		f2 := xf{hand.Mul(axisAngle(ax, curl*3.0)), f1.at(kR, k2)}
		d.set(b+sF1, f1, kR)
		d.set(b+sF2, f2, k2)

		// --- leg
		var f [4]float32
		ft.at(T, f[:])
		d.Groove.foot(&f)
		if d.Clumsy {
			oops.foot(&f, T, s)
		}
		d.Mood.foot(&f, T, wall+d.seed, s)
		d.Act.foot(&f, s)
		d.Show.foot(&f, s)
		hpR, knR, anR := side(HipR, s), side(KneeR, s), side(AnkleR, s)
		hp := pel.at(PelvisR, hpR)
		pt := f[3]
		// on the ground the heel peels up slightly just before take-off
		an := V{sg * f[0], AnkleR.Y + f[1]*e + max(0, pt)*.02, AnkleR.Z + f[2]}
		out := .30 + f[1]*1.1
		kn, ae := ik2(hp, an, thighLen, shinLen, V{sg * out, 0, 1})
		restL := frame(V{0, -1, 0}, V{0, 0, 1})
		bend := kn.Sub(hp.Lerp(ae, .5))
		if bend.Len() < .002 {
			bend = V{sg * out, 0, 1}
		}
		d.set(b+sThigh, xf{frame(kn.Sub(hp), bend).Mul(restL.T()), hp}, hpR)
		d.set(b+sShin, xf{frame(ae.Sub(kn), bend).Mul(restL.T()), kn}, knR)
		d.set(b+sFoot, xf{rotY(sg * (.22 + f[1]*.5)).Mul(rotX(pt)), ae}, anR)

		// --- eyes
		blinkT := float32(math.Mod(float64(wall*.37+d.seed), 1.31))
		bl := ss(.035, 0, abs(blinkT-.05))
		eR := side(EyeC, s)
		eyeP := h.at(HeadR, eR)
		look := rotY(-hd[0] * .25).Mul(rotX(-hd[1] * .3))
		d.set(BEye+s, xf{h.r.Mul(look), eyeP}, eR)
		d.set(BLid+s, xf{h.r.Mul(rotX(bl * .95)), eyeP}, eR)
	}

	// --- hair and coat tails lag behind the body
	if dt > 0 {
		root, rootP := h.at(HeadR, V{0, 1.42, -.08}), pel.p
		if !d.warm {
			d.prev, d.prevP, d.warm = root, rootP, true
		}
		dt = min(dt, .05)
		vh, vp := root.Sub(d.prev).Mul(1/dt), rootP.Sub(d.prevP).Mul(1/dt)
		d.prev, d.prevP = root, rootP
		g := h.r.ApT(V{0, -1, 0})
		d.hair.step(V{-vh.X*.26 + g.X*.5, 0, -vh.Z*.2 + g.Z*.35 - vh.Y*.10}, dt, 130, 9)
		d.tail.step(V{-vp.X * .4, 0, -.05 - abs(vp.Y)*.22 - vp.Z*.3}, dt, 90, 7)
	}
	sw := func(x V, f float32) M { return rotZ(clamp(x.X, -.5, .5) * f).Mul(rotX(-clamp(x.Z, -.5, .22) * -f)) }
	p1 := V{0, 1.44, -.05}
	h1 := xf{h.r.Mul(sw(d.hair.x, .55)), h.at(HeadR, p1)}
	d.set(BHair1, h1, p1)
	p2 := V{0, 1.28, -.05}
	d.set(BHair2, xf{h.r.Mul(sw(d.hair.x, 1.15)), h1.at(p1, p2)}, p2)
	tp := V{0, .93, -.10}
	d.set(BTail, xf{pel.r.Mul(rotZ(d.tail.x.X)).Mul(rotX(-d.tail.x.Z)), pel.at(PelvisR, tp)}, tp)
	d.place()
}
