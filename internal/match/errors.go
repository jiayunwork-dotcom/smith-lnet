package match

import (
	"errors"
	"fmt"
	"strings"

	"smith-lnet/internal/impedance"
)

var (
	ErrTopologyNoSolution   = errors.New("该拓扑无解")
	ErrNoRealizableTopology = errors.New("match: 两种 L 节拓扑都无解")
	ErrVerification         = errors.New("match: 正向验证不通过")
	ErrUnknownTopology      = errors.New("match: 未知拓扑名")
	ErrRatioTooLow          = errors.New("match: 目标电阻高于并联等效电阻，Q 变换无解")
)

func errTopologyNoSolution(t Topology, reason string) error {
	return fmt.Errorf("%w（%s：%s）", ErrTopologyNoSolution, t, reason)
}

func errUnknownTopology(name string) error {
	return fmt.Errorf("%w %q，可选：%s", ErrUnknownTopology, name, strings.Join(topologyNames(), " / "))
}

func errVerification(zin, target impedance.Rect, residual, tol float64) error {
	return fmt.Errorf("%w：Zin = %s，目标 Zs* = %s，相对残差 %.3e 超过容差 %.3e",
		ErrVerification, zin, target, residual, tol)
}

func errGammaIn(mag, tol float64) error {
	return fmt.Errorf("%w：匹配频率上 |Γ_in| = %.3e 超过容差 %.3e", ErrVerification, mag, tol)
}

func errNoRealizableTopology(reasons []string) error {
	return fmt.Errorf("%w：%s", ErrNoRealizableTopology, strings.Join(reasons, "；"))
}
