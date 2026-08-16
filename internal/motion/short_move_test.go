package motion

import (
	"math"
	"testing"
)

// TestShortMovesAreTriangles checks a move that is too short to reach the speed
// it was asked for. Ramping up to a speed and straight back down again covers the
// speed squared over the ramp rate, and a move shorter than that never cruises at
// all: it peaks lower and finishes sooner. The cue sheet is timed off these
// durations, so getting the crossover wrong moves every cue after it.
func TestShortMovesAreTriangles(t *testing.T) {
	const speed = 1.2
	const accel = 0.6
	// Ramping up to 1.2 m/s and back down covers 1.44 / 0.6 = 2.4 m.
	const crossover = speed * speed / accel

	for _, distance := range []float64{0.4, 1.0, 1.5, 2.0, 2.39} {
		p, err := FromSpeed(distance, speed, accel)
		if err != nil {
			t.Fatalf("%.2f m: %v", distance, err)
		}
		if !p.Triangular {
			t.Fatalf("%.2f m is under the %.2f m it takes to ramp up and down, so it cannot cruise: %+v",
				distance, crossover, p)
		}
		if p.CruiseTime != 0 {
			t.Fatalf("%.2f m cruises for %.4f s", distance, p.CruiseTime)
		}
		wantPeak := math.Sqrt(distance * accel)
		if math.Abs(p.Peak-wantPeak) > 1e-9 {
			t.Fatalf("%.2f m peaks at %.6f m/s, want %.6f", distance, p.Peak, wantPeak)
		}
		if p.Peak > speed+1e-9 {
			t.Fatalf("%.2f m peaks at %.6f m/s, above the %.2f it was asked for", distance, p.Peak, speed)
		}
		wantDuration := 2 * math.Sqrt(distance/accel)
		if math.Abs(p.Duration-wantDuration) > 1e-9 {
			t.Fatalf("%.2f m takes %.6f s, want %.6f", distance, p.Duration, wantDuration)
		}
		// Two ramps and nothing else add up to the distance.
		if math.Abs(p.RampDistance()-distance) > 1e-9 {
			t.Fatalf("%.2f m ramps over %.6f m", distance, p.RampDistance())
		}
		if math.Abs(p.RampTime*2-p.Duration) > 1e-9 {
			t.Fatalf("%.2f m ramps for %.6f s of %.6f", distance, p.RampTime*2, p.Duration)
		}
	}

	// A 1.5 m move takes 3.162 s and peaks at 0.949 m/s, not the 1.2 m/s asked
	// for.
	p, err := FromSpeed(1.5, speed, accel)
	if err != nil {
		t.Fatalf("FromSpeed: %v", err)
	}
	if math.Abs(p.Duration-3.162278) > 1e-5 {
		t.Fatalf("1.5 m takes %.6f s, want 3.162278", p.Duration)
	}
	if math.Abs(p.Peak-0.948683) > 1e-5 {
		t.Fatalf("1.5 m peaks at %.6f m/s, want 0.948683", p.Peak)
	}

	// Exactly at the crossover the move is still a triangle, and just past it the
	// hoist reaches its speed and cruises.
	edge, err := FromSpeed(crossover, speed, accel)
	if err != nil {
		t.Fatalf("crossover: %v", err)
	}
	if !edge.Triangular || math.Abs(edge.Peak-speed) > 1e-9 {
		t.Fatalf("at the crossover the profile is %+v", edge)
	}
	over, err := FromSpeed(crossover+0.5, speed, accel)
	if err != nil {
		t.Fatalf("over the crossover: %v", err)
	}
	if over.Triangular || over.CruiseTime <= 0 || math.Abs(over.Peak-speed) > 1e-9 {
		t.Fatalf("just over the crossover the profile is %+v", over)
	}
	if over.Duration <= edge.Duration {
		t.Fatalf("a longer move takes %.6f s, no longer than %.6f", over.Duration, edge.Duration)
	}
	// The profile is honest about how far it covers, whichever shape it is.
	for _, distance := range []float64{0.4, 1.5, 2.4, 3.0, 12.0} {
		q, err := FromSpeed(distance, speed, accel)
		if err != nil {
			t.Fatalf("%.2f m: %v", distance, err)
		}
		covered := q.RampDistance() + q.Peak*q.CruiseTime
		if math.Abs(covered-distance) > 1e-9 {
			t.Fatalf("%.2f m is worked out as %.6f m", distance, covered)
		}
		if math.Abs(q.Covered(q.Duration)-distance) > 1e-9 {
			t.Fatalf("%.2f m arrives at %.6f m", distance, q.Covered(q.Duration))
		}
	}
}
