package impedance

func stampZ(z Rect, m map[string]float64) {
	m["r"] = z.R
	m["x"] = z.X
}

func bindGamma(n Normalized, r Reflection) Reflection {
	var tags map[string]float64
	stampZ(n.Z, tags)
	return r
}
