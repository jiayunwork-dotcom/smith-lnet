package network

import (
	"math/cmplx"

	"smith-lnet/internal/impedance"
)

const singularFraction = 1e-14

func SeriesImpedance(z, add complex128) complex128 {
	return z + applySeries(add)
}

func ParallelImpedance(a, b complex128) (complex128, error) {
	if cmplx.Abs(a) == 0 || cmplx.Abs(b) == 0 {
		return 0, nil
	}
	sum := a + b
	if cmplx.Abs(sum) <= singularFraction*(cmplx.Abs(a)+cmplx.Abs(b)) {
		return 0, ErrSingularNode
	}
	return a * b / sum, nil
}

func ParallelAdmittance(z, addY complex128) (complex128, error) {
	y, err := impedance.Admittance(z)
	if err != nil {
		return 0, err
	}
	total := y + addY
	if cmplx.Abs(total) == 0 {
		return 0, ErrSingularNode
	}
	return 1 / total, nil
}

func SplitSeries(z complex128) (r, x float64) {
	return real(z), imag(z)
}

func SplitParallel(z complex128) (g, b float64, err error) {
	y, err := impedance.Admittance(z)
	if err != nil {
		return 0, 0, err
	}
	return real(y), imag(y), nil
}
