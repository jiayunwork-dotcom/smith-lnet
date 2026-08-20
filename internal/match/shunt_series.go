package match

import (
	"errors"
	"fmt"
	"math"

	"smith-lnet/internal/impedance"
	"smith-lnet/internal/network"
)

func designShuntThenSeries(sp impedance.Spec) ([]Solution, error) {
	zl := sp.LoadZ()
	yl, err := impedance.Admittance(zl)
	if err != nil {
		return nil, err
	}
	gLoad := real(yl)
	bLoad := imag(yl)
	rHigh, err := network.ParallelEquivalentResistance(zl)
	if err != nil {
		return nil, err
	}
	rLow := sp.Zs.R
	q, err := TransformationQ(rHigh, rLow)
	if err != nil {
		if errors.Is(err, ErrRatioTooLow) {
			return nil, errTopologyNoSolution(ShuntThenSeries, fmt.Sprintf(
				"负载并联等效电阻 %.4f Ω 低于源电阻 %.4f Ω，负载侧并联元件只会把等效电阻压得更低",
				rHigh, rLow))
		}
		return nil, err
	}

	out := make([]Solution, 0, 2)
	for _, branch := range []float64{1, -1} {
		bNode := branch * q * gLoad
		bShunt := bNode - bLoad
		xSeries := branch*SeriesReactanceMagnitude(q, rLow) - sp.Zs.X

		shunt, err := network.ElementFromSusceptance(bShunt, sp.F)
		if err != nil {
			return nil, err
		}
		series, err := network.ElementFromReactance(xSeries, sp.F)
		if err != nil {
			return nil, err
		}
		if err := shunt.Validate(); err != nil {
			return nil, errTopologyNoSolution(ShuntThenSeries, err.Error())
		}
		if err := series.Validate(); err != nil {
			return nil, errTopologyNoSolution(ShuntThenSeries, err.Error())
		}
		ladder := network.NewLadder(string(ShuntThenSeries),
			network.ShuntStage(shunt, "负载并联"),
			network.SeriesStage(series, "源侧串联"),
		)
		out = append(out, Solution{
			Topology:         ShuntThenSeries,
			Description:      ShuntThenSeries.Description(),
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

func shuntThenSeriesNodeImpedance(sp impedance.Spec, bShunt float64) (complex128, error) {
	yl, err := impedance.Admittance(sp.LoadZ())
	if err != nil {
		return 0, err
	}
	return impedance.Reciprocal(yl + complex(0, bShunt))
}

func shuntThenSeriesNodeCheck(sp impedance.Spec, sol Solution) error {
	z, err := shuntThenSeriesNodeImpedance(sp, sol.ShuntSusceptance)
	if err != nil {
		return err
	}
	want := sp.Zs.R
	tol := nodeTolerance(sp.Tolerance)
	if math.Abs(real(z)-want) > tol*math.Max(1, want) {
		return fmt.Errorf("match: %s 并联后节点电阻 %.6f Ω 与源电阻 %.6f Ω 不符", ShuntThenSeries, real(z), want)
	}
	return nil
}
