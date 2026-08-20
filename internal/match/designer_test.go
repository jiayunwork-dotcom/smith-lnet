package match

import (
	"math"
	"math/cmplx"
	"math/rand"
	"strings"
	"testing"

	"smith-lnet/internal/impedance"
	"smith-lnet/internal/network"
)

func spec50to200() impedance.Spec {
	return impedance.Spec{
		F:  1e8,
		Zs: impedance.Rect{R: 50},
		ZL: impedance.Rect{R: 200},
	}
}

func TestDesign50To200ConjugateMatch(t *testing.T) {
	sols, err := Design(spec50to200(), "")
	if err != nil {
		t.Fatalf("Design: %v", err)
	}
	if len(sols) != 2 {
		t.Fatalf("expected 2 shunt-then-series branches, got %d", len(sols))
	}
	for _, sol := range sols {
		if sol.Topology != ShuntThenSeries {
			t.Errorf("expected topology %q, got %q", ShuntThenSeries, sol.Topology)
		}
		if sol.Inductance <= 0 || sol.Capacitance <= 0 {
			t.Errorf("expected positive L and C, got L = %g, C = %g", sol.Inductance, sol.Capacitance)
		}
		if sol.Residual > 1e-6 {
			t.Errorf("expected |Zin−Zs*|/|Zs| <= 1e-6, got %.3e", sol.Residual)
		}
		if sol.GammaIn > 1e-6 {
			t.Errorf("expected |Γ_in| <= 1e-6, got %.3e", sol.GammaIn)
		}
		if math.Abs(sol.Zin.R-50) > 1e-6 || math.Abs(sol.Zin.X) > 1e-6 {
			t.Errorf("expected Zin = 50, got %v", sol.Zin)
		}
	}
}

func TestDesign50To200ClosedForm(t *testing.T) {
	sols, err := Design(spec50to200(), ShuntThenSeries)
	if err != nil {
		t.Fatalf("Design: %v", err)
	}
	w := 2 * math.Pi * 1e8
	sqrt3 := math.Sqrt(3)
	for _, sol := range sols {
		var wantL, wantC float64
		if sol.Branch == 1 {
			wantL = sqrt3 * 50 / w
			wantC = sqrt3 / (200 * w)
		} else {
			wantL = 200 / (w * sqrt3)
			wantC = 1 / (w * sqrt3 * 50)
		}
		if math.Abs(sol.Inductance-wantL) > 1e-9*wantL {
			t.Errorf("branch %+d: expected L = %g, got %g", sol.Branch, wantL, sol.Inductance)
		}
		if math.Abs(sol.Capacitance-wantC) > 1e-9*wantC {
			t.Errorf("branch %+d: expected C = %g, got %g", sol.Branch, wantC, sol.Capacitance)
		}
	}
}

func TestDesignSeriesThenShunt200To50(t *testing.T) {
	sp := impedance.Spec{F: 1e8, Zs: impedance.Rect{R: 200}, ZL: impedance.Rect{R: 50}}
	sols, err := Design(sp, "")
	if err != nil {
		t.Fatalf("Design: %v", err)
	}
	if len(sols) == 0 {
		t.Fatal("expected solutions for a 200Ω source matched to a 50Ω load")
	}
	for _, sol := range sols {
		if sol.Topology != SeriesThenShunt {
			t.Errorf("expected topology %q, got %q", SeriesThenShunt, sol.Topology)
		}
		if sol.Inductance <= 0 || sol.Capacitance <= 0 {
			t.Errorf("expected positive L and C, got L = %g, C = %g", sol.Inductance, sol.Capacitance)
		}
		if sol.GammaIn > 1e-6 {
			t.Errorf("expected |Γ_in| <= 1e-6, got %.3e", sol.GammaIn)
		}
	}
}

func TestDesignTopologyNoSolution(t *testing.T) {
	_, err := Design(spec50to200(), SeriesThenShunt)
	if err == nil {
		t.Fatal("expected a no-solution error, got nil")
	}
	if !strings.Contains(err.Error(), "该拓扑无解") {
		t.Errorf("expected a message containing 该拓扑无解, got %q", err.Error())
	}
}

func TestDesignPurelyReactiveLoadRejected(t *testing.T) {
	sp := impedance.Spec{F: 1e8, Zs: impedance.Rect{R: 50}, ZL: impedance.Rect{R: 0, X: 100}}
	_, err := Design(sp, "")
	if err == nil {
		t.Fatal("expected an error for a purely reactive load, got nil")
	}
	if !strings.Contains(err.Error(), "无法把纯电抗配到电阻") {
		t.Errorf("expected a message containing 无法把纯电抗配到电阻, got %q", err.Error())
	}
}

func TestDesignComplexConjugateMatch(t *testing.T) {
	sp := impedance.Spec{
		F:  1e8,
		Zs: impedance.Rect{R: 50, X: 30},
		ZL: impedance.Rect{R: 60, X: 20},
	}
	sols, err := Design(sp, "")
	if err != nil {
		t.Fatalf("Design: %v", err)
	}
	seen := map[Topology]bool{}
	for _, sol := range sols {
		seen[sol.Topology] = true
		if sol.Residual > 1e-6 {
			t.Errorf("%s: expected |Zin−Zs*|/|Zs| <= 1e-6, got %.3e", sol.Topology, sol.Residual)
		}
		if sol.GammaIn > 1e-6 {
			t.Errorf("%s: expected |Γ_in| <= 1e-6, got %.3e", sol.Topology, sol.GammaIn)
		}
		if math.Abs(sol.Zin.R-sp.Zs.R) > 1e-6 || math.Abs(sol.Zin.X+sp.Zs.X) > 1e-6 {
			t.Errorf("%s: expected Zin = Zs* = %v, got %v", sol.Topology, sp.Zs.Conjugate(), sol.Zin)
		}
	}
	if !seen[ShuntThenSeries] || !seen[SeriesThenShunt] {
		t.Errorf("expected both topologies realizable, got %v", seen)
	}
}

func TestDesignDoublingFrequencySameElements(t *testing.T) {
	sols, err := Design(spec50to200(), ShuntThenSeries)
	if err != nil {
		t.Fatalf("Design: %v", err)
	}
	sol := sols[0]
	L := sol.Inductance
	C := sol.Capacitance
	if L <= 0 || C <= 0 {
		t.Fatalf("expected positive elements, got L = %g, C = %g", L, C)
	}
	xL1, err := network.Inductor(L).Reactance(1e8)
	if err != nil {
		t.Fatalf("inductor reactance at f: %v", err)
	}
	xL2, err := network.Inductor(L).Reactance(2e8)
	if err != nil {
		t.Fatalf("inductor reactance at 2f: %v", err)
	}
	xC1, err := network.Capacitor(C).Reactance(1e8)
	if err != nil {
		t.Fatalf("capacitor reactance at f: %v", err)
	}
	xC2, err := network.Capacitor(C).Reactance(2e8)
	if err != nil {
		t.Fatalf("capacitor reactance at 2f: %v", err)
	}
	if math.Abs(xL2-2*xL1) > 1e-12*math.Abs(xL1) {
		t.Errorf("expected the same L to double its reactance, got %g -> %g", xL1, xL2)
	}
	if math.Abs(xC2-xC1/2) > 1e-12*math.Abs(xC1) {
		t.Errorf("expected the same C to halve its reactance, got %g -> %g", xC1, xC2)
	}
}

func TestDesignUnknownTopology(t *testing.T) {
	_, err := Design(spec50to200(), Topology("tee"))
	if err == nil {
		t.Fatal("expected an unknown-topology error, got nil")
	}
	if !strings.Contains(err.Error(), "未知拓扑") {
		t.Errorf("expected a message mentioning 未知拓扑, got %q", err.Error())
	}
}

func TestDesignRandomSpecsForwardVerify(t *testing.T) {
	rng := rand.New(rand.NewSource(42))
	for i := 0; i < 60; i++ {
		sp := impedance.Spec{
			F:  20e6 + rng.Float64()*180e6,
			Zs: impedance.Rect{R: 20 + rng.Float64()*180, X: (rng.Float64() - 0.5) * 300},
			ZL: impedance.Rect{R: 20 + rng.Float64()*180, X: (rng.Float64() - 0.5) * 300},
		}
		sols, err := Design(sp, "")
		if err != nil {
			t.Fatalf("case %d: Design: %v", i, err)
		}
		if len(sols) == 0 {
			t.Fatalf("case %d: expected at least one solution", i)
		}
		for _, sol := range sols {
			for _, e := range sol.Ladder().Elements() {
				if err := e.Validate(); err != nil {
					t.Fatalf("case %d %s branch %+d: element invalid: %v", i, sol.Topology, sol.Branch, err)
				}
			}
			if sol.Residual > 1e-6 {
				t.Fatalf("case %d %s branch %+d: forward residual %g exceeds 1e-6", i, sol.Topology, sol.Branch, sol.Residual)
			}
			zin, err := recomputeZin(sol.Ladder(), sp.F, sp.LoadZ())
			if err != nil {
				t.Fatalf("case %d: recompute: %v", i, err)
			}
			if cmplx.Abs(zin-sol.Zin.Complex()) > 1e-9*cmplx.Abs(sol.Zin.Complex()) {
				t.Fatalf("case %d %s branch %+d: recomputed Zin %v != reported %v", i, sol.Topology, sol.Branch, zin, sol.Zin)
			}
			if residual, _ := impedance.RelativeDistance(zin, sp.SourceConjugate(), sp.Zs.Magnitude()); residual > 1e-6 {
				t.Fatalf("case %d %s branch %+d: recomputed residual %g exceeds 1e-6", i, sol.Topology, sol.Branch, residual)
			}
		}
	}
}

func recomputeZin(l network.Ladder, f float64, zl complex128) (complex128, error) {
	z := zl
	for _, s := range l.Stages {
		if s.Element.Kind == network.KindNone {
			continue
		}
		x, err := s.Element.Reactance(f)
		if err != nil {
			return 0, err
		}
		ze := complex(0, x)
		if s.Position == network.PositionSeries {
			z += ze
		} else {
			z, err = network.ParallelImpedance(z, ze)
			if err != nil {
				return 0, err
			}
		}
	}
	return z, nil
}
