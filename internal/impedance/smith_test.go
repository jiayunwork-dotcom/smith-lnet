package impedance

import (
	"math"
	"testing"
)

func TestResistanceCircleGeometry(t *testing.T) {
	c, err := ResistanceCircle(4)
	if err != nil {
		t.Fatalf("ResistanceCircle: %v", err)
	}
	if math.Abs(c.CX-0.8) > 1e-12 || math.Abs(c.CY) > 1e-12 {
		t.Errorf("expected center (0.8, 0), got (%g, %g)", c.CX, c.CY)
	}
	if math.Abs(c.Radius-0.2) > 1e-12 {
		t.Errorf("expected radius 0.2, got %g", c.Radius)
	}
}

func TestArcIntersectionMatchesGamma(t *testing.T) {
	zl := complex(200, 100)
	g, err := GammaValue(zl, 50)
	if err != nil {
		t.Fatalf("GammaValue: %v", err)
	}
	n, err := Normalize(zl, 50)
	if err != nil {
		t.Fatalf("Normalize: %v", err)
	}
	p, err := ArcIntersection(n.Z.R, n.Z.X)
	if err != nil {
		t.Fatalf("ArcIntersection: %v", err)
	}
	if math.Abs(p.Re-real(g)) > 1e-9 {
		t.Errorf("expected Re = %g, got %g", real(g), p.Re)
	}
	if math.Abs(p.Im-imag(g)) > 1e-9 {
		t.Errorf("expected Im = %g, got %g", imag(g), p.Im)
	}
}

func TestArcIntersectionRealAxis(t *testing.T) {
	p, err := ArcIntersection(4, 0)
	if err != nil {
		t.Fatalf("ArcIntersection: %v", err)
	}
	if math.Abs(p.Re-0.6) > 1e-12 || math.Abs(p.Im) > 1e-12 {
		t.Errorf("expected (0.6, 0), got (%g, %g)", p.Re, p.Im)
	}
}

func TestBuildChartGeometryConsistent(t *testing.T) {
	zl := complex(200, 100)
	ch, err := BuildChart(zl, 50)
	if err != nil {
		t.Fatalf("BuildChart: %v", err)
	}
	if ch.Deviation > 1e-9 {
		t.Errorf("expected geometric point to match Γ within 1e-9, deviation %g", ch.Deviation)
	}
	if ch.Reactance == nil {
		t.Fatal("expected a reactance circle for a reactive load")
	}
	if math.Abs(ch.Resistance.Radius-1.0/5.0) > 1e-12 {
		t.Errorf("expected resistance circle radius 0.2, got %g", ch.Resistance.Radius)
	}
}
