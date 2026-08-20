package network

import (
	"errors"
	"fmt"
)

var (
	ErrSingularNode = errors.New("network: node impedance collapses to zero, cannot combine")
	ErrEmptyLadder  = errors.New("network: ladder has no stages")
	ErrSweepPoints  = errors.New("network: sweep needs at least two points")
	ErrSweepRange   = errors.New("network: sweep range must satisfy 0 < fLow < fHigh")
)

func errElementNotPositive(k Kind, v float64) error {
	return fmt.Errorf("network: %s value must be > 0, got %g %s", k, v, k.Unit())
}

func errElementNotFinite(k Kind) error {
	return fmt.Errorf("network: %s value must be a finite number", k)
}

func errReactanceNotFinite(x float64) error {
	return fmt.Errorf("network: reactance %g Ω is not a finite number", x)
}

func errSusceptanceNotFinite(b float64) error {
	return fmt.Errorf("network: susceptance %g S is not a finite number", b)
}

func errUnknownPosition(p Position) error {
	return fmt.Errorf("network: unknown stage position %d", int(p))
}

func errNonPositiveResistance(r float64) error {
	return fmt.Errorf("network: resistance must be > 0 for a Q figure, got %g Ω", r)
}
