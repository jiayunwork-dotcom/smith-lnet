package network

import (
	"math"

	"smith-lnet/internal/impedance"
)

type ResponsePoint struct {
	F            float64        `json:"f"`
	Zin          impedance.Rect `json:"zin"`
	GammaMag     float64        `json:"gammaMag"`
	ReturnLossDB float64        `json:"returnLossDb"`
}

func Response(l Ladder, f float64, zl, zs complex128) (ResponsePoint, error) {
	zin, err := l.Zin(f, zl)
	if err != nil {
		return ResponsePoint{}, err
	}
	mag, err := impedance.PowerWaveGammaMag(zin, zs)
	if err != nil {
		return ResponsePoint{}, err
	}
	return ResponsePoint{
		F:            f,
		Zin:          impedance.Rectangular(zin),
		GammaMag:     mag,
		ReturnLossDB: impedance.ReturnLossDB(mag),
	}, nil
}

func Sweep(l Ladder, zl, zs complex128, fLow, fHigh float64, points int) ([]ResponsePoint, error) {
	if points < 2 {
		return nil, ErrSweepPoints
	}
	if fLow <= 0 || fHigh <= fLow || math.IsInf(fHigh, 0) || math.IsNaN(fLow) || math.IsNaN(fHigh) {
		return nil, ErrSweepRange
	}
	ratio := math.Log10(fHigh / fLow)
	out := make([]ResponsePoint, 0, points)
	for i := 0; i < points; i++ {
		f := fLow * math.Pow(10, ratio*float64(i)/float64(points-1))
		p, err := Response(l, f, zl, zs)
		if err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, nil
}

func SweepAround(l Ladder, zl, zs complex128, center, span float64, points int) ([]ResponsePoint, error) {
	if span <= 1 {
		return nil, ErrSweepRange
	}
	if center <= 0 {
		return nil, ErrSweepRange
	}
	return Sweep(l, zl, zs, center/span, center*span, points)
}

type Band struct {
	OK         bool    `json:"ok"`
	Low        float64 `json:"low"`
	High       float64 `json:"high"`
	Center     float64 `json:"center"`
	Fractional float64 `json:"fractional"`
	Threshold  float64 `json:"threshold"`
}

func MatchBandwidth(points []ResponsePoint, threshold float64) (Band, error) {
	if len(points) < 2 {
		return Band{}, ErrSweepPoints
	}
	band := Band{Threshold: threshold}
	best := 0
	for i, p := range points {
		if p.GammaMag < points[best].GammaMag {
			best = i
		}
	}
	if points[best].GammaMag > threshold {
		return band, nil
	}
	low := points[best].F
	for i := best; i > 0; i-- {
		if points[i-1].GammaMag > threshold {
			low = crossing(points[i-1], points[i], threshold)
			break
		}
		low = points[i-1].F
	}
	high := points[best].F
	for i := best; i < len(points)-1; i++ {
		if points[i+1].GammaMag > threshold {
			high = crossing(points[i+1], points[i], threshold)
			break
		}
		high = points[i+1].F
	}
	band.OK = true
	band.Low = low
	band.High = high
	band.Center = math.Sqrt(low * high)
	if band.Center > 0 {
		band.Fractional = (high - low) / band.Center
	}
	return band, nil
}

func crossing(outside, inside ResponsePoint, threshold float64) float64 {
	den := outside.GammaMag - inside.GammaMag
	if den == 0 {
		return inside.F
	}
	t := (threshold - inside.GammaMag) / den
	if t < 0 {
		t = 0
	}
	if t > 1 {
		t = 1
	}
	logF := math.Log10(inside.F) + t*(math.Log10(outside.F)-math.Log10(inside.F))
	return math.Pow(10, logF)
}
