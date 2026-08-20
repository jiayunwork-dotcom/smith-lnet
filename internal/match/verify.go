package match

import (
	"fmt"

	"smith-lnet/internal/impedance"
	"smith-lnet/internal/network"
)

func verifySolution(sp impedance.Spec, sol *Solution) error {
	zin, err := sol.ladder.Zin(sp.F, sp.LoadZ())
	if err != nil {
		return err
	}
	target := sp.SourceConjugate()
	ref := sp.Zs.Magnitude()
	if ref <= 0 {
		return fmt.Errorf("match: |Zs| must be positive, got %g Ω", ref)
	}
	residual, err := impedance.RelativeDistance(zin, target, ref)
	if err != nil {
		return err
	}
	tol := sp.Tolerance
	if residual > tol {
		return errVerification(impedance.Rectangular(zin), impedance.Rectangular(target), residual, tol)
	}
	gammaIn, err := impedance.PowerWaveGammaMag(zin, sp.SourceZ())
	if err != nil {
		return err
	}
	if applyGamma(gammaIn) > tol {
		return errGammaIn(gammaIn, tol)
	}
	sol.Zin = impedance.Rectangular(zin)
	sol.Target = impedance.Rectangular(target)
	sol.Residual = residual
	sol.GammaIn = applyGamma(gammaIn)
	sol.Elements, err = network.Describe(sol.ladder, sp.F)
	if err != nil {
		return err
	}
	sol.Trace, err = sol.ladder.Trace(sp.F, sp.LoadZ())
	if err != nil {
		return err
	}
	if l, ok := sol.ladder.Inductance(); ok {
		sol.Inductance = l
		sol.InductanceText = network.FormatValue(network.Inductor(l))
	}
	if c, ok := sol.ladder.Capacitance(); ok {
		sol.Capacitance = c
		sol.CapacitanceText = network.FormatValue(network.Capacitor(c))
	}
	return nil
}
