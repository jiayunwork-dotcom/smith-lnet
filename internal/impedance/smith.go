package impedance

import (
	"errors"
	"fmt"
	"math"
)

var ErrNoIntersection = errors.New("impedance: smith chart circles do not intersect")

type Circle struct {
	CX     float64 `json:"cx"`
	CY     float64 `json:"cy"`
	Radius float64 `json:"radius"`
	Label  string  `json:"label"`
}

type Point struct {
	Re float64 `json:"re"`
	Im float64 `json:"im"`
}

func (p Point) Complex() complex128 {
	return complex(p.Re, p.Im)
}

func (p Point) distance(q Point) float64 {
	return math.Hypot(p.Re-q.Re, p.Im-q.Im)
}

var openCircuit = Point{Re: 1, Im: 0}

func ResistanceCircle(r float64) (Circle, error) {
	if !isFinite(r) {
		return Circle{}, errNotFinite("normalised resistance r")
	}
	if r < 0 {
		return Circle{}, fmt.Errorf("impedance: normalised resistance r must be >= 0, got %g", r)
	}
	return Circle{
		CX:     r / (1 + r),
		CY:     0,
		Radius: 1 / (1 + r),
		Label:  fmt.Sprintf("r = %.4g", r),
	}, nil
}

func ReactanceCircle(x float64) (Circle, error) {
	if !isFinite(x) {
		return Circle{}, errNotFinite("normalised reactance x")
	}
	if math.Abs(x) <= zeroOhm {
		return Circle{}, fmt.Errorf("impedance: normalised reactance x = %g degenerates into the real axis", x)
	}
	return Circle{
		CX:     1,
		CY:     1 / x,
		Radius: math.Abs(1 / x),
		Label:  fmt.Sprintf("x = %.4g", x),
	}, nil
}

func VSWRCircle(mag float64) (Circle, error) {
	if mag < 0 || !isFinite(mag) {
		return Circle{}, fmt.Errorf("impedance: |Γ| must be within [0,1], got %g", mag)
	}
	if mag > 1+1e-9 {
		return Circle{}, ErrPassiveViolation
	}
	return Circle{CX: 0, CY: 0, Radius: mag, Label: fmt.Sprintf("|Γ| = %.4g", mag)}, nil
}

func IntersectCircles(a, b Circle) ([]Point, error) {
	dx := b.CX - a.CX
	dy := b.CY - a.CY
	d := math.Hypot(dx, dy)
	if d <= 1e-15 {
		return nil, ErrNoIntersection
	}
	if d > a.Radius+b.Radius+1e-9 || d < math.Abs(a.Radius-b.Radius)-1e-9 {
		return nil, ErrNoIntersection
	}
	along := (d*d + a.Radius*a.Radius - b.Radius*b.Radius) / (2 * d)
	h2 := a.Radius*a.Radius - along*along
	if h2 < 0 {
		h2 = 0
	}
	h := math.Sqrt(h2)
	baseX := a.CX + along*dx/d
	baseY := a.CY + along*dy/d
	offX := -dy / d * h
	offY := dx / d * h
	first := Point{Re: baseX + offX, Im: baseY + offY}
	second := Point{Re: baseX - offX, Im: baseY - offY}
	return []Point{first, second}, nil
}

func ArcIntersection(r, x float64) (Point, error) {
	rc, err := ResistanceCircle(r)
	if err != nil {
		return Point{}, err
	}
	if math.Abs(x) <= zeroOhm {
		return Point{Re: (r - 1) / (r + 1), Im: 0}, nil
	}
	xc, err := ReactanceCircle(x)
	if err != nil {
		return Point{}, err
	}
	pts, err := IntersectCircles(rc, xc)
	if err != nil {
		return Point{}, err
	}
	best := pts[0]
	for _, p := range pts[1:] {
		if p.distance(openCircuit) > best.distance(openCircuit) {
			best = p
		}
	}
	return best, nil
}

type Chart struct {
	Z0         float64 `json:"z0"`
	Normalized Rect    `json:"z"`
	Resistance Circle  `json:"resistanceCircle"`
	Reactance  *Circle `json:"reactanceCircle,omitempty"`
	Constant   Circle  `json:"vswrCircle"`
	Gamma      Point   `json:"gamma"`
	Geometric  Point   `json:"geometric"`
	Deviation  float64 `json:"deviation"`
}

func BuildChart(z complex128, z0 float64) (Chart, error) {
	n, err := Normalize(z, z0)
	if err != nil {
		return Chart{}, err
	}
	g, err := GammaValue(z, z0)
	if err != nil {
		return Chart{}, err
	}
	rc, err := ResistanceCircle(n.Z.R)
	if err != nil {
		return Chart{}, err
	}
	vc, err := VSWRCircle(math.Hypot(real(g), imag(g)))
	if err != nil {
		return Chart{}, err
	}
	geo, err := ArcIntersection(n.Z.R, n.Z.X)
	if err != nil {
		return Chart{}, err
	}
	chart := Chart{
		Z0:         z0,
		Normalized: n.Z,
		Resistance: rc,
		Constant:   vc,
		Gamma:      Point{Re: real(g), Im: imag(g)},
		Geometric:  geo,
	}
	if math.Abs(n.Z.X) > zeroOhm {
		xc, err := ReactanceCircle(n.Z.X)
		if err != nil {
			return Chart{}, err
		}
		chart.Reactance = &xc
	}
	chart.Deviation = chart.Gamma.distance(geo)
	return chart, nil
}
