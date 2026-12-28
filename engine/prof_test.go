package engine

import (
	"os"
	"testing"
	"time"
)

// PARTS=1 go test -run TestPartCost -v ./engine prints where sculpting time goes.
func TestPartCost(t *testing.T) {
	if os.Getenv("PARTS") == "" {
		t.Skip("diagnostic")
	}
	parts := Cast[0].Sculpt()
	for _, p := range parts {
		t0 := time.Now()
		vs, _ := p.polygonise(nil, nil)
		t.Logf("%-11s prims %4d verts %6d %v", p.Name, len(p.Shape.P), len(vs), time.Since(t0).Round(time.Millisecond/10))
	}
	t0 := time.Now()
	newAO(parts)
	t.Logf("ao grid %v", time.Since(t0).Round(time.Millisecond/10))
}
