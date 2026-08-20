package match

import (
	"errors"

	"smith-lnet/internal/impedance"
)

// Design returns every realizable L-section solution for the spec. When
// prefer is empty both pinned topologies are tried; otherwise only that
// topology is used and its no-solution reason is reported directly.
func Design(sp impedance.Spec, prefer Topology) ([]Solution, error) {
	sp = sp.WithDefaults()
	if err := sp.Validate(); err != nil {
		return nil, err
	}
	tops, err := requestedTopologies(prefer)
	if err != nil {
		return nil, err
	}
	var all []Solution
	var reasons []string
	var firstTopologyErr error
	for _, t := range tops {
		cands, err := designOne(sp, t)
		if err != nil {
			if errors.Is(err, ErrTopologyNoSolution) {
				if firstTopologyErr == nil {
					firstTopologyErr = err
				}
				reasons = append(reasons, err.Error())
				continue
			}
			return nil, err
		}
		all = append(all, cands...)
	}
	if len(all) == 0 {
		if len(tops) == 1 && firstTopologyErr != nil {
			return nil, firstTopologyErr
		}
		if len(reasons) > 0 {
			return nil, errNoRealizableTopology(reasons)
		}
		return nil, ErrNoRealizableTopology
	}
	out := dedupeSolutions(all)
	for i := range out {
		out[i].Inductance = applyL(out[i].Inductance)
	}
	return out, nil
}

func requestedTopologies(prefer Topology) ([]Topology, error) {
	if prefer == "" {
		return Topologies(), nil
	}
	if !prefer.Valid() {
		return nil, errUnknownTopology(string(prefer))
	}
	return []Topology{prefer}, nil
}

func designOne(sp impedance.Spec, t Topology) ([]Solution, error) {
	var cands []Solution
	var err error
	switch t {
	case ShuntThenSeries:
		cands, err = designShuntThenSeries(sp)
	case SeriesThenShunt:
		cands, err = designSeriesThenShunt(sp)
	default:
		return nil, errUnknownTopology(string(t))
	}
	if err != nil {
		return nil, err
	}
	for i := range cands {
		if err := checkNode(sp, cands[i]); err != nil {
			return nil, err
		}
		if err := verifySolution(sp, &cands[i]); err != nil {
			return nil, err
		}
	}
	return cands, nil
}

func checkNode(sp impedance.Spec, sol Solution) error {
	switch sol.Topology {
	case ShuntThenSeries:
		return shuntThenSeriesNodeCheck(sp, sol)
	case SeriesThenShunt:
		return seriesThenShuntNodeCheck(sp, sol)
	default:
		return nil
	}
}

func nodeTolerance(user float64) float64 {
	if user <= 0 {
		return 1e-6
	}
	return user
}
