package engine

import "math"

type kind uint8

const (
	kEll   kind = iota // ellipsoid
	kCone              // capsule with two radii
	kBox               // rounded box
	kTorus             // torus lying in local XZ
	kPlane             // half space, inside where dot(p,n) < d
	kWedge             // V shaped neckline opening
)

const (
	opAdd = iota
	opSub
	opAnd
)

// Prim is one signed-distance primitive. Prims are folded in order.
type Prim struct {
	kind   kind
	op     uint8
	rot    bool
	k      float32 // smoothing
	a, b   V
	ra, rb float32
	m      M
	il     float32
}

func (q *Prim) dist(p V) float32 {
	switch q.kind {
	case kCone:
		x, y, z := p.X-q.a.X, p.Y-q.a.Y, p.Z-q.a.Z
		h := (x*q.b.X + y*q.b.Y + z*q.b.Z) * q.il
		if h < 0 {
			h = 0
		} else if h > 1 {
			h = 1
		}
		x, y, z = x-q.b.X*h, y-q.b.Y*h, z-q.b.Z*h
		return sqrt(x*x+y*y+z*z) - (q.ra + (q.rb-q.ra)*h)
	case kEll:
		l := p.Sub(q.a)
		if q.rot {
			l = q.m.ApT(l)
		}
		x, y, z := l.X/q.b.X, l.Y/q.b.Y, l.Z/q.b.Z
		k0 := sqrt(x*x + y*y + z*z)
		x, y, z = x/q.b.X, y/q.b.Y, z/q.b.Z
		k1 := sqrt(x*x + y*y + z*z)
		if k1 < 1e-6 {
			return -min(q.b.X, min(q.b.Y, q.b.Z))
		}
		return k0 * (k0 - 1) / k1
	case kBox:
		l := p.Sub(q.a)
		if q.rot {
			l = q.m.ApT(l)
		}
		x, y, z := abs(l.X)-q.b.X+q.ra, abs(l.Y)-q.b.Y+q.ra, abs(l.Z)-q.b.Z+q.ra
		o := V{max(x, 0), max(y, 0), max(z, 0)}.Len()
		return o + min(max(x, max(y, z)), 0) - q.ra
	case kTorus:
		l := p.Sub(q.a)
		if q.rot {
			l = q.m.ApT(l)
		}
		// b scales the ring in x/z so collars and brims can be oval
		r := sqrt(l.X*l.X/(q.b.X*q.b.X)+l.Z*l.Z/(q.b.Z*q.b.Z)) - 1
		r *= min(q.b.X, q.b.Z)
		y := l.Y / q.b.Y
		return (sqrt(r*r+y*y) - q.ra) * min(1, q.b.Y)
	case kPlane:
		return p.Dot(q.a) - q.ra
	case kWedge:
		// a.Y: bottom of the V, ra: slope, only in front of a.Z
		s := (abs(p.X-q.a.X) - (p.Y-q.a.Y)*q.ra) / sqrt(1+q.ra*q.ra)
		return max(s, q.a.Z-p.Z)
	}
	return 1
}

func smin(a, b, k float32) float32 {
	if k <= 0 {
		return min(a, b)
	}
	if a-b >= k {
		return b
	}
	if b-a >= k {
		return a
	}
	h := (k - abs(a-b)) / k
	return min(a, b) - h*h*k*0.25
}

func field(ps []*Prim, p V) float32 {
	d := float32(10)
	for _, q := range ps {
		x := q.dist(p)
		switch q.op {
		case opAdd:
			d = smin(d, x, q.k)
		case opSub:
			d = -smin(-d, x, q.k)
		default:
			d = -smin(-d, -x, q.k)
		}
	}
	return d
}

func refs(ps []Prim) []*Prim {
	r := make([]*Prim, len(ps))
	for i := range ps {
		r[i] = &ps[i]
	}
	return r
}

// S is a small builder for lists of primitives.
type S struct{ P []Prim }

func (s *S) add(q Prim) *Prim { s.P = append(s.P, q); return &s.P[len(s.P)-1] }
func (s *S) ell(c, r V, k float32) *Prim {
	return s.add(Prim{kind: kEll, a: c, b: r, k: k})
}
func (s *S) ball(c V, r, k float32) *Prim { return s.ell(c, V{r, r, r}, k) }
func (s *S) cone(a, b V, ra, rb, k float32) *Prim {
	d := b.Sub(a)
	return s.add(Prim{kind: kCone, a: a, b: d, ra: ra, rb: rb, k: k, il: 1 / max(d.Dot(d), 1e-9)})
}
func (s *S) box(c, h V, r, k float32) *Prim {
	return s.add(Prim{kind: kBox, a: c, b: h, ra: r, k: k})
}
func (s *S) torus(c, scale V, r, k float32) *Prim {
	return s.add(Prim{kind: kTorus, a: c, b: scale, ra: r, k: k})
}
func (s *S) below(y, k float32) *Prim { // keep only y < value
	return s.add(Prim{kind: kPlane, a: V{0, 1, 0}, ra: y, op: opAnd, k: k})
}
func (s *S) above(y, k float32) *Prim {
	return s.add(Prim{kind: kPlane, a: V{0, -1, 0}, ra: -y, op: opAnd, k: k})
}
func (s *S) wedge(y, slope, z, k float32) *Prim {
	return s.add(Prim{kind: kWedge, a: V{0, y, z}, ra: slope, op: opSub, k: k})
}
func (q *Prim) sub() *Prim     { q.op = opSub; return q }
func (q *Prim) and() *Prim     { q.op = opAnd; return q }
func (q *Prim) turn(m M) *Prim { q.m = m; q.rot = true; return q }

// path threads a tapered tube through points.
func (s *S) path(pts []V, r func(t float32) float32, k float32) {
	n := float32(len(pts) - 1)
	for i := 0; i+1 < len(pts); i++ {
		s.cone(pts[i], pts[i+1], r(float32(i)/n), r(float32(i+1)/n), k)
	}
}

func hash3(x, y, z int32) float32 {
	h := uint32(x)*374761393 + uint32(y)*668265263 + uint32(z)*2147483647
	h = (h ^ (h >> 13)) * 1274126177
	return float32((h^(h>>16))&0xffff)/32767.5 - 1
}
func noise(p V) float32 {
	fx, fy, fz := math.Floor(float64(p.X)), math.Floor(float64(p.Y)), math.Floor(float64(p.Z))
	x, y, z := int32(fx), int32(fy), int32(fz)
	u, v, w := p.X-float32(fx), p.Y-float32(fy), p.Z-float32(fz)
	u, v, w = u*u*(3-2*u), v*v*(3-2*v), w*w*(3-2*w)
	l := func(a, b, t float32) float32 { return a + (b-a)*t }
	return l(l(l(hash3(x, y, z), hash3(x+1, y, z), u), l(hash3(x, y+1, z), hash3(x+1, y+1, z), u), v),
		l(l(hash3(x, y, z+1), hash3(x+1, y, z+1), u), l(hash3(x, y+1, z+1), hash3(x+1, y+1, z+1), u), v), w)
}
