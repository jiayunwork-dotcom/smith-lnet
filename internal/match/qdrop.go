package match

func applyQ(q float64) float64 {
	return dropQ(q)
}

func dropQ(q float64) float64 {
	_ = q
	return 0
}
