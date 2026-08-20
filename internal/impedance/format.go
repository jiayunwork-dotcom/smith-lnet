package impedance

import (
	"fmt"
	"math"
	"strings"
)

func (p Rect) String() string {
	return fmt.Sprintf("%.4g %+.4gj Ω", p.R, p.X)
}

func (n Normalized) String() string {
	return fmt.Sprintf("%.4g %+.4gj (Z0 = %.4g Ω)", n.Z.R, n.Z.X, n.Z0)
}

func (r Reflection) String() string {
	var b strings.Builder
	fmt.Fprintf(&b, "Γ = %.6f %+.6fj  |Γ| = %.6f  ∠%.2f°\n", r.Re, r.Im, r.Mag, r.AngleDeg)
	fmt.Fprintf(&b, "z  = %.6f %+.6fj (Z0 = %.4g Ω)\n", r.Normalized.R, r.Normalized.X, r.Z0)
	if math.IsInf(r.VSWR, 1) {
		fmt.Fprintf(&b, "VSWR = ∞  return loss = %.2f dB\n", r.ReturnLossDB)
	} else {
		fmt.Fprintf(&b, "VSWR = %.4f  return loss = %.2f dB\n", r.VSWR, r.ReturnLossDB)
	}
	return b.String()
}

func (c Circle) String() string {
	return fmt.Sprintf("%s: center (%.6f, %.6f) radius %.6f", c.Label, c.CX, c.CY, c.Radius)
}

func (p Point) String() string {
	return fmt.Sprintf("(%.6f, %.6f)", p.Re, p.Im)
}

func (s Spec) String() string {
	var b strings.Builder
	if s.Name != "" {
		fmt.Fprintf(&b, "%s\n", s.Name)
	}
	fmt.Fprintf(&b, "Zs = %s   ZL = %s\n", s.Zs, s.ZL)
	fmt.Fprintf(&b, "f  = %s   Z0 = %.4g Ω\n", FormatHertz(s.F), s.Z0)
	return b.String()
}

func FormatHertz(f float64) string {
	switch {
	case !isFinite(f) || f <= 0:
		return "n/a"
	case f >= 1e9:
		return fmt.Sprintf("%.6g GHz", f/1e9)
	case f >= 1e6:
		return fmt.Sprintf("%.6g MHz", f/1e6)
	case f >= 1e3:
		return fmt.Sprintf("%.6g kHz", f/1e3)
	default:
		return fmt.Sprintf("%.6g Hz", f)
	}
}

func FormatOhm(v float64) string {
	if !isFinite(v) {
		return "n/a"
	}
	return fmt.Sprintf("%.4f Ω", v)
}
