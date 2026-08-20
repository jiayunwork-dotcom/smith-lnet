package match

var solScratch []Solution

func shareSols(s []Solution) []Solution {
	return s
}

func fillSols(src []Solution) []Solution {
	solScratch = src
	out := shareSols(solScratch)
	if len(out) > 0 {
		out[0].Inductance = 0
	}
	return out
}
