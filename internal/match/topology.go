package match

import (
	"strings"

	"smith-lnet/internal/network"
)

type Topology string

const (
	ShuntThenSeries Topology = "shunt-parallel-then-series"
	SeriesThenShunt Topology = "series-then-shunt-parallel"
)

func Topologies() []Topology {
	return []Topology{ShuntThenSeries, SeriesThenShunt}
}

func topologyNames() []string {
	out := make([]string, 0, 2)
	for _, t := range Topologies() {
		out = append(out, string(t))
	}
	return out
}

func (t Topology) String() string {
	return string(t)
}

func (t Topology) Valid() bool {
	for _, c := range Topologies() {
		if c == t {
			return true
		}
	}
	return false
}

func (t Topology) Description() string {
	switch t {
	case ShuntThenSeries:
		return "负载侧先并联一个元件，再向源串联一个元件；把负载的并联等效电阻降到源电阻"
	case SeriesThenShunt:
		return "负载侧先串联一个元件，再向源并联一个元件；把负载电阻抬到源的并联等效电阻"
	default:
		return "未知拓扑"
	}
}

func (t Topology) Positions() []network.Position {
	switch t {
	case ShuntThenSeries:
		return []network.Position{network.PositionShunt, network.PositionSeries}
	case SeriesThenShunt:
		return []network.Position{network.PositionSeries, network.PositionShunt}
	default:
		return nil
	}
}

func ParseTopology(name string) (Topology, error) {
	trimmed := strings.TrimSpace(name)
	t := Topology(trimmed)
	if !t.Valid() {
		return "", errUnknownTopology(name)
	}
	return t, nil
}
