package impedance

import "testing"

func TestSpecWithDefaults(t *testing.T) {
	sp := Spec{F: 1e8, Zs: Rect{R: 50}, ZL: Rect{R: 200}}
	sp = sp.WithDefaults()
	if sp.Z0 != DefaultZ0 {
		t.Errorf("expected default Z0 = %g, got %g", DefaultZ0, sp.Z0)
	}
	if sp.Tolerance != DefaultTolerance {
		t.Errorf("expected default tolerance = %g, got %g", DefaultTolerance, sp.Tolerance)
	}
}

func TestSpecValidateRejectsInvalidInputs(t *testing.T) {
	cases := []struct {
		name string
		sp   Spec
	}{
		{"negative source resistance", Spec{F: 1e8, Zs: Rect{R: -5, X: 0}, ZL: Rect{R: 200}}},
		{"zero source resistance", Spec{F: 1e8, Zs: Rect{R: 0, X: 0}, ZL: Rect{R: 200}}},
		{"purely reactive source", Spec{F: 1e8, Zs: Rect{R: 0, X: 20}, ZL: Rect{R: 200}}},
		{"negative load resistance", Spec{F: 1e8, Zs: Rect{R: 50}, ZL: Rect{R: -5, X: 0}}},
		{"purely reactive load", Spec{F: 1e8, Zs: Rect{R: 50}, ZL: Rect{R: 0, X: 100}}},
		{"zero frequency", Spec{F: 0, Zs: Rect{R: 50}, ZL: Rect{R: 200}}},
		{"negative frequency", Spec{F: -1e8, Zs: Rect{R: 50}, ZL: Rect{R: 200}}},
		{"zero reference", Spec{F: 1e8, Zs: Rect{R: 50}, ZL: Rect{R: 200}, Z0: 0}},
		{"negative reference", Spec{F: 1e8, Zs: Rect{R: 50}, ZL: Rect{R: 200}, Z0: -50}},
	}
	for _, tc := range cases {
		if err := tc.sp.Validate(); err == nil {
			t.Errorf("%s: expected error, got nil", tc.name)
		}
	}
}

func TestSpecValidateAcceptsPassiveComplex(t *testing.T) {
	sp := Spec{F: 1e8, Zs: Rect{R: 50, X: 20}, ZL: Rect{R: 100, X: -40}, Z0: 50}
	if err := sp.Validate(); err != nil {
		t.Errorf("expected a valid spec, got error: %v", err)
	}
}
