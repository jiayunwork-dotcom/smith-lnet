package network

import (
	"fmt"
)

type Position int

const (
	PositionShunt Position = iota
	PositionSeries
)

func (p Position) String() string {
	switch p {
	case PositionShunt:
		return "shunt"
	case PositionSeries:
		return "series"
	default:
		return "unknown"
	}
}

type Stage struct {
	Position Position
	Element  Element
	Label    string
}

func ShuntStage(e Element, label string) Stage {
	return Stage{Position: PositionShunt, Element: e, Label: label}
}

func SeriesStage(e Element, label string) Stage {
	return Stage{Position: PositionSeries, Element: e, Label: label}
}

func (s Stage) Apply(z complex128, f float64) (complex128, error) {
	if err := s.Element.Validate(); err != nil {
		return 0, err
	}
	if s.Element.Kind == KindNone {
		return z, nil
	}
	ze, err := s.Element.Impedance(f)
	if err != nil {
		return 0, err
	}
	switch s.Position {
	case PositionSeries:
		return SeriesImpedance(z, ze), nil
	case PositionShunt:
		return ParallelImpedance(z, ze)
	default:
		return 0, errUnknownPosition(s.Position)
	}
}

func (s Stage) Describe(f float64) (string, error) {
	x, err := s.Element.Reactance(f)
	if err != nil {
		return "", err
	}
	if s.Element.Kind == KindNone {
		return fmt.Sprintf("%s %s: 无需元件", s.Label, s.Position), nil
	}
	return fmt.Sprintf("%s %s %s = %s (X = %.4f Ω)",
		s.Label, s.Position, s.Element.Kind.Symbol(), FormatValue(s.Element), x), nil
}
