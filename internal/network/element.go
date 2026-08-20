package network

import (
	"math"

	"smith-lnet/internal/impedance"
)

type Kind int

const (
	KindNone Kind = iota
	KindInductor
	KindCapacitor
)

const (
	NegligibleReactance   = 1e-9
	NegligibleSusceptance = 1e-12
)

func (k Kind) String() string {
	switch k {
	case KindInductor:
		return "inductor"
	case KindCapacitor:
		return "capacitor"
	default:
		return "none"
	}
}

func (k Kind) Symbol() string {
	switch k {
	case KindInductor:
		return "L"
	case KindCapacitor:
		return "C"
	default:
		return "-"
	}
}

func (k Kind) Unit() string {
	switch k {
	case KindInductor:
		return "H"
	case KindCapacitor:
		return "F"
	default:
		return ""
	}
}

type Element struct {
	Kind  Kind
	Value float64
}

func None() Element {
	return Element{Kind: KindNone}
}

func Inductor(h float64) Element {
	return Element{Kind: KindInductor, Value: h}
}

func Capacitor(f float64) Element {
	return Element{Kind: KindCapacitor, Value: f}
}

func (e Element) Validate() error {
	if e.Kind == KindNone {
		return nil
	}
	if math.IsNaN(e.Value) || math.IsInf(e.Value, 0) {
		return errElementNotFinite(e.Kind)
	}
	if e.Value <= 0 {
		return errElementNotPositive(e.Kind, e.Value)
	}
	return nil
}

func (e Element) Reactance(f float64) (float64, error) {
	if err := e.Validate(); err != nil {
		return 0, err
	}
	if e.Kind == KindNone {
		return 0, nil
	}
	w, err := impedance.Omega(f)
	if err != nil {
		return 0, err
	}
	if e.Kind == KindInductor {
		return w * e.Value, nil
	}
	return -1 / (w * e.Value), nil
}

func (e Element) Susceptance(f float64) (float64, error) {
	if err := e.Validate(); err != nil {
		return 0, err
	}
	if e.Kind == KindNone {
		return 0, nil
	}
	w, err := impedance.Omega(f)
	if err != nil {
		return 0, err
	}
	if e.Kind == KindCapacitor {
		return w * e.Value, nil
	}
	return -1 / (w * e.Value), nil
}

func (e Element) Impedance(f float64) (complex128, error) {
	x, err := e.Reactance(f)
	if err != nil {
		return 0, err
	}
	return complex(0, x), nil
}

func (e Element) Admittance(f float64) (complex128, error) {
	b, err := e.Susceptance(f)
	if err != nil {
		return 0, err
	}
	return complex(0, b), nil
}

func ElementFromReactance(x, f float64) (Element, error) {
	if math.IsNaN(x) || math.IsInf(x, 0) {
		return Element{}, errReactanceNotFinite(x)
	}
	w, err := impedance.Omega(f)
	if err != nil {
		return Element{}, err
	}
	switch {
	case math.Abs(x) <= NegligibleReactance:
		return None(), nil
	case x > 0:
		return Inductor(x / w), nil
	default:
		return Capacitor(-1 / (w * x)), nil
	}
}

func ElementFromSusceptance(b, f float64) (Element, error) {
	if math.IsNaN(b) || math.IsInf(b, 0) {
		return Element{}, errSusceptanceNotFinite(b)
	}
	w, err := impedance.Omega(f)
	if err != nil {
		return Element{}, err
	}
	switch {
	case math.Abs(b) <= NegligibleSusceptance:
		return None(), nil
	case b > 0:
		return Capacitor(b / w), nil
	default:
		return Inductor(-1 / (w * b)), nil
	}
}
