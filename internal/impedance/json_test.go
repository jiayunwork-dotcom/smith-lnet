package impedance

import (
	"strings"
	"testing"
)

func TestParseGammaRequest(t *testing.T) {
	zl, z0, err := ParseGammaRequest([]byte(`{"zl":{"r":200,"x":0}}`))
	if err != nil {
		t.Fatalf("ParseGammaRequest: %v", err)
	}
	if z0 != DefaultZ0 {
		t.Errorf("expected default Z0 = %g, got %g", DefaultZ0, z0)
	}
	if zl != complex(200, 0) {
		t.Errorf("expected zl = 200, got %v", zl)
	}
}

func TestParseGammaRequestOverridesZ0(t *testing.T) {
	_, z0, err := ParseGammaRequest([]byte(`{"zl":{"r":100,"x":-10},"z0":75}`))
	if err != nil {
		t.Fatalf("ParseGammaRequest: %v", err)
	}
	if z0 != 75 {
		t.Errorf("expected Z0 = 75, got %g", z0)
	}
}

func TestParseGammaRequestMissingLoad(t *testing.T) {
	if _, _, err := ParseGammaRequest([]byte(`{"z0":50}`)); err == nil {
		t.Error("expected error for a missing zl field, got nil")
	}
}

func TestParseGammaRequestUnknownField(t *testing.T) {
	if _, _, err := ParseGammaRequest([]byte(`{"zl":{"r":200,"x":0},"rs":5}`)); err == nil {
		t.Error("expected error for an unknown field, got nil")
	}
}

func TestParseDocumentSpec(t *testing.T) {
	sp, err := LoadBytes([]byte(`{"zs":{"r":50,"x":0},"zl":{"r":200,"x":0},"f":1e8}`))
	if err != nil {
		t.Fatalf("LoadBytes: %v", err)
	}
	if sp.Z0 != DefaultZ0 {
		t.Errorf("expected default Z0 = %g, got %g", DefaultZ0, sp.Z0)
	}
	if sp.ZL.R != 200 {
		t.Errorf("expected RL = 200, got %g", sp.ZL.R)
	}
	if sp.F != 1e8 {
		t.Errorf("expected f = 1e8, got %g", sp.F)
	}
}

func TestParseDocumentRejectsMissingField(t *testing.T) {
	_, err := LoadBytes([]byte(`{"zs":{"r":50,"x":0}}`))
	if err == nil || !strings.Contains(err.Error(), "zl") {
		t.Errorf("expected a missing-field error mentioning zl, got %v", err)
	}
}
