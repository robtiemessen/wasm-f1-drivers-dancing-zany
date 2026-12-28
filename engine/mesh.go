package engine

import (
	"encoding/binary"
	"math"
)

type Mat uint8

const (
	MSkin Mat = iota
	MCloth
	MHair
	MEye
	MGloss
	MMetal
	MTeeth
	MSatin
	MSequin
)

const (
	DecNone = iota
	DecTorso
	DecFace
)

type RigMode uint8

const (
	RBody RigMode = iota
	RJacket
	RHead
	RLid
	REye
	RHair
	RTail
)

// Part is one surface with a single material.
type Part struct {
	Name   string     `json:"name"`
	Mat    Mat        `json:"mat"`
	Color  [3]float32 `json:"color"`
	Rough  float32    `json:"rough"`
	Decal  int        `json:"decal"`
	Start  int        `json:"start"`
	Count  int        `json:"count"`
	Shape  S          `json:"-"`
	Rig    RigMode    `json:"-"`
	H      float32    `json:"-"` // voxel size
	Folds  float32    `json:"-"` // cloth wrinkle depth
	Lo, Hi V          `json:"-"`
}

type Mesh struct {
	Verts, Index []byte
	Parts        []*Part
	NV, NT       int
}

type vert struct {
	p, n, t V
	ao      float32
}

const Stride = 36

func (p *Part) eval(ps []*Prim, q V) float32 {
	d := field(ps, q)
	if p.Folds > 0 && d < 0.03 && d > -0.03 {
		d += foldNoise(q) * p.Folds
	}
	return d
}

// foldNoise makes diagonal creases that gather at elbows, knees and waist.
func foldNoise(q V) float32 {
	gather := float32(0.35)
	for _, y := range [...]float32{ElbowR.Y, KneeR.Y, 0.95} {
		g := (q.Y - y) / 0.09
		gather += float32(math.Exp(float64(-g * g)))
	}
	s := float32(1)
	if q.X < 0 {
		s = -1
	}
	n := noise(V{q.X*14 + q.Y*9*s, q.Y*34 - q.X*s*12, q.Z*16 + 3*s})
	return (abs(n)*1.7 - 0.6) * min(gather, 1.2)
}

func bounds(ps []Prim) (lo, hi V) {
	lo, hi = V{9, 9, 9}, V{-9, -9, -9}
	inc := func(c V, r float32) {
		lo = V{min(lo.X, c.X-r), min(lo.Y, c.Y-r), min(lo.Z, c.Z-r)}
		hi = V{max(hi.X, c.X+r), max(hi.Y, c.Y+r), max(hi.Z, c.Z+r)}
	}
	for _, q := range ps {
		if q.op != opAdd {
			continue
		}
		switch q.kind {
		case kCone:
			inc(q.a, q.ra)
			inc(q.a.Add(q.b), q.rb)
		case kEll:
			if q.rot {
				inc(q.a, max(q.b.X, max(q.b.Y, q.b.Z)))
			} else {
				lo = V{min(lo.X, q.a.X-q.b.X), min(lo.Y, q.a.Y-q.b.Y), min(lo.Z, q.a.Z-q.b.Z)}
				hi = V{max(hi.X, q.a.X+q.b.X), max(hi.Y, q.a.Y+q.b.Y), max(hi.Z, q.a.Z+q.b.Z)}
			}
		case kBox:
			inc(q.a, q.b.Len())
		case kTorus:
			inc(q.a, max(q.b.X, q.b.Z)*(1+q.ra)+q.ra)
		}
	}
	return
}

type pruner struct{ d []float32 }

// prune keeps only primitives that can influence a ball of radius r around c.
func (pr *pruner) prune(dst, ps []*Prim, c V, r float32) []*Prim {
	dst = dst[:0]
	pr.d = pr.d[:0]
	near, rn := float32(10), r
	for _, q := range ps {
		x := q.dist(c)
		pr.d = append(pr.d, x)
		if q.op == opAdd && x < near {
			near, rn = x, r
			if q.kind == kEll || q.kind == kTorus {
				rn *= 1.5
			}
		}
	}
	for i, q := range ps {
		x, r := pr.d[i], r
		if q.kind == kEll || q.kind == kTorus { // these distances are approximate
			r *= 1.5
		}
		switch q.op {
		case opAdd:
			if x-r > near+rn+q.k {
				continue
			}
		case opSub:
			if x-r > q.k {
				continue
			}
		default:
			if x+r < -q.k {
				continue
			}
		}
		dst = append(dst, q)
	}
	return dst
}

const bs = 8 // cells per block

// polygonise runs sparse surface nets over the part and snaps vertices to the surface.
func (p *Part) polygonise(vs []vert, idx []uint32) ([]vert, []uint32) {
	h := p.H
	lo, hi := bounds(p.Shape.P)
	pad := V{h * 3, h * 3, h * 3}
	lo, hi = lo.Sub(pad), hi.Add(pad)
	p.Lo, p.Hi = lo, hi
	bx, by, bz := int((hi.X-lo.X)/h/bs)+1, int((hi.Y-lo.Y)/h/bs)+1, int((hi.Z-lo.Z)/h/bs)+1
	nx, ny, nz := bx*bs+1, by*bs+1, bz*bs+1
	f := make([]float32, nx*ny*nz)
	at := func(x, y, z int) int { return x + nx*(y+ny*z) }
	pos := func(x, y, z int) V { return V{lo.X + float32(x)*h, lo.Y + float32(y)*h, lo.Z + float32(z)*h} }
	type block struct {
		x, y, z int
		ps      []*Prim
	}
	var act []block
	for i := range f {
		f[i] = 1
	}
	half := float32(bs) * h / 2
	rad := half*1.7321 + p.Folds*2 + h
	var tmp, big []*Prim
	var pr pruner
	all := refs(p.Shape.P)
	const g = 3 // blocks per super-block
	for i := 0; i < ((bx+g-1)/g)*((by+g-1)/g)*((bz+g-1)/g); i++ {
		gx, gy := (bx+g-1)/g, (by+g-1)/g
		X, Y, Z := i%gx*g, i/gx%gy*g, i/gx/gy*g
		big = pr.prune(big, all, pos(X*bs, Y*bs, Z*bs).Add(V{half, half, half}.Mul(g)), half*g*1.7321+p.Folds*2+h)
		for j := 0; j < g*g*g; j++ {
			x, y, z := X+j%g, Y+j/g%g, Z+j/g/g
			if x < bx && y < by && z < bz {
				c := pos(x*bs, y*bs, z*bs).Add(V{half, half, half})
				tmp = pr.prune(tmp, big, c, rad)
				d := field(tmp, c)
				if abs(d) > rad*1.7 {
					if d < 0 {
						for k := 0; k <= bs; k++ {
							for j := 0; j <= bs; j++ {
								for i := 0; i <= bs; i++ {
									f[at(x*bs+i, y*bs+j, z*bs+k)] = -1
								}
							}
						}
					}
					continue
				}
				act = append(act, block{x, y, z, append([]*Prim(nil), tmp...)})
			}
		}
	}
	// evaluate in 4-cell sub-blocks, each with its own shorter primitive list
	const hb = bs / 2
	sub := float32(hb)*h*.8661 + p.Folds*2 + h*.1
	for _, b := range act {
		for q := 0; q < 8; q++ {
			ox, oy, oz := b.x*bs+(q&1)*hb, b.y*bs+(q>>1&1)*hb, b.z*bs+(q>>2)*hb
			tmp = pr.prune(tmp, b.ps, pos(ox, oy, oz).Add(V{half / 2, half / 2, half / 2}), sub)
			for k := 0; k <= hb; k++ {
				for j := 0; j <= hb; j++ {
					for i := 0; i <= hb; i++ {
						f[at(ox+i, oy+j, oz+k)] = p.eval(tmp, pos(ox+i, oy+j, oz+k))
					}
				}
			}
		}
	}
	id := make([]uint32, len(f))
	var corner [8]float32
	for _, b := range act {
		for k := 0; k < bs; k++ {
			for j := 0; j < bs; j++ {
				for i := 0; i < bs; i++ {
					X, Y, Z := b.x*bs+i, b.y*bs+j, b.z*bs+k
					o := at(X, Y, Z)
					mask := 0
					for c := 0; c < 8; c++ {
						v := f[o+(c&1)+nx*((c>>1&1)+ny*(c>>2))]
						corner[c] = v
						if v < 0 {
							mask |= 1 << c
						}
					}
					if mask == 0 || mask == 255 {
						continue
					}
					var sum V
					n := float32(0)
					for a := 0; a < 8; a++ {
						for ax := 0; ax < 3; ax++ {
							c := a | 1<<ax
							if c == a || (mask>>a&1) == (mask>>c&1) {
								continue
							}
							t := corner[a] / (corner[a] - corner[c])
							q := V{float32(a & 1), float32(a >> 1 & 1), float32(a >> 2)}
							switch ax {
							case 0:
								q.X = t
							case 1:
								q.Y = t
							default:
								q.Z = t
							}
							sum = sum.Add(q)
							n++
						}
					}
					q := pos(X, Y, Z).Add(sum.Mul(h / n))
					tmp = pr.prune(tmp, b.ps, q, h*1.5+p.Folds*2)
					near := tmp
					nrm := p.normal(near, q)
					d := clamp(p.eval(near, q), -h*0.6, h*0.6)
					q = q.Sub(nrm.Mul(d))
					nrm = p.normal(near, q)
					v := vert{p: q, n: nrm, t: V{0, -1, 0}}
					if p.Mat == MHair {
						best := float32(9)
						for x := range near {
							r := near[x]
							if r.kind == kCone && r.op == opAdd {
								if d := r.dist(q); d < best {
									best, v.t = d, r.b.Norm()
								}
							}
						}
						if best > 0.012 {
							v.t = V{0, -0.6, -0.8}
						}
					}
					vs = append(vs, v)
					id[o] = uint32(len(vs))
				}
			}
		}
	}
	quad := func(a, b, c, d uint32, flip bool) {
		if a == 0 || b == 0 || c == 0 || d == 0 {
			return
		}
		a, b, c, d = a-1, b-1, c-1, d-1
		if flip {
			b, d = d, b
		}
		idx = append(idx, a, b, c, a, c, d)
	}
	for _, b := range act {
		for k := 0; k < bs; k++ {
			for j := 0; j < bs; j++ {
				for i := 0; i < bs; i++ {
					X, Y, Z := b.x*bs+i, b.y*bs+j, b.z*bs+k
					o := at(X, Y, Z)
					if id[o] == 0 && f[o] > 0 && f[o] == 1 {
						continue
					}
					in := f[o] < 0
					sx, sy, sz := 1, nx, nx*ny
					if Y > 0 && Z > 0 && (f[o+sx] < 0) != in {
						quad(id[o-sy-sz], id[o-sz], id[o], id[o-sy], !in)
					}
					if X > 0 && Z > 0 && (f[o+sy] < 0) != in {
						quad(id[o-sx-sz], id[o-sx], id[o], id[o-sz], !in)
					}
					if X > 0 && Y > 0 && (f[o+sz] < 0) != in {
						quad(id[o-sx-sy], id[o-sy], id[o], id[o-sx], !in)
					}
				}
			}
		}
	}
	return vs, idx
}

func (p *Part) normal(ps []*Prim, q V) V {
	e := p.H * 0.6
	a := p.eval(ps, V{q.X + e, q.Y - e, q.Z - e})
	b := p.eval(ps, V{q.X - e, q.Y - e, q.Z + e})
	c := p.eval(ps, V{q.X - e, q.Y + e, q.Z - e})
	d := p.eval(ps, V{q.X + e, q.Y + e, q.Z + e})
	return V{a - b - c + d, -a - b + c + d, -a + b - c + d}.Norm()
}

// aoGrid is a coarse distance volume of the entire avatar.
type aoGrid struct {
	lo         V
	h          float32
	nx, ny, nz int
	d          []float32
}

func newAO(parts []*Part) *aoGrid {
	lo, hi := V{9, 9, 9}, V{-9, -9, -9}
	for _, p := range parts {
		lo = V{min(lo.X, p.Lo.X), min(lo.Y, p.Lo.Y), min(lo.Z, p.Lo.Z)}
		hi = V{max(hi.X, p.Hi.X), max(hi.Y, p.Hi.Y), max(hi.Z, p.Hi.Z)}
	}
	g := &aoGrid{h: 0.016}
	g.lo = lo.Sub(V{.06, .06, .06})
	hi = hi.Add(V{.06, .06, .06})
	const b = 4
	r := func(a float32) int { return (int(a/g.h)/b + 1) * b }
	g.nx, g.ny, g.nz = r(hi.X-g.lo.X), r(hi.Y-g.lo.Y), r(hi.Z-g.lo.Z)
	g.d = make([]float32, g.nx*g.ny*g.nz)
	for i := range g.d {
		g.d[i] = 0.16
	}
	rad := g.h * b * 0.87
	var pr pruner
	var tmp, big []*Prim
	for _, p := range parts {
		all := refs(p.Shape.P)
		const sb = b * 3
		for i := 0; i < g.nx*g.ny*g.nz; {
			X, Y, Z := i%g.nx, i/g.nx%g.ny, i/g.nx/g.ny
			// advance to the next super-block origin
			i += sb
			if X+sb >= g.nx {
				i = (Y+sb)*g.nx + Z*g.nx*g.ny
				if Y+sb >= g.ny {
					i = (Z + sb) * g.nx * g.ny
				}
			}
			mid := g.lo.Add(V{float32(X) + sb/2 - .5, float32(Y) + sb/2 - .5, float32(Z) + sb/2 - .5}.Mul(g.h))
			far := func(c V, r float32) bool {
				q := V{clamp(c.X, p.Lo.X, p.Hi.X), clamp(c.Y, p.Lo.Y, p.Hi.Y), clamp(c.Z, p.Lo.Z, p.Hi.Z)}
				return q.Sub(c).Len() > 0.13+r
			}
			if far(mid, rad*3) {
				continue
			}
			big = pr.prune(big, all, mid, rad*3)
			for j := 0; j < 27; j++ {
				x, y, z := X+j%3*b, Y+j/3%3*b, Z+j/9*b
				if x >= g.nx || y >= g.ny || z >= g.nz {
					continue
				}
				c := g.lo.Add(V{float32(x) + 1.5, float32(y) + 1.5, float32(z) + 1.5}.Mul(g.h))
				if far(c, rad) {
					continue
				}
				tmp = pr.prune(tmp, big, c, rad)
				if d := field(tmp, c); d > 0.13+rad || d < -0.05-rad {
					if d < 0 {
						for k := 0; k < b*b*b; k++ {
							o := x + k%b + g.nx*(y+k/b%b+g.ny*(z+k/b/b))
							g.d[o] = min(g.d[o], d)
						}
					}
					continue
				}
				for k := 0; k < b*b*b; k++ {
					ox, oy, oz := x+k%b, y+k/b%b, z+k/b/b
					o := ox + g.nx*(oy+g.ny*oz)
					g.d[o] = min(g.d[o], field(tmp, g.lo.Add(V{float32(ox), float32(oy), float32(oz)}.Mul(g.h))))
				}
			}
		}
	}
	return g
}

func (g *aoGrid) at(p V) float32 {
	q := p.Sub(g.lo).Mul(1 / g.h)
	x, y, z := int(q.X), int(q.Y), int(q.Z)
	if q.X < 0 || q.Y < 0 || q.Z < 0 || x >= g.nx-1 || y >= g.ny-1 || z >= g.nz-1 {
		return 0.16
	}
	u, v, w := q.X-float32(x), q.Y-float32(y), q.Z-float32(z)
	o, sy, sz := x+g.nx*(y+g.ny*z), g.nx, g.nx*g.ny
	l := func(o int) float32 { return g.d[o] + (g.d[o+1]-g.d[o])*u }
	a := l(o) + (l(o+sy)-l(o))*v
	b := l(o+sz) + (l(o+sy+sz)-l(o+sz))*v
	return a + (b-a)*w
}

func (g *aoGrid) occ(p, n V) float32 {
	s, wt := float32(0), float32(0)
	for _, e := range [...]float32{.014, .03, .06, .11} {
		w := 0.016/e + 0.35
		s += clamp((e-g.at(p.Add(n.Mul(e))))/e, 0, 1) * w
		wt += w
	}
	return clamp(1-s/wt*1.15, 0.06, 1)
}

// Build turns a cast member into a skinned mesh. coarse is 1 for a close-up; larger values give
// proportionally larger triangles, for when many share the grid.
func Build(c *Star, coarse float32) *Mesh {
	parts := c.Sculpt()
	for _, p := range parts {
		if p.H < .0032 || p.Name == "hair" && c.Style == HairBraids { // eyelids, lips, lashes and braids would fall apart
			p.H *= min(coarse, 1.35)
		} else {
			p.H *= coarse
		}
	}
	m := &Mesh{}
	var vs []vert
	var idx []uint32
	var ends []int
	for _, p := range parts {
		if len(p.Shape.P) == 0 {
			continue
		}
		p.Start = len(idx)
		vs, idx = p.polygonise(vs, idx)
		p.Count = len(idx) - p.Start
		ends = append(ends, len(vs))
		m.Parts = append(m.Parts, p)
	}
	g := newAO(m.Parts)
	m.NV, m.NT = len(vs), len(idx)/3
	m.Verts = make([]byte, len(vs)*Stride)
	pi := 0
	le := binary.LittleEndian
	pf := func(b []byte, v float32) { le.PutUint32(b, math.Float32bits(v)) }
	for i := range vs {
		for i >= ends[pi] {
			pi++
		}
		v, b := &vs[i], m.Verts[i*Stride:]
		pf(b, v.p.X)
		pf(b[4:], v.p.Y)
		pf(b[8:], v.p.Z)
		for j, x := range [...]float32{v.n.X, v.n.Y, v.n.Z} {
			le.PutUint16(b[12+2*j:], uint16(int16(clamp(x, -1, 1)*32767)))
		}
		for j, x := range [...]float32{v.t.X, v.t.Y, v.t.Z} {
			b[20+j] = byte(int8(clamp(x, -1, 1) * 127))
		}
		bn, w := weigh(v.p, m.Parts[pi].Rig)
		sum := 0
		for j := 3; j >= 0; j-- {
			b[24+j] = bn[j]
			q := int(w[j]*255 + .5)
			if j == 0 {
				q = 255 - sum
			}
			sum += q
			b[28+j] = byte(q)
		}
		ao := g.occ(v.p, v.n)
		if m.Parts[pi].Rig == RLid {
			ao = max(ao, .75)
		}
		b[32] = byte(ao * 255)
	}
	m.Index = make([]byte, len(idx)*4)
	for i, x := range idx {
		le.PutUint32(m.Index[i*4:], x)
	}
	return m
}
