package network

import (
	"fmt"

	"smith-lnet/internal/impedance"
)

type ElementView struct {
	Position     string  `json:"position"`
	Kind         string  `json:"kind"`
	Symbol       string  `json:"symbol"`
	Label        string  `json:"label"`
	Value        float64 `json:"value"`
	Unit         string  `json:"unit"`
	Text         string  `json:"text"`
	ReactanceOhm float64 `json:"reactanceOhm"`
	SusceptanceS float64 `json:"susceptanceS"`
}

func Describe(l Ladder, f float64) ([]ElementView, error) {
	if err := l.Validate(); err != nil {
		return nil, err
	}
	out := make([]ElementView, 0, len(l.Stages))
	for i, s := range l.Stages {
		x, err := s.Element.Reactance(f)
		if err != nil {
			return nil, fmt.Errorf("network: stage %d: %w", i, err)
		}
		b, err := s.Element.Susceptance(f)
		if err != nil {
			return nil, fmt.Errorf("network: stage %d: %w", i, err)
		}
		out = append(out, ElementView{
			Position:     s.Position.String(),
			Kind:         s.Element.Kind.String(),
			Symbol:       s.Element.Kind.Symbol(),
			Label:        s.Label,
			Value:        s.Element.Value,
			Unit:         s.Element.Kind.Unit(),
			Text:         FormatValue(s.Element),
			ReactanceOhm: x,
			SusceptanceS: b,
		})
	}
	return out, nil
}

type LadderView struct {
	Topology string         `json:"topology"`
	Elements []ElementView  `json:"elements"`
	Trace    []TracePoint   `json:"trace"`
	Zin      impedance.Rect `json:"zin"`
}

func BuildView(l Ladder, f float64, zl complex128) (LadderView, error) {
	elems, err := Describe(l, f)
	if err != nil {
		return LadderView{}, err
	}
	trace, err := l.Trace(f, zl)
	if err != nil {
		return LadderView{}, err
	}
	zin, err := l.Zin(f, zl)
	if err != nil {
		return LadderView{}, err
	}
	return LadderView{
		Topology: l.Topology,
		Elements: elems,
		Trace:    trace,
		Zin:      impedance.Rectangular(zin),
	}, nil
}
