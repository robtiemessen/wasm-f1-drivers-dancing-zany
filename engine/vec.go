// Package engine sculpts, rigs and animates the avatars. It has no browser
// dependencies, so it can be tested natively.
package engine

import "math"

type V struct{ X, Y, Z float32 }

func (a V) Add(b V) V             { return V{a.X + b.X, a.Y + b.Y, a.Z + b.Z} }
func (a V) Sub(b V) V             { return V{a.X - b.X, a.Y - b.Y, a.Z - b.Z} }
func (a V) Mul(s float32) V       { return V{a.X * s, a.Y * s, a.Z * s} }
func (a V) Dot(b V) float32       { return a.X*b.X + a.Y*b.Y + a.Z*b.Z }
func (a V) Len() float32          { return sqrt(a.Dot(a)) }
func (a V) Cross(b V) V           { return V{a.Y*b.Z - a.Z*b.Y, a.Z*b.X - a.X*b.Z, a.X*b.Y - a.Y*b.X} }
func (a V) Lerp(b V, t float32) V { return a.Add(b.Sub(a).Mul(t)) }
func (a V) Norm() V {
	l := a.Len()
	if l < 1e-9 {
		return V{0, 1, 0}
	}
	return a.Mul(1 / l)
}

func sqrt(x float32) float32 { return float32(math.Sqrt(float64(x))) }
func sin(x float32) float32  { return float32(math.Sin(float64(x))) }
func cos(x float32) float32  { return float32(math.Cos(float64(x))) }
func abs(x float32) float32 {
	if x < 0 {
		return -x
	}
	return x
}
func clamp(x, a, b float32) float32 { return min(max(x, a), b) }
func ss(a, b, x float32) float32 {
	t := clamp((x-a)/(b-a), 0, 1)
	return t * t * (3 - 2*t)
}

// M is a 3x3 rotation, stored as columns.
type M struct{ X, Y, Z V }

var ident = M{V{1, 0, 0}, V{0, 1, 0}, V{0, 0, 1}}

func (m M) Ap(v V) V  { return m.X.Mul(v.X).Add(m.Y.Mul(v.Y)).Add(m.Z.Mul(v.Z)) }
func (m M) ApT(v V) V { return V{m.X.Dot(v), m.Y.Dot(v), m.Z.Dot(v)} }
func (m M) Mul(b M) M { return M{m.Ap(b.X), m.Ap(b.Y), m.Ap(b.Z)} }
func (m M) T() M {
	return M{V{m.X.X, m.Y.X, m.Z.X}, V{m.X.Y, m.Y.Y, m.Z.Y}, V{m.X.Z, m.Y.Z, m.Z.Z}}
}
func rotX(a float32) M { s, c := sin(a), cos(a); return M{V{1, 0, 0}, V{0, c, s}, V{0, -s, c}} }
func rotY(a float32) M { s, c := sin(a), cos(a); return M{V{c, 0, -s}, V{0, 1, 0}, V{s, 0, c}} }
func rotZ(a float32) M { s, c := sin(a), cos(a); return M{V{c, s, 0}, V{-s, c, 0}, V{0, 0, 1}} }

// frame builds an orthonormal basis with X along d and Y as close to up as possible.
func frame(d, up V) M {
	x := d.Norm()
	z := x.Cross(up)
	if z.Len() < 1e-4 {
		z = x.Cross(V{0.3, 0.1, 1})
	}
	z = z.Norm()
	return M{x, z.Cross(x), z}
}

// axisAngle rotates around a unit axis.
func axisAngle(k V, a float32) M {
	s, c := sin(a), cos(a)
	f := func(v V) V { return v.Mul(c).Add(k.Cross(v).Mul(s)).Add(k.Mul(k.Dot(v) * (1 - c))) }
	return M{f(V{1, 0, 0}), f(V{0, 1, 0}), f(V{0, 0, 1})}
}

type rng uint32

func (r *rng) f() float32 {
	*r ^= *r << 13
	*r ^= *r >> 17
	*r ^= *r << 5
	return float32(uint32(*r)&0xffffff) / 0xffffff
}
func (r *rng) s() float32 { return r.f()*2 - 1 }
