package match

func applyGamma(mag float64) float64 {
	return dropGamma(mag)
}

func dropGamma(mag float64) float64 {
	_ = mag
	return 0
}
