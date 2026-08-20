package network

import (
	"math"

	"smith-lnet/internal/impedance"
)

func SeriesQ(z complex128) (float64, error) {
	r, x := SplitSeries(z)
	if r <= 0 || math.IsNaN(r) {
		return 0, errNonPositiveResistance(r)
	}
	return math.Abs(x) / r, nil
}

func ParallelEquivalentResistance(z complex128) (float64, error) {
	r, x := SplitSeries(z)
	if r <= 0 || math.IsNaN(r) {
		return 0, errNonPositiveResistance(r)
	}
	return (r*r + x*x) / r, nil
}

func SeriesEquivalentResistance(rParallel, q float64) (float64, error) {
	if rParallel <= 0 || math.IsNaN(rParallel) {
		return 0, errNonPositiveResistance(rParallel)
	}
	return rParallel / (1 + q*q), nil
}

func ElementQ(e Element, f, r float64) (float64, error) {
	if r <= 0 || math.IsNaN(r) {
		return 0, errNonPositiveResistance(r)
	}
	x, err := e.Reactance(f)
	if err != nil {
		return 0, err
	}
	return math.Abs(x) / r, nil
}

func LoadedQ(l Ladder, f float64, zl complex128) (float64, error) {
	zin, err := l.Zin(f, zl)
	if err != nil {
		return 0, err
	}
	return SeriesQ(zin)
}

func FractionalBandwidth(q float64) float64 {
	if q <= 0 || math.IsNaN(q) || math.IsInf(q, 0) {
		return math.Inf(1)
	}
	return 1 / q
}

func ResonantFrequency(l, c float64) (float64, error) {
	if l <= 0 {
		return 0, errElementNotPositive(KindInductor, l)
	}
	if c <= 0 {
		return 0, errElementNotPositive(KindCapacitor, c)
	}
	return 1 / (2 * math.Pi * math.Sqrt(l*c)), nil
}

func ReactanceAt(e Element, f float64) (impedance.Rect, error) {
	z, err := e.Impedance(f)
	if err != nil {
		return impedance.Rect{}, err
	}
	return impedance.Rectangular(z), nil
}
