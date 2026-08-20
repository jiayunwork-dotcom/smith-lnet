package network

import (
	"fmt"
	"strings"

	"smith-lnet/internal/impedance"
)

type Ladder struct {
	Topology string
	Stages   []Stage
}

func NewLadder(topology string, stages ...Stage) Ladder {
	return Ladder{Topology: topology, Stages: stages}
}

func (l Ladder) Validate() error {
	if len(l.Stages) == 0 {
		return ErrEmptyLadder
	}
	for i, s := range l.Stages {
		if err := s.Element.Validate(); err != nil {
			return fmt.Errorf("network: stage %d (%s): %w", i, s.Position, err)
		}
		if s.Position != PositionShunt && s.Position != PositionSeries {
			return errUnknownPosition(s.Position)
		}
	}
	return nil
}

func (l Ladder) Zin(f float64, zl complex128) (complex128, error) {
	if err := l.Validate(); err != nil {
		return 0, err
	}
	if _, err := impedance.Omega(f); err != nil {
		return 0, err
	}
	z := zl
	for i, s := range l.Stages {
		next, err := s.Apply(z, f)
		if err != nil {
			return 0, fmt.Errorf("network: stage %d (%s): %w", i, s.Position, err)
		}
		z = next
	}
	return z, nil
}

type TracePoint struct {
	Index    int             `json:"index"`
	Position string          `json:"position"`
	Kind     string          `json:"kind"`
	Label    string          `json:"label"`
	Value    float64         `json:"value"`
	Text     string          `json:"text"`
	Z        impedance.Rect  `json:"z"`
}

func (l Ladder) Trace(f float64, zl complex128) ([]TracePoint, error) {
	if err := l.Validate(); err != nil {
		return nil, err
	}
	z := zl
	out := make([]TracePoint, 0, len(l.Stages))
	for i, s := range l.Stages {
		next, err := s.Apply(z, f)
		if err != nil {
			return nil, fmt.Errorf("network: stage %d (%s): %w", i, s.Position, err)
		}
		z = next
		out = append(out, TracePoint{
			Index:    i,
			Position: s.Position.String(),
			Kind:     s.Element.Kind.String(),
			Label:    s.Label,
			Value:    s.Element.Value,
			Text:     FormatValue(s.Element),
			Z:        impedance.Rectangular(z),
		})
	}
	return out, nil
}

func (l Ladder) Elements() []Element {
	out := make([]Element, 0, len(l.Stages))
	for _, s := range l.Stages {
		out = append(out, s.Element)
	}
	return out
}

func (l Ladder) singleValue(kind Kind) (float64, bool) {
	value := 0.0
	count := 0
	for _, s := range l.Stages {
		if s.Element.Kind == kind {
			value = s.Element.Value
			count++
		}
	}
	if count != 1 {
		return 0, false
	}
	return value, true
}

func (l Ladder) Inductance() (float64, bool) {
	return l.singleValue(KindInductor)
}

func (l Ladder) Capacitance() (float64, bool) {
	return l.singleValue(KindCapacitor)
}

func (l Ladder) Describe(f float64) (string, error) {
	var b strings.Builder
	fmt.Fprintf(&b, "topology: %s\n", l.Topology)
	for i, s := range l.Stages {
		line, err := s.Describe(f)
		if err != nil {
			return "", fmt.Errorf("network: stage %d: %w", i, err)
		}
		fmt.Fprintf(&b, "  %d. %s\n", i+1, line)
	}
	return b.String(), nil
}
