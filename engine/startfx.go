package engine

import "math"

// Start procedure sound, mono. The light beep follows the broadcast graphic:
// a 492 Hz tone with a deep thump that dies away in a third of a second.

// LightBeep is played once for every red light.
func LightBeep(rate int) []float32 {
	sr := float64(rate)
	out := make([]float32, int(.42*sr))
	ph, thump := 0.0, 0.0
	for i := range out {
		t := float64(i) / sr
		env := math.Min(1, t*400) * math.Max(0, 1-t/.36)
		ph += 492 / sr
		thump += (47 + 85*math.Exp(-t*26)) / sr
		s := func(x float64) float64 { return math.Sin(2 * math.Pi * x) }
		tone := s(ph) + .22*s(2*ph) + .12*s(3*ph) + .05*s(5*ph)
		out[i] = float32(math.Tanh(.42*tone*env*env + .95*s(thump)*env))
	}
	return out
}
