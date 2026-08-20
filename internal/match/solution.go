package match

import (
	"fmt"
	"math"
	"strings"

	"smith-lnet/internal/impedance"
	"smith-lnet/internal/network"
)

type Solution struct {
	Topology         Topology              `json:"topology"`
	Description      string                `json:"description"`
	Branch           int                   `json:"branch"`
	Q                float64               `json:"q"`
	RHigh            float64               `json:"rHigh"`
	RLow             float64               `json:"rLow"`
	ShuntSusceptance float64               `json:"shuntSusceptanceS"`
	SeriesReactance  float64               `json:"seriesReactanceOhm"`
	Elements         []network.ElementView `json:"elements"`
	Inductance       float64               `json:"l"`
	Capacitance      float64               `json:"c"`
	InductanceText   string                `json:"lText"`
	CapacitanceText  string                `json:"cText"`
	Zin              impedance.Rect        `json:"zin"`
	Target           impedance.Rect        `json:"target"`
	Residual         float64               `json:"residual"`
	GammaIn          float64               `json:"gammaIn"`
	Trace            []network.TracePoint  `json:"trace"`
	ladder           network.Ladder
}

func (s Solution) Ladder() network.Ladder {
	return s.ladder
}

func (s Solution) Describe() string {
	var b strings.Builder
	fmt.Fprintf(&b, "%s (branch %+d, Q = %.6f)\n", s.Topology, s.Branch, s.Q)
	for _, e := range s.Elements {
		fmt.Fprintf(&b, "  %-6s %-9s %-12s X = %10.4f Ω\n", e.Position, e.Kind, e.Text, e.ReactanceOhm)
	}
	fmt.Fprintf(&b, "  Zin = %s   目标 Zs* = %s\n", s.Zin, s.Target)
	fmt.Fprintf(&b, "  |Zin−Zs*|/|Zs| = %.3e   |Γ_in| = %.3e\n", s.Residual, s.GammaIn)
	return b.String()
}

func (s Solution) sameShapeAs(other Solution) bool {
	if s.Topology != other.Topology || len(s.Elements) != len(other.Elements) {
		return false
	}
	for i := range s.Elements {
		a := s.Elements[i]
		b := other.Elements[i]
		if a.Kind != b.Kind || a.Position != b.Position {
			return false
		}
		scale := math.Max(math.Abs(a.Value), math.Abs(b.Value))
		if scale == 0 {
			continue
		}
		if math.Abs(a.Value-b.Value) > 1e-9*scale {
			return false
		}
	}
	return true
}

func dedupeSolutions(list []Solution) []Solution {
	out := make([]Solution, 0, len(list))
	for _, cand := range list {
		duplicate := false
		for _, kept := range out {
			if kept.sameShapeAs(cand) {
				duplicate = true
				break
			}
		}
		if !duplicate {
			out = append(out, cand)
		}
	}
	return out
}

func finite(v float64) float64 {
	return impedance.FiniteOr(v, 0)
}
