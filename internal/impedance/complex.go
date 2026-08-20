package impedance

import (
	"math"
	"math/cmplx"
)

const (
	zeroOhm     = 1e-12
	zeroSiemens = 1e-15
)

type Rect struct {
	R float64 `json:"r"`
	X float64 `json:"x"`
}

func Rectangular(z complex128) Rect {
	return Rect{R: real(z), X: imag(z)}
}

func (p Rect) Complex() complex128 {
	return complex(p.R, p.X)
}

func (p Rect) Conjugate() Rect {
	return Rect{R: p.R, X: -p.X}
}

func (p Rect) Magnitude() float64 {
	return math.Hypot(p.R, p.X)
}

func (p Rect) AngleDeg() float64 {
	return math.Atan2(p.X, p.R) * 180 / math.Pi
}

func (p Rect) Finite() bool {
	return isFinite(p.R) && isFinite(p.X)
}

func isFinite(v float64) bool {
	return !math.IsNaN(v) && !math.IsInf(v, 0)
}

func Reciprocal(z complex128) (complex128, error) {
	if cmplx.Abs(z) <= zeroOhm {
		return 0, ErrSingular
	}
	return 1 / z, nil
}

func Admittance(z complex128) (complex128, error) {
	return Reciprocal(z)
}

func Conductance(z complex128) (float64, error) {
	y, err := Reciprocal(z)
	if err != nil {
		return 0, err
	}
	return real(y), nil
}

func LoadSusceptance(z complex128) (float64, error) {
	y, err := Reciprocal(z)
	if err != nil {
		return 0, err
	}
	return imag(y), nil
}

func Conj(z complex128) complex128 {
	return cmplx.Conj(z)
}

func Distance(a, b complex128) float64 {
	return cmplx.Abs(a - b)
}

func RelativeDistance(a, b complex128, ref float64) (float64, error) {
	if ref <= 0 || !isFinite(ref) {
		return 0, errBadReference(ref)
	}
	return cmplx.Abs(a-b) / ref, nil
}

func NearlyEqual(a, b complex128, tol float64) bool {
	scale := math.Max(cmplx.Abs(a), cmplx.Abs(b))
	if scale < 1 {
		scale = 1
	}
	return cmplx.Abs(a-b) <= tol*scale
}

func Omega(f float64) (float64, error) {
	if f <= 0 || !isFinite(f) {
		return 0, errFrequencyValue(f)
	}
	return 2 * math.Pi * f, nil
}
