package impedance

import "math/cmplx"

type Normalized struct {
	Z0 float64 `json:"z0"`
	Z  Rect    `json:"z"`
}

func Normalize(z complex128, z0 float64) (Normalized, error) {
	if err := ValidateReference(z0); err != nil {
		return Normalized{}, err
	}
	return Normalized{Z0: z0, Z: Rectangular(z / complex(z0, 0))}, nil
}

func (n Normalized) Denormalize() complex128 {
	return n.Z.Complex() * complex(n.Z0, 0)
}

func (n Normalized) Complex() complex128 {
	return n.Z.Complex()
}

func NormalizedAdmittance(z complex128, z0 float64) (Rect, error) {
	n, err := Normalize(z, z0)
	if err != nil {
		return Rect{}, err
	}
	if cmplx.Abs(n.Z.Complex()) <= zeroOhm {
		return Rect{}, ErrSingular
	}
	y := 1 / n.Z.Complex()
	return Rectangular(y), nil
}

func Renormalize(g complex128, fromZ0, toZ0 float64) (complex128, error) {
	z, err := ImpedanceFromGamma(g, fromZ0)
	if err != nil {
		return 0, err
	}
	return GammaValue(z, toZ0)
}
