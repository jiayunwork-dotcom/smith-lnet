package network

import (
	"math"
	"math/cmplx"
	"testing"
)

func TestSeriesImpedance(t *testing.T) {
	a := complex(50, 20)
	b := complex(0, -30)
	got := SeriesImpedance(a, b)
	want := complex(50, -10)
	if cmplx.Abs(got-want) > 1e-12 {
		t.Errorf("expected %v, got %v", want, got)
	}
}

func TestParallelImpedance(t *testing.T) {
	a := complex(100, 0)
	b := complex(0, 50)
	got, err := ParallelImpedance(a, b)
	if err != nil {
		t.Fatalf("ParallelImpedance: %v", err)
	}
	want := a * b / (a + b)
	if cmplx.Abs(got-want) > 1e-12*cmplx.Abs(want) {
		t.Errorf("expected %v, got %v", want, got)
	}
}

func TestParallelAdmittance(t *testing.T) {
	z := complex(100, 0)
	addY := complex(0, 8.66e-3)
	got, err := ParallelAdmittance(z, addY)
	if err != nil {
		t.Fatalf("ParallelAdmittance: %v", err)
	}
	want := 1 / (complex(0.01, 0) + addY)
	if cmplx.Abs(got-want) > 1e-12*cmplx.Abs(want) {
		t.Errorf("expected %v, got %v", want, got)
	}
}

func TestParallelEquivalentResistance(t *testing.T) {
	r, err := ParallelEquivalentResistance(complex(100, -40))
	if err != nil {
		t.Fatalf("ParallelEquivalentResistance: %v", err)
	}
	want := (100.0*100.0 + 40.0*40.0) / 100.0
	if math.Abs(r-want) > 1e-9 {
		t.Errorf("expected Rp = %g, got %g", want, r)
	}
}

func TestSeriesEquivalentResistance(t *testing.T) {
	r, err := SeriesEquivalentResistance(116, math.Sqrt(3))
	if err != nil {
		t.Fatalf("SeriesEquivalentResistance: %v", err)
	}
	want := 116.0 / 4.0
	if math.Abs(r-want) > 1e-9 {
		t.Errorf("expected Rs = %g, got %g", want, r)
	}
}
