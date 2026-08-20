package network

import (
	"math"
	"testing"
)

func TestLadderZinShuntSeries(t *testing.T) {
	f := 1e8
	w := 2 * math.Pi * f
	l := math.Sqrt(3) * 50 / w
	c := math.Sqrt(3) / (200 * w)
	ladder := NewLadder("shunt-parallel-then-series",
		ShuntStage(Capacitor(c), "load shunt"),
		SeriesStage(Inductor(l), "source series"),
	)
	zin, err := ladder.Zin(f, complex(200, 0))
	if err != nil {
		t.Fatalf("Zin: %v", err)
	}
	if math.Abs(real(zin)-50) > 1e-6 || math.Abs(imag(zin)) > 1e-6 {
		t.Errorf("expected Zin = 50, got %v", zin)
	}
}

func TestLadderZinSeriesShunt(t *testing.T) {
	f := 1e8
	w := 2 * math.Pi * f
	l := math.Sqrt(3) * 50 / w
	c := math.Sqrt(3) / (200 * w)
	ladder := NewLadder("series-then-shunt-parallel",
		SeriesStage(Inductor(l), "load series"),
		ShuntStage(Capacitor(c), "source shunt"),
	)
	zin, err := ladder.Zin(f, complex(50, 0))
	if err != nil {
		t.Fatalf("Zin: %v", err)
	}
	if math.Abs(real(zin)-200) > 1e-6 || math.Abs(imag(zin)) > 1e-6 {
		t.Errorf("expected Zin = 200, got %v", zin)
	}
}

func TestLadderTraceSteps(t *testing.T) {
	f := 1e8
	w := 2 * math.Pi * f
	l := math.Sqrt(3) * 50 / w
	c := math.Sqrt(3) / (200 * w)
	ladder := NewLadder("shunt-parallel-then-series",
		ShuntStage(Capacitor(c), "load shunt"),
		SeriesStage(Inductor(l), "source series"),
	)
	trace, err := ladder.Trace(f, complex(200, 0))
	if err != nil {
		t.Fatalf("Trace: %v", err)
	}
	if len(trace) != 2 {
		t.Fatalf("expected 2 trace points, got %d", len(trace))
	}
	if math.Abs(trace[0].Z.R-50) > 1e-6 {
		t.Errorf("expected intermediate node resistance 50, got %g", trace[0].Z.R)
	}
	if math.Abs(trace[1].Z.R-50) > 1e-6 || math.Abs(trace[1].Z.X) > 1e-6 {
		t.Errorf("expected final Zin = 50, got %v", trace[1].Z)
	}
}

func TestSweepResponse(t *testing.T) {
	f := 1e8
	w := 2 * math.Pi * f
	l := math.Sqrt(3) * 50 / w
	c := math.Sqrt(3) / (200 * w)
	ladder := NewLadder("shunt-parallel-then-series",
		ShuntStage(Capacitor(c), "load shunt"),
		SeriesStage(Inductor(l), "source series"),
	)
	pts, err := SweepAround(ladder, complex(200, 0), complex(50, 0), f, 2, 41)
	if err != nil {
		t.Fatalf("SweepAround: %v", err)
	}
	if len(pts) != 41 {
		t.Fatalf("expected 41 points, got %d", len(pts))
	}
	best := 0
	for i, p := range pts {
		if p.GammaMag < pts[best].GammaMag {
			best = i
		}
	}
	if pts[best].GammaMag > 0.1 {
		t.Errorf("expected a deep match near the center, best |Γ| = %.3e", pts[best].GammaMag)
	}
	if math.Abs(pts[best].F-f) > f*0.05 {
		t.Errorf("expected the best match near the design frequency, got %g", pts[best].F)
	}
	band, err := MatchBandwidth(pts, 0.3)
	if err != nil {
		t.Fatalf("MatchBandwidth: %v", err)
	}
	if !band.OK {
		t.Error("expected a match bandwidth around the center frequency")
	}
	if band.Low >= band.High {
		t.Errorf("expected low < high, got low = %g, high = %g", band.Low, band.High)
	}
}
