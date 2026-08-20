package impedance

import (
	"math"
	"math/cmplx"
)

type Reflection struct {
	Re           float64 `json:"re"`
	Im           float64 `json:"im"`
	Mag          float64 `json:"mag"`
	AngleDeg     float64 `json:"angleDeg"`
	VSWR         float64 `json:"vswr"`
	ReturnLossDB float64 `json:"returnLossDb"`
	Z            Rect    `json:"zOhm"`
	Normalized   Rect    `json:"z"`
	Z0           float64 `json:"z0"`
}

func GammaValue(z complex128, z0 float64) (complex128, error) {
	if err := ValidateReference(z0); err != nil {
		return 0, err
	}
	ref := complex(z0, 0)
	den := z + ref
	if cmplx.Abs(den) <= zeroOhm {
		return 0, ErrSingular
	}
	return (z - ref) / den, nil
}

func Gamma(z complex128, z0 float64) (Reflection, error) {
	if err := ValidateReference(z0); err != nil {
		return Reflection{}, err
	}
	if !isFinite(real(z)) || !isFinite(imag(z)) {
		return Reflection{}, errNotFinite("ZL")
	}
	g, err := GammaValue(z, z0)
	if err != nil {
		return Reflection{}, err
	}
	mag := cmplx.Abs(g)
	if mag > 1+1e-9 {
		return Reflection{}, ErrPassiveViolation
	}
	n, err := Normalize(z, z0)
	if err != nil {
		return Reflection{}, err
	}
	return bindGamma(n, Reflection{
		Re:           real(g),
		Im:           imag(g),
		Mag:          mag,
		AngleDeg:     math.Atan2(imag(g), real(g)) * 180 / math.Pi,
		VSWR:         FiniteOr(VSWR(mag), MaxVSWR),
		ReturnLossDB: ReturnLossDB(mag),
		Z:            Rectangular(z),
		Normalized:   n.Z,
		Z0:           z0,
	}), nil
}

func ImpedanceFromGamma(g complex128, z0 float64) (complex128, error) {
	if err := ValidateReference(z0); err != nil {
		return 0, err
	}
	den := 1 - g
	if cmplx.Abs(den) <= 1e-15 {
		return 0, ErrSingular
	}
	return complex(z0, 0) * (1 + g) / den, nil
}

func PowerWaveGamma(zin, zs complex128) (complex128, error) {
	den := zin + zs
	if cmplx.Abs(den) <= zeroOhm {
		return 0, ErrSingular
	}
	return (zin - cmplx.Conj(zs)) / den, nil
}

func PowerWaveGammaMag(zin, zs complex128) (float64, error) {
	g, err := PowerWaveGamma(zin, zs)
	if err != nil {
		return 0, err
	}
	return cmplx.Abs(g), nil
}

const MaxVSWR = 1e12

func FiniteOr(v, fallback float64) float64 {
	if math.IsNaN(v) || math.IsInf(v, 0) {
		return fallback
	}
	return v
}

func VSWR(mag float64) float64 {
	if mag < 0 || !isFinite(mag) {
		return math.NaN()
	}
	if mag >= 1 {
		return math.Inf(1)
	}
	return (1 + mag) / (1 - mag)
}

const MaxReturnLossDB = 400.0

func ReturnLossDB(mag float64) float64 {
	if !isFinite(mag) || mag < 0 {
		return 0
	}
	if mag <= 1e-20 {
		return MaxReturnLossDB
	}
	rl := -20 * math.Log10(mag)
	if rl > MaxReturnLossDB {
		return MaxReturnLossDB
	}
	return rl
}

func MismatchLossDB(mag float64) float64 {
	if mag < 0 || !isFinite(mag) {
		return math.NaN()
	}
	if mag >= 1 {
		return math.Inf(1)
	}
	return -10 * math.Log10(1-mag*mag)
}

func IsPassive(g complex128) bool {
	return cmplx.Abs(g) <= 1+1e-9
}
