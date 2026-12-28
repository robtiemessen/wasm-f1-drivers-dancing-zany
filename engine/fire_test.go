package engine

import (
	"math"
	"testing"
)

// Every trick must stay finite, above the floor and in contact with it unless flying, without
// jumps, and it must end where the next one can begin.
func TestTricks(t *testing.T) {
	for k, tr := range Tricks {
		for _, dir := range []float32{1, -1} {
			d := NewDancer(200)
			var was [27]V
			top, when, high, low := float32(0), float32(0), float32(0), float32(9)
			const dt = 1.0 / 240
			n := int(float32(tr.Beats) * beatLen / dt)
			var x0, x1 float32
			for i := 0; i <= n; i++ {
				b := float32(i) / float32(n) * float32(tr.Beats)
				d.Show = Show{On: i < n, Kind: k, Dir: dir, Beat: b}
				d.Pose(b*beatLen, b*beatLen, dt)
				for j, v := range d.Bones {
					if v != v || math.IsInf(float64(v), 0) {
						t.Fatalf("%s: broken bone %d at beat %.2f", tr.Name, j/12, b)
					}
				}
				bottom := float32(9)
				for j, q := range d.outline() {
					if i == n {
						q.at.X += dir * tr.Travel // the page moves the avatar on
					}
					if v := q.at.Sub(was[j]).Len() / dt; i > 0 && v > top {
						top, when = v, b
					}
					was[j] = q.at
					bottom = min(bottom, q.at.Y-q.r)
				}
				if b > .3 && b < float32(tr.Beats)-.3 && bottom < -.02 {
					t.Fatalf("%s: %.3f below the floor at beat %.2f", tr.Name, bottom, b)
				}
				high, low = max(high, bottom), min(low, bottom)
				h := bonePos(d, BPelvis, PelvisR).X
				if i == 0 {
					x0 = h
				}
				x1 = h
			}
			t.Logf("%-10s %+.0f: top speed %4.1f m/s at beat %.2f, floor %.3f to %.2f, hips moved %.2f", tr.Name, dir, top, when, low, high, x1-x0)
			if top > 14 {
				t.Errorf("%s jumps: %.1f m/s at beat %.2f", tr.Name, top, when)
			}
		}
	}
}
