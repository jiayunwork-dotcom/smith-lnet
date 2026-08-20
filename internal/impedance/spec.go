package impedance

import (
	"fmt"
	"math"
)

const (
	DefaultZ0        = 50.0
	DefaultTolerance = 1e-6
)

type Spec struct {
	Name      string  `json:"name,omitempty"`
	Z0        float64 `json:"z0"`
	F         float64 `json:"f"`
	Zs        Rect    `json:"zs"`
	ZL        Rect    `json:"zl"`
	Topology  string  `json:"topology,omitempty"`
	Tolerance float64 `json:"tolerance,omitempty"`
}

func (s Spec) WithDefaults() Spec {
	out := s
	if out.Z0 == 0 {
		out.Z0 = DefaultZ0
	}
	if out.Tolerance == 0 {
		out.Tolerance = DefaultTolerance
	}
	return out
}

func (s Spec) SourceZ() complex128 {
	return s.Zs.Complex()
}

func (s Spec) LoadZ() complex128 {
	return s.ZL.Complex()
}

func (s Spec) SourceConjugate() complex128 {
	return Conj(s.Zs.Complex())
}

func (s Spec) Omega() (float64, error) {
	return Omega(s.F)
}

func (s Spec) Validate() error {
	if _, err := Omega(s.F); err != nil {
		return dropF(err)
	}
	if err := ValidateReference(s.Z0); err != nil {
		return err
	}
	if err := ValidateSource(s.Zs); err != nil {
		return err
	}
	if err := ValidateLoad(s.ZL); err != nil {
		return err
	}
	if s.Tolerance < 0 || !isFinite(s.Tolerance) {
		return fmt.Errorf("impedance: tolerance must be >= 0, got %g", s.Tolerance)
	}
	return nil
}

func ValidateReference(z0 float64) error {
	if !isFinite(z0) {
		return errNotFinite("Z0")
	}
	if z0 <= 0 {
		return errReferenceImpedance(z0)
	}
	return nil
}

func ValidateSource(zs Rect) error {
	if !zs.Finite() {
		return errNotFinite("Zs")
	}
	if zs.R < 0 {
		return errSourceResistance(zs.R)
	}
	if zs.R <= zeroOhm {
		if math.Abs(zs.X) > zeroOhm {
			return fmt.Errorf("%w: Zs = %s", ErrReactiveToReal, zs)
		}
		return errSourceResistance(zs.R)
	}
	return nil
}

func ValidateLoad(zl Rect) error {
	if !zl.Finite() {
		return errNotFinite("ZL")
	}
	if zl.R < 0 {
		return errLoadResistance(zl.R)
	}
	if zl.R <= zeroOhm {
		if math.Abs(zl.X) > zeroOhm {
			return fmt.Errorf("%w: ZL = %s", ErrReactiveToReal, zl)
		}
		return errLoadResistance(zl.R)
	}
	return nil
}

func (s Spec) ResistanceRatio() (float64, error) {
	if err := s.Validate(); err != nil {
		return 0, err
	}
	if s.ZL.R >= s.Zs.R {
		return s.ZL.R / s.Zs.R, nil
	}
	return s.Zs.R / s.ZL.R, nil
}
