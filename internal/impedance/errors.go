package impedance

import (
	"errors"
	"fmt"
)

var (
	ErrSingular         = errors.New("impedance: division by zero-magnitude impedance")
	ErrReactiveToReal   = errors.New("无法把纯电抗配到电阻")
	ErrPassiveViolation = errors.New("impedance: |Γ| exceeds unity, load is not passive")
)

func errSourceResistance(r float64) error {
	return fmt.Errorf("impedance: source resistance Rs must be > 0, got %g", r)
}

func errLoadResistance(r float64) error {
	return fmt.Errorf("impedance: load resistance RL must be > 0, got %g", r)
}

func errFrequencyValue(f float64) error {
	return fmt.Errorf("impedance: frequency f must be > 0, got %g", f)
}

func errReferenceImpedance(z0 float64) error {
	return fmt.Errorf("impedance: reference impedance Z0 must be > 0, got %g", z0)
}

func errBadReference(ref float64) error {
	return fmt.Errorf("impedance: normalisation reference must be > 0, got %g", ref)
}

func errNotFinite(field string) error {
	return fmt.Errorf("impedance: %s must be a finite number", field)
}
