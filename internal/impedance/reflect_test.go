package impedance

import (
	"math"
	"math/cmplx"
	"testing"
)

func TestGammaRealLoad(t *testing.T) {
	g, err := Gamma(complex(200, 0), 50)
	if err != nil {
		t.Fatalf("Gamma returned error: %v", err)
	}
	if math.Abs(g.Re-0.6) > 1e-12 {
		t.Errorf("expected Re = 0.6, got %g", g.Re)
	}
	if math.Abs(g.Im) > 1e-12 {
		t.Errorf("expected Im = 0, got %g", g.Im)
	}
	if math.Abs(g.Mag-0.6) > 1e-12 {
		t.Errorf("expected |Γ| = 0.6, got %g", g.Mag)
	}
	if math.Abs(g.Normalized.R-4) > 1e-12 {
		t.Errorf("expected normalized r = 4, got %g", g.Normalized.R)
	}
}

func TestGammaComplexRoundTrip(t *testing.T) {
	zl := complex(75, -25)
	g, err := GammaValue(zl, 50)
	if err != nil {
		t.Fatalf("GammaValue: %v", err)
	}
	back, err := ImpedanceFromGamma(g, 50)
	if err != nil {
		t.Fatalf("ImpedanceFromGamma: %v", err)
	}
	if cmplx.Abs(back-zl) > 1e-9 {
		t.Errorf("round trip mismatch: got %v, want %v", back, zl)
	}
}

func TestReactiveLoadOnUnitCircle(t *testing.T) {
	g, err := Gamma(complex(0, 100), 50)
	if err != nil {
		t.Fatalf("Gamma for reactive load: %v", err)
	}
	if math.Abs(g.Mag-1) > 1e-12 {
		t.Errorf("expected |Γ| = 1 for a pure reactance, got %g", g.Mag)
	}
	if math.Abs(g.Normalized.R) > 1e-12 {
		t.Errorf("expected normalized r = 0, got %g", g.Normalized.R)
	}
}

func TestGammaRejectsBadReference(t *testing.T) {
	if _, err := Gamma(complex(50, 0), 0); err == nil {
		t.Error("expected error for Z0 = 0, got nil")
	}
	if _, err := Gamma(complex(50, 0), -10); err == nil {
		t.Error("expected error for Z0 < 0, got nil")
	}
	if _, err := Gamma(complex(50, 0), math.NaN()); err == nil {
		t.Error("expected error for NaN Z0, got nil")
	}
}

func TestGammaRejectsActiveLoad(t *testing.T) {
	if _, err := Gamma(complex(-50, 10), 50); err == nil {
		t.Error("expected passivity error for a negative-resistance load, got nil")
	}
}
