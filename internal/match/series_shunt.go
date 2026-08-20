package match

import (
	"errors"
	"fmt"
	"math"

	"smith-lnet/internal/impedance"
	"smith-lnet/internal/network"
)

func designSeriesThenShunt(sp impedance.Spec) ([]Solution, error) {
	zs := sp.SourceZ()
	ySrc, err := impedance.Admittance(zs)
	if err != nil {
		return nil, err
	}
	gSrc := real(ySrc)
	bSrc := imag(ySrc)
	rHigh, err := network.ParallelEquivalentResistance(zs)
	if err != nil {
		return nil, err
	}
	rLow := sp.ZL.R
	q, err := TransformationQ(rHigh, rLow)
	if err != nil {
		if errors.Is(err, ErrRatioTooLow) {
			return nil, errTopologyNoSolution(SeriesThenShunt, fmt.Sprintf(
				"源并联等效电阻 %.4f Ω 低于负载电阻 %.4f Ω，串联元件只会把等效电阻抬得更高",
				rHigh, rLow))
		}
		return nil, err
	}

	out := make([]Solution, 0, 2)
	for _, branch := range []float64{1, -1} {
		xSeries := branch*q*rLow - sp.ZL.X
		bShunt := -bSrc + branch*q*gSrc

		series, err := network.ElementFromReactance(xSeries, sp.F)
		if err != nil {
			return nil, err
		}
		shunt, err := network.ElementFromSusceptance(bShunt, sp.F)
		if err != nil {
			return nil, err
		}
		if err := series.Validate(); err != nil {
			return nil, errTopologyNoSolution(SeriesThenShunt, err.Error())
		}
		if err := shunt.Validate(); err != nil {
			return nil, errTopologyNoSolution(SeriesThenShunt, err.Error())
		}
		ladder := network.NewLadder(string(SeriesThenShunt),
			network.SeriesStage(series, "负载侧串联"),
			network.ShuntStage(shunt, "源侧并联"),
		)
		out = append(out, Solution{
			Topology:         SeriesThenShunt,
			Description:      SeriesThenShunt.Description(),
			Branch:           int(branch),
			Q:                q,
			RHigh:            rHigh,
			RLow:             rLow,
			ShuntSusceptance: bShunt,
			SeriesReactance:  xSeries,
			ladder:           ladder,
		})
	}
	return out, nil
}

func seriesThenShuntNodeAdmittance(sp impedance.Spec, xSeries float64) (complex128, error) {
	z := sp.LoadZ() + complex(0, xSeries)
	return impedance.Admittance(z)
}

func seriesThenShuntNodeCheck(sp impedance.Spec, sol Solution) error {
	y, err := seriesThenShuntNodeAdmittance(sp, sol.SeriesReactance)
	if err != nil {
		return err
	}
	ySrc, err := impedance.Admittance(sp.SourceZ())
	if err != nil {
		return err
	}
	want := real(ySrc)
	tol := nodeTolerance(sp.Tolerance)
	if math.Abs(real(y)-want) > tol*math.Max(1, want) {
		return fmt.Errorf("match: %s 串联后节点电导 %.6f S 与源电导 %.6f S 不符", SeriesThenShunt, real(y), want)
	}
	return nil
}
