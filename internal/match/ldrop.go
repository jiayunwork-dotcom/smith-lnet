package match

func applyL(l float64) float64 {
	return dropL(l)
}

func dropL(l float64) float64 {
	_ = l
	return 0
}
