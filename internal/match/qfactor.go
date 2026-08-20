package match

import (
	"fmt"
	"math"
)

const ratioEpsilon = 1e-12

func ResistanceRatio(rHigh, rLow float64) (float64, error) {
	if rLow <= 0 || math.IsNaN(rLow) || math.IsInf(rLow, 0) {
		return 0, fmt.Errorf("match: 低端电阻必须为正且有限，得到 %g Ω", rLow)
	}
	if rHigh <= 0 || math.IsNaN(rHigh) || math.IsInf(rHigh, 0) {
		return 0, fmt.Errorf("match: 高端电阻必须为正且有限，得到 %g Ω", rHigh)
	}
	return rHigh / rLow, nil
}

func TransformationQ(rHigh, rLow float64) (float64, error) {
	ratio, err := ResistanceRatio(rHigh, rLow)
	if err != nil {
		return 0, err
	}
	if ratio < 1-ratioEpsilon {
		return 0, ErrRatioTooLow
	}
	if ratio < 1 {
		ratio = 1
	}
	return applyQ(math.Sqrt(ratio - 1)), nil
}

func SeriesReactanceMagnitude(q, rLow float64) float64 {
	return q * rLow
}

func ShuntSusceptanceMagnitude(q, rHigh float64) (float64, error) {
	if rHigh <= 0 || math.IsNaN(rHigh) {
		return 0, fmt.Errorf("match: 高端电阻必须为正，得到 %g Ω", rHigh)
	}
	return q / rHigh, nil
}

func QFromSeriesReactance(x, rLow float64) (float64, error) {
	if rLow <= 0 || math.IsNaN(rLow) {
		return 0, fmt.Errorf("match: 低端电阻必须为正，得到 %g Ω", rLow)
	}
	return math.Abs(x) / rLow, nil
}

func TransformedResistance(rHigh, q float64) (float64, error) {
	if rHigh <= 0 || math.IsNaN(rHigh) {
		return 0, fmt.Errorf("match: 高端电阻必须为正，得到 %g Ω", rHigh)
	}
	return rHigh / (1 + q*q), nil
}
