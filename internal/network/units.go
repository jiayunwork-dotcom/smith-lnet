package network

import (
	"fmt"
	"math"
)

var siPrefixes = []struct {
	exp    int
	symbol string
}{
	{-15, "f"},
	{-12, "p"},
	{-9, "n"},
	{-6, "µ"},
	{-3, "m"},
	{0, ""},
	{3, "k"},
	{6, "M"},
	{9, "G"},
}

func FormatEngineering(v float64, unit string) string {
	if math.IsNaN(v) || math.IsInf(v, 0) {
		return "n/a"
	}
	if v == 0 {
		return "0 " + unit
	}
	sign := ""
	if v < 0 {
		sign = "-"
		v = -v
	}
	chosen := siPrefixes[0]
	for _, p := range siPrefixes {
		if v >= math.Pow10(p.exp) {
			chosen = p
		}
	}
	return fmt.Sprintf("%s%.4g %s%s", sign, v/math.Pow10(chosen.exp), chosen.symbol, unit)
}

func FormatValue(e Element) string {
	switch e.Kind {
	case KindInductor:
		return FormatEngineering(e.Value, "H")
	case KindCapacitor:
		return FormatEngineering(e.Value, "F")
	default:
		return "—"
	}
}

func FormatSiemens(b float64) string {
	return FormatEngineering(b, "S")
}
