package network

import (
	"math"
	"testing"
)

func TestReactanceDoublingFrequency(t *testing.T) {
	l := Inductor(1e-6)
	c := Capacitor(1e-9)
	xL1, err := l.Reactance(1e8)
	if err != nil {
		t.Fatalf("inductor reactance at f: %v", err)
	}
	xL2, err := l.Reactance(2e8)
	if err != nil {
		t.Fatalf("inductor reactance at 2f: %v", err)
	}
	xC1, err := c.Reactance(1e8)
	if err != nil {
		t.Fatalf("capacitor reactance at f: %v", err)
	}
	xC2, err := c.Reactance(2e8)
	if err != nil {
		t.Fatalf("capacitor reactance at 2f: %v", err)
	}
	if xL1 <= 0 || xC1 >= 0 {
		t.Errorf("sign convention: XL > 0 and XC < 0 expected, got XL = %g, XC = %g", xL1, xC1)
	}
	if math.Abs(xL2-2*xL1) > 1e-12*math.Abs(xL1) {
		t.Errorf("expected inductive reactance to double, got %g -> %g", xL1, xL2)
	}
	if math.Abs(xC2-xC1/2) > 1e-12*math.Abs(xC1) {
		t.Errorf("expected capacitive reactance to halve, got %g -> %g", xC1, xC2)
	}
}

func TestElementFromReactanceSign(t *testing.T) {
	f := 1e8
	pos, err := ElementFromReactance(86.6, f)
	if err != nil {
		t.Fatalf("ElementFromReactance(positive): %v", err)
	}
	if pos.Kind != KindInductor {
		t.Errorf("positive reactance should give an inductor, got %s", pos.Kind)
	}
	x, err := pos.Reactance(f)
	if err != nil || math.Abs(x-86.6) > 1e-9 {
		t.Errorf("expected reactance round trip 86.6, got %g (err %v)", x, err)
	}
	neg, err := ElementFromReactance(-86.6, f)
	if err != nil {
		t.Fatalf("ElementFromReactance(negative): %v", err)
	}
	if neg.Kind != KindCapacitor {
		t.Errorf("negative reactance should give a capacitor, got %s", neg.Kind)
	}
}

func TestElementFromSusceptanceSign(t *testing.T) {
	f := 1e8
	pos, err := ElementFromSusceptance(8.66e-3, f)
	if err != nil {
		t.Fatalf("ElementFromSusceptance(positive): %v", err)
	}
	if pos.Kind != KindCapacitor {
		t.Errorf("positive susceptance should give a capacitor, got %s", pos.Kind)
	}
	neg, err := ElementFromSusceptance(-8.66e-3, f)
	if err != nil {
		t.Fatalf("ElementFromSusceptance(negative): %v", err)
	}
	if neg.Kind != KindInductor {
		t.Errorf("negative susceptance should give an inductor, got %s", neg.Kind)
	}
}

func TestElementRejectsNonPositive(t *testing.T) {
	if err := Inductor(-1e-6).Validate(); err == nil {
		t.Error("expected error for a negative inductance, got nil")
	}
	if err := Capacitor(0).Validate(); err == nil {
		t.Error("expected error for a zero capacitance, got nil")
	}
	if err := None().Validate(); err != nil {
		t.Errorf("expected a none element to validate, got %v", err)
	}
}
